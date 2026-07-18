package dataio

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

func exportXLSX(def *EntityDef, rows []map[string]interface{}) ([]byte, error) {
	f := excelize.NewFile()
	sheet := def.Label
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, sheet); err != nil {
		sheet = defaultSheet
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#1D2129", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#F2F3F5"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "bottom", Color: "#E5E6EB", Style: 1},
		},
	})
	if err != nil {
		return nil, err
	}
	cellStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "#E5E6EB", Style: 1},
			{Type: "top", Color: "#E5E6EB", Style: 1},
			{Type: "bottom", Color: "#E5E6EB", Style: 1},
			{Type: "right", Color: "#E5E6EB", Style: 1},
		},
	})
	if err != nil {
		return nil, err
	}

	for i, col := range def.Columns {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, col.Label)
		_ = f.SetCellStyle(sheet, cell, cell, headerStyle)
		colName, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, colName, colName, 16)
	}

	for rowIdx, row := range rows {
		for colIdx, col := range def.Columns {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			val := formatExportValue(def.Key, col.Key, fmt.Sprintf("%v", row[col.Key]))
			_ = f.SetCellValue(sheet, cell, val)
			_ = f.SetCellStyle(sheet, cell, cell, cellStyle)
		}
	}

	if len(rows) > 0 {
		_ = f.SetPanes(sheet, &excelize.Panes{
			Freeze:      true,
			Split:       false,
			XSplit:      0,
			YSplit:      1,
			TopLeftCell: "A2",
			ActivePane:  "bottomLeft",
		})
	}

	_ = f.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: boolPtr(true)})

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func boolPtr(v bool) *bool { return &v }
