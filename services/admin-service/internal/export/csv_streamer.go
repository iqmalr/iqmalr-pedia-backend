package export

import (
	"encoding/csv"
	"fmt"
	"net/http"
)

// CSVStreamer implements Streamer by encoding rows as UTF-8 CSV and streaming
// them directly to the response writer — no intermediate buffer.
type CSVStreamer struct{}

// NewCSVStreamer returns a CSVStreamer.
func NewCSVStreamer() *CSVStreamer { return &CSVStreamer{} }

// Stream sets the required headers and writes rows as CSV to w.
func (s *CSVStreamer) Stream(w http.ResponseWriter, rows [][]string, filename string) error {
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"`, filename))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	cw := csv.NewWriter(w)
	for _, row := range rows {
		if err := cw.Write(row); err != nil {
			return fmt.Errorf("csv write row: %w", err)
		}
	}
	cw.Flush()
	return cw.Error()
}
