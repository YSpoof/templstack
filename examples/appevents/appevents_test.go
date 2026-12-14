package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestListeners checks that the page binds its two listeners: the toast on
// the window ("w"), the colour on the list around the buttons ("e").
func TestListeners(t *testing.T) {
	c := uitest.New(t, Handler())
	response := c.Get("/")
	if response.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", response.Status)
	}
	page := response.Body
	for _, want := range []string{` w app:toast `, ` e colour:picked `, `<ul class="colours"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// TestSaveEmitsAToast calls the procedure as the browser does and reads the
// event the answer carries: the name, then the detail.
func TestSaveEmitsAToast(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Call(save, "  milk  ")
	if got := uitest.Value[string](answer); answer.Status != http.StatusOK || got != "milk" {
		t.Errorf("%d %s, want 200 milk", answer.Status, got)
	}
	if events := answer.Emitted(); len(events) != 1 || events[0] != (uitest.Event{Name: "app:toast", Detail: "saved: milk"}) {
		t.Errorf("events %v, want app:toast saved: milk", events)
	}
}

// TestLongNote shows the limit of the detail: the note is cut to maxNote
// characters, and a character outside ASCII travels as \uXXXX in the
// header, which is why it is read on the wire.
func TestLongNote(t *testing.T) {
	c := uitest.New(t, Handler())
	response := c.Call(save, strings.Repeat("\u00e9", 50))
	want := `[["app:toast","saved: ` + strings.Repeat(`\u00e9`, maxNote) + `"]]`
	if got := response.Header.Get("X-Templstack-Emit"); response.Status != http.StatusOK || got != want {
		t.Errorf("%d %q, want %q", response.Status, got, want)
	}
}
