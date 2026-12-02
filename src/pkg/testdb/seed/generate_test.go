package seed

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"glossias/src/pkg/worksheets"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestGenerateDeterministic(t *testing.T) {
	a, b := Generate(Realistic), Generate(Realistic)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("Generate(Realistic) differs between runs")
	}
}

func TestGenerateInvariants(t *testing.T) {
	for name, spec := range map[string]Spec{"small": Small, "realistic": Realistic} {
		t.Run(name, func(t *testing.T) {
			ds := Generate(spec)

			if got := len(ds.Stories); got != spec.Stories {
				t.Fatalf("stories = %d, want %d", got, spec.Stories)
			}
			for _, kind := range Kinds {
				if len(ds.Students[kind]) != spec.StudentsPerKind {
					t.Errorf("students of kind %s = %d, want %d", kind, len(ds.Students[kind]), spec.StudentsPerKind)
				}
			}
			if _, ok := ds.TrialStory(); !ok {
				t.Error("no trial story")
			}
			if spec.MultiCourseFraction > 0 {
				if _, ok := ds.MultiCourseStory(); !ok {
					t.Error("no multi-course story")
				}
			}
			if len(ds.Progress) == 0 || len(ds.Archived) == 0 {
				t.Error("no progress or archived attempts")
			}

			for _, tbl := range ds.Tables {
				for _, row := range tbl.Rows {
					if len(row) != len(tbl.Columns) {
						t.Fatalf("%s row has %d values for %d columns", tbl.Name, len(row), len(tbl.Columns))
					}
				}
			}

			// Line numbers are contiguous from 1 per story.
			next := map[int32]int32{}
			text := map[[2]int32]string{}
			for _, row := range ds.Table("story_lines").Rows {
				sid, ln := row[0].(int32), row[1].(int32)
				if ln != next[sid]+1 {
					t.Fatalf("story %d line %d follows %d", sid, ln, next[sid])
				}
				next[sid] = ln
				text[[2]int32{sid, ln}] = row[2].(string)
			}

			// Vocabulary positions point at the word in the line text.
			for _, row := range ds.Table("vocabulary_items").Rows {
				line := text[[2]int32{row[1].(int32), row[2].(int32)}]
				start, end := row[5].(int32), row[6].(int32)
				if int(end) > len(line) || line[start:end] != row[3].(string) {
					t.Fatalf("vocab %v does not match line %q", row, line)
				}
			}

			for _, row := range ds.Table("recall_sentences").Rows {
				if o := row[2].(int32); o < 1 || o > 5 {
					t.Fatalf("recall sequence_order %d out of range", o)
				}
			}
			for _, row := range ds.Table("produce_segments").Rows {
				if o := row[2].(int32); o < 1 || o > 2 {
					t.Fatalf("produce segment_order %d out of range", o)
				}
			}

			sheets := map[[2]any]string{}
			for _, ref := range ds.Worksheets {
				sheets[[2]any{ref.CourseID, ref.Code}] = ref.Status
			}
			for _, course := range slices.Concat(ds.PaidCourses, ds.TrialCourses) {
				if sheets[[2]any{course, "7.1"}] != "published" || sheets[[2]any{course, "7.2"}] != "draft" {
					t.Errorf("course %d worksheets = %v", course, sheets)
				}
			}
			items := ds.Table("worksheet_items")
			col := func(name string) int {
				for i, c := range items.Columns {
					if c == name {
						return i
					}
				}
				t.Fatalf("worksheet_items has no %s", name)
				return -1
			}
			typeCol, configCol, keyCol, gradingCol := col("type"), col("config"), col("answer_key"), col("grading")
			parentCol, pointsCol := col("parent_id"), col("points")
			var children int
			for _, row := range items.Rows {
				item := worksheets.Item{
					Type:    row[typeCol].(string),
					Grading: row[gradingCol].(string),
					Config:  json.RawMessage(row[configCol].(string)),
					Points:  numericFloat(row[pointsCol]),
				}
				if key, ok := row[keyCol].(string); ok {
					item.AnswerKey = json.RawMessage(key)
				}
				if row[parentCol] != nil {
					id := int(row[parentCol].(int32))
					item.ParentID = &id
					children++
				}
				if err := worksheets.ValidateItem(item); err != nil {
					t.Errorf("%s: %v", item.Type, err)
				}
			}
			if children == 0 {
				t.Error("no grouped worksheet items")
			}
			if spec.StudentsPerKind > 0 && len(ds.PaidCourses) > 0 && len(ds.Table("worksheet_responses").Rows) == 0 {
				t.Error("no seeded worksheet responses")
			}

			emails := map[string]bool{}
			for _, row := range ds.Table("users").Rows {
				e := row[1].(string)
				if emails[e] || !strings.Contains(e, "@") {
					t.Fatalf("bad or duplicate email %q", e)
				}
				emails[e] = true
			}
		})
	}
}

func numericFloat(v any) float64 {
	n, ok := v.(pgtype.Numeric)
	if !ok || !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}
