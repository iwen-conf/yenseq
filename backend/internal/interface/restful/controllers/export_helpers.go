package controllers

import "github.com/xuri/excelize/v2"

func newWorkbookWithSheet(sheetName string) (*excelize.File, error) {
	workbook := excelize.NewFile()
	workbook.SetSheetName(workbook.GetSheetName(0), sheetName)
	return workbook, nil
}

func newWorkbookStyles(workbook *excelize.File) (int, int, int, error) {
	titleStyle, err := workbook.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 15},
	})
	if err != nil {
		return 0, 0, 0, err
	}
	headerStyle, err := workbook.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return 0, 0, 0, err
	}
	bodyStyle, err := workbook.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})
	if err != nil {
		return 0, 0, 0, err
	}
	return titleStyle, headerStyle, bodyStyle, nil
}
