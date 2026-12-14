// Package first holds the writer of uitest.Client.StreamFirst, outside
// the package's public surface.
package first

import (
	"bytes"
	"net/http/httptest"
)

// Writer records a stream's frames, counts its value frames (IsValue)
// and calls Cancel once Left reaches zero.
type Writer struct {
	*httptest.ResponseRecorder
	Left    int
	Cancel  func()
	IsValue func(line []byte) bool
}

// Write writes one frame, as the stream writes them.
func (w *Writer) Write(p []byte) (int, error) {
	n, err := w.ResponseRecorder.Write(p)
	if w.Left > 0 && w.IsValue(bytes.TrimSuffix(p, []byte("\n"))) {
		if w.Left--; w.Left == 0 {
			w.Cancel()
		}
	}
	return n, err
}
