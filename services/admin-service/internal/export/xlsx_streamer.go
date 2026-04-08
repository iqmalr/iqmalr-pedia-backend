package export

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/xuri/excelize/v2"
)

// XLSXStreamer implements Streamer by writing rows into an XLSX workbook.
// For len(rows) <= XLSXTempFileThreshold the workbook is buffered in memory.
// For larger datasets a temporary file is used and streamed to avoid OOM.
type XLSXStreamer struct{}

// NewXLSXStreamer returns an XLSXStreamer.
func NewXLSXStreamer() *XLSXStreamer { return &XLSXStreamer{} }

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// Stream writes all rows into a Sheet1 workbook and delivers it as a download.
func (s *XLSXStreamer) Stream(w http.ResponseWriter, rows [][]string, filename string) error {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := "Sheet1"

	for i, row := range rows {
		rowNum := i + 1
		for j, cell := range row {
			colName, err := excelize.ColumnNumberToName(j + 1)
			if err != nil {
				return fmt.Errorf("xlsx column name: %w", err)
			}
			cellAddr := fmt.Sprintf("%s%d", colName, rowNum)
			if err := f.SetCellValue(sheet, cellAddr, cell); err != nil {
				return fmt.Errorf("xlsx set cell %s: %w", cellAddr, err)
			}
		}
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.xlsx"`, filename))
	w.Header().Set("Content-Type", xlsxContentType)
	w.WriteHeader(http.StatusOK)

	if len(rows) <= XLSXTempFileThreshold {
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			return fmt.Errorf("xlsx write buffer: %w", err)
		}
		_, err := io.Copy(w, &buf)
		return err
	}

	// Large dataset: write to temp file, stream, then remove.
	tmp, err := os.CreateTemp("", "admin-export-*.xlsx")
	if err != nil {
		return fmt.Errorf("xlsx create temp: %w", err)
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()

	if err := f.SaveAs(tmp.Name()); err != nil {
		return fmt.Errorf("xlsx save temp: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("xlsx seek temp: %w", err)
	}
	_, err = io.Copy(w, tmp)
	return err
}
