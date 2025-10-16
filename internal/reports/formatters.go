package reports

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

// generatePDF creates a PDF report
func (rg *ReportGenerator) generatePDF(filePath string, data *ReportData) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Set title
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(190, 10, data.Title)
	pdf.Ln(12)

	// Set subtitle
	pdf.SetFont("Arial", "", 12)
	pdf.Cell(190, 8, data.Subtitle)
	pdf.Ln(10)

	// Generated info
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(190, 6, fmt.Sprintf("Generated: %s", data.GeneratedAt.Format("2006-01-02 15:04:05")))
	pdf.Ln(8)

	// Summary section
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(190, 8, "Summary")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 10)
	
	// Key metrics
	for key, value := range data.Summary.KeyMetrics {
		pdf.Cell(95, 6, fmt.Sprintf("%s:", strings.ReplaceAll(key, "_", " ")))
		pdf.Cell(95, 6, fmt.Sprintf("%v", value))
		pdf.Ln(6)
	}
	pdf.Ln(5)

	// Highlights
	if len(data.Summary.Highlights) > 0 {
		pdf.SetFont("Arial", "B", 12)
		pdf.Cell(190, 8, "Key Highlights")
		pdf.Ln(8)
		
		pdf.SetFont("Arial", "", 10)
		for _, highlight := range data.Summary.Highlights {
			pdf.Cell(10, 6, "•")
			pdf.Cell(180, 6, highlight)
			pdf.Ln(6)
		}
		pdf.Ln(5)
	}

	// Tables
	for _, table := range data.Tables {
		pdf.AddPage()
		pdf.SetFont("Arial", "B", 14)
		pdf.Cell(190, 8, table.Title)
		pdf.Ln(12)

		// Table headers
		pdf.SetFont("Arial", "B", 10)
		colWidth := 190.0 / float64(len(table.Headers))
		for _, header := range table.Headers {
			pdf.CellFormat(colWidth, 8, header, "1", 0, "C", false, 0, "")
		}
		pdf.Ln(8)

		// Table rows
		pdf.SetFont("Arial", "", 9)
		for _, row := range table.Rows {
			for _, cell := range row {
				cellStr := fmt.Sprintf("%v", cell)
				if len(cellStr) > 20 {
					cellStr = cellStr[:17] + "..."
				}
				pdf.CellFormat(colWidth, 6, cellStr, "1", 0, "L", false, 0, "")
			}
			pdf.Ln(6)
		}
	}

	return pdf.OutputFileAndClose(filePath)
}

// generateExcel creates an Excel report
func (rg *ReportGenerator) generateExcel(filePath string, data *ReportData) error {
	f := excelize.NewFile()
	
	// Create summary sheet
	sheetName := "Summary"
	f.SetSheetName("Sheet1", sheetName)

	// Set title
	f.SetCellValue(sheetName, "A1", data.Title)
	f.SetCellValue(sheetName, "A2", data.Subtitle)
	f.SetCellValue(sheetName, "A3", fmt.Sprintf("Generated: %s", data.GeneratedAt.Format("2006-01-02 15:04:05")))

	// Style for title
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 16},
	})
	f.SetCellStyle(sheetName, "A1", "A1", titleStyle)

	// Key metrics
	row := 5
	f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "Key Metrics")
	
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12},
	})
	f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "A"+strconv.Itoa(row), headerStyle)
	row++

	for key, value := range data.Summary.KeyMetrics {
		f.SetCellValue(sheetName, "A"+strconv.Itoa(row), strings.Title(strings.ReplaceAll(key, "_", " ")))
		f.SetCellValue(sheetName, "B"+strconv.Itoa(row), value)
		row++
	}

	// Highlights
	if len(data.Summary.Highlights) > 0 {
		row++
		f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "Key Highlights")
		f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "A"+strconv.Itoa(row), headerStyle)
		row++

		for _, highlight := range data.Summary.Highlights {
			f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "• "+highlight)
			row++
		}
	}

	// Create separate sheets for tables
	for _, table := range data.Tables {
		sheetName := strings.ReplaceAll(table.Title, " ", "_")
		f.NewSheet(sheetName)

		// Table title
		f.SetCellValue(sheetName, "A1", table.Title)
		f.SetCellStyle(sheetName, "A1", "A1", titleStyle)

		// Headers
		for i, header := range table.Headers {
			col := string(rune('A' + i))
			f.SetCellValue(sheetName, col+"3", header)
			f.SetCellStyle(sheetName, col+"3", col+"3", headerStyle)
		}

		// Data rows
		for rowIdx, row := range table.Rows {
			for colIdx, cell := range row {
				col := string(rune('A' + colIdx))
				f.SetCellValue(sheetName, col+strconv.Itoa(rowIdx+4), cell)
			}
		}

		// Auto-fit columns
		for i := 0; i < len(table.Headers); i++ {
			col := string(rune('A' + i))
			f.SetColWidth(sheetName, col, col, 15)
		}
	}

	return f.SaveAs(filePath)
}

// generateCSV creates a CSV report
func (rg *ReportGenerator) generateCSV(filePath string, data *ReportData) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header information
	writer.Write([]string{"Report Title", data.Title})
	writer.Write([]string{"Generated", data.GeneratedAt.Format("2006-01-02 15:04:05")})
	writer.Write([]string{}) // Empty row

	// Write summary
	writer.Write([]string{"SUMMARY"})
	writer.Write([]string{"Metric", "Value"})
	
	for key, value := range data.Summary.KeyMetrics {
		writer.Write([]string{
			strings.Title(strings.ReplaceAll(key, "_", " ")),
			fmt.Sprintf("%v", value),
		})
	}

	writer.Write([]string{}) // Empty row

	// Write highlights
	if len(data.Summary.Highlights) > 0 {
		writer.Write([]string{"KEY HIGHLIGHTS"})
		for _, highlight := range data.Summary.Highlights {
			writer.Write([]string{highlight})
		}
		writer.Write([]string{}) // Empty row
	}

	// Write tables
	for _, table := range data.Tables {
		writer.Write([]string{table.Title})
		writer.Write(table.Headers)
		
		for _, row := range table.Rows {
			strRow := make([]string, len(row))
			for i, cell := range row {
				strRow[i] = fmt.Sprintf("%v", cell)
			}
			writer.Write(strRow)
		}
		writer.Write([]string{}) // Empty row
	}

	return nil
}

// generateJSON creates a JSON report
func (rg *ReportGenerator) generateJSON(filePath string, data *ReportData) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}