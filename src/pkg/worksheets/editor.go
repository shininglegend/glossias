package worksheets

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

const revisionGap = 5 * time.Minute

const (
	IssueMissingKey   = "missing_key"
	IssueMissingMedia = "missing_media"
	IssueEmptyGroup   = "empty_group"
	IssueSelectAnchor = "select_anchor"
	IssuePoints       = "points_differ"
	IssuePictureFacts = "picture_facts"
	IssueMixedScript  = "mixed_script"
	IssueReviewFlag   = "review_flag"
)

// CheckIssue is one publish-checklist row. Blocking issues refuse publish.
type CheckIssue struct {
	Code    string `json:"code"`
	ItemID  int    `json:"itemId,omitempty"`
	Message string `json:"message"`
}

// Checklist is what the publish button shows. Errors block; warnings do not.
type Checklist struct {
	Errors   []CheckIssue `json:"errors"`
	Warnings []CheckIssue `json:"warnings"`
}

// EditorDoc is the worksheet as the editor reads it, including answer keys.
type EditorDoc struct {
	Worksheet Worksheet `json:"worksheet"`
	Items     []Item    `json:"items"`
	Started   int       `json:"started"`
	Checklist Checklist `json:"checklist"`
}

// PublishError is a checklist that refused to publish.
type PublishError struct {
	Checklist Checklist
}

func (e *PublishError) Error() string { return "publish blocked" }

func (e *PublishError) Unwrap() error { return ErrInvalid }

// ChecklistFor reports publish blockers and warnings for a worksheet already
// loaded. Media and passages are the course library rows those items cite.
func ChecklistFor(sheet Worksheet, items []Item, media []Media, passages []Passage) Checklist {
	out := Checklist{Errors: []CheckIssue{}, Warnings: []CheckIssue{}}
	children := map[int]int{}
	for _, item := range items {
		if item.ParentID != nil {
			children[*item.ParentID]++
		}
	}
	mediaByID := map[int]Media{}
	for _, row := range media {
		mediaByID[row.ID] = row
	}
	passageByID := map[int]Passage{}
	for _, row := range passages {
		passageByID[row.ID] = row
	}
	var points float64
	for _, item := range items {
		if item.Type != TypeGroup {
			points += item.Points
		}
		if needsKey(item) && !keyHasAnswer(item.AnswerKey) && !chartBacked(item.Config) {
			out.Errors = append(out.Errors, CheckIssue{Code: IssueMissingKey, ItemID: item.ID, Message: "auto-graded item has no answer key"})
		}
		for _, id := range mediaIDs(item.Config) {
			row, ok := mediaByID[id]
			if !ok || row.Missing {
				out.Errors = append(out.Errors, CheckIssue{Code: IssueMissingMedia, ItemID: item.ID, Message: "media reference has no file or link"})
				break
			}
		}
		if item.Type == TypeGroup && children[item.ID] == 0 {
			out.Errors = append(out.Errors, CheckIssue{Code: IssueEmptyGroup, ItemID: item.ID, Message: "group has no items"})
		}
		if issue, ok := selectAnchor(item, passageByID); ok {
			out.Errors = append(out.Errors, issue)
		}
		if pictureWithoutFacts(item) {
			out.Warnings = append(out.Warnings, CheckIssue{Code: IssuePictureFacts, ItemID: item.ID, Message: "picture has no picture facts"})
		}
		if mixedScript(item.Config) {
			out.Warnings = append(out.Warnings, CheckIssue{Code: IssueMixedScript, ItemID: item.ID, Message: "a word mixes alphabets"})
		}
		for _, flag := range item.ReviewFlags {
			out.Warnings = append(out.Warnings, CheckIssue{Code: IssueReviewFlag, ItemID: item.ID, Message: "unresolved flag " + flag})
		}
	}
	if sheet.ExpectedPoints != nil && *sheet.ExpectedPoints != points {
		out.Warnings = append(out.Warnings, CheckIssue{Code: IssuePoints, Message: "point total differs from the expected total"})
	}
	return out
}

// LoadEditor reads one worksheet for editing: live items, how many students
// have started, and the publish checklist.
func LoadEditor(ctx context.Context, id int) (EditorDoc, error) {
	sheet, err := GetWorksheet(ctx, id)
	if err != nil {
		return EditorDoc{}, err
	}
	items, err := ListItems(ctx, id)
	if err != nil {
		return EditorDoc{}, err
	}
	started, err := queries.CountWorksheetScores(ctx, int32(id))
	if err != nil {
		return EditorDoc{}, err
	}
	media, err := ListMedia(ctx, sheet.CourseID)
	if err != nil {
		return EditorDoc{}, err
	}
	passages, err := ListPassages(ctx, sheet.CourseID)
	if err != nil {
		return EditorDoc{}, err
	}
	return EditorDoc{
		Worksheet: sheet,
		Items:     items,
		Started:   int(started),
		Checklist: ChecklistFor(sheet, items, media, passages),
	}, nil
}

// Publish marks a worksheet published when the checklist has no errors, and
// stores a publish revision.
func Publish(ctx context.Context, id, version int, userID string) (EditorDoc, error) {
	doc, err := LoadEditor(ctx, id)
	if err != nil {
		return EditorDoc{}, err
	}
	if len(doc.Checklist.Errors) > 0 {
		return EditorDoc{}, &PublishError{Checklist: doc.Checklist}
	}
	doc.Worksheet.Status = StatusPublished
	doc.Worksheet.Version = version
	saved, err := UpdateWorksheet(ctx, doc.Worksheet)
	if err != nil {
		return EditorDoc{}, err
	}
	doc.Worksheet = saved
	if err := RecordRevision(ctx, id, userID, "publish"); err != nil {
		return EditorDoc{}, err
	}
	return doc, nil
}

// ReorderItems sets the order of one parent's live children. ids must be
// exactly those children. The returned version is the one the editor should
// send next.
func ReorderItems(ctx context.Context, worksheetID, version int, parentID *int, ids []int) (int, error) {
	items, err := ListItems(ctx, worksheetID)
	if err != nil {
		return 0, err
	}
	var siblings []Item
	for _, item := range items {
		if sameParent(item.ParentID, parentID) {
			siblings = append(siblings, item)
		}
	}
	if len(ids) != len(siblings) || !sameIDSet(ids, siblings) {
		return 0, fmt.Errorf("%w: reorder must list every item in the group", ErrInvalid)
	}
	err = models.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := bumpVersion(txCtx, worksheetID, version); err != nil {
			return err
		}
		if err := placeItems(txCtx, worksheetID, ids, 1_000_000); err != nil {
			return err
		}
		return placeItems(txCtx, worksheetID, ids, 1)
	})
	if err != nil {
		return 0, err
	}
	return version + 1, nil
}

// RecordRevision stores a snapshot. Autosave revisions collapse to one every
// five minutes per editor; publish and restore always store one.
func RecordRevision(ctx context.Context, worksheetID int, userID, reason string) error {
	if reason == "autosave" {
		latest, err := ListRevisions(ctx, worksheetID, 1)
		if err != nil {
			return err
		}
		if len(latest) == 1 && !revisionDue(latest[0], userID, time.Now()) {
			return nil
		}
	}
	doc, err := LoadEditor(ctx, worksheetID)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(struct {
		Worksheet Worksheet `json:"worksheet"`
		Items     []Item    `json:"items"`
	}{doc.Worksheet, doc.Items})
	if err != nil {
		return err
	}
	_, err = CreateRevision(ctx, Revision{
		WorksheetID: worksheetID,
		Snapshot:    raw,
		Reason:      reason,
		SavedBy:     userID,
	})
	return err
}

// revisionDue reports whether an autosave should open a new history row.
func revisionDue(latest Revision, userID string, now time.Time) bool {
	if latest.Reason != "autosave" || latest.SavedBy != userID {
		return true
	}
	return now.Sub(latest.SavedAt) >= revisionGap
}

// Restore replaces the worksheet's content with a revision. Item ids stay
// put, so answers already stored stay attached. version is the editor's
// current version.
func Restore(ctx context.Context, worksheetID, revisionID, version int, userID string) (EditorDoc, error) {
	rev, err := GetRevision(ctx, revisionID)
	if err != nil {
		return EditorDoc{}, err
	}
	if rev.WorksheetID != worksheetID {
		return EditorDoc{}, ErrNotFound
	}
	var snap struct {
		Worksheet Worksheet `json:"worksheet"`
		Items     []Item    `json:"items"`
	}
	if err := json.Unmarshal(rev.Snapshot, &snap); err != nil {
		return EditorDoc{}, fmt.Errorf("%w: revision snapshot", ErrInvalid)
	}
	current, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return EditorDoc{}, err
	}
	err = models.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := bumpVersion(txCtx, worksheetID, version); err != nil {
			return err
		}
		sheet := snap.Worksheet
		sheet.ID = worksheetID
		sheet.CourseID = current.CourseID
		sheet.Version = version + 1
		saved, err := UpdateWorksheet(txCtx, sheet)
		if err != nil {
			return err
		}
		rows, err := queries.ListWorksheetItemsIncludingDeleted(txCtx, int32(worksheetID))
		if err != nil {
			return err
		}
		existing := map[int]Item{}
		for _, row := range rows {
			item, err := toItem(row)
			if err != nil {
				return err
			}
			existing[item.ID] = item
		}
		keep := map[int]struct{}{}
		for _, item := range snap.Items {
			if _, ok := existing[item.ID]; !ok {
				return fmt.Errorf("%w: revision item %d is gone", ErrInvalid, item.ID)
			}
			keep[item.ID] = struct{}{}
			if existing[item.ID].DeletedAt != nil {
				if err := queries.UndeleteWorksheetItem(txCtx, db.UndeleteWorksheetItemParams{
					ItemID: int32(item.ID), WorksheetID: int32(worksheetID),
				}); err != nil {
					return err
				}
			}
		}
		for id, item := range existing {
			if _, ok := keep[id]; ok || item.DeletedAt != nil {
				continue
			}
			if _, err := queries.SoftDeleteWorksheetItem(txCtx, int32(id)); err != nil {
				return err
			}
		}
		ids := make([]int, len(snap.Items))
		for i, item := range snap.Items {
			ids[i] = item.ID
		}
		if err := placeItems(txCtx, worksheetID, ids, 1_000_000); err != nil {
			return err
		}
		next := saved.Version
		for _, item := range snap.Items {
			item.WorksheetID = worksheetID
			item.WorksheetVersion = next
			item.DeletedAt = nil
			if _, err := UpdateItem(txCtx, item); err != nil {
				return err
			}
			next++
		}
		return nil
	})
	if err != nil {
		return EditorDoc{}, err
	}
	if err := RecordRevision(ctx, worksheetID, userID, "restore"); err != nil {
		return EditorDoc{}, err
	}
	return LoadEditor(ctx, worksheetID)
}

// DefaultItem is a valid empty item of this type. The answer key is left
// blank so the publish checklist can ask for one.
func DefaultItem(itemType string) (Item, error) {
	cfg, grading, points, ok := defaultItem(itemType)
	if !ok {
		return Item{}, fmt.Errorf("%w: unknown type %q", ErrInvalid, itemType)
	}
	return Item{
		Type:     itemType,
		Config:   json.RawMessage(cfg),
		Grading:  grading,
		Points:   points,
		Position: 0,
	}, nil
}

func placeItems(ctx context.Context, worksheetID int, ids []int, start int) error {
	if len(ids) == 0 {
		return nil
	}
	itemIDs := make([]int32, len(ids))
	positions := make([]int32, len(ids))
	for i, id := range ids {
		itemIDs[i] = int32(id)
		positions[i] = int32(start + i)
	}
	n, err := queries.SetWorksheetItemPositions(ctx, db.SetWorksheetItemPositionsParams{
		WorksheetID: int32(worksheetID),
		ItemIds:     itemIDs,
		Positions:   positions,
	})
	if err != nil {
		return err
	}
	if int(n) != len(ids) {
		return fmt.Errorf("%w: could not place every item", ErrInvalid)
	}
	return nil
}

func needsKey(item Item) bool {
	return item.Grading == GradingAuto || item.Grading == GradingAutoThenAI
}

func chartBacked(raw json.RawMessage) bool {
	ref, ok, err := parseChartRef(raw)
	return err == nil && ok && (ref.Key != "" || ref.ID > 0)
}

func keyHasAnswer(raw json.RawMessage) bool {
	if isNullJSON(raw) {
		return false
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		return false
	}
	for _, name := range []string{"accepted", "blanks", "correct", "pairs", "targets", "cells"} {
		value := bytes.TrimSpace(body[name])
		if len(value) > 2 && !bytes.Equal(value, []byte("null")) {
			return true
		}
	}
	return false
}

func mediaIDs(raw json.RawMessage) []int {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil
	}
	var ids []int
	var walk func(any)
	walk = func(node any) {
		switch typed := node.(type) {
		case map[string]any:
			for key, child := range typed {
				if key == "media_id" || strings.HasSuffix(key, "_media_id") {
					if n, ok := asInt(child); ok && n > 0 {
						ids = append(ids, n)
					}
				}
				walk(child)
			}
		case []any:
			for _, child := range typed {
				walk(child)
			}
		}
	}
	walk(value)
	return ids
}

func asInt(value any) (int, bool) {
	switch n := value.(type) {
	case float64:
		return int(n), n == float64(int(n))
	default:
		return 0, false
	}
}

func selectAnchor(item Item, passages map[int]Passage) (CheckIssue, bool) {
	if item.Type != TypeSelect || !keyHasAnswer(item.AnswerKey) {
		return CheckIssue{}, false
	}
	var key struct {
		Targets []struct {
			Text string `json:"text"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(item.AnswerKey, &key); err != nil {
		return CheckIssue{Code: IssueSelectAnchor, ItemID: item.ID, Message: "select key does not match the passage"}, true
	}
	passageID := item.PassageID
	if passageID == nil {
		var cfg struct {
			PassageID *int `json:"passage_id"`
		}
		_ = json.Unmarshal(item.Config, &cfg)
		passageID = cfg.PassageID
	}
	if passageID == nil {
		return CheckIssue{Code: IssueSelectAnchor, ItemID: item.ID, Message: "select item has no passage"}, true
	}
	passage, ok := passages[*passageID]
	if !ok {
		return CheckIssue{Code: IssueSelectAnchor, ItemID: item.ID, Message: "select passage is missing"}, true
	}
	var lines []struct {
		Text   string   `json:"text"`
		Tokens []string `json:"tokens"`
	}
	_ = json.Unmarshal(passage.Lines, &lines)
	haystack := map[string]struct{}{}
	for _, line := range lines {
		haystack[line.Text] = struct{}{}
		for _, token := range line.Tokens {
			haystack[token] = struct{}{}
		}
	}
	for _, target := range key.Targets {
		if target.Text == "" {
			continue
		}
		if _, ok := haystack[target.Text]; ok {
			continue
		}
		if !strings.Contains(passageText(lines), target.Text) {
			return CheckIssue{Code: IssueSelectAnchor, ItemID: item.ID, Message: "select key no longer matches the passage"}, true
		}
	}
	return CheckIssue{}, false
}

func passageText(lines []struct {
	Text   string   `json:"text"`
	Tokens []string `json:"tokens"`
}) string {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func pictureWithoutFacts(item Item) bool {
	if item.Type != TypeGroup {
		return false
	}
	var cfg struct {
		ImageMediaID *int   `json:"image_media_id"`
		PictureFacts string `json:"picture_facts"`
	}
	if err := json.Unmarshal(item.Config, &cfg); err != nil {
		return false
	}
	return cfg.ImageMediaID != nil && strings.TrimSpace(cfg.PictureFacts) == ""
}

func mixedScript(raw json.RawMessage) bool {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return false
	}
	var found bool
	var walk func(any)
	walk = func(node any) {
		if found {
			return
		}
		switch typed := node.(type) {
		case map[string]any:
			for _, child := range typed {
				walk(child)
			}
		case []any:
			for _, child := range typed {
				walk(child)
			}
		case string:
			if wordMixesAlphabets(typed) {
				found = true
			}
		}
	}
	walk(value)
	return found
}

func wordMixesAlphabets(text string) bool {
	for _, word := range strings.Fields(text) {
		var hebrew, greek, latin bool
		for _, r := range word {
			switch {
			case unicode.In(r, unicode.Hebrew):
				hebrew = true
			case unicode.In(r, unicode.Greek):
				greek = true
			case r <= unicode.MaxASCII && unicode.IsLetter(r):
				latin = true
			}
		}
		if (hebrew && latin) || (hebrew && greek) || (greek && latin) {
			return true
		}
	}
	return false
}

func sameParent(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameIDSet(ids []int, items []Item) bool {
	if len(ids) != len(items) {
		return false
	}
	seen := map[int]struct{}{}
	for _, id := range ids {
		seen[id] = struct{}{}
	}
	for _, item := range items {
		if _, ok := seen[item.ID]; !ok {
			return false
		}
	}
	return true
}

const editorDocText = `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"","lang":"en"}]}]}`

func defaultItem(itemType string) (config, grading string, points float64, ok bool) {
	prompt := `"prompt":` + editorDocText
	switch itemType {
	case TypeInstruction:
		return `{` + prompt + `}`, GradingNone, 0, true
	case TypeTask:
		return `{"boxes":1,"checks":[{"id":"done","label":` + editorDocText + `}]}`, GradingCompletion, 1, true
	case TypeDuration:
		return `{` + prompt + `}`, GradingCompletion, 1, true
	case TypeResponse:
		return `{` + prompt + `,"language":"en","size":"sentence"}`, GradingAuto, 1, true
	case TypeCloze:
		return `{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"","lang":"en"},{"type":"blank","id":"b","width":"medium"}]}]}}`, GradingAuto, 1, true
	case TypeChoice:
		option := func(id, label string) string {
			return `{"id":"` + id + `","content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + label + `","lang":"en"}]}]}}`
		}
		return `{` + prompt + `,"multi":false,"options":[` + option("a", "A") + `,` + option("b", "B") + `]}`, GradingAuto, 1, true
	case TypeMatch:
		entry := func(id string) string {
			return `{"id":"` + id + `","content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + id + `","lang":"en"}]}]}}`
		}
		col := func(id string) string {
			return `{"id":"` + id + `","label":` + editorDocText + `,"entries":[` + entry(id+"1") + `]}`
		}
		return `{"columns":[` + col("left") + `,` + col("right") + `]}`, GradingAuto, 1, true
	case TypeGrid:
		header := func(id string) string {
			return `{"id":"` + id + `","label":` + editorDocText + `}`
		}
		return `{"language":"en","columns":[` + header("c") + `],"rows":[` + header("r") + `],"cells":{"r/c":{"state":"blank"}}}`, GradingAuto, 1, true
	case TypeSelect:
		return `{` + prompt + `,"unit":"word","max_selections":1}`, GradingAuto, 1, true
	case TypePrint:
		return `{` + prompt + `,"pages":[{"url":"https://example.invalid/print"}]}`, GradingCompletion, 1, true
	case TypeGroup:
		return `{"scoring":"sum","stimulus":` + editorDocText + `}`, GradingNone, 0, true
	default:
		return "", "", 0, false
	}
}
