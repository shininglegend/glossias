package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

// CreateTemplate inserts a worksheet or item template.
func CreateTemplate(ctx context.Context, in Template) (Template, error) {
	if err := ready(); err != nil {
		return Template{}, err
	}
	if err := validateTemplate(in); err != nil {
		return Template{}, err
	}
	row, err := queries.CreateWorksheetTemplate(ctx, db.CreateWorksheetTemplateParams{
		CourseID: int32(in.CourseID),
		Kind:     in.Kind,
		Name:     in.Name,
		Body:     string(in.Body),
	})
	if err != nil {
		return Template{}, err
	}
	return toTemplate(row), nil
}

// GetTemplate returns one template.
func GetTemplate(ctx context.Context, id int) (Template, error) {
	if err := ready(); err != nil {
		return Template{}, err
	}
	row, err := queries.GetWorksheetTemplate(ctx, int32(id))
	if err != nil {
		return Template{}, dbErr(err)
	}
	return toTemplate(row), nil
}

// ListTemplates returns a course's templates, ordered by kind then name.
func ListTemplates(ctx context.Context, courseID int) ([]Template, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetTemplatesByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	out := make([]Template, len(rows))
	for i, row := range rows {
		out[i] = toTemplate(row)
	}
	return out, nil
}

// UpdateTemplate replaces a template's kind, name, and body.
func UpdateTemplate(ctx context.Context, in Template) (Template, error) {
	if err := ready(); err != nil {
		return Template{}, err
	}
	if in.ID < 1 {
		return Template{}, fmt.Errorf("%w: template id is required", ErrInvalid)
	}
	if err := validateTemplate(in); err != nil {
		return Template{}, err
	}
	row, err := queries.UpdateWorksheetTemplate(ctx, db.UpdateWorksheetTemplateParams{
		TemplateID: int32(in.ID),
		Kind:       in.Kind,
		Name:       in.Name,
		Body:       string(in.Body),
	})
	if err != nil {
		return Template{}, dbErr(err)
	}
	return toTemplate(row), nil
}

// DeleteTemplate removes a template.
func DeleteTemplate(ctx context.Context, id int) error {
	if err := ready(); err != nil {
		return err
	}
	return queries.DeleteWorksheetTemplate(ctx, int32(id))
}

func validateTemplate(in Template) error {
	if in.CourseID < 1 || in.Name == "" {
		return fmt.Errorf("%w: template name and course are required", ErrInvalid)
	}
	if err := oneOf(templateKinds, in.Kind, "template kind"); err != nil {
		return err
	}
	return requireJSON(in.Body, "template body")
}

// CreateRevision stores a snapshot. limit on the list side is separate.
func CreateRevision(ctx context.Context, in Revision) (Revision, error) {
	if err := ready(); err != nil {
		return Revision{}, err
	}
	if err := oneOf(revisionReasons, in.Reason, "revision reason"); err != nil {
		return Revision{}, err
	}
	if err := requireJSON(in.Snapshot, "revision snapshot"); err != nil {
		return Revision{}, err
	}
	row, err := queries.CreateWorksheetRevision(ctx, db.CreateWorksheetRevisionParams{
		WorksheetID: int32(in.WorksheetID),
		Reason:      in.Reason,
		SavedBy:     textOrNull(in.SavedBy),
		Snapshot:    string(in.Snapshot),
	})
	if err != nil {
		return Revision{}, err
	}
	return toRevision(row), nil
}

// GetRevision returns one snapshot.
func GetRevision(ctx context.Context, id int) (Revision, error) {
	if err := ready(); err != nil {
		return Revision{}, err
	}
	row, err := queries.GetWorksheetRevision(ctx, int64(id))
	if err != nil {
		return Revision{}, dbErr(err)
	}
	return toRevision(row), nil
}

// ListRevisions returns the newest snapshots first. n <= 0 means 100.
func ListRevisions(ctx context.Context, worksheetID, n int) ([]Revision, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetRevisions(ctx, db.ListWorksheetRevisionsParams{
		WorksheetID: int32(worksheetID),
		Limit:       listLimit(n),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Revision, len(rows))
	for i, row := range rows {
		out[i] = toRevision(row)
	}
	return out, nil
}

// CreateChart inserts a paradigm chart.
func CreateChart(ctx context.Context, in Chart) (Chart, error) {
	if err := ready(); err != nil {
		return Chart{}, err
	}
	if err := validateChart(in); err != nil {
		return Chart{}, err
	}
	row, err := queries.CreateWorksheetChart(ctx, db.CreateWorksheetChartParams{
		CourseID:   int32(in.CourseID),
		ChartKey:   in.Key,
		Definition: string(in.Definition),
		AnswerKey:  string(in.AnswerKey),
	})
	if err != nil {
		return Chart{}, err
	}
	return toChart(row), nil
}

// GetChart returns one chart.
func GetChart(ctx context.Context, id int) (Chart, error) {
	if err := ready(); err != nil {
		return Chart{}, err
	}
	row, err := queries.GetWorksheetChart(ctx, int32(id))
	if err != nil {
		return Chart{}, dbErr(err)
	}
	return toChart(row), nil
}

// GetChartByKey returns the chart with this stable key in the course.
func GetChartByKey(ctx context.Context, courseID int, key string) (Chart, error) {
	if err := ready(); err != nil {
		return Chart{}, err
	}
	row, err := queries.GetWorksheetChartByKey(ctx, db.GetWorksheetChartByKeyParams{
		CourseID: int32(courseID),
		ChartKey: key,
	})
	if err != nil {
		return Chart{}, dbErr(err)
	}
	return toChart(row), nil
}

// ListCharts returns a course's charts, ordered by key.
func ListCharts(ctx context.Context, courseID int) ([]Chart, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetChartsByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	out := make([]Chart, len(rows))
	for i, row := range rows {
		out[i] = toChart(row)
	}
	return out, nil
}

// UpdateChart replaces a chart's key, definition, and answer key. Answers on
// items that use the chart are re-graded against the new chart in the same
// transaction; a regrade that would lower awarded points is refused with a
// *PointLossError unless confirm is set. The key cannot change while items
// refer to the chart by it.
func UpdateChart(ctx context.Context, in Chart, confirm bool) (Chart, error) {
	if err := ready(); err != nil {
		return Chart{}, err
	}
	if in.ID < 1 {
		return Chart{}, fmt.Errorf("%w: chart id is required", ErrInvalid)
	}
	if err := validateChart(in); err != nil {
		return Chart{}, err
	}
	var saved Chart
	var jobs []aiJob
	err := models.WithTransaction(ctx, func(txCtx context.Context) error {
		currentRow, err := queries.LockWorksheetChart(txCtx, int32(in.ID))
		if err != nil {
			return dbErr(err)
		}
		current := toChart(currentRow)
		if current.CourseID != in.CourseID {
			return ErrNotFound
		}
		rows, err := queries.ListLiveItemsByChart(txCtx, db.ListLiveItemsByChartParams{
			CourseID: int32(in.CourseID), ChartKey: current.Key, ChartID: strconv.Itoa(current.ID),
		})
		if err != nil {
			return err
		}
		if in.Key != current.Key && len(rows) > 0 {
			return fmt.Errorf("%w: %d items use chart %s; its key cannot change", ErrInvalid, len(rows), current.Key)
		}
		row, err := queries.UpdateWorksheetChart(txCtx, db.UpdateWorksheetChartParams{
			ChartID:    int32(in.ID),
			ChartKey:   in.Key,
			Definition: string(in.Definition),
			AnswerKey:  string(in.AnswerKey),
		})
		if err != nil {
			return dbErr(err)
		}
		saved = toChart(row)
		if len(rows) == 0 || (sameJSON(current.Definition, saved.Definition) && sameJSON(current.AnswerKey, saved.AnswerKey)) {
			return nil
		}
		jobs, err = regradeChartItems(txCtx, saved, rows, confirm)
		return err
	})
	if err != nil {
		return Chart{}, err
	}
	if svc := currentAIGrading(); svc != nil && len(jobs) > 0 {
		svc.Enqueue(jobs)
	}
	return saved, nil
}

// regradeChartItems re-grades the answered items among rows after chart
// changed. Losses are collected across items and refused together. The
// items' answers are read in one query, and the rows already carry each
// item's worksheet and the chart itself.
func regradeChartItems(ctx context.Context, chart Chart, rows []db.ListLiveItemsByChartRow, confirm bool) ([]aiJob, error) {
	ids := make([]int32, len(rows))
	for i, row := range rows {
		ids[i] = row.WorksheetItem.ItemID
	}
	if err := queries.DeleteWorksheetAIVerdictsByItems(ctx, ids); err != nil {
		return nil, err
	}
	answerRows, err := queries.ListWorksheetResponsesByItems(ctx, ids)
	if err != nil {
		return nil, err
	}
	answers, err := responsesOf(answerRows)
	if err != nil {
		return nil, err
	}
	byItem := map[int][]Response{}
	for _, answer := range answers {
		byItem[answer.ItemID] = append(byItem[answer.ItemID], answer)
	}
	known := chartIndex{byID: map[int]Chart{chart.ID: chart}, byKey: map[string]Chart{chart.Key: chart}}
	var jobs []aiJob
	var losses []PointLoss
	for _, row := range rows {
		responses := byItem[int(row.WorksheetItem.ItemID)]
		if len(responses) == 0 {
			continue
		}
		item, err := toItem(row.WorksheetItem)
		if err != nil {
			return nil, err
		}
		sheet, err := toWorksheet(row.Worksheet)
		if err != nil {
			return nil, err
		}
		in := regradeInputs{responses: responses}
		// An item that names this chart by id and another by key grades
		// against whatever its reference resolves to, so it loads its charts.
		if ref, ok, err := parseChartRef(item.Config); err == nil && ok {
			if _, err := known.lookup(ref); err == nil {
				in.charts = &known
			}
		}
		_, more, err := regradeItemFrom(ctx, item, sheet, confirm, nil, "", true, in)
		var loss *PointLossError
		if errors.As(err, &loss) {
			losses = append(losses, loss.Losses...)
			continue
		}
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, more...)
	}
	if len(losses) > 0 {
		return nil, &PointLossError{Losses: losses}
	}
	return jobs, nil
}

// DeleteChart removes a chart that has no student cells. A chart that already
// has cells returns ErrChartHasCells instead of cascading them away.
func DeleteChart(ctx context.Context, id int) error {
	if err := ready(); err != nil {
		return err
	}
	return models.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := queries.LockWorksheetChart(txCtx, int32(id)); err != nil {
			if errors.Is(dbErr(err), ErrNotFound) {
				return nil
			}
			return err
		}
		has, err := queries.ChartHasCells(txCtx, int32(id))
		if err != nil {
			return err
		}
		if has {
			return ErrChartHasCells
		}
		return queries.DeleteWorksheetChart(txCtx, int32(id))
	})
}

// GetChartForStudent returns a chart without its answer key.
func GetChartForStudent(ctx context.Context, id int) (StudentChart, error) {
	if err := ready(); err != nil {
		return StudentChart{}, err
	}
	row, err := queries.GetWorksheetChartForStudent(ctx, int32(id))
	if err != nil {
		return StudentChart{}, dbErr(err)
	}
	return StudentChart{
		ID:         int(row.ChartID),
		CourseID:   int(row.CourseID),
		Key:        row.ChartKey,
		Definition: rawMessage(row.Definition),
	}, nil
}

// ListChartsForStudent returns a course's charts without answer keys.
func ListChartsForStudent(ctx context.Context, courseID int) ([]StudentChart, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetChartsForStudent(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	out := make([]StudentChart, len(rows))
	for i, row := range rows {
		out[i] = StudentChart{
			ID:         int(row.ChartID),
			CourseID:   int(row.CourseID),
			Key:        row.ChartKey,
			Definition: rawMessage(row.Definition),
		}
	}
	return out, nil
}

// ValidateChart checks a chart definition and answer key against the chart
// schemas and against each other.
func ValidateChart(definition, answerKey json.RawMessage) error {
	return validateChartDocument(definition, answerKey)
}

func validateChart(in Chart) error {
	if in.CourseID < 1 || strings.TrimSpace(in.Key) == "" {
		return fmt.Errorf("%w: chart key and course are required", ErrInvalid)
	}
	if !asciiKey(in.Key) {
		return fmt.Errorf("%w: chart key must be ASCII", ErrInvalid)
	}
	return validateChartDocument(in.Definition, in.AnswerKey)
}
