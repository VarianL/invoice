package exporter

import (
	"fmt"
	"invoice-exporter-desk/parser"
	"strconv"

	"github.com/xuri/excelize/v2"
)

func ExportToExcel(items []parser.InvoiceItem, savePath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "发票明细"
	f.SetSheetName("Sheet1", sheet)
	// f.SetPanes()
	headers := []string{"发票号码", "项目名称", "规格型号", "单位", "数量", "单价", "金额", "税率", "税额"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	// 写入数据行
	for rowIdx, item := range items {
		r := rowIdx + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", r), item.InvoiceNo)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", r), item.Name)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", r), item.Spec)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", r), item.Unit)

		qty, err := toNumber(item.Quantity, r, "数量")
		if err != nil {
			return err
		}
		f.SetCellValue(sheet, fmt.Sprintf("E%d", r), qty)

		price, err := toNumber(item.UnitPrice, r, "单价")
		if err != nil {
			return err
		}
		f.SetCellValue(sheet, fmt.Sprintf("F%d", r), price)

		amount, err := toNumber(item.Amount, r, "金额")
		if err != nil {
			return err
		}
		f.SetCellValue(sheet, fmt.Sprintf("G%d", r), amount)

		f.SetCellValue(sheet, fmt.Sprintf("H%d", r), item.TaxRate)

		tax, err := toNumber(item.TaxAmount, r, "税额")
		if err != nil {
			return err
		}
		f.SetCellValue(sheet, fmt.Sprintf("I%d", r), tax)
	}

	// 设置项目名称列宽，防止显示不全
	f.SetColWidth(sheet, "A", "A", 24)
	f.SetColWidth(sheet, "B", "B", 32)
	f.SetColWidth(sheet, "C", "I", 15)

	return f.SaveAs(savePath)
}

func toNumber(input string, row int, fieldName string) (interface{}, error) {
	number, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return nil, fmt.Errorf("第 %d 行的【%s】数值格式异常（原始值: %q）", row-1, fieldName, input)
	}
	return number, nil
}
