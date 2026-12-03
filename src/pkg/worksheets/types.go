package worksheets

import (
	"encoding/json"
	"time"
)

const (
	LangHebrew = "he"
	LangGreek  = "grc"

	StatusDraft     = "draft"
	StatusPublished = "published"

	TypeInstruction = "instruction"
	TypeTask        = "task"
	TypeDuration    = "duration"
	TypeResponse    = "response"
	TypeCloze       = "cloze"
	TypeChoice      = "choice"
	TypeMatch       = "match"
	TypeGrid        = "grid"
	TypeSelect      = "select"
	TypePrint       = "print"
	TypeGroup       = "group"

	GradingAuto       = "auto"
	GradingAutoThenAI = "auto_then_ai"
	GradingAI         = "ai"
	GradingTeacher    = "teacher"
	GradingCompletion = "completion"
	GradingNone       = "none"

	FeedbackPerItem  = "per_item"
	FeedbackOnSubmit = "on_submit"
)

// Media is one course library entry: an upload, a link, or a Glossias story.
// Missing is true when the row has no URL, no story, and no stored file.
type Media struct {
	ID       int    `json:"id"`
	CourseID int    `json:"courseId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	URL      string `json:"url,omitempty"`
	Bucket   string `json:"bucket,omitempty"`
	FilePath string `json:"filePath,omitempty"`
	StoryID  *int   `json:"storyId,omitempty"`
	Missing  bool   `json:"missing"`
}

const (
	NumberingDigit   = "digit"
	NumberingHebrew  = "hebrew"
	LegendCharacter  = "character"
	LegendSymbol     = "symbol"
	LegendPersonCue  = "person_cue"
	BucketImages     = "images"
	BucketAudioFiles = "audio-files"
)

// PassageLine is one numbered line after a passage is split.
// Tokens are the words a select item can target, 0-based in the slice.
type PassageLine struct {
	Label  string   `json:"label"`
	Text   string   `json:"text"`
	Tokens []string `json:"tokens"`
}

// Passage is text a select item (or a worksheet) shows on screen.
// Lines keep full pointing. Numbering and the show flags are display options.
type Passage struct {
	ID               int             `json:"id"`
	CourseID         int             `json:"courseId"`
	Name             string          `json:"name"`
	StoryID          *int            `json:"storyId,omitempty"`
	Lines            json.RawMessage `json:"lines,omitempty"`
	LanguageCode     string          `json:"languageCode"`
	Numbering        string          `json:"numbering"`
	ShowVowels       bool            `json:"showVowels"`
	ShowCantillation bool            `json:"showCantillation"`
}

// LegendEntry is a character, picture symbol, or person cue defined once per course.
type LegendEntry struct {
	ID       int    `json:"id"`
	CourseID int    `json:"courseId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	MediaID  *int   `json:"mediaId,omitempty"`
	Position int    `json:"position"`
}

// StoryLink is a worksheet's optional Glossias story.
type StoryLink struct {
	ID           int    `json:"id"`
	Code         string `json:"code"`
	Week         int    `json:"week"`
	Part         int    `json:"part"`
	Title        string `json:"title,omitempty"`
	LanguageCode string `json:"languageCode"`
	StoryID      *int   `json:"storyId,omitempty"`
	Version      int    `json:"version"`
}

// CourseStory is a story the course owns or has linked, for the library pickers.
type CourseStory struct {
	ID    int    `json:"id"`
	Week  int    `json:"week"`
	Day   string `json:"day"`
	Title string `json:"title"`
}

// Library is one course's shared media, passages, legend, and story links.
type Library struct {
	Media      []Media       `json:"media"`
	Missing    []Media       `json:"missing"`
	Passages   []Passage     `json:"passages"`
	Legend     []LegendEntry `json:"legend"`
	Worksheets []StoryLink   `json:"worksheets"`
	Stories    []CourseStory `json:"stories"`
}

// MediaMatch is how one dropped file lines up with the library.
// Status is matched, filled, unmatched, or ambiguous.
type MediaMatch struct {
	FileName string `json:"fileName"`
	MediaID  int    `json:"mediaId,omitempty"`
	Name     string `json:"name,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Status   string `json:"status"`
}

// Worksheet is one numbered unit owned by a course, for example "7.1".
type Worksheet struct {
	ID             int             `json:"id"`
	CourseID       int             `json:"courseId"`
	Code           string          `json:"code"`
	Week           int             `json:"week"`
	Part           int             `json:"part"`
	Title          string          `json:"title,omitempty"`
	LanguageCode   string          `json:"languageCode"`
	StoryID        *int            `json:"storyId,omitempty"`
	ExpectedPoints *float64        `json:"expectedPoints,omitempty"`
	Status         string          `json:"status"`
	AvailableFrom  *time.Time      `json:"availableFrom,omitempty"`
	DueAt          *time.Time      `json:"dueAt,omitempty"`
	Settings       json.RawMessage `json:"settings"`
	Version        int             `json:"version"`
	SourceRef      string          `json:"sourceRef,omitempty"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

// SectionDates is a section's override of a worksheet's open and due times.
// SectionCourseID is the section's own course id.
type SectionDates struct {
	SectionCourseID int        `json:"sectionCourseId"`
	WorksheetID     int        `json:"worksheetId"`
	AvailableFrom   *time.Time `json:"availableFrom,omitempty"`
	DueAt           *time.Time `json:"dueAt,omitempty"`
}

// Item is one row on a worksheet. Config and AnswerKey are validated against
// the item type's JSON Schema. A nil AnswerKey means the key has not been
// written yet.
type Item struct {
	ID            int             `json:"id"`
	WorksheetID   int             `json:"worksheetId"`
	ParentID      *int            `json:"parentId,omitempty"`
	Position      int             `json:"position"`
	Type          string          `json:"type"`
	SchemaVersion int             `json:"schemaVersion"`
	Config        json.RawMessage `json:"config"`
	AnswerKey     json.RawMessage `json:"answerKey,omitempty"`
	Points        float64         `json:"points"`
	Grading       string          `json:"grading"`
	GradedMarks   []string        `json:"gradedMarks"`
	PassageID     *int            `json:"passageId,omitempty"`
	ReviewFlags   []string        `json:"reviewFlags"`
	DeletedAt     *time.Time      `json:"deletedAt,omitempty"`
	// WorksheetVersion is the worksheet version the editor read. Item writes
	// bump it; a stale value returns ErrConflict. It is not stored on the item.
	WorksheetVersion int `json:"worksheetVersion,omitempty"`
	// ConfirmPointLoss lets a key change lower points already awarded.
	// Without it, UpdateItem refuses a regrade that would take points away.
	ConfirmPointLoss bool `json:"confirmPointLoss,omitempty"`
}

// StudentItem is one live item as a student reads it. AnswerKey is set only
// after that item has been checked or the worksheet has been submitted.
// Review flags are never included.
type StudentItem struct {
	ID            int             `json:"id"`
	WorksheetID   int             `json:"worksheetId"`
	ParentID      *int            `json:"parentId,omitempty"`
	Position      int             `json:"position"`
	Type          string          `json:"type"`
	SchemaVersion int             `json:"schemaVersion"`
	Config        json.RawMessage `json:"config"`
	AnswerKey     json.RawMessage `json:"answerKey,omitempty"`
	Points        float64         `json:"points"`
	Grading       string          `json:"grading"`
	GradedMarks   []string        `json:"gradedMarks"`
	PassageID     *int            `json:"passageId,omitempty"`
}

// StudentChart is a paradigm without its answer key.
type StudentChart struct {
	ID         int             `json:"id"`
	CourseID   int             `json:"courseId"`
	Key        string          `json:"key"`
	Definition json.RawMessage `json:"definition"`
}

// Template is a worksheet skeleton or a saved item, with {variables} in the body.
type Template struct {
	ID       int             `json:"id"`
	CourseID int             `json:"courseId"`
	Kind     string          `json:"kind"`
	Name     string          `json:"name"`
	Body     json.RawMessage `json:"body"`
}

// Revision is a snapshot of a worksheet, taken on a timer or at publish.
type Revision struct {
	ID          int             `json:"id"`
	WorksheetID int             `json:"worksheetId"`
	Snapshot    json.RawMessage `json:"snapshot"`
	Reason      string          `json:"reason"`
	SavedBy     string          `json:"savedBy,omitempty"`
	SavedAt     time.Time       `json:"savedAt"`
}

// Chart is a paradigm stored once per course and filled across worksheets.
type Chart struct {
	ID         int             `json:"id"`
	CourseID   int             `json:"courseId"`
	Key        string          `json:"key"`
	Definition json.RawMessage `json:"definition"`
	AnswerKey  json.RawMessage `json:"answerKey"`
}

// Response is one student's answer to one part of an item.
type Response struct {
	UserID        string          `json:"userId"`
	ItemID        int             `json:"itemId"`
	PartKey       string          `json:"partKey"`
	WorksheetID   int             `json:"worksheetId"`
	Value         json.RawMessage `json:"value"`
	State         string          `json:"state"`
	VerdictSource string          `json:"verdictSource,omitempty"`
	AIConfidence  *float64        `json:"aiConfidence,omitempty"`
	Feedback      string          `json:"feedback,omitempty"`
	PointsAwarded *float64        `json:"pointsAwarded,omitempty"`
	ChecksUsed    int             `json:"checksUsed"`
	UpdatedAt     time.Time       `json:"updatedAt"`
	GradedAt      *time.Time      `json:"gradedAt,omitempty"`
}

// ChartCell is one student's entry in a paradigm cell, shared across worksheets.
type ChartCell struct {
	UserID    string    `json:"userId"`
	ChartID   int       `json:"chartId"`
	RowKey    string    `json:"rowKey"`
	ColKey    string    `json:"colKey"`
	Value     string    `json:"value"`
	Correct   *bool     `json:"correct,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Event is one append-only audit row: a check, a submit, or a grade.
type Event struct {
	ID          int             `json:"id"`
	UserID      string          `json:"userId"`
	WorksheetID int             `json:"worksheetId"`
	ItemID      *int            `json:"itemId,omitempty"`
	PartKey     string          `json:"partKey,omitempty"`
	Name        string          `json:"event"`
	Value       json.RawMessage `json:"value,omitempty"`
	ActorID     string          `json:"actorId,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
}

// Score is the gradebook row for one student and one worksheet.
type Score struct {
	UserID       string     `json:"userId"`
	WorksheetID  int        `json:"worksheetId"`
	Status       string     `json:"status"`
	Points       float64    `json:"points"`
	MaxPoints    float64    `json:"maxPoints"`
	PendingCount int        `json:"pendingCount"`
	SubmittedAt  *time.Time `json:"submittedAt,omitempty"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	Code         string     `json:"code,omitempty"`
	Week         int        `json:"week,omitempty"`
	Part         int        `json:"part,omitempty"`
	Title        string     `json:"title,omitempty"`
}

// AIVerdict is a cached model judgement for one normalized answer.
type AIVerdict struct {
	ItemID           int      `json:"itemId"`
	PartKey          string   `json:"partKey"`
	NormalizedAnswer string   `json:"normalizedAnswer"`
	Verdict          string   `json:"verdict"`
	Confidence       *float64 `json:"confidence,omitempty"`
	Feedback         string   `json:"feedback,omitempty"`
	PromptVersion    *int     `json:"promptVersion,omitempty"`
}

// GradingPrompt is one version of the worksheet grader's system prompt.
type GradingPrompt struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	Note      string    `json:"note,omitempty"`
	CreatedBy string    `json:"createdBy,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// GradingLog is one run of the worksheet grader, including failures.
type GradingLog struct {
	ID                   int       `json:"id"`
	UserID               string    `json:"userId"`
	WorksheetID          int       `json:"worksheetId"`
	ItemID               int       `json:"itemId"`
	PartKey              string    `json:"partKey"`
	StudentAnswer        string    `json:"studentAnswer"`
	ReferenceAnswer      string    `json:"referenceAnswer"`
	Model                string    `json:"model,omitempty"`
	UserPrompt           string    `json:"userPrompt,omitempty"`
	RawResponse          string    `json:"rawResponse,omitempty"`
	StopReason           string    `json:"stopReason,omitempty"`
	InputTokens          *int      `json:"inputTokens,omitempty"`
	OutputTokens         *int      `json:"outputTokens,omitempty"`
	CacheReadInputTokens *int      `json:"cacheReadInputTokens,omitempty"`
	LatencyMs            *int      `json:"latencyMs,omitempty"`
	Verdict              string    `json:"verdict,omitempty"`
	Confidence           *float64  `json:"confidence,omitempty"`
	Feedback             string    `json:"feedback,omitempty"`
	Error                string    `json:"error,omitempty"`
	PromptID             *int      `json:"promptId,omitempty"`
	CreatedAt            time.Time `json:"createdAt"`
}

// SheetChart is a paradigm a worksheet item points at, without its answer key.
// Cells are this student's entries for the whole chart, including rows filled
// on an earlier worksheet. Hints that wait until grading are already removed
// from Definition unless this worksheet has released them.
type SheetChart struct {
	ID         int             `json:"id"`
	CourseID   int             `json:"courseId"`
	Key        string          `json:"key"`
	Definition json.RawMessage `json:"definition"`
	Cells      []ChartCell     `json:"cells,omitempty"`
}

// SheetView is what opening a published worksheet reads: the sheet, its live
// items without review flags, the passages those items use, and one student's
// answers. Answer keys are attached only for items the student has checked
// or for every item once the worksheet is submitted. Charts is set when an
// item's config has a chart_ref.
type SheetView struct {
	Worksheet Worksheet     `json:"worksheet"`
	Items     []StudentItem `json:"items"`
	Passages  []Passage     `json:"passages"`
	Responses []Response    `json:"responses"`
	Charts    []SheetChart  `json:"charts,omitempty"`
}
