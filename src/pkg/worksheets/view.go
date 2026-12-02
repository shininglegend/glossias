package worksheets

import "context"

// LoadForStudent reads a worksheet, its live items, the passages those items
// use, and one student's answers. It does not apply the paywall.
func LoadForStudent(ctx context.Context, worksheetID int, userID string) (SheetView, error) {
	sheet, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return SheetView{}, err
	}
	items, err := ListItems(ctx, worksheetID)
	if err != nil {
		return SheetView{}, err
	}
	passages, err := ListPassagesForWorksheet(ctx, worksheetID)
	if err != nil {
		return SheetView{}, err
	}
	responses, err := ListResponses(ctx, worksheetID, userID)
	if err != nil {
		return SheetView{}, err
	}
	return SheetView{
		Worksheet: sheet,
		Items:     items,
		Passages:  passages,
		Responses: responses,
	}, nil
}
