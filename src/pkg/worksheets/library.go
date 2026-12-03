package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"glossias/src/pkg/generated/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// PassageDraft is a professor's save of a passage. Text, when set, is split
// into lines. FromStory with an empty Text copies the Glossias story's lines.
// A nil Text on update keeps the lines already stored.
type PassageDraft struct {
	ID               int
	CourseID         int
	Name             string
	LanguageCode     string
	StoryID          *int
	Text             *string
	FromStory        bool
	Numbering        string
	ShowVowels       *bool
	ShowCantillation *bool
}

// LoadLibrary reads one course's shared library. Missing is the media rows
// that still have no file, link, or story, in the same name order as Media.
func LoadLibrary(ctx context.Context, courseID int) (Library, error) {
	if err := ready(); err != nil {
		return Library{}, err
	}
	media, err := ListMedia(ctx, courseID)
	if err != nil {
		return Library{}, err
	}
	passages, err := ListPassages(ctx, courseID)
	if err != nil {
		return Library{}, err
	}
	legendRows, err := queries.ListWorksheetLegendByCourse(ctx, int32(courseID))
	if err != nil {
		return Library{}, err
	}
	linkRows, err := queries.ListWorksheetStoryLinks(ctx, int32(courseID))
	if err != nil {
		return Library{}, err
	}
	storyRows, err := queries.ListWorksheetCourseStories(ctx, pgtype.Int4{Int32: int32(courseID), Valid: true})
	if err != nil {
		return Library{}, err
	}
	lib := Library{
		Media:      media,
		Missing:    missingMedia(media),
		Passages:   passages,
		Legend:     legendOf(legendRows),
		Worksheets: storyLinksOf(linkRows),
		Stories:    courseStoriesOf(storyRows),
	}
	if lib.Media == nil {
		lib.Media = []Media{}
	}
	if lib.Missing == nil {
		lib.Missing = []Media{}
	}
	if lib.Passages == nil {
		lib.Passages = []Passage{}
	}
	if lib.Legend == nil {
		lib.Legend = []LegendEntry{}
	}
	if lib.Worksheets == nil {
		lib.Worksheets = []StoryLink{}
	}
	if lib.Stories == nil {
		lib.Stories = []CourseStory{}
	}
	return lib, nil
}

func missingMedia(media []Media) []Media {
	out := make([]Media, 0)
	for _, m := range media {
		if m.Missing {
			out = append(out, m)
		}
	}
	return out
}

// SavePassage creates or replaces a passage, splitting pasted text or a
// linked story into numbered lines and words.
func SavePassage(ctx context.Context, in PassageDraft) (Passage, error) {
	if err := ready(); err != nil {
		return Passage{}, err
	}
	if in.StoryID != nil {
		if err := requireStoryInCourse(ctx, in.CourseID, *in.StoryID); err != nil {
			return Passage{}, err
		}
	}
	numbering := in.Numbering
	if numbering == "" {
		numbering = NumberingDigit
	}
	showVowels := true
	if in.ShowVowels != nil {
		showVowels = *in.ShowVowels
	}
	showCantillation := false
	if in.ShowCantillation != nil {
		showCantillation = *in.ShowCantillation
	}

	var lines json.RawMessage
	switch {
	case in.Text != nil:
		split, err := SplitText(*in.Text, numbering)
		if err != nil {
			return Passage{}, err
		}
		raw, err := json.Marshal(split)
		if err != nil {
			return Passage{}, err
		}
		lines = raw
	case in.FromStory:
		if in.StoryID == nil {
			return Passage{}, fmt.Errorf("%w: a story is required", ErrInvalid)
		}
		rows, err := queries.GetStoryLines(ctx, int32(*in.StoryID))
		if err != nil {
			return Passage{}, err
		}
		split, err := SplitStoryLines(rows, numbering)
		if err != nil {
			return Passage{}, err
		}
		raw, err := json.Marshal(split)
		if err != nil {
			return Passage{}, err
		}
		lines = raw
	case in.ID < 1:
		return Passage{}, fmt.Errorf("%w: paste a passage or choose a story", ErrInvalid)
	}

	passage := Passage{
		ID:               in.ID,
		CourseID:         in.CourseID,
		Name:             strings.TrimSpace(in.Name),
		StoryID:          in.StoryID,
		Lines:            lines,
		LanguageCode:     in.LanguageCode,
		Numbering:        numbering,
		ShowVowels:       showVowels,
		ShowCantillation: showCantillation,
	}
	if in.ID < 1 {
		return CreatePassage(ctx, passage)
	}
	existing, err := GetPassage(ctx, in.ID)
	if err != nil {
		return Passage{}, err
	}
	if existing.CourseID != in.CourseID {
		return Passage{}, ErrNotFound
	}
	if lines == nil {
		passage.Lines = existing.Lines
	}
	return UpdatePassage(ctx, passage)
}

// SplitText splits pasted passage text into numbered lines and words.
func SplitText(text, numbering string) ([]PassageLine, error) {
	if err := oneOf(numberingKinds, numberingOrDigit(numbering), "numbering"); err != nil {
		return nil, err
	}
	numbering = numberingOrDigit(numbering)
	var lines []PassageLine
	n := 0
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		n++
		lines = append(lines, passageLine(n, raw, numbering))
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("%w: passage has no lines", ErrInvalid)
	}
	return lines, nil
}

// SplitStoryLines numbers each Glossias line with its own line number.
func SplitStoryLines(rows []db.StoryLine, numbering string) ([]PassageLine, error) {
	if err := oneOf(numberingKinds, numberingOrDigit(numbering), "numbering"); err != nil {
		return nil, err
	}
	numbering = numberingOrDigit(numbering)
	lines := make([]PassageLine, 0, len(rows))
	for _, row := range rows {
		text := strings.TrimSpace(row.Text)
		if text == "" {
			continue
		}
		lines = append(lines, passageLine(int(row.LineNumber), text, numbering))
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("%w: story has no lines", ErrInvalid)
	}
	return lines, nil
}

func passageLine(n int, text, numbering string) PassageLine {
	label := strconv.Itoa(n)
	if numbering == NumberingHebrew {
		label = HebrewNumeral(n)
	}
	return PassageLine{Label: label, Text: text, Tokens: Tokens(text)}
}

func numberingOrDigit(numbering string) string {
	if numbering == "" {
		return NumberingDigit
	}
	return numbering
}

// Tokens splits a line into words on whitespace and maqaf (U+05BE).
func Tokens(text string) []string {
	parts := strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || r == '\u05BE'
	})
	if len(parts) == 0 {
		return []string{}
	}
	return parts
}

// HebrewNumeral is the Hebrew-letter line number used by the printed workbook.
// 15 and 16 are ט ו and ט ז so the letters do not spell a divine name.
// Values above 999 fall back to decimal digits.
func HebrewNumeral(n int) string {
	if n <= 0 || n > 999 {
		return strconv.Itoa(n)
	}
	var b strings.Builder
	for n >= 400 {
		b.WriteString("ת")
		n -= 400
	}
	if n >= 100 {
		b.WriteString([]string{"", "ק", "ר", "ש"}[n/100])
		n %= 100
	}
	if n == 15 {
		b.WriteString("טו")
		return b.String()
	}
	if n == 16 {
		b.WriteString("טז")
		return b.String()
	}
	if n >= 10 {
		b.WriteString([]string{"", "י", "כ", "ל", "מ", "נ", "ס", "ע", "פ", "צ"}[n/10])
		n %= 10
	}
	if n > 0 {
		b.WriteString([]string{"", "א", "ב", "ג", "ד", "ה", "ו", "ז", "ח", "ט"}[n])
	}
	return b.String()
}

// StripDisplayMarks removes Hebrew vowels and cantillation the passage view
// is set to hide. The stored line is left unchanged.
func StripDisplayMarks(text string, showVowels, showCantillation bool) string {
	if showVowels && showCantillation {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		if !showCantillation && r >= 0x0591 && r <= 0x05AF {
			continue
		}
		if !showVowels && ((r >= 0x05B0 && r <= 0x05BB) || r == 0x05C7) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// MatchMediaFiles pairs dropped filenames with library rows.
// A file fills a missing row when the name matches aside from case, spacing,
// underscores, and a known extension. A row that already has a source is
// reported as filled and is not replaced.
func MatchMediaFiles(items []Media, files []string) []MediaMatch {
	type group struct {
		missing []Media
		filled  []Media
	}
	byName := map[string]*group{}
	for _, item := range items {
		key := NormalizeMediaName(item.Name)
		g := byName[key]
		if g == nil {
			g = &group{}
			byName[key] = g
		}
		if item.Missing {
			g.missing = append(g.missing, item)
		} else {
			g.filled = append(g.filled, item)
		}
	}
	out := make([]MediaMatch, 0, len(files))
	for _, file := range files {
		g := byName[NormalizeMediaName(FileStem(file))]
		switch {
		case g == nil || (len(g.missing) == 0 && len(g.filled) == 0):
			out = append(out, MediaMatch{FileName: file, Status: "unmatched"})
		case len(g.missing) == 1:
			m := g.missing[0]
			out = append(out, MediaMatch{
				FileName: file, MediaID: m.ID, Name: m.Name, Kind: m.Kind, Status: "matched",
			})
		case len(g.missing) > 1:
			out = append(out, MediaMatch{FileName: file, Status: "ambiguous"})
		default:
			m := g.filled[0]
			out = append(out, MediaMatch{
				FileName: file, MediaID: m.ID, Name: m.Name, Kind: m.Kind, Status: "filled",
			})
		}
	}
	return out
}

// NormalizeMediaName folds case, underscores, and repeated spaces.
func NormalizeMediaName(name string) string {
	name = strings.ReplaceAll(name, "_", " ")
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

// mediaExtensions maps a filename suffix to the library kind it implies.
var mediaExtensions = map[string]string{
	".mp3": "audio", ".m4a": "audio", ".wav": "audio", ".ogg": "audio", ".aac": "audio",
	".mp4": "video", ".webm": "video", ".mov": "video",
	".jpg": "image", ".jpeg": "image", ".png": "image", ".gif": "image", ".webp": "image",
	".pdf":  "reading",
	".apkg": "flashcards",
}

// FileStem removes one known media extension. Other dots stay, so a name
// like "Chapter 07.1" is left whole.
func FileStem(name string) string {
	base := path.Base(strings.ReplaceAll(name, "\\", "/"))
	ext := strings.ToLower(path.Ext(base))
	if _, ok := mediaExtensions[ext]; !ok {
		return base
	}
	return strings.TrimSuffix(base, path.Ext(base))
}

// MediaNameFromFile is the library name a new row gets from a dropped file.
func MediaNameFromFile(file string) string {
	stem := strings.ReplaceAll(FileStem(file), "_", " ")
	return strings.Join(strings.Fields(stem), " ")
}

// KindForFileName infers a media kind from the filename. Unknown files are readings.
func KindForFileName(file string) string {
	ext := strings.ToLower(path.Ext(path.Base(strings.ReplaceAll(file, "\\", "/"))))
	if kind, ok := mediaExtensions[ext]; ok {
		return kind
	}
	return "reading"
}

// KindForURL classifies a pasted link. Anything else is a plain link.
func KindForURL(raw string) string {
	u := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(u, "youtube.com") || strings.Contains(u, "youtu.be"):
		return "youtube"
	case strings.Contains(u, "populi"):
		return "populi"
	default:
		return "link"
	}
}

// StorageBucketForName picks an existing Supabase bucket. Images use "images".
// Audio and every other upload use "audio-files"; large video stays a URL.
func StorageBucketForName(fileName string) string {
	if KindForFileName(fileName) == "image" {
		return BucketImages
	}
	return BucketAudioFiles
}

// NewMediaObject is the bucket and path for one upload. The path stays under
// this media row so a confirm cannot attach another course's object.
func NewMediaObject(courseID, mediaID int, fileName string, now time.Time) (string, string, error) {
	clean := sanitizeFileName(fileName)
	if clean == "" || clean == "." {
		return "", "", fmt.Errorf("%w: file name", ErrInvalid)
	}
	bucket := StorageBucketForName(clean)
	object := fmt.Sprintf("worksheets/%d/media/%d/%d_%s", courseID, mediaID, now.Unix(), clean)
	return bucket, object, nil
}

// ValidMediaObject reports whether path was minted for this media row and
// bucket is one of the two buckets the app already uses.
func ValidMediaObject(courseID, mediaID int, bucket, objectPath string) bool {
	if bucket != BucketImages && bucket != BucketAudioFiles {
		return false
	}
	prefix := fmt.Sprintf("worksheets/%d/media/%d/", courseID, mediaID)
	if !strings.HasPrefix(objectPath, prefix) {
		return false
	}
	rest := strings.TrimPrefix(objectPath, prefix)
	return rest != "" && !strings.Contains(rest, "/") && !strings.Contains(rest, "\\") && !strings.Contains(rest, "..")
}

func sanitizeFileName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.ReplaceAll(name, "..", "")
	if !utf8.ValidString(name) {
		return ""
	}
	return strings.TrimSpace(name)
}

// AttachMediaFile records an uploaded object on a media row. The previous
// bucket and path are returned so the caller can remove the old object.
func AttachMediaFile(ctx context.Context, id int, bucket, objectPath string) (Media, string, string, error) {
	current, err := GetMedia(ctx, id)
	if err != nil {
		return Media{}, "", "", err
	}
	if !ValidMediaObject(current.CourseID, current.ID, bucket, objectPath) {
		return Media{}, "", "", fmt.Errorf("%w: file path", ErrInvalid)
	}
	prevBucket, prevPath := current.Bucket, current.FilePath
	current.Bucket = bucket
	current.FilePath = objectPath
	saved, err := UpdateMedia(ctx, current)
	if err != nil {
		return Media{}, "", "", err
	}
	return saved, prevBucket, prevPath, nil
}

// RequireStoryInCourse returns ErrInvalid when the story is not owned by or
// linked to the course.
func requireStoryInCourse(ctx context.Context, courseID, storyID int) error {
	if storyID < 1 {
		return fmt.Errorf("%w: story", ErrInvalid)
	}
	ok, err := queries.WorksheetStoryInCourse(ctx, db.WorksheetStoryInCourseParams{
		CourseID: pgtype.Int4{Int32: int32(courseID), Valid: true},
		StoryID:  int32(storyID),
	})
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: story is not in this course", ErrInvalid)
	}
	return nil
}

// CheckStoryInCourse is the exported check used by media and legend saves.
func CheckStoryInCourse(ctx context.Context, courseID, storyID int) error {
	if err := ready(); err != nil {
		return err
	}
	return requireStoryInCourse(ctx, courseID, storyID)
}

// SaveLegend creates or updates one legend entry. A linked image must belong
// to the same course.
func SaveLegend(ctx context.Context, in LegendEntry) (LegendEntry, error) {
	if err := ready(); err != nil {
		return LegendEntry{}, err
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Label = strings.TrimSpace(in.Label)
	if in.CourseID < 1 || in.Name == "" || in.Label == "" {
		return LegendEntry{}, fmt.Errorf("%w: legend name, label, and course are required", ErrInvalid)
	}
	if err := oneOf(legendKinds, in.Kind, "legend kind"); err != nil {
		return LegendEntry{}, err
	}
	if in.MediaID != nil {
		media, err := GetMedia(ctx, *in.MediaID)
		if err != nil {
			return LegendEntry{}, err
		}
		if media.CourseID != in.CourseID {
			return LegendEntry{}, fmt.Errorf("%w: image is from another course", ErrInvalid)
		}
	}
	if in.ID < 1 {
		var position pgtype.Int4
		if in.Position > 0 {
			position = pgtype.Int4{Int32: int32(in.Position), Valid: true}
		}
		row, err := queries.CreateWorksheetLegend(ctx, db.CreateWorksheetLegendParams{
			CourseID: int32(in.CourseID),
			Name:     in.Name,
			Kind:     in.Kind,
			Label:    in.Label,
			MediaID:  pgInt(in.MediaID),
			Position: position,
		})
		if err != nil {
			return LegendEntry{}, writeErr(err)
		}
		return toLegend(row), nil
	}
	existing, err := queries.GetWorksheetLegend(ctx, int32(in.ID))
	if err != nil {
		return LegendEntry{}, dbErr(err)
	}
	if int(existing.CourseID) != in.CourseID {
		return LegendEntry{}, ErrNotFound
	}
	position := int32(in.Position)
	if in.Position < 0 {
		position = existing.Position
	}
	row, err := queries.UpdateWorksheetLegend(ctx, db.UpdateWorksheetLegendParams{
		LegendID: int32(in.ID),
		Name:     in.Name,
		Kind:     in.Kind,
		Label:    in.Label,
		MediaID:  pgInt(in.MediaID),
		Position: position,
	})
	if err != nil {
		return LegendEntry{}, writeErr(dbErr(err))
	}
	return toLegend(row), nil
}

// DeleteLegend removes one legend entry in the course.
func DeleteLegend(ctx context.Context, courseID, id int) error {
	if err := ready(); err != nil {
		return err
	}
	row, err := queries.GetWorksheetLegend(ctx, int32(id))
	if err != nil {
		if errorsIsNotFound(err) {
			return nil
		}
		return err
	}
	if int(row.CourseID) != courseID {
		return ErrNotFound
	}
	return queries.DeleteWorksheetLegend(ctx, int32(id))
}

func errorsIsNotFound(err error) bool {
	return errors.Is(dbErr(err), ErrNotFound)
}

// EnsureLegendDefaults inserts the person cues and the four recurring
// characters that are not already in the course. Existing names are left alone.
func EnsureLegendDefaults(ctx context.Context, courseID int) ([]LegendEntry, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	if courseID < 1 {
		return nil, fmt.Errorf("%w: course", ErrInvalid)
	}
	rows, err := queries.ListWorksheetLegendByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	next := 0
	for _, row := range rows {
		if int(row.Position) >= next {
			next = int(row.Position) + 1
		}
	}
	names, kinds, labels, positions := legendDefaultColumns(next)
	inserted, err := queries.InsertWorksheetLegendDefaults(ctx, db.InsertWorksheetLegendDefaultsParams{
		CourseID:  int32(courseID),
		Names:     names,
		Kinds:     kinds,
		Labels:    labels,
		Positions: positions,
	})
	if err != nil {
		return nil, err
	}
	out := legendOf(rows)
	out = append(out, legendOf(inserted)...)
	return out, nil
}

func legendDefaultColumns(start int) ([]string, []string, []string, []int32) {
	type seed struct {
		name, kind, label string
	}
	var seeds []seed
	for _, cue := range []string{"1cs", "1cp", "2ms", "2fs", "2mp", "2fp", "3ms", "3fs", "3mp", "3fp"} {
		seeds = append(seeds, seed{cue, LegendPersonCue, cue})
	}
	for _, name := range []string{"David", "Adam", "Rachel", "Sarah"} {
		seeds = append(seeds, seed{name, LegendCharacter, name})
	}
	names := make([]string, len(seeds))
	kinds := make([]string, len(seeds))
	labels := make([]string, len(seeds))
	positions := make([]int32, len(seeds))
	for i, s := range seeds {
		names[i] = s.name
		kinds[i] = s.kind
		labels[i] = s.label
		positions[i] = int32(start + i)
	}
	return names, kinds, labels, positions
}

// SetStoryLink sets or clears a worksheet's Glossias story. Version is the
// version the professor read; a stale version returns ErrConflict.
func SetStoryLink(ctx context.Context, courseID, worksheetID, version int, storyID *int) (StoryLink, error) {
	if err := ready(); err != nil {
		return StoryLink{}, err
	}
	if worksheetID < 1 || version < 1 {
		return StoryLink{}, fmt.Errorf("%w: worksheet version is required", ErrInvalid)
	}
	if storyID != nil {
		if err := requireStoryInCourse(ctx, courseID, *storyID); err != nil {
			return StoryLink{}, err
		}
	}
	row, err := queries.SetWorksheetStory(ctx, db.SetWorksheetStoryParams{
		WorksheetID: int32(worksheetID),
		CourseID:    int32(courseID),
		Version:     int32(version),
		StoryID:     pgInt(storyID),
	})
	if err == nil {
		return storyLinkFromSet(row), nil
	}
	if !errorsIsNotFound(err) {
		return StoryLink{}, err
	}
	existing, getErr := queries.GetWorksheet(ctx, int32(worksheetID))
	if getErr != nil {
		return StoryLink{}, dbErr(getErr)
	}
	if int(existing.CourseID) != courseID {
		return StoryLink{}, ErrNotFound
	}
	return StoryLink{}, ErrConflict
}

func storyLinkFromSet(row db.SetWorksheetStoryRow) StoryLink {
	return StoryLink{
		ID:           int(row.WorksheetID),
		Code:         row.Code,
		Week:         int(row.Week),
		Part:         int(row.Part),
		Title:        textOf(row.Title),
		LanguageCode: row.LanguageCode,
		StoryID:      intPtr(row.StoryID),
		Version:      int(row.Version),
	}
}

func legendOf(rows []db.WorksheetLegend) []LegendEntry {
	out := make([]LegendEntry, len(rows))
	for i, row := range rows {
		out[i] = toLegend(row)
	}
	return out
}

func toLegend(row db.WorksheetLegend) LegendEntry {
	return LegendEntry{
		ID:       int(row.LegendID),
		CourseID: int(row.CourseID),
		Name:     row.Name,
		Kind:     row.Kind,
		Label:    row.Label,
		MediaID:  intPtr(row.MediaID),
		Position: int(row.Position),
	}
}

func storyLinksOf(rows []db.ListWorksheetStoryLinksRow) []StoryLink {
	out := make([]StoryLink, len(rows))
	for i, row := range rows {
		out[i] = StoryLink{
			ID:           int(row.WorksheetID),
			Code:         row.Code,
			Week:         int(row.Week),
			Part:         int(row.Part),
			Title:        textOf(row.Title),
			LanguageCode: row.LanguageCode,
			StoryID:      intPtr(row.StoryID),
			Version:      int(row.Version),
		}
	}
	return out
}

func courseStoriesOf(rows []db.ListWorksheetCourseStoriesRow) []CourseStory {
	out := make([]CourseStory, len(rows))
	for i, row := range rows {
		out[i] = CourseStory{
			ID:    int(row.StoryID),
			Week:  int(row.WeekNumber),
			Day:   row.DayLetter,
			Title: row.Title,
		}
	}
	return out
}
