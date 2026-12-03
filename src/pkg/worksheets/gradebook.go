package worksheets

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

// Gradebook is one course's matrix: students down the side, published
// worksheets across the top. Cells come from worksheet_scores. A student
// with no row yet has an empty cell. Totals use each worksheet's expected
// points as the denominator, so an unstarted sheet still counts.
type Gradebook struct {
	CourseID    int                  `json:"course_id"`
	Section     string               `json:"section"`
	Worksheets  []GradebookWorksheet `json:"worksheets"`
	Students    []GradebookStudent   `json:"students"`
	TotalPoints float64              `json:"total_points"`
	TotalMax    float64              `json:"total_max"`
}

// GradebookWorksheet is one column.
type GradebookWorksheet struct {
	ID             int      `json:"id"`
	Code           string   `json:"code"`
	Week           int      `json:"week"`
	Part           int      `json:"part"`
	Title          string   `json:"title,omitempty"`
	ExpectedPoints *float64 `json:"expected_points,omitempty"`
	TotalPoints    float64  `json:"total_points"`
	TotalMax       float64  `json:"total_max"`
}

// GradebookStudent is one row. Cells line up with Worksheets.
type GradebookStudent struct {
	UserID      string          `json:"user_id"`
	Email       string          `json:"email"`
	Name        string          `json:"name"`
	Cells       []GradebookCell `json:"cells"`
	TotalPoints float64         `json:"total_points"`
	TotalMax    float64         `json:"total_max"`
}

// GradebookCell is one student on one worksheet. Points is nil when the
// student has no score row.
type GradebookCell struct {
	WorksheetID  int        `json:"worksheet_id"`
	Status       string     `json:"status,omitempty"`
	Points       *float64   `json:"points,omitempty"`
	MaxPoints    *float64   `json:"max_points,omitempty"`
	PendingCount int        `json:"pending_count,omitempty"`
	SubmittedAt  *time.Time `json:"submitted_at,omitempty"`
}

// GradebookDetail is one cell: the student's answers, including soft-deleted
// items, and the answer key the teacher compares them with.
type GradebookDetail struct {
	Worksheet GradebookWorksheet `json:"worksheet"`
	Student   GradebookStudent   `json:"student"`
	Score     *GradebookCell     `json:"score,omitempty"`
	Answers   []GradebookAnswer  `json:"answers"`
}

// GradebookAnswer is one item and every part the student stored for it.
type GradebookAnswer struct {
	ItemID    int             `json:"item_id"`
	ParentID  *int            `json:"parent_id,omitempty"`
	Position  int             `json:"position"`
	Type      string          `json:"type"`
	Points    float64         `json:"points"`
	Grading   string          `json:"grading"`
	Prompt    string          `json:"prompt,omitempty"`
	AnswerKey json.RawMessage `json:"answer_key,omitempty"`
	Deleted   bool            `json:"deleted,omitempty"`
	Parts     []GradebookPart `json:"parts"`
}

// GradebookPart is one stored response on an item.
type GradebookPart struct {
	PartKey       string          `json:"part_key,omitempty"`
	Value         json.RawMessage `json:"value,omitempty"`
	State         string          `json:"state,omitempty"`
	VerdictSource string          `json:"verdict_source,omitempty"`
	Feedback      string          `json:"feedback,omitempty"`
	PointsAwarded *float64        `json:"points_awarded,omitempty"`
	UpdatedAt     *time.Time      `json:"updated_at,omitempty"`
}

// ReadingSpeed is one duration answer, kept so a teacher can see reading
// time change across the year. PairKey links the before and after readings
// on an "a" worksheet.
type ReadingSpeed struct {
	UserID       string     `json:"user_id"`
	Email        string     `json:"email,omitempty"`
	Name         string     `json:"name,omitempty"`
	WorksheetID  int        `json:"worksheet_id"`
	Code         string     `json:"code"`
	Week         int        `json:"week"`
	Part         int        `json:"part"`
	Title        string     `json:"title,omitempty"`
	ItemID       int        `json:"item_id"`
	Position     int        `json:"position"`
	Label        string     `json:"label,omitempty"`
	PairKey      string     `json:"pair_key,omitempty"`
	Minutes      int        `json:"minutes"`
	Seconds      int        `json:"seconds"`
	TotalSeconds int        `json:"total_seconds"`
	State        string     `json:"state,omitempty"`
	UpdatedAt    time.Time  `json:"updated_at"`
	SubmittedAt  *time.Time `json:"submitted_at,omitempty"`
}

// Gradebook loads the matrix for a course. section uses the same values as
// the story roster: empty or "all", "unassigned", or a section course id.
// The caller must already have checked that the user may read this course.
func OpenGradebook(ctx context.Context, courseID int, section string) (Gradebook, error) {
	if err := ready(); err != nil {
		return worksheetsEmpty(), err
	}
	if courseID < 1 {
		return worksheetsEmpty(), fmt.Errorf("%w: course_id", ErrInvalid)
	}
	if _, err := models.GetCourse(ctx, int32(courseID)); err != nil {
		return worksheetsEmpty(), err
	}
	scope, err := models.ResolveStoryRosterScope(ctx, int32(courseID), section)
	if err != nil {
		return worksheetsEmpty(), err
	}
	people, err := listGradebookStudents(ctx, scope)
	if err != nil {
		return worksheetsEmpty(), err
	}
	sheets, err := listGradebookWorksheets(ctx, courseID)
	if err != nil {
		return worksheetsEmpty(), err
	}
	scores, err := ListScoresByCourse(ctx, courseID)
	if err != nil {
		return worksheetsEmpty(), err
	}
	return assembleGradebook(courseID, section, people, sheets, scores), nil
}

// GradebookDetail returns one student's answers on one published worksheet
// in the course. A draft, or a worksheet from another course, is not found.
func OpenGradebookCell(ctx context.Context, courseID, worksheetID int, userID string) (GradebookDetail, error) {
	if err := ready(); err != nil {
		return GradebookDetail{}, err
	}
	if courseID < 1 || worksheetID < 1 || userID == "" {
		return GradebookDetail{}, fmt.Errorf("%w: course, worksheet, and student are required", ErrInvalid)
	}
	sheet, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return GradebookDetail{}, err
	}
	if sheet.CourseID != courseID || sheet.Status != StatusPublished {
		return GradebookDetail{}, ErrNotFound
	}
	user, err := models.GetUser(ctx, userID)
	if err != nil {
		return GradebookDetail{}, err
	}
	items, err := queries.ListGradebookItems(ctx, int32(worksheetID))
	if err != nil {
		return GradebookDetail{}, err
	}
	responses, err := queries.ListGradebookResponses(ctx, db.ListGradebookResponsesParams{
		WorksheetID: int32(worksheetID),
		UserID:      userID,
	})
	if err != nil {
		return GradebookDetail{}, err
	}
	score, err := GetScore(ctx, userID, worksheetID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return GradebookDetail{}, err
	}
	detail := GradebookDetail{
		Worksheet: worksheetColumn(sheet),
		Student: GradebookStudent{
			UserID: user.UserID,
			Email:  user.Email,
			Name:   user.Name,
		},
		Answers: answersFrom(items, responses),
	}
	if err == nil {
		cell := cellFromScore(score)
		detail.Score = &cell
	}
	return detail, nil
}

// ReadingSpeeds returns duration answers for the active roster. userID, when
// set, must be on that roster.
func ReadingSpeeds(ctx context.Context, courseID int, section, userID string) ([]ReadingSpeed, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	if courseID < 1 {
		return nil, fmt.Errorf("%w: course_id", ErrInvalid)
	}
	if _, err := models.GetCourse(ctx, int32(courseID)); err != nil {
		return nil, err
	}
	scope, err := models.ResolveStoryRosterScope(ctx, int32(courseID), section)
	if err != nil {
		return nil, err
	}
	people, err := listGradebookStudents(ctx, scope)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]GradebookStudent, len(people))
	ids := make([]string, 0, len(people))
	for _, p := range people {
		byID[p.UserID] = p
		if userID == "" || p.UserID == userID {
			ids = append(ids, p.UserID)
		}
	}
	if userID != "" && len(ids) == 0 {
		return nil, ErrNotFound
	}
	if len(ids) == 0 {
		return []ReadingSpeed{}, nil
	}
	rows, err := queries.ListReadingSpeeds(ctx, db.ListReadingSpeedsParams{
		CourseID: int32(courseID),
		UserIds:  ids,
	})
	if err != nil {
		return nil, err
	}
	out := make([]ReadingSpeed, len(rows))
	for i, row := range rows {
		minutes, seconds, total := durationOf(row.Value)
		label, pair := durationMeta(row.Config)
		who := byID[row.UserID]
		out[i] = ReadingSpeed{
			UserID:       row.UserID,
			Email:        who.Email,
			Name:         who.Name,
			WorksheetID:  int(row.WorksheetID),
			Code:         row.Code,
			Week:         int(row.Week),
			Part:         int(row.Part),
			Title:        textOf(row.Title),
			ItemID:       int(row.ItemID),
			Position:     int(row.Position),
			Label:        label,
			PairKey:      pair,
			Minutes:      minutes,
			Seconds:      seconds,
			TotalSeconds: total,
			State:        row.State,
			UpdatedAt:    timeOf(row.UpdatedAt),
			SubmittedAt:  timePtr(row.SubmittedAt),
		}
	}
	return out, nil
}

// PopuliCSV writes the matrix for Populi's assignment-grade import.
//
// Populi matches a column headed "Student ID" to the ID on the student
// profile, then one column per assignment whose header is the assignment's
// name. Glossias does not store a Populi person id, so the Student ID cell
// is the student's email (or their user id when the email is empty). Each
// assignment column is the worksheet code, which is what the assignment
// should be named in Populi. The cell is points earned after the worksheet
// is submitted or graded. In-progress and missing work stay blank so Populi
// does not record them as a final grade.
func PopuliCSV(book Gradebook) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := make([]string, 1+len(book.Worksheets))
	header[0] = "Student ID"
	for i, sheet := range book.Worksheets {
		header[i+1] = sheet.Code
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	for _, student := range book.Students {
		row := make([]string, len(header))
		row[0] = student.Email
		if row[0] == "" {
			row[0] = student.UserID
		}
		for i, cell := range student.Cells {
			if i+1 >= len(row) {
				break
			}
			row[i+1] = populiPoints(cell)
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func populiPoints(cell GradebookCell) string {
	if cell.Points == nil {
		return ""
	}
	if cell.Status != ScoreSubmitted && cell.Status != ScoreGraded {
		return ""
	}
	return strconv.FormatFloat(*cell.Points, 'f', -1, 64)
}

func listGradebookStudents(ctx context.Context, scope models.StoryRosterScope) ([]GradebookStudent, error) {
	rows, err := queries.ListGradebookStudents(ctx, db.ListGradebookStudentsParams{
		CourseIds:      nonNilInt32(scope.CourseIDs),
		UnassignedOnly: scope.UnassignedOnly,
		SectionIds:     nonNilInt32(scope.SectionIDs),
	})
	if err != nil {
		return nil, err
	}
	out := make([]GradebookStudent, len(rows))
	for i, row := range rows {
		out[i] = GradebookStudent{UserID: row.UserID, Email: row.Email, Name: row.Name}
	}
	return out, nil
}

func listGradebookWorksheets(ctx context.Context, courseID int) ([]GradebookWorksheet, error) {
	rows, err := queries.ListGradebookWorksheets(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	out := make([]GradebookWorksheet, len(rows))
	for i, row := range rows {
		points, err := floatPtr(row.ExpectedPoints)
		if err != nil {
			return nil, err
		}
		out[i] = GradebookWorksheet{
			ID:             int(row.WorksheetID),
			Code:           row.Code,
			Week:           int(row.Week),
			Part:           int(row.Part),
			Title:          textOf(row.Title),
			ExpectedPoints: points,
		}
	}
	return out, nil
}

func assembleGradebook(courseID int, section string, people []GradebookStudent, sheets []GradebookWorksheet, scores []Score) Gradebook {
	if section == "" {
		section = "all"
	}
	published := make(map[int]struct{}, len(sheets))
	denom := make(map[int]float64, len(sheets))
	hasExpected := make(map[int]bool, len(sheets))
	for i := range sheets {
		published[sheets[i].ID] = struct{}{}
		if sheets[i].ExpectedPoints != nil {
			denom[sheets[i].ID] = *sheets[i].ExpectedPoints
			hasExpected[sheets[i].ID] = true
		}
	}
	type key struct {
		user  string
		sheet int
	}
	byCell := make(map[key]Score, len(scores))
	for _, score := range scores {
		if _, ok := published[score.WorksheetID]; !ok {
			continue
		}
		byCell[key{score.UserID, score.WorksheetID}] = score
		if !hasExpected[score.WorksheetID] && score.MaxPoints > denom[score.WorksheetID] {
			denom[score.WorksheetID] = score.MaxPoints
		}
	}
	book := Gradebook{
		CourseID:   courseID,
		Section:    section,
		Worksheets: sheets,
		Students:   make([]GradebookStudent, len(people)),
	}
	if book.Worksheets == nil {
		book.Worksheets = []GradebookWorksheet{}
	}
	for i, person := range people {
		row := GradebookStudent{
			UserID: person.UserID,
			Email:  person.Email,
			Name:   person.Name,
			Cells:  make([]GradebookCell, len(sheets)),
		}
		for c, sheet := range sheets {
			if score, ok := byCell[key{person.UserID, sheet.ID}]; ok {
				row.Cells[c] = cellFromScore(score)
				row.TotalPoints += score.Points
				book.Worksheets[c].TotalPoints += score.Points
			} else {
				row.Cells[c] = GradebookCell{WorksheetID: sheet.ID}
			}
			row.TotalMax += denom[sheet.ID]
			book.Worksheets[c].TotalMax += denom[sheet.ID]
		}
		book.TotalPoints += row.TotalPoints
		book.TotalMax += row.TotalMax
		book.Students[i] = row
	}
	return book
}

func cellFromScore(score Score) GradebookCell {
	points := score.Points
	maxPoints := score.MaxPoints
	return GradebookCell{
		WorksheetID:  score.WorksheetID,
		Status:       score.Status,
		Points:       &points,
		MaxPoints:    &maxPoints,
		PendingCount: score.PendingCount,
		SubmittedAt:  score.SubmittedAt,
	}
}

func worksheetColumn(sheet Worksheet) GradebookWorksheet {
	return GradebookWorksheet{
		ID:             sheet.ID,
		Code:           sheet.Code,
		Week:           sheet.Week,
		Part:           sheet.Part,
		Title:          sheet.Title,
		ExpectedPoints: sheet.ExpectedPoints,
	}
}

func answersFrom(items []db.ListGradebookItemsRow, responses []db.ListGradebookResponsesRow) []GradebookAnswer {
	parts := make(map[int][]GradebookPart, len(items))
	for _, row := range responses {
		awarded, err := floatPtr(row.PointsAwarded)
		if err != nil {
			awarded = nil
		}
		updated := timeOf(row.UpdatedAt)
		var updatedPtr *time.Time
		if !updated.IsZero() {
			updatedPtr = &updated
		}
		parts[int(row.ItemID)] = append(parts[int(row.ItemID)], GradebookPart{
			PartKey:       row.PartKey,
			Value:         rawMessage(row.Value),
			State:         row.State,
			VerdictSource: textOf(row.VerdictSource),
			Feedback:      textOf(row.Feedback),
			PointsAwarded: awarded,
			UpdatedAt:     updatedPtr,
		})
	}
	out := make([]GradebookAnswer, len(items))
	for i, item := range items {
		points, err := floatOf(item.Points)
		if err != nil {
			points = 0
		}
		itemParts := parts[int(item.ItemID)]
		if itemParts == nil {
			itemParts = []GradebookPart{}
		}
		out[i] = GradebookAnswer{
			ItemID:    int(item.ItemID),
			ParentID:  intPtr(item.ParentID),
			Position:  int(item.Position),
			Type:      item.Type,
			Points:    points,
			Grading:   item.Grading,
			Prompt:    itemPrompt(item.Config),
			AnswerKey: rawMessage(item.AnswerKey),
			Deleted:   item.DeletedAt.Valid,
			Parts:     itemParts,
		}
	}
	return out
}

func itemPrompt(config []byte) string {
	var cfg struct {
		Prompt json.RawMessage `json:"prompt"`
	}
	if json.Unmarshal(config, &cfg) != nil {
		return ""
	}
	return gradebookPlain(cfg.Prompt)
}

func durationMeta(config []byte) (label, pair string) {
	var cfg struct {
		Prompt  json.RawMessage `json:"prompt"`
		PairKey string          `json:"pair_key"`
	}
	if json.Unmarshal(config, &cfg) != nil {
		return "", ""
	}
	return gradebookPlain(cfg.Prompt), cfg.PairKey
}

func durationOf(raw []byte) (minutes, seconds, total int) {
	var v struct {
		Minutes *int `json:"minutes"`
		Seconds *int `json:"seconds"`
	}
	if json.Unmarshal(raw, &v) != nil {
		return 0, 0, 0
	}
	if v.Minutes != nil {
		minutes = *v.Minutes
	}
	if v.Seconds != nil {
		seconds = *v.Seconds
	}
	if minutes >= 0 && seconds >= 0 && (v.Minutes != nil || v.Seconds != nil) {
		total = minutes*60 + seconds
	}
	return minutes, seconds, total
}

func gradebookPlain(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}
	var b strings.Builder
	writePlain(&b, raw)
	return strings.TrimSpace(b.String())
}

func writePlain(b *strings.Builder, raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			appendWord(b, s)
		}
		return
	}
	var node struct {
		Text    string            `json:"text"`
		Content []json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &node) != nil {
		return
	}
	if node.Text != "" {
		appendWord(b, node.Text)
	}
	for _, child := range node.Content {
		writePlain(b, child)
	}
}

func appendWord(b *strings.Builder, s string) {
	if s == "" {
		return
	}
	if b.Len() > 0 {
		b.WriteByte(' ')
	}
	b.WriteString(s)
}

func nonNilInt32(ids []int32) []int32 {
	if ids == nil {
		return []int32{}
	}
	return ids
}

func worksheetsEmpty() Gradebook {
	return Gradebook{}
}
