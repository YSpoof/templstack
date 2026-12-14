package ui

import (
	"bytes"
	"io"
	"log/slog"
	"testing"
)

// How the tests of this package read what the framework logs.

// logAt sends slog output from level on to w for the rest of the test.
func logAt(t *testing.T, w io.Writer, level slog.Level) {
	t.Helper()
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
	t.Cleanup(func() { slog.SetDefault(old) })
}

// withLog sends slog output to w for the rest of the test.
func withLog(t *testing.T, w io.Writer) {
	t.Helper()
	logAt(t, w, slog.LevelInfo)
}

// debugLog sends slog output, debug records included, to w for the rest of
// the test.
func debugLog(t *testing.T, w io.Writer) {
	t.Helper()
	logAt(t, w, slog.LevelDebug)
}

// captureCallLog sends slog output to a buffer for the rest of the test.
func captureCallLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	withLog(t, &buf)
	return &buf
}

// captureShardLog sends slog output, debug records included, to a buffer
// for the rest of the test.
func captureShardLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	debugLog(t, &buf)
	return &buf
}
