package worksheets

import (
	"context"
	"fmt"

	"glossias/src/pkg/generated/db"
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

// UpdateChart replaces a chart's key, definition, and answer key.
func UpdateChart(ctx context.Context, in Chart) (Chart, error) {
	if err := ready(); err != nil {
		return Chart{}, err
	}
	if in.ID < 1 {
		return Chart{}, fmt.Errorf("%w: chart id is required", ErrInvalid)
	}
	if err := validateChart(in); err != nil {
		return Chart{}, err
	}
	row, err := queries.UpdateWorksheetChart(ctx, db.UpdateWorksheetChartParams{
		ChartID:    int32(in.ID),
		ChartKey:   in.Key,
		Definition: string(in.Definition),
		AnswerKey:  string(in.AnswerKey),
	})
	if err != nil {
		return Chart{}, dbErr(err)
	}
	return toChart(row), nil
}

// DeleteChart removes a chart and the student cells that cascade from it.
func DeleteChart(ctx context.Context, id int) error {
	if err := ready(); err != nil {
		return err
	}
	return queries.DeleteWorksheetChart(ctx, int32(id))
}

func validateChart(in Chart) error {
	if in.CourseID < 1 || in.Key == "" {
		return fmt.Errorf("%w: chart key and course are required", ErrInvalid)
	}
	if err := requireJSON(in.Definition, "chart definition"); err != nil {
		return err
	}
	return requireJSON(in.AnswerKey, "chart answer key")
}
