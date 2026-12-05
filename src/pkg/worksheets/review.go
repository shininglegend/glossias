package worksheets

// The teacher review queue (WORKSHEETS.md W7).
//
// W6 leaves partial, low-confidence, and failed AI grades in pending_teacher.
// A teacher accepts, rejects, or marks partial, and can promote a written
// answer onto the key. Adding to the key re-grades everyone who gave that
// answer. A change that would lower points already awarded is refused until
// the teacher confirms it.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"glossias/schemas/worksheets"
	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
	"glossias/src/pkg/worksheets/grading"
)

// ErrPointLoss is returned when a regrade or a teacher verdict would lower
// points that were already awarded and the caller did not confirm it.
var ErrPointLoss = errors.New("regrade would remove points")

// PointLoss is one student whose awarded points would fall.
type PointLoss struct {
	UserID string  `json:"userId"`
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

// PointLossError carries every student who would lose points.
type PointLossError struct {
	Losses []PointLoss
}

func (e *PointLossError) Error() string { return ErrPointLoss.Error() }
func (e *PointLossError) Unwrap() error { return ErrPointLoss }

// ReviewAnswer is one student's answer waiting on the teacher.
type ReviewAnswer struct {
	UserID  string          `json:"userId"`
	PartKey string          `json:"partKey,omitempty"`
	Value   json.RawMessage `json:"value"`
	// State is pending_teacher, or pending_ai for an answer whose AI job
	// has not settled after ten minutes (lost job or no AI service).
	State        string    `json:"state"`
	Feedback     string    `json:"feedback,omitempty"`
	AIConfidence *float64  `json:"aiConfidence,omitempty"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// ReviewGroup is one item and every answer in the class still waiting on it.
type ReviewGroup struct {
	ItemID    int             `json:"itemId"`
	Position  int             `json:"position"`
	Type      string          `json:"type"`
	Points    float64         `json:"points"`
	Grading   string          `json:"grading"`
	Config    json.RawMessage `json:"config"`
	AnswerKey json.RawMessage `json:"answerKey,omitempty"`
	Answers   []ReviewAnswer  `json:"answers"`
}

// ReviewQueue is the pending-teacher queue for one worksheet, grouped by item.
// Code, Title and LanguageCode let the review page label the sheet and set
// the direction of answers without loading the editor document.
type ReviewQueue struct {
	WorksheetID  int           `json:"worksheetId"`
	Code         string        `json:"code"`
	Title        string        `json:"title,omitempty"`
	LanguageCode string        `json:"languageCode"`
	Groups       []ReviewGroup `json:"groups"`
}

// ReviewVerdict is a teacher's decision on one student's answer.
// Verdict is accept, reject, or partial. Partial requires Points.
// Promote adds a written answer to the key, which re-grades the class.
type ReviewVerdict struct {
	UserID   string   `json:"userId"`
	PartKey  string   `json:"partKey,omitempty"`
	Verdict  string   `json:"verdict"`
	Feedback string   `json:"feedback,omitempty"`
	Points   *float64 `json:"points,omitempty"`
	Promote  bool     `json:"promote,omitempty"`
}

// ReviewApplied is what a successful review write changed.
type ReviewApplied struct {
	Graded   int  `json:"graded"`
	Promoted bool `json:"promoted"`
}

// ListReviewQueue reads every answer on a worksheet that is waiting for the teacher.
func ListReviewQueue(ctx context.Context, worksheetID int) (ReviewQueue, error) {
	if err := ready(); err != nil {
		return ReviewQueue{}, err
	}
	if worksheetID < 1 {
		return ReviewQueue{}, fmt.Errorf("%w: worksheet", ErrInvalid)
	}
	rows, err := queries.ListPendingTeacherQueue(ctx, int32(worksheetID))
	if err != nil {
		return ReviewQueue{}, err
	}
	out := ReviewQueue{WorksheetID: worksheetID, Groups: []ReviewGroup{}}
	index := map[int]int{}
	for _, row := range rows {
		id := int(row.ItemID)
		at, ok := index[id]
		if !ok {
			points, err := floatOf(row.Points)
			if err != nil {
				return ReviewQueue{}, err
			}
			out.Groups = append(out.Groups, ReviewGroup{
				ItemID: id, Position: int(row.Position), Type: row.Type,
				Points: points, Grading: row.Grading,
				Config: rawMessage(row.Config), AnswerKey: rawMessage(row.AnswerKey),
				Answers: []ReviewAnswer{},
			})
			at = len(out.Groups) - 1
			index[id] = at
		}
		out.Groups[at].Answers = append(out.Groups[at].Answers, ReviewAnswer{
			UserID: row.UserID, PartKey: row.PartKey, Value: rawMessage(row.Value), State: row.State,
			Feedback: textOf(row.Feedback), AIConfidence: float4Ptr(row.AiConfidence),
			UpdatedAt: timeOf(row.UpdatedAt),
		})
	}
	return out, nil
}

// ApplyReview records teacher verdicts for one item. Promote extends the key
// and re-grades the class. Points already awarded are not lowered unless confirm is set.
func ApplyReview(ctx context.Context, actor string, itemID int, verdicts []ReviewVerdict, confirm bool) (ReviewApplied, error) {
	if err := ready(); err != nil {
		return ReviewApplied{}, err
	}
	if actor == "" || itemID < 1 || len(verdicts) == 0 {
		return ReviewApplied{}, fmt.Errorf("%w: a teacher, an item, and a verdict are required", ErrInvalid)
	}
	var jobs []aiJob
	var applied ReviewApplied
	err := models.WithTransaction(ctx, func(txCtx context.Context) error {
		item, err := GetItem(txCtx, itemID)
		if err != nil {
			return err
		}
		sheet, err := GetWorksheet(txCtx, item.WorksheetID)
		if err != nil {
			return err
		}
		rows, err := queries.ListWorksheetResponsesByItem(txCtx, int32(item.ID))
		if err != nil {
			return err
		}
		responses, err := responsesOf(rows)
		if err != nil {
			return err
		}
		promoted, newKey, err := promoteAnswers(item, sheet, responses, verdicts)
		if err != nil {
			return err
		}
		if promoted {
			if err := bumpVersion(txCtx, sheet.ID, sheet.Version); err != nil {
				return err
			}
			item.AnswerKey = newKey
			if err := saveItemKey(txCtx, item); err != nil {
				return err
			}
			if err := queries.DeleteWorksheetAIVerdictsByItem(txCtx, int32(item.ID)); err != nil {
				return err
			}
			applied.Promoted = true
		}
		// Only a key change re-grades the rest of the class. A plain
		// verdict touches the students it names and nobody else.
		var graded int
		graded, jobs, err = regradeItemFrom(txCtx, item, sheet, confirm, verdicts, actor, promoted, regradeInputs{responses: responses})
		applied.Graded = graded
		return err
	})
	if err != nil {
		return ReviewApplied{}, err
	}
	if svc := currentAIGrading(); svc != nil && len(jobs) > 0 {
		svc.Enqueue(jobs)
	}
	return applied, nil
}

// regradeItem grades stored answers against the item's current key and writes
// the rows that changed. overlays are teacher verdicts and win over the
// automatic result. class re-grades every answer already graded (after a key
// or grading change); without it only the overlay students are touched. A
// teacher verdict is never replaced by the automatic grade. A lower point
// total is refused unless confirm is set.
//
// Score rows are locked before any answer is written, the same order the AI
// settle uses, and the answers are read again under those locks so the plan
// is not computed from rows another transaction has just settled.
func regradeItem(ctx context.Context, item Item, sheet Worksheet, confirm bool, overlays []ReviewVerdict, actor string, class bool) (int, []aiJob, error) {
	return regradeItemFrom(ctx, item, sheet, confirm, overlays, actor, class, regradeInputs{})
}

// regradeInputs are rows a caller already read in the same transaction, so
// the regrade does not read them again.
type regradeInputs struct {
	// responses are the item's answers read before the score locks; they only
	// pick the students to lock. nil reads them.
	responses []Response
	// charts holds every chart the item may use. nil loads them.
	charts *chartIndex
}

// regradeItemFrom is regradeItem with rows the caller already has.
func regradeItemFrom(ctx context.Context, item Item, sheet Worksheet, confirm bool, overlays []ReviewVerdict, actor string, class bool, in regradeInputs) (int, []aiJob, error) {
	responses := in.responses
	if responses == nil {
		var err error
		if responses, err = itemResponses(ctx, item.ID); err != nil {
			return 0, nil, err
		}
	}
	users, err := regradeCandidates(responses, overlays, class)
	if err != nil || len(users) == 0 {
		return 0, nil, err
	}
	locked, err := lockScores(ctx, item.WorksheetID, users)
	if err != nil {
		return 0, nil, err
	}
	responses, err = itemResponses(ctx, item.ID)
	if err != nil {
		return 0, nil, err
	}
	plans, losses, err := planGrades(ctx, item, sheet, responses, overlays, class, in.charts)
	if err != nil {
		return 0, nil, err
	}
	// A student whose first answer arrived between the two reads holds no
	// lock here; their own check grades it against the new key.
	plans = slices.DeleteFunc(plans, func(p gradePlan) bool { _, ok := locked[p.userID]; return !ok })
	losses = slices.DeleteFunc(losses, func(l PointLoss) bool { _, ok := locked[l.UserID]; return !ok })
	if len(losses) > 0 && !confirm {
		return 0, nil, &PointLossError{Losses: losses}
	}
	if len(plans) == 0 {
		return 0, nil, nil
	}
	if err := writePlans(ctx, item, plans, actor, locked); err != nil {
		return 0, nil, err
	}
	if err := remarkChartCells(ctx, plans); err != nil {
		return 0, nil, err
	}
	return len(plans), aiJobsFor(item, sheet, plans), nil
}

// remarkChartCells brings the accumulated chart cells of re-graded grid
// answers in line with the new verdicts, in one statement.
func remarkChartCells(ctx context.Context, plans []gradePlan) error {
	var p db.RegradeWorksheetChartCellsParams
	for _, plan := range plans {
		if plan.chart == nil {
			continue
		}
		values, err := responseCells(plan.answer)
		if err != nil {
			return err
		}
		graded := map[string]bool{}
		for _, part := range plan.parts {
			graded[part.Key] = part.Correct
		}
		for _, blank := range plan.chart.Blanks {
			value, ok := values[blank.ID]
			if !ok {
				continue
			}
			correct := ""
			if flag, ok := graded[blank.ID]; ok {
				correct = strconv.FormatBool(flag)
			}
			p.UserIds = append(p.UserIds, plan.userID)
			p.ChartIds = append(p.ChartIds, int32(plan.chart.ChartID))
			p.RowKeys = append(p.RowKeys, blank.Row)
			p.ColKeys = append(p.ColKeys, blank.Col)
			p.Values = append(p.Values, value)
			p.Corrects = append(p.Corrects, correct)
		}
	}
	if len(p.UserIds) == 0 {
		return nil
	}
	return queries.RegradeWorksheetChartCells(ctx, p)
}

func itemResponses(ctx context.Context, itemID int) ([]Response, error) {
	rows, err := queries.ListWorksheetResponsesByItem(ctx, int32(itemID))
	if err != nil {
		return nil, err
	}
	return responsesOf(rows)
}

// regradeCandidates lists the students a regrade may write: the overlay
// students, plus every student with a graded answer when class is set.
func regradeCandidates(responses []Response, overlays []ReviewVerdict, class bool) ([]string, error) {
	answered := map[string]bool{}
	for _, response := range responses {
		if response.PartKey == "" {
			answered[response.UserID] = true
		}
	}
	var users []string
	seen := map[string]bool{}
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			users = append(users, id)
		}
	}
	for _, verdict := range overlays {
		if verdict.UserID == "" {
			return nil, fmt.Errorf("%w: verdict user", ErrInvalid)
		}
		if !answered[verdict.UserID] {
			return nil, fmt.Errorf("%w: no answer from %s", ErrInvalid, verdict.UserID)
		}
		add(verdict.UserID)
	}
	if class {
		for _, response := range responses {
			if response.PartKey == "" && classRegradable(response) {
				add(response.UserID)
			}
		}
	}
	return users, nil
}

// classRegradable reports whether a key change may re-grade this answer. An
// answer the student has not checked stays theirs to check, and a teacher
// verdict always wins.
func classRegradable(response Response) bool {
	return response.State != StateSaved && response.VerdictSource != "teacher"
}

type gradePlan struct {
	userID   string
	partKey  string
	state    string
	source   string
	feedback string
	points   *float64
	answer   json.RawMessage
	parts    []grading.PartResult
	event    string
	// chart is set for a chart-backed grid: its blanks map parts to cells.
	chart *gradedChart
}

// planGrades works out the new grade of each answer. known, when set, holds
// the item's chart; nil loads it.
func planGrades(ctx context.Context, item Item, sheet Worksheet, responses []Response, overlays []ReviewVerdict, class bool, known *chartIndex) ([]gradePlan, []PointLoss, error) {
	byUser := map[string]Response{}
	for _, response := range responses {
		if response.PartKey == "" {
			byUser[response.UserID] = response
		}
	}
	overlay := map[string]ReviewVerdict{}
	for _, verdict := range overlays {
		if verdict.UserID == "" {
			return nil, nil, fmt.Errorf("%w: verdict user", ErrInvalid)
		}
		if _, ok := byUser[verdict.UserID]; !ok {
			return nil, nil, fmt.Errorf("%w: no answer from %s", ErrInvalid, verdict.UserID)
		}
		overlay[verdict.UserID] = verdict
	}
	var charts chartIndex
	if known != nil {
		charts = *known
	} else {
		var err error
		if charts, err = gradingCharts(ctx, sheet.CourseID, map[int]Item{item.ID: item}, []int{item.ID}); err != nil {
			return nil, nil, err
		}
	}
	var plans []gradePlan
	var losses []PointLoss
	seen := map[string]bool{}
	for _, response := range responses {
		if response.PartKey != "" || seen[response.UserID] {
			continue
		}
		seen[response.UserID] = true
		verdict, teacher := overlay[response.UserID]
		if !teacher && (!class || !classRegradable(response)) {
			continue
		}
		plan, err := automaticPlan(charts, item, sheet, response)
		if err != nil {
			return nil, nil, err
		}
		event := "regrade"
		if teacher {
			plan, err = teacherPlan(item, plan, verdict)
			if err != nil {
				return nil, nil, err
			}
			event = "teacher_grade"
		} else {
			// The AI already settled this answer and the new key does not
			// settle it outright: the AI verdict stands rather than the
			// answer going back into a queue.
			if response.VerdictSource == "ai" && pendingState(plan.state) {
				continue
			}
			if !gradeChanged(response, plan) {
				continue
			}
		}
		plan.event = event
		before := awardedPoints(response)
		after := awardedOf(plan.state, plan.points)
		if roundCents(after) < roundCents(before) {
			losses = append(losses, PointLoss{UserID: response.UserID, Before: before, After: after})
		}
		plans = append(plans, plan)
	}
	return plans, losses, nil
}

func pendingState(state string) bool {
	return state == StatePendingAI || state == StatePendingTeacher
}

func automaticPlan(charts chartIndex, item Item, sheet Worksheet, response Response) (gradePlan, error) {
	expanded, chart, err := charts.apply(item)
	if err != nil {
		return gradePlan{}, err
	}
	settings := ParseSettings(sheet.Settings)
	result, err := grading.Grade(grading.Item{
		Type:        expanded.Type,
		Points:      expanded.Points,
		Grading:     expanded.Grading,
		Language:    sheet.LanguageCode,
		GradedMarks: grading.EffectiveGradedMarks(settings.GradedMarks, expanded.GradedMarks),
		Config:      expanded.Config,
		Key:         expanded.AnswerKey,
	}, response.Value)
	if err != nil {
		return gradePlan{}, err
	}
	check, _ := storedVerdict(expanded, result)
	return gradePlan{
		userID: response.UserID, partKey: response.PartKey,
		state: check.State, source: check.VerdictSource,
		points: check.PointsAwarded, answer: response.Value, parts: result.Parts,
		chart: chart,
	}, nil
}

func teacherPlan(item Item, base gradePlan, verdict ReviewVerdict) (gradePlan, error) {
	feedback := strings.TrimSpace(verdict.Feedback)
	if len(feedback) > 2000 {
		return gradePlan{}, fmt.Errorf("%w: feedback is too long", ErrInvalid)
	}
	state, points, err := teacherOutcome(item.Points, verdict)
	if err != nil {
		return gradePlan{}, err
	}
	base.state = state
	base.source = "teacher"
	base.points = points
	base.feedback = feedback
	return base, nil
}

func teacherOutcome(maxPoints float64, verdict ReviewVerdict) (string, *float64, error) {
	switch verdict.Verdict {
	case "accept":
		points := roundCents(maxPoints)
		return StateCorrect, &points, nil
	case "reject":
		points := 0.0
		return StateIncorrect, &points, nil
	case "partial":
		if verdict.Points == nil || *verdict.Points < 0 || *verdict.Points > maxPoints {
			return "", nil, fmt.Errorf("%w: partial points must be between 0 and the item total", ErrInvalid)
		}
		points := roundCents(*verdict.Points)
		return StatePartial, &points, nil
	default:
		return "", nil, fmt.Errorf("%w: verdict must be accept, reject, or partial", ErrInvalid)
	}
}

func gradeChanged(response Response, plan gradePlan) bool {
	if response.State != plan.state || response.VerdictSource != plan.source || response.Feedback != plan.feedback {
		return true
	}
	switch {
	case response.PointsAwarded == nil && plan.points == nil:
		return false
	case response.PointsAwarded == nil || plan.points == nil:
		return true
	default:
		return roundCents(*response.PointsAwarded) != roundCents(*plan.points)
	}
}

func awardedPoints(response Response) float64 {
	if response.PointsAwarded == nil || response.State == StatePendingAI || response.State == StatePendingTeacher {
		return 0
	}
	return *response.PointsAwarded
}

func awardedOf(state string, points *float64) float64 {
	if points == nil || state == StatePendingAI || state == StatePendingTeacher {
		return 0
	}
	return *points
}

func writePlans(ctx context.Context, item Item, plans []gradePlan, actor string, locked map[string]Score) error {
	n := len(plans)
	users := make([]string, n)
	parts := make([]string, n)
	states := make([]string, n)
	sources := make([]string, n)
	feedbacks := make([]string, n)
	points := make([]string, n)
	events := make([]string, n)
	values := make([]string, n)
	ids := make([]string, 0, n)
	seen := map[string]bool{}
	for i, plan := range plans {
		users[i] = plan.userID
		parts[i] = plan.partKey
		states[i] = plan.state
		sources[i] = plan.source
		feedbacks[i] = plan.feedback
		points[i] = formatPoints(plan.points)
		events[i] = plan.event
		raw, err := json.Marshal(map[string]any{
			"state": plan.state, "points": plan.points, "source": plan.source,
		})
		if err != nil {
			return err
		}
		values[i] = string(raw)
		if !seen[plan.userID] {
			seen[plan.userID] = true
			ids = append(ids, plan.userID)
		}
	}
	// One statement writes the verdicts and their review events.
	if err := queries.SetWorksheetResponseVerdicts(ctx, db.SetWorksheetResponseVerdictsParams{
		WorksheetID: int32(item.WorksheetID), ItemID: int32(item.ID), ActorID: actor,
		UserIds: users, PartKeys: parts, States: states,
		VerdictSources: sources, Feedbacks: feedbacks, Points: points,
		Events: events, Values: values,
	}); err != nil {
		return err
	}
	return refreshLockedScores(ctx, item.WorksheetID, ids, locked)
}

// refreshScores recomputes the gradebook rows of these students.
func refreshScores(ctx context.Context, worksheetID int, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	locked, err := lockScores(ctx, worksheetID, userIDs)
	if err != nil {
		return err
	}
	return refreshLockedScores(ctx, worksheetID, userIDs, locked)
}

// lockScores creates any missing score rows and locks them FOR UPDATE.
func lockScores(ctx context.Context, worksheetID int, userIDs []string) (map[string]Score, error) {
	if err := queries.EnsureWorksheetScores(ctx, db.EnsureWorksheetScoresParams{
		WorksheetID: int32(worksheetID), UserIds: userIDs,
	}); err != nil {
		return nil, err
	}
	rows, err := queries.LockWorksheetScoresForUsers(ctx, db.LockWorksheetScoresForUsersParams{
		WorksheetID: int32(worksheetID), UserIds: userIDs,
	})
	if err != nil {
		return nil, err
	}
	scores := make(map[string]Score, len(rows))
	for _, row := range rows {
		score, err := toScore(row)
		if err != nil {
			return nil, err
		}
		scores[score.UserID] = score
	}
	return scores, nil
}

// refreshLockedScores recomputes score rows the caller already locked.
func refreshLockedScores(ctx context.Context, worksheetID int, userIDs []string, scores map[string]Score) error {
	if len(userIDs) == 0 {
		return nil
	}
	items, err := ListItems(ctx, worksheetID)
	if err != nil {
		return err
	}
	rows, err := queries.ListWorksheetResponsesForUsers(ctx, db.ListWorksheetResponsesForUsersParams{
		WorksheetID: int32(worksheetID), UserIds: userIDs,
	})
	if err != nil {
		return err
	}
	responses, err := responsesOf(rows)
	if err != nil {
		return err
	}
	byUser := map[string][]Response{}
	for _, response := range responses {
		byUser[response.UserID] = append(byUser[response.UserID], response)
	}
	params := db.UpsertWorksheetScoresParams{WorksheetID: int32(worksheetID)}
	for _, userID := range userIDs {
		current, ok := scores[userID]
		if !ok {
			return fmt.Errorf("%w: score for %s", ErrNotFound, userID)
		}
		next := current
		next.Points, next.MaxPoints, next.PendingCount = Tally(items, byUser[userID])
		if submitted(&current) {
			if next.PendingCount == 0 {
				next.Status = ScoreGraded
			} else {
				next.Status = ScoreSubmitted
			}
		}
		params.UserIds = append(params.UserIds, userID)
		params.Statuses = append(params.Statuses, next.Status)
		params.Points = append(params.Points, strconv.FormatFloat(next.Points, 'f', -1, 64))
		params.MaxPoints = append(params.MaxPoints, strconv.FormatFloat(next.MaxPoints, 'f', -1, 64))
		params.Pendings = append(params.Pendings, strconv.Itoa(next.PendingCount))
		params.SubmittedAts = append(params.SubmittedAts, formatTime(next.SubmittedAt))
	}
	return queries.UpsertWorksheetScores(ctx, params)
}

func aiJobsFor(item Item, sheet Worksheet, plans []gradePlan) []aiJob {
	settings := ParseSettings(sheet.Settings)
	var jobs []aiJob
	for _, plan := range plans {
		if plan.state != StatePendingAI {
			continue
		}
		jobs = append(jobs, aiJob{
			UserID: plan.userID, Item: item, Answer: plan.answer, PartKey: plan.partKey,
			Language:    sheet.LanguageCode,
			GradedMarks: grading.EffectiveGradedMarks(settings.GradedMarks, item.GradedMarks),
			StoryID:     sheet.StoryID, Parts: plan.parts,
		})
	}
	return jobs
}

func saveItemKey(ctx context.Context, item Item) error {
	points, err := numeric(item.Points)
	if err != nil {
		return err
	}
	_, err = queries.UpdateWorksheetItem(ctx, db.UpdateWorksheetItemParams{
		ItemID:        int32(item.ID),
		ParentID:      pgInt(item.ParentID),
		Position:      int32(item.Position),
		Type:          item.Type,
		SchemaVersion: int32(item.SchemaVersion),
		Points:        points,
		Grading:       item.Grading,
		PassageID:     pgInt(item.PassageID),
		Config:        string(item.Config),
		AnswerKey:     jsonOrNull(item.AnswerKey),
		GradedMarks:   slices.Clone(item.GradedMarks),
		ReviewFlags:   nonNilStrings(item.ReviewFlags),
	})
	return err
}

// ---- promote ----

func promoteAnswers(item Item, sheet Worksheet, responses []Response, verdicts []ReviewVerdict) (bool, json.RawMessage, error) {
	var want []ReviewVerdict
	for _, verdict := range verdicts {
		if verdict.Promote {
			if verdict.Verdict != "accept" {
				return false, nil, fmt.Errorf("%w: promote requires an accept verdict", ErrInvalid)
			}
			want = append(want, verdict)
		}
	}
	if len(want) == 0 {
		return false, nil, nil
	}
	byUser := map[string]Response{}
	for _, response := range responses {
		if response.PartKey == "" {
			byUser[response.UserID] = response
		}
	}
	settings := ParseSettings(sheet.Settings)
	marks := grading.EffectiveGradedMarks(settings.GradedMarks, item.GradedMarks)
	lang := grading.AnswerLanguage(sheet.LanguageCode, configuredLanguage(item.Config))
	key := item.AnswerKey
	changed := false
	for _, verdict := range want {
		response, ok := byUser[verdict.UserID]
		if !ok {
			return false, nil, fmt.Errorf("%w: no answer from %s", ErrInvalid, verdict.UserID)
		}
		next, grew, err := addPromoted(item.Type, lang, marks, key, response.Value)
		if err != nil {
			return false, nil, err
		}
		if grew {
			key = next
			changed = true
		}
	}
	if !changed {
		return false, nil, nil
	}
	if err := validatePromotedKey(item.Type, key); err != nil {
		return false, nil, err
	}
	return true, key, nil
}

func configuredLanguage(raw json.RawMessage) string {
	var cfg struct {
		Language string `json:"language"`
	}
	_ = json.Unmarshal(raw, &cfg)
	return cfg.Language
}

func addPromoted(itemType, lang string, marks []string, key, value json.RawMessage) (json.RawMessage, bool, error) {
	switch itemType {
	case TypeResponse:
		text, items, err := responseAnswer(value)
		if err != nil {
			return nil, false, err
		}
		if len(items) > 0 || text == "" {
			return nil, false, fmt.Errorf("%w: promote a single written answer", ErrInvalid)
		}
		return appendAccepted(lang, marks, key, []string{text})
	case TypeCloze:
		blanks, err := clozeAnswer(value)
		if err != nil {
			return nil, false, err
		}
		return appendClozeAccepted(lang, marks, key, blanks)
	default:
		return nil, false, fmt.Errorf("%w: only written answers can be promoted", ErrInvalid)
	}
}

func responseAnswer(raw json.RawMessage) (string, []string, error) {
	var value struct {
		Text  string   `json:"text"`
		Items []string `json:"items"`
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", nil, fmt.Errorf("%w: answer", ErrInvalid)
	}
	return strings.TrimSpace(value.Text), value.Items, nil
}

func clozeAnswer(raw json.RawMessage) (map[string]string, error) {
	var value struct {
		Blanks map[string]string `json:"blanks"`
	}
	if err := json.Unmarshal(raw, &value); err != nil || len(value.Blanks) == 0 {
		return nil, fmt.Errorf("%w: cloze answer", ErrInvalid)
	}
	return value.Blanks, nil
}

func appendAccepted(lang string, marks []string, key json.RawMessage, texts []string) (json.RawMessage, bool, error) {
	doc, err := keyObject(key)
	if err != nil {
		return nil, false, err
	}
	var accepted []string
	if raw, ok := doc["accepted"]; ok {
		_ = json.Unmarshal(raw, &accepted)
	}
	grew := false
	for _, text := range texts {
		text = strings.TrimSpace(text)
		if text == "" || acceptedCovers(lang, marks, accepted, text) {
			continue
		}
		accepted = append(accepted, text)
		grew = true
	}
	if !grew {
		return key, false, nil
	}
	raw, err := json.Marshal(accepted)
	if err != nil {
		return nil, false, err
	}
	doc["accepted"] = raw
	out, err := json.Marshal(doc)
	return out, err == nil, err
}

func appendClozeAccepted(lang string, marks []string, key json.RawMessage, blanks map[string]string) (json.RawMessage, bool, error) {
	var doc struct {
		Blanks map[string]struct {
			Accepted []string `json:"accepted"`
		} `json:"blanks"`
		Rest map[string]json.RawMessage `json:"-"`
	}
	obj, err := keyObject(key)
	if err != nil {
		return nil, false, err
	}
	if raw, ok := obj["blanks"]; ok {
		if err := json.Unmarshal(raw, &doc.Blanks); err != nil {
			return nil, false, fmt.Errorf("%w: cloze key", ErrInvalid)
		}
	}
	if doc.Blanks == nil {
		doc.Blanks = map[string]struct {
			Accepted []string `json:"accepted"`
		}{}
	}
	grew := false
	for id, text := range blanks {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		slot := doc.Blanks[id]
		if acceptedCovers(lang, marks, slot.Accepted, text) {
			continue
		}
		slot.Accepted = append(slot.Accepted, text)
		doc.Blanks[id] = slot
		grew = true
	}
	if !grew {
		return key, false, nil
	}
	raw, err := json.Marshal(doc.Blanks)
	if err != nil {
		return nil, false, err
	}
	obj["blanks"] = raw
	out, err := json.Marshal(obj)
	return out, err == nil, err
}

func keyObject(key json.RawMessage) (map[string]json.RawMessage, error) {
	trimmed := strings.TrimSpace(string(key))
	if trimmed == "" || trimmed == "null" {
		return map[string]json.RawMessage{}, nil
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(key, &doc); err != nil {
		return nil, fmt.Errorf("%w: answer key", ErrInvalid)
	}
	if doc == nil {
		doc = map[string]json.RawMessage{}
	}
	return doc, nil
}

func acceptedCovers(lang string, marks, accepted []string, text string) bool {
	want := grading.Normalize(lang, text, marks)
	if want == "" {
		return true
	}
	for _, answer := range accepted {
		if grading.Normalize(lang, answer, marks) == want {
			return true
		}
	}
	return false
}

func validatePromotedKey(itemType string, key json.RawMessage) error {
	if err := registry.ValidateAnswerKey(itemType, key); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return nil
}

func formatPoints(points *float64) string {
	if points == nil {
		return ""
	}
	return strconv.FormatFloat(*points, 'f', -1, 64)
}

func formatTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}
