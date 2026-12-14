package ui

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// sharedFlashTable is browser/testdata/flash.json: the limits of a flash,
// the value of its cookie and header for some flashes, and values that
// carry none (browser/test/flash.test.mjs reads it too).
type sharedFlashTable struct {
	Limits struct {
		KindBytes int `json:"kindBytes"`
		TextBytes int `json:"textBytes"`
	} `json:"limits"`
	Values []struct {
		Kind  string `json:"kind"`
		Text  string `json:"text"`
		Value string `json:"value"`
	} `json:"values"`
	Refused []string `json:"refused"`
}

// The encoding of the flash's cookie and header, and the rules a value is
// read by, are the shared table's.
func TestFlashFollowsTheSharedTable(t *testing.T) {
	var table sharedFlashTable
	readShared(t, "flash.json", &table)
	if table.Limits.KindBytes != maxFlashKind || table.Limits.TextBytes != maxFlashText {
		t.Errorf("limits %+v", table.Limits)
	}
	for _, row := range table.Values {
		f := &render.Flash{Kind: row.Kind, Text: row.Text}
		if got := encodeFlash(f); got != row.Value {
			t.Errorf("%q %q: encoded %q, want %q", row.Kind, row.Text, got, row.Value)
		}
		if got := decodeFlash(row.Value); got == nil || *got != *f {
			t.Errorf("%q: decoded %+v", row.Value, got)
		}
	}
	for _, raw := range table.Refused {
		if got := decodeFlash(raw); got != nil {
			t.Errorf("%q: decoded %+v, want none", raw, got)
		}
	}
	// The limits, built from the table's numbers.
	kind, text := strings.Repeat("k", table.Limits.KindBytes), strings.Repeat("é", table.Limits.TextBytes/2)
	if decodeFlash(encodeFlash(&render.Flash{Kind: kind, Text: text})) == nil {
		t.Error("a flash at the limits was refused")
	}
	for _, f := range []render.Flash{{Kind: kind + "k", Text: "x"}, {Kind: "k", Text: text + "x"}} {
		if decodeFlash(encodeFlash(&f)) != nil {
			t.Errorf("a flash over the limits was read: %d, %d bytes", len(f.Kind), len(f.Text))
		}
	}
}
