package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"glossias/schemas/worksheets"
	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

// ImportRequest is one Hebrew worksheet draft, or a chart-only import.
// The admin endpoint validates it against the item-type schemas and stores
// it as a draft. Weeks 1–6 items are stored without answer keys.
type ImportRequest struct {
	CourseID int    `json:"courseId"`
	SavedBy  string `json:"-"`
	// Replace lets the import delete a draft that has been edited since it
	// was imported (the admin route's ?replace=1).
	Replace   bool             `json:"-"`
	Worksheet *ImportWorksheet `json:"worksheet"`
	Items     []ImportItem     `json:"items"`
	Media     []ImportMedia    `json:"media"`
	Passages  []ImportPassage  `json:"passages"`
	Charts    []ImportChart    `json:"charts"`
}

// ImportWorksheet is the worksheet row. Status is forced to draft.
type ImportWorksheet struct {
	Code           string          `json:"code"`
	Title          string          `json:"title,omitempty"`
	LanguageCode   string          `json:"languageCode"`
	ExpectedPoints *float64        `json:"expectedPoints,omitempty"`
	SourceRef      string          `json:"sourceRef,omitempty"`
	Settings       json.RawMessage `json:"settings,omitempty"`
}

// ImportItem is one item. ClientID is the importer's id, used only to attach
// children to a group. It is not stored.
type ImportItem struct {
	ClientID       string          `json:"clientId"`
	ParentClientID string          `json:"parentClientId,omitempty"`
	Position       int             `json:"position"`
	Type           string          `json:"type"`
	SchemaVersion  int             `json:"schemaVersion,omitempty"`
	Config         json.RawMessage `json:"config"`
	AnswerKey      json.RawMessage `json:"answerKey,omitempty"`
	Points         float64         `json:"points"`
	Grading        string          `json:"grading"`
	ReviewFlags    []string        `json:"reviewFlags,omitempty"`
	ImageMediaName string          `json:"imageMediaName,omitempty"`
	PassageName    string          `json:"passageName,omitempty"`
}

// ImportMedia is a library entry. Named resources arrive with no file or
// link; the professor uploads the file in the library. FilePath is the
// importer's local file name and is never stored: nothing has been uploaded
// to storage, so the row stays a placeholder the checklist reports.
type ImportMedia struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	URL      string `json:"url,omitempty"`
	FilePath string `json:"filePath,omitempty"`
}

// ImportPassage is pasted passage text for select items.
type ImportPassage struct {
	Name  string          `json:"name"`
	Lines json.RawMessage `json:"lines"`
}

// ImportChart is a paradigm chart. Keys from the verb-answer documents land here.
type ImportChart struct {
	Key        string          `json:"key"`
	Definition json.RawMessage `json:"definition"`
	AnswerKey  json.RawMessage `json:"answerKey"`
}

// ImportResult is what the admin endpoint returns after a draft is stored.
type ImportResult struct {
	WorksheetID int           `json:"worksheetId,omitempty"`
	Code        string        `json:"code,omitempty"`
	ItemCount   int           `json:"itemCount"`
	Media       []ImportedRef `json:"media,omitempty"`
	Passages    []ImportedRef `json:"passages,omitempty"`
	Charts      []ImportedRef `json:"charts,omitempty"`
}

// ImportedRef is an id the import assigned to a library row.
type ImportedRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ImportDraft validates a Hebrew draft and writes it. A draft worksheet with
// the same code and no student answers is replaced. A published worksheet is
// left alone.
func ImportDraft(ctx context.Context, in ImportRequest) (ImportResult, error) {
	if err := ready(); err != nil {
		return ImportResult{}, err
	}
	prepared, err := prepareImport(in)
	if err != nil {
		return ImportResult{}, err
	}
	var result ImportResult
	err = models.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		result, err = writeImport(txCtx, prepared)
		return err
	})
	if err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

type preparedImport struct {
	courseID int
	sheet    Worksheet
	items    []ImportItem
	media    []ImportMedia
	passages []ImportPassage
	charts   []ImportChart
	savedBy  string
	replace  bool
}

func prepareImport(in ImportRequest) (preparedImport, error) {
	if in.CourseID < 1 {
		return preparedImport{}, fmt.Errorf("%w: course", ErrInvalid)
	}
	if in.Worksheet == nil && len(in.Charts) == 0 {
		return preparedImport{}, fmt.Errorf("%w: worksheet or charts required", ErrInvalid)
	}
	out := preparedImport{
		courseID: in.CourseID,
		media:    dedupeMedia(in.Media),
		passages: in.Passages,
		charts:   in.Charts,
		savedBy:  in.SavedBy,
		replace:  in.Replace,
	}
	for _, m := range out.media {
		if m.Name == "" {
			return preparedImport{}, fmt.Errorf("%w: media name", ErrInvalid)
		}
		if err := oneOf(mediaKinds, m.Kind, "media kind"); err != nil {
			return preparedImport{}, err
		}
	}
	seenPassage := map[string]bool{}
	for _, p := range out.passages {
		if p.Name == "" {
			return preparedImport{}, fmt.Errorf("%w: passage name", ErrInvalid)
		}
		if seenPassage[p.Name] {
			return preparedImport{}, fmt.Errorf("%w: duplicate passage %s", ErrInvalid, p.Name)
		}
		seenPassage[p.Name] = true
		if err := requireJSON(p.Lines, "passage lines"); err != nil {
			return preparedImport{}, err
		}
	}
	seenChart := map[string]struct{}{}
	for _, c := range out.charts {
		if c.Key == "" {
			return preparedImport{}, fmt.Errorf("%w: chart key", ErrInvalid)
		}
		if _, ok := seenChart[c.Key]; ok {
			return preparedImport{}, fmt.Errorf("%w: duplicate chart %s", ErrInvalid, c.Key)
		}
		seenChart[c.Key] = struct{}{}
		if err := requireJSON(c.Definition, "chart definition"); err != nil {
			return preparedImport{}, err
		}
		if err := requireJSON(c.AnswerKey, "chart answer key"); err != nil {
			return preparedImport{}, err
		}
		if !asciiKey(c.Key) {
			return preparedImport{}, fmt.Errorf("%w: chart key %s must be ASCII", ErrInvalid, c.Key)
		}
		if err := validateChartDocument(c.Definition, c.AnswerKey); err != nil {
			return preparedImport{}, fmt.Errorf("chart %s: %w", c.Key, err)
		}
	}
	if in.Worksheet == nil {
		return out, nil
	}
	sheet := Worksheet{
		CourseID:       in.CourseID,
		Code:           in.Worksheet.Code,
		Title:          in.Worksheet.Title,
		LanguageCode:   in.Worksheet.LanguageCode,
		ExpectedPoints: in.Worksheet.ExpectedPoints,
		Status:         StatusDraft,
		Settings:       in.Worksheet.Settings,
		SourceRef:      in.Worksheet.SourceRef,
	}
	if sheet.LanguageCode == "" {
		sheet.LanguageCode = LangHebrew
	}
	if sheet.LanguageCode != LangHebrew {
		return preparedImport{}, fmt.Errorf("%w: importer is Hebrew only", ErrInvalid)
	}
	week, part, err := ParseCode(sheet.Code)
	if err != nil {
		return preparedImport{}, err
	}
	sheet.Week, sheet.Part = week, part
	if isNullJSON(sheet.Settings) {
		sheet.Settings = DefaultSettings()
	}
	if err := ValidateWorksheet(sheet); err != nil {
		return preparedImport{}, err
	}
	items, err := normalizeItems(sheet, in.Items)
	if err != nil {
		return preparedImport{}, err
	}
	out.sheet = sheet
	out.items = items
	return out, nil
}

func normalizeItems(sheet Worksheet, items []ImportItem) ([]ImportItem, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: worksheet has no items", ErrInvalid)
	}
	out := slices.Clone(items)
	seen := map[string]struct{}{}
	for i := range out {
		if out[i].ClientID == "" {
			out[i].ClientID = fmt.Sprintf("i%d", i+1)
		}
		if _, ok := seen[out[i].ClientID]; ok {
			return nil, fmt.Errorf("%w: duplicate item %s", ErrInvalid, out[i].ClientID)
		}
		seen[out[i].ClientID] = struct{}{}
	}
	byID := map[string]ImportItem{}
	for _, it := range out {
		byID[it.ClientID] = it
	}
	top, childN := 0, map[string]int{}
	for i := range out {
		it := &out[i]
		if it.ParentClientID != "" {
			parent, ok := byID[it.ParentClientID]
			if !ok || parent.Type != TypeGroup || it.Type == TypeGroup {
				return nil, fmt.Errorf("%w: item %s parent", ErrInvalid, it.ClientID)
			}
			childN[it.ParentClientID]++
			it.Position = childN[it.ParentClientID]
		} else {
			top++
			it.Position = top
		}
		if err := enforceImportItem(sheet, it); err != nil {
			return nil, err
		}
		model := Item{
			Type:          it.Type,
			SchemaVersion: it.SchemaVersion,
			Config:        it.Config,
			AnswerKey:     it.AnswerKey,
			Points:        it.Points,
			Grading:       it.Grading,
			ReviewFlags:   it.ReviewFlags,
		}
		if err := ValidateItem(model); err != nil {
			return nil, err
		}
		it.SchemaVersion = model.SchemaVersion
		if model.SchemaVersion == 0 {
			it.SchemaVersion, _ = registry.SchemaVersion(it.Type)
		}
	}
	return out, nil
}

// enforceImportItem strips keys the importer must not keep. Picture-workbook
// weeks have handwritten keys, so weeks 1–6 are stored with needs_key.
func enforceImportItem(sheet Worksheet, it *ImportItem) error {
	version, ok := registry.SchemaVersion(it.Type)
	if !ok {
		return fmt.Errorf("%w: unknown type %q", ErrInvalid, it.Type)
	}
	if it.SchemaVersion == 0 {
		it.SchemaVersion = version
	}
	if nullKeyType(it.Type) {
		it.AnswerKey = nil
	}
	if it.Type == TypeInstruction || it.Type == TypeSection {
		it.Points = 0
	}
	if sheet.Week <= 6 && keyedType(it.Type) {
		it.AnswerKey = nil
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	} else if keyedType(it.Type) && isNullJSON(it.AnswerKey) && needsKeyWhenEmpty(it.Grading) {
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	}
	return nil
}

func nullKeyType(itemType string) bool {
	switch itemType {
	case TypeInstruction, TypeSection, TypeTask, TypeDuration, TypePrint, TypeGroup:
		return true
	default:
		return false
	}
}

func keyedType(itemType string) bool {
	switch itemType {
	case TypeResponse, TypeCloze, TypeChoice, TypeMatch, TypeGrid, TypeSelect:
		return true
	default:
		return false
	}
}

func needsKeyWhenEmpty(grading string) bool {
	switch grading {
	case GradingAI, GradingTeacher, GradingCompletion, GradingNone:
		return false
	default:
		return true
	}
}

func addFlag(flags []string, flag string) []string {
	if slices.Contains(flags, flag) {
		return flags
	}
	return append(flags, flag)
}

func dedupeMedia(in []ImportMedia) []ImportMedia {
	seen := map[string]struct{}{}
	var out []ImportMedia
	for _, m := range in {
		if _, ok := seen[m.Name]; ok {
			continue
		}
		seen[m.Name] = struct{}{}
		out = append(out, m)
	}
	return out
}

func writeImport(ctx context.Context, in preparedImport) (ImportResult, error) {
	var result ImportResult
	if in.sheet.Code != "" {
		existing, err := GetWorksheetByCode(ctx, in.sheet.CourseID, in.sheet.Code)
		if err == nil {
			if existing.Status != StatusDraft {
				return ImportResult{}, fmt.Errorf("%w: worksheet %s is published", ErrConflict, in.sheet.Code)
			}
			// An import is stored at version 1; any editor save bumps it.
			// Replacing an edited draft would delete that work and its
			// history, so it takes an explicit replace.
			if existing.Version > 1 && !in.replace {
				return ImportResult{}, fmt.Errorf("%w: draft %s has been edited since it was imported; import again with replace to discard those edits", ErrConflict, in.sheet.Code)
			}
			if err := DeleteWorksheet(ctx, existing.ID); err != nil {
				return ImportResult{}, err
			}
		} else if !errors.Is(err, ErrNotFound) {
			return ImportResult{}, err
		}
	}
	mediaIDs, mediaRefs, err := upsertImportMedia(ctx, in.courseID, in.media)
	if err != nil {
		return ImportResult{}, err
	}
	result.Media = mediaRefs
	language := in.sheet.LanguageCode
	if language == "" {
		language = LangHebrew
	}
	passageIDs, passageRefs, err := upsertImportPassages(ctx, in.courseID, language, in.passages)
	if err != nil {
		return ImportResult{}, err
	}
	result.Passages = passageRefs
	if in.sheet.Code != "" {
		for i := range in.items {
			if err := applyLibraryIDs(&in.items[i], mediaIDs, passageIDs); err != nil {
				return ImportResult{}, err
			}
			model := Item{
				Type:          in.items[i].Type,
				SchemaVersion: in.items[i].SchemaVersion,
				Config:        in.items[i].Config,
				AnswerKey:     in.items[i].AnswerKey,
				Points:        in.items[i].Points,
				Grading:       in.items[i].Grading,
				ReviewFlags:   in.items[i].ReviewFlags,
			}
			if err := ValidateItem(model); err != nil {
				return ImportResult{}, err
			}
		}
		created, err := CreateWorksheet(ctx, in.sheet)
		if err != nil {
			return ImportResult{}, err
		}
		result.WorksheetID = created.ID
		result.Code = created.Code
		items, err := insertImportItems(ctx, created.ID, in.items, passageIDs)
		if err != nil {
			return ImportResult{}, err
		}
		result.ItemCount = len(in.items)
		// The standard {worksheet, items} snapshot, so History can restore
		// the draft as imported.
		if err := createSnapshotRevision(ctx, created, items, "import", in.savedBy); err != nil {
			return ImportResult{}, err
		}
	}
	chartRefs, err := upsertImportCharts(ctx, in.courseID, in.charts)
	if err != nil {
		return ImportResult{}, err
	}
	result.Charts = chartRefs
	return result, nil
}

func applyLibraryIDs(it *ImportItem, mediaIDs, passageIDs map[string]int) error {
	if it.ImageMediaName != "" {
		id, ok := mediaIDs[it.ImageMediaName]
		if !ok {
			return fmt.Errorf("%w: image %s", ErrInvalid, it.ImageMediaName)
		}
		raw, err := setJSONID(it.Config, "image_media_id", id)
		if err != nil {
			return err
		}
		it.Config = raw
	}
	if it.PassageName != "" {
		id, ok := passageIDs[it.PassageName]
		if !ok {
			return fmt.Errorf("%w: passage %s", ErrInvalid, it.PassageName)
		}
		raw, err := setJSONID(it.Config, "passage_id", id)
		if err != nil {
			return err
		}
		it.Config = raw
	}
	return nil
}

func setJSONID(raw json.RawMessage, field string, id int) (json.RawMessage, error) {
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("%w: config", ErrInvalid)
	}
	obj[field] = id
	out, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func upsertImportMedia(ctx context.Context, courseID int, media []ImportMedia) (map[string]int, []ImportedRef, error) {
	ids := map[string]int{}
	if len(media) == 0 {
		return ids, nil, nil
	}
	names := make([]string, len(media))
	kinds := make([]string, len(media))
	urls := make([]string, len(media))
	buckets := make([]string, len(media))
	paths := make([]string, len(media))
	for i, m := range media {
		// buckets and paths stay empty: see ImportMedia.FilePath.
		names[i], kinds[i], urls[i] = m.Name, m.Kind, m.URL
	}
	rows, err := queries.UpsertImportedWorksheetMedia(ctx, db.UpsertImportedWorksheetMediaParams{
		CourseID:  int32(courseID),
		Names:     names,
		Kinds:     kinds,
		Urls:      urls,
		Buckets:   buckets,
		FilePaths: paths,
	})
	if err != nil {
		return nil, nil, err
	}
	if len(rows) != len(media) {
		return nil, nil, fmt.Errorf("import media: stored %d of %d", len(rows), len(media))
	}
	refs := make([]ImportedRef, len(rows))
	for i, row := range rows {
		ids[row.Name] = int(row.MediaID)
		refs[i] = ImportedRef{ID: int(row.MediaID), Name: row.Name}
	}
	return ids, refs, nil
}

func upsertImportPassages(ctx context.Context, courseID int, language string, passages []ImportPassage) (map[string]int, []ImportedRef, error) {
	ids := map[string]int{}
	if len(passages) == 0 {
		return ids, nil, nil
	}
	if language == "" {
		language = LangHebrew
	}
	names := make([]string, len(passages))
	lines := make([]string, len(passages))
	for i, p := range passages {
		names[i] = p.Name
		lines[i] = string(p.Lines)
	}
	rows, err := queries.UpsertImportedWorksheetPassages(ctx, db.UpsertImportedWorksheetPassagesParams{
		CourseID:     int32(courseID),
		LanguageCode: language,
		Names:        names,
		Lines:        lines,
	})
	if err != nil {
		return nil, nil, err
	}
	if len(rows) != len(passages) {
		return nil, nil, fmt.Errorf("import passages: stored %d of %d", len(rows), len(passages))
	}
	refs := make([]ImportedRef, len(rows))
	for i, row := range rows {
		ids[row.Name] = int(row.PassageID)
		refs[i] = ImportedRef{ID: int(row.PassageID), Name: row.Name}
	}
	return ids, refs, nil
}

func upsertImportCharts(ctx context.Context, courseID int, charts []ImportChart) ([]ImportedRef, error) {
	if len(charts) == 0 {
		return nil, nil
	}
	keys := make([]string, len(charts))
	defs := make([]string, len(charts))
	answers := make([]string, len(charts))
	for i, c := range charts {
		keys[i] = c.Key
		defs[i] = string(c.Definition)
		answers[i] = string(c.AnswerKey)
	}
	rows, err := queries.UpsertImportedWorksheetCharts(ctx, db.UpsertImportedWorksheetChartsParams{
		CourseID:    int32(courseID),
		ChartKeys:   keys,
		Definitions: defs,
		AnswerKeys:  answers,
	})
	if err != nil {
		return nil, err
	}
	// A chart students have already filled is left as it is (the upsert
	// skips it), so the result lists only the charts written.
	refs := make([]ImportedRef, len(rows))
	for i, row := range rows {
		refs[i] = ImportedRef{ID: int(row.ChartID), Name: row.ChartKey}
	}
	return refs, nil
}

// insertImportItems stores the items and returns them as the editor reads
// them, so the import revision needs no second read.
func insertImportItems(ctx context.Context, worksheetID int, items []ImportItem, passageIDs map[string]int) ([]Item, error) {
	p := db.CreateImportedWorksheetItemsParams{
		WorksheetIds:    make([]int32, len(items)),
		ClientIds:       make([]string, len(items)),
		ParentClientIds: make([]string, len(items)),
		Positions:       make([]int32, len(items)),
		Types:           make([]string, len(items)),
		SchemaVersions:  make([]int32, len(items)),
		Configs:         make([]string, len(items)),
		AnswerKeys:      make([]string, len(items)),
		Points:          make([]string, len(items)),
		Gradings:        make([]string, len(items)),
		ReviewFlags:     make([]string, len(items)),
		PassageIds:      make([]int32, len(items)),
		GradedMarks:     make([]string, len(items)),
	}
	for i, it := range items {
		p.WorksheetIds[i] = int32(worksheetID)
		p.GradedMarks[i] = marksText(nil)
		p.ClientIds[i] = it.ClientID
		p.ParentClientIds[i] = it.ParentClientID
		p.Positions[i] = int32(it.Position)
		p.Types[i] = it.Type
		p.SchemaVersions[i] = int32(it.SchemaVersion)
		p.Configs[i] = string(it.Config)
		p.AnswerKeys[i] = keyText(it.AnswerKey)
		p.Points[i] = strconv.FormatFloat(it.Points, 'f', -1, 64)
		p.Gradings[i] = it.Grading
		p.ReviewFlags[i] = strings.Join(it.ReviewFlags, ",")
		if it.PassageName != "" {
			p.PassageIds[i] = int32(passageIDs[it.PassageName])
		}
	}
	rows, err := queries.CreateImportedWorksheetItems(ctx, p)
	if err != nil {
		return nil, err
	}
	if len(rows) != len(items) {
		return nil, fmt.Errorf("import items: stored %d of %d", len(rows), len(items))
	}
	ids := make(map[string]int, len(rows))
	for _, row := range rows {
		ids[fmt.Sprint(row.ClientID)] = int(row.ItemID)
	}
	out := make([]Item, len(items))
	for i, it := range items {
		item := Item{
			ID: ids[it.ClientID], WorksheetID: worksheetID, Position: it.Position,
			Type: it.Type, SchemaVersion: it.SchemaVersion, Config: it.Config,
			AnswerKey: it.AnswerKey, Points: it.Points, Grading: it.Grading,
			ReviewFlags: nonNilStrings(it.ReviewFlags),
		}
		if it.ParentClientID != "" {
			parent := ids[it.ParentClientID]
			item.ParentID = &parent
		}
		if p.PassageIds[i] != 0 {
			passage := int(p.PassageIds[i])
			item.PassageID = &passage
		}
		out[i] = item
	}
	return out, nil
}

func keyText(raw json.RawMessage) string {
	if isNullJSON(raw) {
		return ""
	}
	return string(raw)
}
