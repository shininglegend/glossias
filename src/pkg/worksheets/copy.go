package worksheets

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"glossias/schemas/worksheets"
	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

// CommitQuickEntry appends confirmed quick-entry lines to a worksheet.
// version is the editor's current worksheet version.
func CommitQuickEntry(ctx context.Context, worksheetID, courseID, version int, text, userID string) (EditorDoc, error) {
	if err := ready(); err != nil {
		return EditorDoc{}, err
	}
	drafts, err := ParseQuickEntry(text)
	if err != nil {
		return EditorDoc{}, err
	}
	var doc EditorDoc
	err = models.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := bumpVersion(txCtx, worksheetID, version); err != nil {
			return err
		}
		if err := ensureDraftMedia(txCtx, courseID, drafts); err != nil {
			return err
		}
		start, err := nextPosition(txCtx, worksheetID, nil)
		if err != nil {
			return err
		}
		items := make([]Item, len(drafts))
		for i, draft := range drafts {
			schemaVersion, _ := registry.SchemaVersion(draft.Type)
			items[i] = Item{
				Type:          draft.Type,
				SchemaVersion: schemaVersion,
				Config:        draft.Config,
				AnswerKey:     draft.AnswerKey,
				Points:        draft.Points,
				Grading:       draft.Grading,
				Position:      start + i,
				ReviewFlags:   draftFlags(draft),
			}
		}
		if err := insertFlatItems(txCtx, worksheetID, items); err != nil {
			return err
		}
		doc, err = LoadEditor(txCtx, worksheetID)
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
		_, err = CreateRevision(txCtx, Revision{
			WorksheetID: worksheetID, Snapshot: raw, Reason: "autosave", SavedBy: userID,
		})
		return err
	})
	if err != nil {
		return EditorDoc{}, err
	}
	return doc, nil
}

func draftFlags(draft QuickDraft) []string {
	if draft.MediaName == "" {
		return nil
	}
	return []string{"media_missing"}
}

func ensureDraftMedia(ctx context.Context, courseID int, drafts []QuickDraft) error {
	seen := map[string]string{}
	for _, draft := range drafts {
		if draft.MediaName == "" {
			continue
		}
		if _, ok := seen[draft.MediaName]; !ok {
			seen[draft.MediaName] = draft.MediaKind
		}
	}
	if len(seen) == 0 {
		return nil
	}
	names := make([]string, 0, len(seen))
	kinds := make([]string, 0, len(seen))
	blanks := make([]string, len(seen))
	for name, kind := range seen {
		if kind == "" {
			kind = "link"
		}
		names = append(names, name)
		kinds = append(kinds, kind)
	}
	_, err := queries.UpsertImportedWorksheetMedia(ctx, db.UpsertImportedWorksheetMediaParams{
		CourseID:  int32(courseID),
		Names:     names,
		Kinds:     kinds,
		Urls:      blanks,
		Buckets:   blanks,
		FilePaths: blanks,
	})
	return err
}

type insertRow struct {
	// worksheetID is the sheet the row goes to; insertRows fills it in.
	worksheetID int
	clientID    string
	parentID    string
	item        Item
}

func insertFlatItems(ctx context.Context, worksheetID int, items []Item) error {
	rows := make([]insertRow, len(items))
	for i, item := range items {
		id := itemClient(item, i)
		parent := ""
		if item.ParentID != nil {
			parent = strconv.Itoa(*item.ParentID)
		}
		rows[i] = insertRow{clientID: id, parentID: parent, item: item}
	}
	return insertRows(ctx, worksheetID, rows)
}

func itemClient(item Item, i int) string {
	if item.ID > 0 {
		return strconv.Itoa(item.ID)
	}
	return fmt.Sprintf("n%d", i+1)
}

func insertRows(ctx context.Context, worksheetID int, rows []insertRow) error {
	for i := range rows {
		rows[i].worksheetID = worksheetID
	}
	return insertSheetRows(ctx, rows)
}

// insertSheetRows stores rows for any number of worksheets in one statement.
// A row's parentID names a row of the same worksheet.
func insertSheetRows(ctx context.Context, rows []insertRow) error {
	if len(rows) == 0 {
		return nil
	}
	p := db.CreateImportedWorksheetItemsParams{
		WorksheetIds:    make([]int32, len(rows)),
		ClientIds:       make([]string, len(rows)),
		ParentClientIds: make([]string, len(rows)),
		Positions:       make([]int32, len(rows)),
		Types:           make([]string, len(rows)),
		SchemaVersions:  make([]int32, len(rows)),
		Configs:         make([]string, len(rows)),
		AnswerKeys:      make([]string, len(rows)),
		Points:          make([]string, len(rows)),
		Gradings:        make([]string, len(rows)),
		ReviewFlags:     make([]string, len(rows)),
		PassageIds:      make([]int32, len(rows)),
		GradedMarks:     make([]string, len(rows)),
	}
	for i, row := range rows {
		item := row.item
		if item.SchemaVersion == 0 {
			item.SchemaVersion, _ = registry.SchemaVersion(item.Type)
		}
		p.WorksheetIds[i] = int32(row.worksheetID)
		p.ClientIds[i] = row.clientID
		p.ParentClientIds[i] = row.parentID
		p.Positions[i] = int32(item.Position)
		p.Types[i] = item.Type
		p.SchemaVersions[i] = int32(item.SchemaVersion)
		p.Configs[i] = string(item.Config)
		p.AnswerKeys[i] = keyText(item.AnswerKey)
		p.Points[i] = strconv.FormatFloat(item.Points, 'f', -1, 64)
		p.Gradings[i] = item.Grading
		p.ReviewFlags[i] = strings.Join(item.ReviewFlags, ",")
		p.GradedMarks[i] = marksText(item.GradedMarks)
		if item.PassageID != nil {
			p.PassageIds[i] = int32(*item.PassageID)
		}
	}
	stored, err := queries.CreateImportedWorksheetItems(ctx, p)
	if err != nil {
		return err
	}
	if len(stored) != len(rows) {
		return fmt.Errorf("stored %d of %d items", len(stored), len(rows))
	}
	return nil
}

// CopyWorksheet makes an independent draft. Grades are not copied. courseID 0
// keeps the worksheet in its own course. An empty title keeps the source's. Library rows are copied only when
// the destination course is different, and item references follow them.
func CopyWorksheet(ctx context.Context, worksheetID, courseID int, code, title string) (Worksheet, error) {
	if err := ready(); err != nil {
		return Worksheet{}, err
	}
	source, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return Worksheet{}, err
	}
	if courseID == 0 {
		courseID = source.CourseID
	}
	if code == "" {
		return Worksheet{}, fmt.Errorf("%w: code is required", ErrInvalid)
	}
	week, part, err := ParseCode(code)
	if err != nil {
		return Worksheet{}, err
	}
	items, err := ListItems(ctx, worksheetID)
	if err != nil {
		return Worksheet{}, err
	}
	var created Worksheet
	err = models.WithTransaction(ctx, func(txCtx context.Context) error {
		var libs libraryMap
		if courseID != source.CourseID {
			var err error
			libs, err = copyLibraries(txCtx, source.CourseID, courseID)
			if err != nil {
				return err
			}
		}
		sheet := source
		sheet.ID = 0
		sheet.CourseID = courseID
		sheet.Code = code
		if title != "" {
			sheet.Title = title
		}
		sheet.Week = week
		sheet.Part = part
		sheet.Status = StatusDraft
		sheet.Version = 0
		created, err = CreateWorksheet(txCtx, sheet)
		if err != nil {
			return writeErr(err)
		}
		rows := make([]insertRow, len(items))
		for i, item := range items {
			item.Config = remapJSON(item.Config, libs)
			if item.PassageID != nil {
				if next, ok := libs.passages[*item.PassageID]; ok {
					item.PassageID = &next
				} else if courseID != source.CourseID {
					item.PassageID = nil
				}
			}
			parent := ""
			if item.ParentID != nil {
				parent = strconv.Itoa(*item.ParentID)
			}
			item.Position = i + 1
			if item.ParentID != nil {
				item.Position = childPosition(items, item)
			}
			rows[i] = insertRow{clientID: strconv.Itoa(item.ID), parentID: parent, item: item}
		}
		return insertRows(txCtx, created.ID, rows)
	})
	if err != nil {
		return Worksheet{}, err
	}
	return created, nil
}

func childPosition(items []Item, item Item) int {
	n := 0
	for _, other := range items {
		if other.ParentID != nil && item.ParentID != nil && *other.ParentID == *item.ParentID {
			n++
			if other.ID == item.ID {
				return n
			}
		}
	}
	return 1
}

// CopyCourseSet copies worksheets, items, and the course library into another
// course. Student answers are not copied. The new worksheets are drafts.
func CopyCourseSet(ctx context.Context, sourceCourseID, destCourseID int) ([]Worksheet, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	if sourceCourseID < 1 || destCourseID < 1 {
		return nil, fmt.Errorf("%w: course", ErrInvalid)
	}
	if sourceCourseID == destCourseID {
		return nil, fmt.Errorf("%w: choose a different course", ErrInvalid)
	}
	var out []Worksheet
	err := models.WithTransaction(ctx, func(txCtx context.Context) error {
		libs, err := copyLibraries(txCtx, sourceCourseID, destCourseID)
		if err != nil {
			return err
		}
		copied, err := queries.CopyCourseWorksheets(txCtx, db.CopyCourseWorksheetsParams{
			DestCourseID:   int32(destCourseID),
			SourceCourseID: int32(sourceCourseID),
		})
		if err != nil {
			return writeErr(err)
		}
		byCode := map[string]int{}
		for _, row := range copied {
			byCode[row.Code] = int(row.WorksheetID)
			sheet, err := toWorksheet(row)
			if err != nil {
				return err
			}
			out = append(out, sheet)
		}
		listed, err := queries.ListCourseWorksheetItems(txCtx, int32(sourceCourseID))
		if err != nil {
			return err
		}
		// Every copied sheet's items go in one statement.
		var rows []insertRow
		for _, row := range listed {
			item, err := itemFromCourseRow(row)
			if err != nil {
				return err
			}
			item.Config = remapJSON(item.Config, libs)
			if item.PassageID != nil {
				if next, ok := libs.passages[*item.PassageID]; ok {
					item.PassageID = &next
				} else {
					item.PassageID = nil
				}
			}
			parent := ""
			if item.ParentID != nil {
				parent = strconv.Itoa(*item.ParentID)
			}
			id := byCode[row.Code]
			if id == 0 {
				continue
			}
			rows = append(rows, insertRow{
				worksheetID: id, clientID: strconv.Itoa(item.ID), parentID: parent, item: item,
			})
		}
		return insertSheetRows(txCtx, rows)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// libraryMap maps a source course's library ids to the copied rows' ids.
type libraryMap struct {
	media, passages, charts map[int]int
}

func copyLibraries(ctx context.Context, source, dest int) (libraryMap, error) {
	mediaBefore, err := ListMedia(ctx, source)
	if err != nil {
		return libraryMap{}, err
	}
	mediaAfter, err := queries.CopyCourseMedia(ctx, db.CopyCourseMediaParams{
		DestCourseID: int32(dest), SourceCourseID: int32(source),
	})
	if err != nil {
		return libraryMap{}, writeErr(err)
	}
	mediaMap := map[int]int{}
	newMedia := map[string]int{}
	for _, row := range mediaAfter {
		newMedia[row.Name] = int(row.MediaID)
	}
	for _, row := range mediaBefore {
		if id, ok := newMedia[row.Name]; ok {
			mediaMap[row.ID] = id
		}
	}
	passagesBefore, err := ListPassages(ctx, source)
	if err != nil {
		return libraryMap{}, err
	}
	passagesAfter, err := queries.CopyCoursePassages(ctx, db.CopyCoursePassagesParams{
		DestCourseID: int32(dest), SourceCourseID: int32(source),
	})
	if err != nil {
		return libraryMap{}, writeErr(err)
	}
	passageMap := map[int]int{}
	newPassage := map[string]int{}
	for _, row := range passagesAfter {
		newPassage[row.Name] = int(row.PassageID)
	}
	for _, row := range passagesBefore {
		if id, ok := newPassage[row.Name]; ok {
			passageMap[row.ID] = id
		}
	}
	chartsBefore, err := ListCharts(ctx, source)
	if err != nil {
		return libraryMap{}, err
	}
	chartsAfter, err := queries.CopyCourseCharts(ctx, db.CopyCourseChartsParams{
		DestCourseID: int32(dest), SourceCourseID: int32(source),
	})
	if err != nil {
		return libraryMap{}, writeErr(err)
	}
	chartMap := map[int]int{}
	newChart := map[string]int{}
	for _, row := range chartsAfter {
		newChart[row.ChartKey] = int(row.ChartID)
	}
	for _, chart := range chartsBefore {
		if id, ok := newChart[chart.Key]; ok {
			chartMap[chart.ID] = id
		}
	}
	if _, err := queries.CopyCourseTemplates(ctx, db.CopyCourseTemplatesParams{
		DestCourseID: int32(dest), SourceCourseID: int32(source),
	}); err != nil {
		return libraryMap{}, writeErr(err)
	}
	if err := queries.CopyCourseLegend(ctx, db.CopyCourseLegendParams{
		DestCourseID: int32(dest), SourceCourseID: int32(source),
	}); err != nil {
		return libraryMap{}, writeErr(err)
	}
	return libraryMap{media: mediaMap, passages: passageMap, charts: chartMap}, nil
}

func itemFromCourseRow(row db.ListCourseWorksheetItemsRow) (Item, error) {
	points, err := floatOf(row.Points)
	if err != nil {
		return Item{}, err
	}
	return Item{
		ID:            int(row.ItemID),
		WorksheetID:   int(row.WorksheetID),
		ParentID:      intPtr(row.ParentID),
		Position:      int(row.Position),
		Type:          row.Type,
		SchemaVersion: int(row.SchemaVersion),
		Config:        rawMessage(row.Config),
		AnswerKey:     rawMessage(row.AnswerKey),
		Points:        points,
		Grading:       row.Grading,
		PassageID:     intPtr(row.PassageID),
		GradedMarks:   row.GradedMarks,
		ReviewFlags:   append([]string{}, row.ReviewFlags...),
	}, nil
}

// remapJSON points media, passage, and chart ids in an item document at the
// copied library rows.
func remapJSON(raw json.RawMessage, libs libraryMap) json.RawMessage {
	if len(libs.media) == 0 && len(libs.passages) == 0 && len(libs.charts) == 0 || len(raw) == 0 {
		return raw
	}
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return raw
	}
	remapValue(value, libs)
	out, err := json.Marshal(value)
	if err != nil {
		return raw
	}
	return out
}

func remapValue(value any, libs libraryMap) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if id, ok := asInt(child); ok {
				var ids map[int]int
				switch {
				case key == "media_id" || strings.HasSuffix(key, "_media_id"):
					ids = libs.media
				case key == "passage_id":
					ids = libs.passages
				case key == "chart_id":
					ids = libs.charts
				}
				if next, ok := ids[id]; ok {
					typed[key] = next
				}
			}
			remapValue(child, libs)
		}
	case []any:
		for _, child := range typed {
			remapValue(child, libs)
		}
	}
}

// TemplateVars are the weekly placeholders.
type TemplateVars struct {
	Story   string
	Chapter string
	Cards   string
	Lecture string
}

// ApplyWorksheetTemplate creates a draft from a builtin or saved template.
// language is "he" or "grc"; empty takes the language of the course's
// existing worksheets.
func ApplyWorksheetTemplate(ctx context.Context, courseID int, name, code, title, language string, vars TemplateVars) (EditorDoc, error) {
	if err := ready(); err != nil {
		return EditorDoc{}, err
	}
	if _, ok := languages[language]; language != "" && !ok {
		return EditorDoc{}, fmt.Errorf("%w: language %q", ErrInvalid, language)
	}
	body, err := templateBody(ctx, courseID, name)
	if err != nil {
		return EditorDoc{}, err
	}
	text := Substitute(body, map[string]string{
		"story": vars.Story, "chapter": vars.Chapter, "cards": vars.Cards, "lecture": vars.Lecture,
	})
	week, part, err := ParseCode(code)
	if err != nil {
		return EditorDoc{}, err
	}
	var points *float64
	if week >= 7 && week <= 27 {
		value := 20.0
		points = &value
	}
	// Parse before creating anything, so a bad template leaves no empty
	// draft holding the code.
	if _, err := ParseQuickEntry(text); err != nil {
		return EditorDoc{}, err
	}
	lang := language
	if lang == "" {
		if lang, err = courseLanguage(ctx, courseID); err != nil {
			return EditorDoc{}, err
		}
	}
	var doc EditorDoc
	err = models.WithTransaction(ctx, func(txCtx context.Context) error {
		sheet, err := CreateWorksheet(txCtx, Worksheet{
			CourseID: courseID, Code: code, Week: week, Part: part, Title: title,
			LanguageCode: lang, ExpectedPoints: points, Status: StatusDraft,
			Settings: DefaultSettings(),
		})
		if err != nil {
			return err
		}
		doc, err = CommitQuickEntry(txCtx, sheet.ID, courseID, sheet.Version, text, "")
		return err
	})
	if err != nil {
		return EditorDoc{}, err
	}
	return doc, nil
}

// courseLanguage is the language of the course's existing worksheets, and
// Hebrew for a course that has none yet. Clients that know the language send
// it instead (the template form asks when the course has no worksheets).
func courseLanguage(ctx context.Context, courseID int) (string, error) {
	sheets, err := ListWorksheets(ctx, courseID)
	if err != nil {
		return "", err
	}
	for _, sheet := range sheets {
		if sheet.LanguageCode != "" {
			return sheet.LanguageCode, nil
		}
	}
	return LangHebrew, nil
}

func templateBody(ctx context.Context, courseID int, name string) (string, error) {
	for _, builtin := range BuiltinTemplates() {
		if builtin.Name == name {
			return builtin.Body, nil
		}
	}
	rows, err := ListTemplates(ctx, courseID)
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if row.Name == name && row.Kind == "worksheet" {
			var wrapped struct {
				Text string `json:"text"`
			}
			if json.Unmarshal(row.Body, &wrapped) == nil && wrapped.Text != "" {
				return wrapped.Text, nil
			}
			var body string
			if json.Unmarshal(row.Body, &body) == nil {
				return body, nil
			}
		}
	}
	return "", fmt.Errorf("%w: template %s", ErrNotFound, name)
}
