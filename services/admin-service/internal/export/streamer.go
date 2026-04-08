package export

import "net/http"

// XLSXTempFileThreshold is the row count above which XLSXStreamer writes to a
// temporary file instead of buffering the workbook in memory.
const XLSXTempFileThreshold = 10_000

// Streamer writes a tabular dataset (header + data rows) to an HTTP response
// with the appropriate Content-Disposition and Content-Type headers.
type Streamer interface {
	// Stream writes rows to w as a downloadable attachment named filename.
	// The first element of rows is treated as the header row.
	Stream(w http.ResponseWriter, rows [][]string, filename string) error
}
