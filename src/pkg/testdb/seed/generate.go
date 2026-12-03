package seed

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"glossias/src/pkg/models"

	"github.com/jackc/pgx/v5/pgtype"
)

// Table is the rows for one database table, in COPY order.
type Table struct {
	Name    string
	Columns []string
	Rows    [][]any
	// Serial is the SERIAL column whose sequence Load advances past the
	// generated ids, or "" when the table has none.
	Serial string
}

// Story describes one generated story for test lookups.
type Story struct {
	ID        int
	Courses   []int // course_stories links; Courses[0] is stories.course_id
	Trial     bool  // linked to a trial course
	Lines     int
	Footnotes int
}

// Dataset is a generated dataset plus handles tests use to pick fixtures.
type Dataset struct {
	Spec   Spec
	Tables []*Table

	SuperAdmin   string
	CourseAdmins map[int]string // course id -> admin user id
	PaidCourses  []int
	TrialCourses []int
	Students     map[Kind][]string
	Stories      []Story
	// Progress lists, per student, the stories they have exercise progress on.
	Progress map[string][]int
	// Archived lists, per student, the stories with a completed attempt.
	Archived map[string][]int
	// Worksheets lists the sheets generated for each course.
	Worksheets []WorksheetRef
}

// WorksheetRef identifies a generated worksheet. ResponseItemID is the
// auto-graded response item on a published sheet, or 0 on a draft.
type WorksheetRef struct {
	ID             int
	CourseID       int
	Code           string
	Status         string
	ResponseItemID int
}

// StoriesInCourse returns the ids of stories linked to courseID.
func (d *Dataset) StoriesInCourse(courseID int) []int {
	var ids []int
	for _, s := range d.Stories {
		for _, c := range s.Courses {
			if c == courseID {
				ids = append(ids, s.ID)
				break
			}
		}
	}
	return ids
}

// MultiCourseStory returns a story linked to more than one course, or false.
func (d *Dataset) MultiCourseStory() (Story, bool) {
	for _, s := range d.Stories {
		if len(s.Courses) > 1 {
			return s, true
		}
	}
	return Story{}, false
}

// TrialStory returns a story in a trial course, or false.
func (d *Dataset) TrialStory() (Story, bool) {
	for _, s := range d.Stories {
		if s.Trial {
			return s, true
		}
	}
	return Story{}, false
}

// Table returns the named table, or nil.
func (d *Dataset) Table(name string) *Table {
	for _, t := range d.Tables {
		if t.Name == name {
			return t
		}
	}
	return nil
}

// words is the vocabulary story lines are built from. ASCII only, so text
// positions are the same in bytes, runes and UTF-16 units.
var words = []string{
	"shalom", "bayit", "sefer", "yeled", "yalda", "ima", "aba", "mayim", "lechem", "shemesh",
	"yareach", "kochav", "eretz", "shamayim", "derech", "ir", "melech", "malka", "lev", "yad",
	"regel", "rosh", "einayim", "kol", "davar", "yom", "layla", "boker", "erev", "shana",
	"chodesh", "shavua", "ish", "isha", "am", "goy", "har", "yam", "nahar", "etz",
	"perach", "kelev", "chatul", "sus", "tzipor", "dag", "lechem", "yayin", "shulchan", "kise",
}

type gen struct {
	spec Spec
	r    *rand.Rand
	ds   *Dataset
	t    map[string]*Table

	nextVocab, nextGrammarPoint, nextGrammarItem, nextFootnote int
	nextAudio, nextTargetVocab, nextRecall, nextProduce        int
}

func (g *gen) table(name, serial string, cols ...string) *Table {
	t := &Table{Name: name, Columns: cols, Serial: serial}
	g.t[name] = t
	g.ds.Tables = append(g.ds.Tables, t)
	return t
}

func (g *gen) add(name string, vals ...any) {
	t := g.t[name]
	if len(vals) != len(t.Columns) {
		panic(fmt.Sprintf("seed: %s got %d values for %d columns", name, len(vals), len(t.Columns)))
	}
	t.Rows = append(t.Rows, vals)
}

func (g *gen) between(r [2]int) int {
	if r[1] <= r[0] {
		return r[0]
	}
	return r[0] + g.r.IntN(r[1]-r[0]+1)
}

// Generate builds the dataset described by spec. It is deterministic: the
// same spec (including Now) always produces identical tables.
func Generate(spec Spec) *Dataset {
	if spec.Now.IsZero() {
		spec.Now = time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	}
	spec.Now = spec.Now.UTC().Truncate(time.Second)
	g := &gen{
		spec: spec,
		r:    rand.New(rand.NewPCG(spec.Seed, 0x9e3779b97f4a7c15)),
		ds: &Dataset{
			Spec:         spec,
			CourseAdmins: map[int]string{},
			Students:     map[Kind][]string{},
			Progress:     map[string][]int{},
			Archived:     map[string][]int{},
		},
		t: map[string]*Table{},
	}

	// Parents before children: Load copies tables in this order.
	g.table("users", "", "user_id", "email", "name", "is_super_admin", "created_at")
	g.table("courses", "course_id", "course_id", "course_number", "name", "description", "is_trial")
	g.table("course_admins", "", "course_id", "user_id")
	g.table("course_users", "", "course_id", "user_id", "enrolled_at", "status")
	g.table("access_entitlements", "", "user_id", "course_id", "source", "starts_at", "expires_at", "amount_cents")
	g.table("stories", "story_id", "story_id", "week_number", "day_letter", "video_url", "last_revision", "author_id", "author_name", "course_id")
	g.table("course_stories", "", "course_id", "story_id")
	g.table("story_titles", "", "story_id", "language_code", "title")
	g.table("story_descriptions", "", "story_id", "language_code", "description_text")
	g.table("grammar_points", "grammar_point_id", "grammar_point_id", "story_id", "name", "description")
	g.table("story_lines", "", "story_id", "line_number", "text")
	g.table("line_translations", "", "story_id", "line_number", "language_code", "translation_text")
	g.table("line_audio_files", "audio_file_id", "audio_file_id", "story_id", "line_number", "file_path", "file_bucket", "label")
	g.table("vocabulary_items", "id", "id", "story_id", "line_number", "word", "lexical_form", "position_start", "position_end")
	g.table("grammar_items", "id", "id", "story_id", "line_number", "grammar_point_id", "text", "position_start", "position_end")
	g.table("footnotes", "id", "id", "story_id", "line_number", "footnote_text")
	g.table("footnote_references", "", "footnote_id", "reference")
	g.table("target_vocabulary", "id", "id", "story_id", "lexical_form", "audio_path", "audio_bucket", "correct_image_path", "image_bucket")
	g.table("recall_sentences", "id", "id", "story_id", "sequence_order", "hebrew_text", "target_vocab_id", "image_path", "image_bucket", "audio_path", "audio_bucket")
	g.table("produce_segments", "id", "id", "story_id", "segment_order", "hebrew_text", "reference_english", "grammar_point_id", "line_start", "line_end")
	g.table("story_produce_explanations", "", "story_id", "explanation_text")
	g.table("vocab_correct_answers", "score_id", "user_id", "story_id", "line_number", "vocab_item_id", "attempted_at")
	g.table("vocab_incorrect_answers", "id", "user_id", "story_id", "line_number", "vocab_item_id", "incorrect_answer", "attempted_at")
	g.table("grammar_correct_answers", "score_id", "user_id", "story_id", "line_number", "grammar_point_id", "attempted_at")
	g.table("identify_correct_answers", "id", "user_id", "story_id", "line_number", "target_vocab_id", "attempted_at")
	g.table("recall_correct_answers", "id", "user_id", "story_id", "recall_sentence_id", "attempted_at")
	g.table("translation_requests", "request_id", "user_id", "story_id", "requested_lines", "created_at", "completed_at")
	g.table("produce_submissions", "id", "user_id", "story_id", "segment_id", "student_text", "created_at")
	g.table("user_time_tracking", "tracking_id", "user_id", "route", "story_id", "started_at", "ended_at", "total_time_seconds", "phase")
	// Identity columns (GENERATED ALWAYS) are left to the database: on a
	// fresh database they are assigned 1..n in COPY order, which Load checks.
	g.table("story_attempts", "", "user_id", "story_id", "attempt_number", "started_at", "completed_at")
	g.table("story_attempt_score_snapshots", "", "attempt_id", "snapshot", "snapshot_at")

	g.table("worksheet_media", "media_id", "media_id", "course_id", "name", "kind", "url", "bucket", "file_path", "story_id")
	g.table("worksheet_passages", "passage_id", "passage_id", "course_id", "name", "story_id", "lines", "language_code")
	g.table("worksheets", "worksheet_id", "worksheet_id", "course_id", "code", "week", "part", "title", "language_code", "story_id", "expected_points", "status", "available_from", "due_at", "settings", "version", "source_ref", "created_at", "updated_at")
	g.table("worksheet_items", "item_id", "item_id", "worksheet_id", "parent_id", "position", "type", "schema_version", "config", "answer_key", "points", "grading", "graded_marks", "passage_id", "review_flags", "deleted_at")
	g.table("worksheet_templates", "template_id", "template_id", "course_id", "kind", "name", "body")
	g.table("worksheet_revisions", "", "worksheet_id", "snapshot", "reason", "saved_by", "saved_at")
	g.table("worksheet_charts", "chart_id", "chart_id", "course_id", "chart_key", "definition", "answer_key")
	g.table("worksheet_responses", "", "user_id", "item_id", "part_key", "worksheet_id", "value", "state", "verdict_source", "ai_confidence", "feedback", "points_awarded", "checks_used", "updated_at", "graded_at")
	g.table("worksheet_chart_cells", "", "user_id", "chart_id", "row_key", "col_key", "value", "correct", "updated_at")
	g.table("worksheet_events", "", "user_id", "worksheet_id", "item_id", "part_key", "event", "value", "actor_id", "created_at")
	g.table("worksheet_scores", "", "user_id", "worksheet_id", "status", "points", "max_points", "pending_count", "submitted_at", "updated_at")
	g.table("worksheet_ai_verdicts", "", "item_id", "part_key", "normalized_answer", "verdict", "confidence", "feedback", "prompt_version")
	g.table("worksheet_grading_prompts", "id", "id", "prompt_text", "note", "created_by", "created_at")
	g.table("worksheet_grading_active_prompt", "", "singleton", "prompt_id", "activated_by", "activated_at")
	g.table("worksheet_grading_log", "id", "id", "user_id", "worksheet_id", "item_id", "part_key", "student_answer", "reference_answer", "model", "user_prompt", "raw_response", "stop_reason", "input_tokens", "output_tokens", "cache_read_input_tokens", "latency_ms", "verdict", "confidence", "feedback", "error", "prompt_id", "created_at")

	g.courses()
	g.people()
	for i := range spec.Stories {
		g.story(i + 1)
	}
	g.progress()
	g.worksheets()
	return g.ds
}

func (g *gen) courses() {
	id := 0
	for i := range g.spec.PaidCourses {
		id++
		g.add("courses", int32(id), fmt.Sprintf("HEB-%d01", i+1), fmt.Sprintf("Biblical Hebrew %d", i+1), "Paid course", false)
		g.ds.PaidCourses = append(g.ds.PaidCourses, id)
	}
	for i := range g.spec.TrialCourses {
		id++
		g.add("courses", int32(id), fmt.Sprintf("TRIAL-%d", i+1), fmt.Sprintf("Hebrew Trial %d", i+1), "Free trial", true)
		g.ds.TrialCourses = append(g.ds.TrialCourses, id)
	}
}

func (g *gen) user(id, name string, super bool) {
	email := strings.ReplaceAll(id, "_", ".") + "@example.test"
	g.add("users", id, email, name, super, g.spec.Now.Add(-200*24*time.Hour))
}

func (g *gen) people() {
	now := g.spec.Now
	g.ds.SuperAdmin = "seed_super_admin"
	g.user(g.ds.SuperAdmin, "Seed Super Admin", true)

	allCourses := slices.Concat(g.ds.PaidCourses, g.ds.TrialCourses)
	for _, c := range allCourses {
		id := fmt.Sprintf("seed_course_admin_%d", c)
		g.user(id, fmt.Sprintf("Seed Course Admin %d", c), false)
		g.add("course_admins", int32(c), id)
		g.ds.CourseAdmins[c] = id
	}

	enroll := func(user string, course int) {
		g.add("course_users", int32(course), user, now.Add(-60*24*time.Hour), "active")
	}
	entitle := func(user string, course int, expires time.Time) {
		g.add("access_entitlements", user, int32(course), "purchase", expires.Add(-180*24*time.Hour), expires, int32(4900))
	}
	for _, kind := range Kinds {
		for i := range g.spec.StudentsPerKind {
			id := fmt.Sprintf("seed_student_%s_%02d", kind, i+1)
			g.user(id, fmt.Sprintf("Seed Student %s %d", kind, i+1), false)
			g.ds.Students[kind] = append(g.ds.Students[kind], id)
			switch kind {
			case KindPaid:
				for _, c := range g.ds.PaidCourses {
					enroll(id, c)
					entitle(id, c, now.Add(90*24*time.Hour))
				}
			case KindExpired:
				if len(g.ds.PaidCourses) > 0 {
					enroll(id, g.ds.PaidCourses[0])
					entitle(id, g.ds.PaidCourses[0], now.Add(-10*24*time.Hour))
				}
			case KindUnpaid:
				if len(g.ds.PaidCourses) > 0 {
					enroll(id, g.ds.PaidCourses[0])
				}
			case KindTrial:
				for _, c := range g.ds.TrialCourses {
					enroll(id, c)
				}
			case KindUnenrolled:
			}
		}
	}
}

func (g *gen) story(id int) {
	spec := g.spec
	now := spec.Now
	s := Story{ID: id}
	if spec.TrialEvery > 0 && id%spec.TrialEvery == 0 && len(g.ds.TrialCourses) > 0 {
		s.Courses = []int{g.ds.TrialCourses[(id/spec.TrialEvery-1)%len(g.ds.TrialCourses)]}
		s.Trial = true
	} else if len(g.ds.PaidCourses) > 0 {
		owner := g.ds.PaidCourses[(id-1)%len(g.ds.PaidCourses)]
		s.Courses = []int{owner}
		if len(g.ds.PaidCourses) > 1 && g.r.Float64() < spec.MultiCourseFraction {
			for _, c := range g.ds.PaidCourses {
				if c != owner {
					s.Courses = append(s.Courses, c)
					break
				}
			}
		}
	}

	var owner any
	if len(s.Courses) > 0 {
		owner = int32(s.Courses[0])
	}
	author := g.ds.SuperAdmin
	g.add("stories", int32(id), int32((id-1)/5+1), string(rune('a'+(id-1)%5)),
		fmt.Sprintf("https://video.example.test/story-%d", id), now.Add(-time.Duration(id)*time.Hour),
		author, "Seed Super Admin", owner)
	for _, c := range s.Courses {
		g.add("course_stories", int32(c), int32(id))
	}
	g.add("story_titles", int32(id), "en", fmt.Sprintf("Story %d", id))
	g.add("story_descriptions", int32(id), "en", fmt.Sprintf("Seeded story number %d.", id))

	// Grammar points.
	var points []int
	for p := range g.between(spec.GrammarPoints) {
		g.nextGrammarPoint++
		points = append(points, g.nextGrammarPoint)
		g.add("grammar_points", int32(g.nextGrammarPoint), int32(id), fmt.Sprintf("Grammar point %d.%d", id, p+1), "Seeded grammar point")
	}

	// Lines and per-line content.
	s.Lines = g.between([2]int{spec.LinesMin, spec.LinesMax})
	var lexicalForms []string
	seenForm := map[string]bool{}
	for ln := 1; ln <= s.Lines; ln++ {
		n := 5 + g.r.IntN(6)
		lineWords := make([]string, n)
		for i := range lineWords {
			lineWords[i] = words[g.r.IntN(len(words))]
		}
		text := strings.Join(lineWords, " ")
		g.add("story_lines", int32(id), int32(ln), text)
		g.add("line_translations", int32(id), int32(ln), "en", fmt.Sprintf("Translation of story %d line %d.", id, ln))
		g.nextAudio++
		g.add("line_audio_files", int32(g.nextAudio), int32(id), int32(ln),
			fmt.Sprintf("stories/%d/line_%d.mp3", id, ln), "audio-files", "complete")

		// Word offsets within the line.
		starts := make([]int, n)
		pos := 0
		for i, w := range lineWords {
			starts[i] = pos
			pos += len(w) + 1
		}
		used := map[int]bool{}
		for range min(g.between(spec.VocabPerLine), n) {
			i := g.r.IntN(n)
			if used[i] {
				continue
			}
			used[i] = true
			w := lineWords[i]
			g.nextVocab++
			g.add("vocabulary_items", int32(g.nextVocab), int32(id), int32(ln), w, w, int32(starts[i]), int32(starts[i]+len(w)))
			if !seenForm[w] {
				seenForm[w] = true
				lexicalForms = append(lexicalForms, w)
			}
		}
		if len(points) > 0 && g.r.Float64() < spec.GrammarItemChance {
			i := g.r.IntN(n)
			g.nextGrammarItem++
			g.add("grammar_items", int32(g.nextGrammarItem), int32(id), int32(ln), int32(points[g.r.IntN(len(points))]),
				lineWords[i], int32(starts[i]), int32(starts[i]+len(lineWords[i])))
		}
		if spec.FootnoteEvery > 0 && ln%spec.FootnoteEvery == 0 {
			g.nextFootnote++
			s.Footnotes++
			g.add("footnotes", int32(g.nextFootnote), int32(id), int32(ln), fmt.Sprintf("Note on story %d line %d.", id, ln))
			for r := range 1 + g.r.IntN(3) {
				g.add("footnote_references", int32(g.nextFootnote), fmt.Sprintf("Ref %d", r+1))
			}
		}
	}

	// Target vocabulary drawn from lexical forms that occur in the story.
	var targets []int
	for i := range min(spec.TargetVocab, len(lexicalForms)) {
		g.nextTargetVocab++
		targets = append(targets, g.nextTargetVocab)
		form := lexicalForms[i]
		g.add("target_vocabulary", int32(g.nextTargetVocab), int32(id), form,
			fmt.Sprintf("target/%d/%s.mp3", id, form), "audio-files",
			fmt.Sprintf("target/%d/%s.png", id, form), "images")
	}
	for i := range min(spec.RecallSentences, 5, len(targets)) {
		g.nextRecall++
		g.add("recall_sentences", int32(g.nextRecall), int32(id), int32(i+1),
			fmt.Sprintf("Recall sentence %d for story %d", i+1, id), int32(targets[i]),
			fmt.Sprintf("recall/%d/%d.png", id, i+1), "images",
			fmt.Sprintf("recall/%d/%d.mp3", id, i+1), "audio-files")
	}
	for i := range min(spec.ProduceSegments, 2) {
		g.nextProduce++
		var gp any
		if len(points) > 0 {
			gp = int32(points[i%len(points)])
		}
		line := int32(min(i+1, s.Lines))
		g.add("produce_segments", int32(g.nextProduce), int32(id), int32(i+1),
			fmt.Sprintf("Hebrew produce segment %d", i+1), fmt.Sprintf("English reference %d", i+1), gp, line, line)
	}
	if spec.ProduceSegments > 0 {
		g.add("story_produce_explanations", int32(id), "Translate each segment into English.")
	}
	g.ds.Stories = append(g.ds.Stories, s)
}

// progress gives paid and unpaid students exercise answers on some of their
// stories, and some of those an archived attempt.
func (g *gen) progress() {
	now := g.spec.Now
	vocabByStory := map[int][][]any{}
	for _, row := range g.t["vocabulary_items"].Rows {
		vocabByStory[int(row[1].(int32))] = append(vocabByStory[int(row[1].(int32))], row)
	}
	grammarByStory := map[int][][]any{}
	for _, row := range g.t["grammar_items"].Rows {
		grammarByStory[int(row[1].(int32))] = append(grammarByStory[int(row[1].(int32))], row)
	}
	targetsByStory := map[int][]int32{}
	for _, row := range g.t["target_vocabulary"].Rows {
		targetsByStory[int(row[1].(int32))] = append(targetsByStory[int(row[1].(int32))], row[0].(int32))
	}
	recallByStory := map[int][]int32{}
	for _, row := range g.t["recall_sentences"].Rows {
		recallByStory[int(row[1].(int32))] = append(recallByStory[int(row[1].(int32))], row[0].(int32))
	}
	segmentsByStory := map[int][]int32{}
	for _, row := range g.t["produce_segments"].Rows {
		segmentsByStory[int(row[1].(int32))] = append(segmentsByStory[int(row[1].(int32))], row[0].(int32))
	}

	attemptID := 0
	students := slices.Concat(g.ds.Students[KindPaid], g.ds.Students[KindUnpaid])
	for _, user := range students {
		for _, s := range g.ds.Stories {
			if s.Trial || g.r.Float64() >= g.spec.ProgressFraction {
				continue
			}
			sid := int32(s.ID)
			at := now.Add(-time.Duration(1+g.r.IntN(30*24)) * time.Hour)
			g.ds.Progress[user] = append(g.ds.Progress[user], s.ID)

			vocab := vocabByStory[s.ID]
			for i, v := range vocab[:len(vocab)/2] {
				if i%5 == 4 {
					g.add("vocab_incorrect_answers", user, sid, v[2], v[0], "wrong", at)
				}
				g.add("vocab_correct_answers", user, sid, v[2], v[0], at)
			}
			for _, gi := range grammarByStory[s.ID][:len(grammarByStory[s.ID])/2] {
				g.add("grammar_correct_answers", user, sid, gi[2], gi[3], at)
			}
			for i, tv := range targetsByStory[s.ID] {
				g.add("identify_correct_answers", user, sid, int32(1+i%s.Lines), tv, at)
			}
			for _, rs := range recallByStory[s.ID][:len(recallByStory[s.ID])/2] {
				g.add("recall_correct_answers", user, sid, rs, at)
			}
			g.add("translation_requests", user, sid, []int32{1, 2}, at, at)
			if segs := segmentsByStory[s.ID]; len(segs) > 0 {
				g.add("produce_submissions", user, sid, segs[0], "My translation attempt.", at)
			}
			for _, phase := range []string{"video", "vocab", "grammar", "identify"} {
				g.add("user_time_tracking", user, fmt.Sprintf("/stories/%d/%s", s.ID, phase), sid,
					at, at.Add(5*time.Minute), int32(300), phase)
			}

			if g.r.Float64() < g.spec.ArchivedFraction {
				attemptID++
				done := at.Add(-24 * time.Hour)
				g.add("story_attempts", user, sid, int32(1), done.Add(-2*time.Hour), done)
				snap, err := json.Marshal(models.AttemptScoreSnapshot{
					StoryTitle:          fmt.Sprintf("Story %d", s.ID),
					TotalTimeSeconds:    1800,
					OverallAccuracy:     0.8,
					VocabAccuracy:       0.85,
					VocabCorrectCount:   len(vocab),
					GrammarAccuracy:     0.75,
					GrammarCorrectCount: len(grammarByStory[s.ID]),
				})
				if err != nil {
					panic(err)
				}
				g.add("story_attempt_score_snapshots", int64(attemptID), string(snap), done)
				g.ds.Archived[user] = append(g.ds.Archived[user], s.ID)
			}
		}
	}
}

// worksheets adds one published sheet and one draft to every course, plus a
// student's in-progress answer on the first paid course. Configs are valid
// against the item-type schemas.
func (g *gen) worksheets() {
	now := g.spec.Now
	g.add("worksheet_grading_prompts", int32(1),
		"Grade the student's answer. Reply with correct, partially_correct, or incorrect, a confidence, and one sentence of feedback.",
		"seed default", g.ds.SuperAdmin, now)
	g.add("worksheet_grading_active_prompt", true, int32(1), g.ds.SuperAdmin, now)

	var itemID int32
	var sheetID int32
	var logged bool
	courses := slices.Concat(g.ds.PaidCourses, g.ds.TrialCourses)
	for _, course := range courses {
		var story any
		if id, ok := g.storyInCourse(course); ok {
			story = id
		}
		g.add("worksheet_media", int32(course), int32(course), "Puppet Story 01a", "youtube",
			"https://video.example.test/puppet-01a", nil, nil, story)
		g.add("worksheet_passages", int32(course), int32(course), "Story 01a", story,
			seedJSON([]any{map[string]any{"label": "1", "text": "yoshev", "tokens": []string{"yoshev"}}}),
			"he")
		def, key := seedQatalChart()
		g.add("worksheet_charts", int32(course), int32(course), "07-paal-qatal", def, key)
		g.add("worksheet_templates", int32(course), int32(course), "worksheet", "weekly-a",
			seedJSON(map[string]any{"code": "{week}.{part}"}))

		published := g.seedSheet(course, &sheetID, &itemID, "7.1", "Story 01a", "published", story, now)
		g.seedSheet(course, &sheetID, &itemID, "7.2", "Story 01b", "draft", nil, now)

		if !logged && len(g.ds.PaidCourses) > 0 && course == g.ds.PaidCourses[0] && len(g.ds.Students[KindPaid]) > 0 && published.ResponseItemID != 0 {
			user := g.ds.Students[KindPaid][0]
			g.add("worksheet_responses", user, int32(published.ResponseItemID), "", int32(published.ID),
				seedJSON(map[string]any{"text": "bah"}), "saved", nil, nil, nil, nil, int32(0), now, nil)
			g.add("worksheet_chart_cells", user, int32(course), "r1", "ani", "מצאתי", nil, now)
			g.add("worksheet_events", user, int32(published.ID), int32(published.ResponseItemID), "", "check",
				seedJSON(map[string]any{"state": "saved"}), nil, now)
			g.add("worksheet_scores", user, int32(published.ID), "in_progress", seedNum("0"), seedNum("20"), int32(0), nil, now)
			g.add("worksheet_ai_verdicts", int32(published.ResponseItemID), "", "bah", "correct", float32(0.95), nil, int32(1))
			g.add("worksheet_grading_log", int32(1), user, int32(published.ID), int32(published.ResponseItemID), "",
				"bah", "bah", "claude", nil, nil, nil, nil, nil, nil, nil, "correct", float32(0.95), nil, nil, int32(1), now)
			logged = true
		}
	}
}

func (g *gen) seedSheet(course int, sheetID, itemID *int32, code, title, status string, story any, now time.Time) WorksheetRef {
	*sheetID++
	id := *sheetID
	var due any
	if status == "published" {
		due = now.Add(14 * 24 * time.Hour)
	}
	week, part := parseSheetCode(code)
	g.add("worksheets", id, int32(course), code, week, part, title, "he", story,
		seedNum("20"), status, nil, due,
		`{"feedback":"per_item","checks_per_item":1,"graded_marks":[]}`,
		int32(1), "workbook/"+code, now, now)
	ref := WorksheetRef{ID: int(id), CourseID: course, Code: code, Status: status}
	if status == "published" {
		g.add("worksheet_revisions", id, seedJSON(map[string]any{"code": code}), "import", g.ds.CourseAdmins[course], now)
		ref.ResponseItemID = g.seedPublishedItems(id, int32(course), itemID)
	} else {
		g.seedItem(itemID, id, nil, 1, "instruction", "none", seedNum("0"),
			seedJSON(map[string]any{"prompt": seedDoc("Directions for the next story.", "en")}), nil, nil)
	}
	g.ds.Worksheets = append(g.ds.Worksheets, ref)
	return ref
}

func (g *gen) seedPublishedItems(sheetID, courseID int32, itemID *int32) int {
	g.seedItem(itemID, sheetID, nil, 1, "instruction", "none", seedNum("0"),
		seedJSON(map[string]any{"prompt": seedDoc("Watch the story, then answer.", "en")}), nil, nil)
	g.seedItem(itemID, sheetID, nil, 2, "task", "completion", seedNum("1"),
		seedJSON(map[string]any{
			"boxes": 1,
			"checks": []any{map[string]any{
				"id": "watch", "label": seedDoc("Watch Puppet Story 01a", "en"), "media_id": courseID,
			}},
		}), nil, nil)
	g.seedItem(itemID, sheetID, nil, 3, "duration", "completion", seedNum("1"),
		seedJSON(map[string]any{"prompt": seedDoc("Speed-read Story 01a out loud.", "en"), "pair_key": "01a"}), nil, nil)
	responseID := g.seedItem(itemID, sheetID, nil, 4, "response", "auto", seedNum("1"),
		seedJSON(map[string]any{
			"prompt": seedDoc("Write the English sound.", "en"), "language": "translit", "size": "word",
		}),
		seedJSON(map[string]any{"accepted": []string{"bah"}}), nil)
	groupID := g.seedItem(itemID, sheetID, nil, 5, "group", "none", seedNum("0"),
		seedJSON(map[string]any{
			"scoring": "sum", "picture_facts": "People behind a table; arrows mark what is lifted.",
			"stimulus": seedDoc("Answer the questions about this picture.", "en"),
		}), nil, nil)
	g.seedItem(itemID, sheetID, groupID, 1, "response", "auto_then_ai", seedNum("1"),
		seedJSON(map[string]any{
			"prompt": seedDoc("Did the man find a lamb?", "en"), "language": "target", "size": "sentence",
		}), nil, nil)
	g.seedItem(itemID, sheetID, nil, 6, "select", "auto", seedNum("1"),
		seedJSON(map[string]any{
			"prompt": seedDoc("Find the form in the passage.", "en"), "unit": "word",
			"passage_id": courseID, "max_selections": 1,
			"labels": []any{map[string]any{"id": "form", "name": "form"}},
		}),
		seedJSON(map[string]any{
			"targets": []any{map[string]any{"label": "form", "units": []int{0}, "text": "yoshev"}},
		}), courseID)
	return int(responseID)
}

func (g *gen) seedItem(itemID *int32, sheetID int32, parent any, position int32, kind, grading string, points pgtype.Numeric, config string, answer any, passage any) int32 {
	*itemID++
	id := *itemID
	g.add("worksheet_items", id, sheetID, parent, position, kind, int32(1), config, answer, points, grading, nil, passage, []string{}, nil)
	return id
}

func (g *gen) storyInCourse(course int) (int32, bool) {
	for _, s := range g.ds.Stories {
		for _, c := range s.Courses {
			if c == course {
				return int32(s.ID), true
			}
		}
	}
	return 0, false
}

func parseSheetCode(code string) (int32, int32) {
	weekS, partS, ok := strings.Cut(code, ".")
	week, errW := strconv.Atoi(weekS)
	part, errP := strconv.Atoi(partS)
	if !ok || errW != nil || errP != nil || fmt.Sprintf("%d.%d", week, part) != code {
		panic("worksheet code " + code)
	}
	return int32(week), int32(part)
}

func seedQatalChart() (string, string) {
	var cols []any
	for _, col := range []struct{ id, label string }{
		{"ani", "אני"},
		{"atah", "אתה"},
		{"at", "את"},
		{"hu", "הוא"},
		{"hi", "היא"},
		{"anachnu", "אנחנו"},
		{"atem", "אתם"},
		{"aten", "אתן"},
		{"hem-henah", "הם|הנה"},
	} {
		cols = append(cols, map[string]any{"id": col.id, "label": seedDoc(col.label, "target")})
	}
	def := seedJSON(map[string]any{
		"shape":   "qatal",
		"columns": cols,
		"rows": []any{map[string]any{
			"id": "r1", "lexeme": "מָצָא", "gloss": "find", "root": "מצא",
			"state": "fill", "given_col": "ani",
		}},
		"cells": map[string]any{
			"r1/ani": map[string]any{"state": "given", "text": "מָצָאתִי"},
		},
	})
	key := seedJSON(map[string]any{"cells": map[string]any{
		"r1/atah": map[string]any{"accepted": []string{"מָצָאתָ"}},
		"r1/at":   map[string]any{"accepted": []string{"מָצָאת"}},
	}})
	return def, key
}

func seedDoc(text, lang string) map[string]any {
	return map[string]any{
		"type": "doc",
		"content": []any{map[string]any{
			"type":    "paragraph",
			"content": []any{map[string]any{"type": "text", "text": text, "lang": lang}},
		}},
	}
}

func seedJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func seedNum(s string) pgtype.Numeric {
	var n pgtype.Numeric
	if err := n.Scan(s); err != nil {
		panic(err)
	}
	return n
}
