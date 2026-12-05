package worksheets

// The AI grading tier (WORKSHEETS.md W6).
//
// W3's auto-grader stays the deterministic path. This service runs only for
// answers it marked needs_ai, which are the ai and auto_then_ai items. It
// reuses a cached verdict for the same normalized answer, otherwise calls
// the shared Claude client, and appends the exchange to worksheet_grading_log.
// A confident correct or incorrect verdict is stored. A partial verdict, a
// low-confidence verdict, an unusable reply, or an API failure is routed to
// the teacher queue so the student is never failed by an outage. API
// failures count on the existing ai_grading incident. Refusals, cut-offs,
// unparseable verdicts, and quota refusals do not.
//
// With no service installed, answers stay pending_ai. That is the ungraded
// state, and startup logs a warning when ANTHROPIC_API_KEY is unset. A
// pending_ai answer whose job never settles (no service, a lost job at a
// redeploy, a store failure) joins the teacher review queue after ten
// minutes (ListPendingTeacherQueue), so it is never stranded.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
	"glossias/src/pkg/worksheets/grading"
)

const (
	// AIConfidenceMin is the confidence below which a correct or incorrect
	// verdict still goes to the teacher. The spec calls this "low-confidence"
	// and does not give a number; 0.8 is the cutoff used here. A partial
	// verdict goes to the teacher at any confidence.
	AIConfidenceMin = 0.8

	aiMaxConcurrent = 4
	aiJobTimeout    = 90 * time.Second
	aiStoreTimeout  = 5 * time.Second
	// contextRuneCap keeps a linked story or passage from dominating the prompt.
	contextRuneCap = 6000
)

// AIGradingService grades worksheet answers in the background after a check
// or a submit has stored them as pending_ai. A nil service is safe to call.
type AIGradingService struct {
	grader  models.WorksheetGrader
	log     *slog.Logger
	sem     chan struct{}
	wg      sync.WaitGroup
	timeout time.Duration
	now     func() time.Time
}

// aiJob is one answer the auto-grader handed to the AI tier.
type aiJob struct {
	UserID      string
	Item        Item
	Answer      json.RawMessage
	PartKey     string
	Language    string
	GradedMarks []string
	StoryID     *int
	Parts       []grading.PartResult
	Parent      itemStimulus
}

// NewAIGradingService wires a grader into the worksheet pipeline.
func NewAIGradingService(grader models.WorksheetGrader, logger *slog.Logger) *AIGradingService {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &AIGradingService{
		grader:  grader,
		log:     logger,
		sem:     make(chan struct{}, aiMaxConcurrent),
		timeout: aiJobTimeout,
		now:     time.Now,
	}
}

// Enqueue grades each answer off the request path. The caller has already
// stored the answers as pending_ai.
func (s *AIGradingService) Enqueue(jobs []aiJob) {
	if s == nil || s.grader == nil {
		return
	}
	for _, job := range jobs {
		s.wg.Go(func() {
			s.sem <- struct{}{}
			defer func() { <-s.sem }()
			ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
			defer cancel()
			if err := s.grade(ctx, job); err != nil {
				s.log.Error("Worksheet AI grading failed; answer left pending",
					"error", err, "userID", job.UserID, "itemID", job.Item.ID)
			}
		})
	}
}

// Close waits for in-flight grading to finish.
func (s *AIGradingService) Close() {
	if s == nil {
		return
	}
	s.wg.Wait()
}

var installedAI atomic.Pointer[AIGradingService]

// SetAIGrading installs the service Check and Submit enqueue into. nil
// leaves pending_ai answers ungraded.
func SetAIGrading(s *AIGradingService) { installedAI.Store(s) }

func currentAIGrading() *AIGradingService { return installedAI.Load() }

// grade resolves one answer: cache, then the model, then the teacher queue.
func (s *AIGradingService) grade(ctx context.Context, job aiJob) error {
	norm := normalizedAnswer(job)
	if norm != "" {
		cached, err := GetAIVerdict(ctx, job.Item.ID, job.PartKey, norm)
		if err == nil {
			storeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), aiStoreTimeout)
			defer cancel()
			_, err := s.applyVerdict(storeCtx, job, cached.Verdict, floatOrZero(cached.Confidence), cached.Feedback)
			return err
		}
		if !errors.Is(err, ErrNotFound) {
			s.log.WarnContext(ctx, "Could not read the AI verdict cache", "error", err, "itemID", job.Item.ID)
		}
	}

	prompt := s.activePrompt(ctx)
	req := s.request(ctx, job, prompt.Text)
	if !models.AllowWorksheetGrading(job.UserID, s.now()) {
		s.log.Warn("Worksheet grading quota exceeded; sending the answer to the teacher",
			"userID", job.UserID, "itemID", job.Item.ID)
		storeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), aiStoreTimeout)
		defer cancel()
		// Quota refusals are not an API outage, so they do not touch the streak.
		s.logExchange(storeCtx, job, prompt.ID, req, models.ProduceGradeTrace{}, models.WorksheetGrade{}, models.ErrGradingQuotaExceeded)
		return s.routeToTeacher(storeCtx, job)
	}

	grade, trace, err := s.grader.GradeWorksheet(ctx, req)
	models.NoteGradingAPIOutcome(ctx, s.log, err)

	storeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), aiStoreTimeout)
	defer cancel()
	s.logExchange(storeCtx, job, prompt.ID, req, trace, grade, err)
	if err != nil {
		// Fail open: the teacher queue holds the answer until the model can grade it.
		return s.routeToTeacher(storeCtx, job)
	}
	applied, err := s.applyVerdict(storeCtx, job, grade.Verdict, grade.Confidence, grade.Feedback)
	if err != nil {
		return err
	}
	// A verdict that matched no row graded an answer that has since changed
	// (or a key that has since been replaced); it is not cached.
	if applied && norm != "" {
		s.remember(storeCtx, job, norm, prompt.ID, grade)
	}
	return nil
}

func (s *AIGradingService) activePrompt(ctx context.Context) GradingPrompt {
	prompt, err := GetActiveGradingPrompt(ctx)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			s.log.WarnContext(ctx, "Could not read the active worksheet grading prompt; using the built-in default", "error", err)
		}
		return GradingPrompt{Text: models.DefaultWorksheetGradingSystemPrompt}
	}
	return prompt
}

func (s *AIGradingService) request(ctx context.Context, job aiJob, system string) models.WorksheetGradeRequest {
	stim := mergedStimulus(job)
	accepted, aliases, reference, rubric := keyFields(job.Item)
	slips, finalForm := markNotes(job.Parts)
	return models.WorksheetGradeRequest{
		SystemPrompt:      system,
		ItemType:          job.Item.Type,
		Language:          grading.AnswerLanguage(job.Language, stim.Language),
		GradedMarks:       job.GradedMarks,
		Prompt:            stim.Prompt,
		PictureFacts:      stim.PictureFacts,
		PersonCue:         cueText(stim.PersonCue),
		AnswerAsAddressed: stim.AnswerAsAddressed,
		Accepted:          accepted,
		Aliases:           aliases,
		Reference:         reference,
		Rubric:            rubric,
		StoryText:         s.storyText(ctx, job.StoryID),
		PassageText:       s.passageText(ctx, passageIDOf(job.Item)),
		ExactMiss:         len(accepted) > 0,
		MarkSlips:         slips,
		FinalFormSlip:     finalForm,
		StudentAnswer:     answerText(job.Item.Type, job.Answer),
	}
}

func (s *AIGradingService) applyVerdict(ctx context.Context, job aiJob, verdict string, confidence float64, feedback string) (bool, error) {
	state, source, points := decide(verdict, confidence, job.Item.Points)
	return s.settle(ctx, job, state, source, feedback, &confidence, points, verdict)
}

func (s *AIGradingService) routeToTeacher(ctx context.Context, job aiJob) error {
	_, err := s.settle(ctx, job, StatePendingTeacher, "", "", nil, nil, "")
	return err
}

// decide turns a model verdict into the row to store. Partial and
// low-confidence verdicts earn nothing until a teacher settles them.
func decide(verdict string, confidence, points float64) (state, source string, awarded *float64) {
	if confidence < AIConfidenceMin {
		return StatePendingTeacher, "", nil
	}
	switch verdict {
	case models.WorksheetVerdictCorrect:
		p := points
		return StateCorrect, "ai", &p
	case models.WorksheetVerdictIncorrect:
		zero := 0.0
		return StateIncorrect, "ai", &zero
	default:
		return StatePendingTeacher, "", nil
	}
}

func (s *AIGradingService) settle(ctx context.Context, job aiJob, state, source, feedback string, confidence, points *float64, modelVerdict string) (bool, error) {
	// The verdict and the gradebook row commit together. A student who
	// reopened the answer (zero rows) keeps the newer response, and the
	// score is left as it was. The match includes the answer value, so a
	// verdict for an older answer never lands on a newer one.
	applied := false
	_, err := UpdateScoreTx(ctx, job.UserID, job.Item.WorksheetID, func(txCtx context.Context, current Score) (Score, error) {
		n, err := queries.SettleWorksheetAIResponse(txCtx, db.SettleWorksheetAIResponseParams{
			UserID:        job.UserID,
			ItemID:        int32(job.Item.ID),
			PartKey:       job.PartKey,
			State:         state,
			VerdictSource: source,
			AiConfidence:  formatFloat(confidence),
			Feedback:      feedback,
			PointsAwarded: formatFloat(points),
			Value:         string(job.Answer),
		})
		if err != nil {
			return Score{}, err
		}
		if n == 0 {
			return current, nil
		}
		applied = true
		items, err := ListItems(txCtx, job.Item.WorksheetID)
		if err != nil {
			return Score{}, err
		}
		responses, err := ListResponses(txCtx, job.Item.WorksheetID, job.UserID)
		if err != nil {
			return Score{}, err
		}
		next := current
		next.Points, next.MaxPoints, next.PendingCount = Tally(items, responses)
		if submitted(&current) {
			if next.PendingCount == 0 {
				next.Status = ScoreGraded
			} else {
				next.Status = ScoreSubmitted
			}
		}
		if err := s.recordAIEvent(txCtx, job, state, modelVerdict, feedback, confidence, points); err != nil {
			return Score{}, err
		}
		return next, nil
	})
	return applied && err == nil, err
}

func (s *AIGradingService) recordAIEvent(ctx context.Context, job aiJob, state, verdict, feedback string, confidence, points *float64) error {
	payload := map[string]any{"state": state}
	if verdict != "" {
		payload["verdict"] = verdict
	}
	if confidence != nil {
		payload["confidence"] = *confidence
	}
	if points != nil {
		payload["points"] = *points
	}
	if feedback != "" {
		payload["feedback"] = feedback
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return queries.InsertWorksheetEvents(ctx, db.InsertWorksheetEventsParams{
		UserID:      job.UserID,
		WorksheetID: int32(job.Item.WorksheetID),
		ItemIds:     []int32{int32(job.Item.ID)},
		PartKeys:    []string{job.PartKey},
		Events:      []string{"ai_grade"},
		Values:      []string{string(raw)},
	})
}

func (s *AIGradingService) remember(ctx context.Context, job aiJob, norm string, promptID int, grade models.WorksheetGrade) {
	conf := grade.Confidence
	var version *int
	if promptID > 0 {
		version = &promptID
	}
	if _, err := SaveAIVerdict(ctx, AIVerdict{
		ItemID:           job.Item.ID,
		PartKey:          job.PartKey,
		NormalizedAnswer: norm,
		Verdict:          grade.Verdict,
		Confidence:       &conf,
		Feedback:         grade.Feedback,
		PromptVersion:    version,
	}); err != nil {
		s.log.Error("Failed to cache the AI verdict", "error", err, "itemID", job.Item.ID)
	}
}

func (s *AIGradingService) logExchange(ctx context.Context, job aiJob, promptID int, req models.WorksheetGradeRequest, trace models.ProduceGradeTrace, grade models.WorksheetGrade, callErr error) {
	entry := GradingLog{
		UserID:          job.UserID,
		WorksheetID:     job.Item.WorksheetID,
		ItemID:          job.Item.ID,
		PartKey:         job.PartKey,
		StudentAnswer:   req.StudentAnswer,
		ReferenceAnswer: req.Reference,
		Model:           trace.Model,
		UserPrompt:      trace.UserPrompt,
		RawResponse:     trace.RawResponse,
		StopReason:      trace.StopReason,
	}
	if entry.ReferenceAnswer == "" && len(req.Accepted) > 0 {
		entry.ReferenceAnswer = strings.Join(req.Accepted, "\n")
	}
	if trace.Model != "" {
		in, out, cache := trace.InputTokens, trace.OutputTokens, trace.CacheReadInputTokens
		ms := int(trace.Latency.Milliseconds())
		entry.InputTokens, entry.OutputTokens, entry.CacheReadInputTokens = &in, &out, &cache
		entry.LatencyMs = &ms
	}
	if promptID > 0 {
		entry.PromptID = &promptID
	}
	if callErr != nil {
		entry.Error = callErr.Error()
	} else {
		entry.Verdict = grade.Verdict
		conf := grade.Confidence
		entry.Confidence = &conf
		entry.Feedback = grade.Feedback
	}
	if _, err := RecordGrading(ctx, entry); err != nil {
		s.log.Error("Failed to write the worksheet grading log", "error", err, "itemID", job.Item.ID)
	}
}

func (s *AIGradingService) storyText(ctx context.Context, id *int) string {
	if id == nil || *id < 1 || queries == nil {
		return ""
	}
	rows, err := queries.GetStoryLines(ctx, int32(*id))
	if err != nil {
		s.log.WarnContext(ctx, "Could not read the linked story for AI grading", "error", err, "storyID", *id)
		return ""
	}
	var b strings.Builder
	for _, row := range rows {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%d %s", row.LineNumber, row.Text)
	}
	return clipRunes(b.String())
}

func (s *AIGradingService) passageText(ctx context.Context, id *int) string {
	if id == nil || *id < 1 {
		return ""
	}
	passage, err := GetPassage(ctx, *id)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			s.log.WarnContext(ctx, "Could not read the passage for AI grading", "error", err, "passageID", *id)
		}
		return ""
	}
	return clipRunes(passageLines(passage.Lines))
}

// enqueueAI hands the answers a check or submit just stored as pending_ai
// to the grading service. It adds no queries of its own.
func enqueueAI(userID string, s session, items map[int]Item, answers map[int]Response, outcomes []ItemOutcome) {
	svc := currentAIGrading()
	if svc == nil {
		return
	}
	jobs := make([]aiJob, 0, len(outcomes))
	for _, outcome := range outcomes {
		if outcome.State != StatePendingAI {
			continue
		}
		item, ok := items[outcome.ItemID]
		answer, answered := answers[outcome.ItemID]
		if !ok || !answered {
			continue
		}
		job := aiJob{
			UserID:      userID,
			Item:        item,
			Answer:      answer.Value,
			PartKey:     answer.PartKey,
			Language:    s.sheet.LanguageCode,
			GradedMarks: grading.EffectiveGradedMarks(s.settings.GradedMarks, item.GradedMarks),
			StoryID:     s.sheet.StoryID,
			Parts:       outcome.Parts,
		}
		if item.ParentID != nil {
			if parent, ok := items[*item.ParentID]; ok {
				job.Parent = stimulusFrom(parent.Config)
			}
		}
		jobs = append(jobs, job)
	}
	svc.Enqueue(jobs)
}

// ---- what the model is shown ----

type itemStimulus struct {
	Prompt            string
	Language          string
	PictureFacts      string
	PersonCue         string
	AnswerAsAddressed bool
}

func stimulusFrom(raw json.RawMessage) itemStimulus {
	var cfg struct {
		Prompt            json.RawMessage `json:"prompt"`
		Language          string          `json:"language"`
		PictureFacts      string          `json:"picture_facts"`
		PersonCue         string          `json:"person_cue"`
		AnswerAsAddressed bool            `json:"answer_as_addressed"`
	}
	_ = json.Unmarshal(raw, &cfg)
	return itemStimulus{
		Prompt:            plainText(cfg.Prompt),
		Language:          cfg.Language,
		PictureFacts:      strings.TrimSpace(cfg.PictureFacts),
		PersonCue:         strings.TrimSpace(cfg.PersonCue),
		AnswerAsAddressed: cfg.AnswerAsAddressed,
	}
}

func mergedStimulus(job aiJob) itemStimulus {
	own := stimulusFrom(job.Item.Config)
	if own.PictureFacts == "" {
		own.PictureFacts = job.Parent.PictureFacts
	}
	if own.PersonCue == "" {
		own.PersonCue = job.Parent.PersonCue
	}
	if !own.AnswerAsAddressed {
		own.AnswerAsAddressed = job.Parent.AnswerAsAddressed
	}
	if own.Prompt == "" {
		own.Prompt = job.Parent.Prompt
	}
	return own
}

func keyFields(item Item) (accepted, aliases []string, reference, rubric string) {
	switch item.Type {
	case "cloze":
		var key struct {
			Blanks map[string]struct {
				Accepted []string `json:"accepted"`
			} `json:"blanks"`
		}
		if err := json.Unmarshal(item.AnswerKey, &key); err != nil {
			return nil, nil, "", ""
		}
		ids := make([]string, 0, len(key.Blanks))
		for id := range key.Blanks {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			for _, answer := range key.Blanks[id].Accepted {
				accepted = append(accepted, id+": "+answer)
			}
		}
		return accepted, nil, "", ""
	case "select":
		var key struct {
			Targets []struct {
				Label string `json:"label"`
				Text  string `json:"text"`
			} `json:"targets"`
		}
		if err := json.Unmarshal(item.AnswerKey, &key); err != nil {
			return nil, nil, "", ""
		}
		for _, target := range key.Targets {
			line := target.Text
			if target.Label != "" {
				line = target.Label + ": " + target.Text
			}
			accepted = append(accepted, line)
		}
		return accepted, nil, "", ""
	default:
		var key struct {
			Accepted  []string   `json:"accepted"`
			Aliases   []string   `json:"aliases"`
			Reference string     `json:"reference"`
			Rubric    string     `json:"rubric"`
			Targets   [][]string `json:"targets"`
		}
		if err := json.Unmarshal(item.AnswerKey, &key); err != nil {
			return nil, nil, "", ""
		}
		accepted = append(accepted, key.Accepted...)
		for _, target := range key.Targets {
			accepted = append(accepted, strings.Join(target, " / "))
		}
		return accepted, key.Aliases, key.Reference, key.Rubric
	}
}

func answerText(itemType string, raw json.RawMessage) string {
	switch itemType {
	case "cloze":
		var value struct {
			Blanks map[string]string `json:"blanks"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return strings.TrimSpace(string(raw))
		}
		ids := make([]string, 0, len(value.Blanks))
		for id := range value.Blanks {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		lines := make([]string, 0, len(ids))
		for _, id := range ids {
			lines = append(lines, id+": "+value.Blanks[id])
		}
		return strings.Join(lines, "\n")
	case "select":
		var value struct {
			Selections []struct {
				Label string `json:"label"`
				Unit  int    `json:"unit"`
			} `json:"selections"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return strings.TrimSpace(string(raw))
		}
		lines := make([]string, len(value.Selections))
		for i, sel := range value.Selections {
			lines[i] = sel.Label + " unit " + strconv.Itoa(sel.Unit)
		}
		return strings.Join(lines, "\n")
	default:
		var value struct {
			Text  string   `json:"text"`
			Items []string `json:"items"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return strings.TrimSpace(string(raw))
		}
		if len(value.Items) > 0 {
			return strings.Join(value.Items, "\n")
		}
		return value.Text
	}
}

func normalizedAnswer(job aiJob) string {
	stim := mergedStimulus(job)
	return normalizeResponse(job.Item.Type, grading.AnswerLanguage(job.Language, stim.Language), job.GradedMarks, job.Answer)
}

// normalizeResponse is the verdict-cache key. Sets are sorted so the same
// words in a different order share a verdict; cloze blanks are keyed by id.
func normalizeResponse(itemType, lang string, marks []string, raw json.RawMessage) string {
	switch itemType {
	case "cloze":
		var value struct {
			Blanks map[string]string `json:"blanks"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return strings.TrimSpace(string(raw))
		}
		ids := make([]string, 0, len(value.Blanks))
		for id := range value.Blanks {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		parts := make([]string, 0, len(ids))
		for _, id := range ids {
			parts = append(parts, id+"="+grading.Normalize(lang, value.Blanks[id], marks))
		}
		return strings.Join(parts, "\n")
	case "select":
		var value struct {
			Selections []struct {
				Label string `json:"label"`
				Unit  int    `json:"unit"`
			} `json:"selections"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return strings.TrimSpace(string(raw))
		}
		parts := make([]string, len(value.Selections))
		for i, sel := range value.Selections {
			parts[i] = sel.Label + ":" + strconv.Itoa(sel.Unit)
		}
		slices.Sort(parts)
		return strings.Join(parts, "\n")
	default:
		var value struct {
			Text  string   `json:"text"`
			Items []string `json:"items"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return strings.TrimSpace(string(raw))
		}
		if len(value.Items) > 0 {
			parts := make([]string, 0, len(value.Items))
			for _, item := range value.Items {
				if strings.TrimSpace(item) == "" {
					continue
				}
				parts = append(parts, grading.Normalize(lang, item, marks))
			}
			slices.Sort(parts)
			return strings.Join(parts, "\n")
		}
		return grading.Normalize(lang, value.Text, marks)
	}
}

func markNotes(parts []grading.PartResult) (slips []string, finalForm bool) {
	seen := map[string]bool{}
	for _, part := range parts {
		finalForm = finalForm || part.FinalFormSlip
		for _, slip := range part.MarkSlips {
			if seen[slip] {
				continue
			}
			seen[slip] = true
			slips = append(slips, slip)
		}
	}
	return slips, finalForm
}

func cueText(cue string) string {
	labels := map[string]string{
		"1cs": "1cs, first person common singular",
		"1cp": "1cp, first person common plural",
		"2ms": "2ms, second person masculine singular",
		"2fs": "2fs, second person feminine singular",
		"2mp": "2mp, second person masculine plural",
		"2fp": "2fp, second person feminine plural",
		"3ms": "3ms, third person masculine singular",
		"3fs": "3fs, third person feminine singular",
		"3mp": "3mp, third person masculine plural",
		"3fp": "3fp, third person feminine plural",
	}
	if label, ok := labels[cue]; ok {
		return label
	}
	return cue
}

func plainText(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return trimmed
	}
	var b strings.Builder
	collectText(v, &b)
	return strings.Join(strings.Fields(b.String()), " ")
}

func collectText(v any, b *strings.Builder) {
	switch node := v.(type) {
	case map[string]any:
		if text, ok := node["text"].(string); ok {
			b.WriteString(text)
			b.WriteByte(' ')
		}
		// Walk content in order. Ranging the whole node would shuffle
		// sibling runs, because map iteration order is random.
		if content, ok := node["content"].([]any); ok {
			for _, child := range content {
				collectText(child, b)
			}
		}
	case []any:
		for _, child := range node {
			collectText(child, b)
		}
	}
}

func passageIDOf(item Item) *int {
	if item.PassageID != nil {
		return item.PassageID
	}
	var cfg struct {
		PassageID *int `json:"passage_id"`
	}
	_ = json.Unmarshal(item.Config, &cfg)
	return cfg.PassageID
}

func passageLines(raw json.RawMessage) string {
	var lines []struct {
		Label string `json:"label"`
		Text  string `json:"text"`
	}
	if err := json.Unmarshal(raw, &lines); err != nil || len(lines) == 0 {
		return plainText(raw)
	}
	var b strings.Builder
	for _, line := range lines {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		if line.Label != "" {
			b.WriteString(line.Label)
			b.WriteByte(' ')
		}
		b.WriteString(line.Text)
	}
	return strings.TrimSpace(b.String())
}

func clipRunes(s string) string {
	r := []rune(s)
	if len(r) <= contextRuneCap {
		return s
	}
	return string(r[:contextRuneCap]) + "…"
}

func formatFloat(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func floatOrZero(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
