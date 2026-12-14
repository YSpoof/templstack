package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page and checks the state it starts from: the
// effects did not run on the server, so nothing has changed or been counted
// yet.
func TestStart(t *testing.T) {
	page := serve(t, "/").Clean()
	for _, want := range []string{
		`<input type="number" class="quantity" value="4">`,
		`<p class="changes">0 changes of the quantity</p>`,
		`<p class="last">Last quantity: none.</p>`,
		`<input type="search" class="term" placeholder="Count words" value="">`,
		`<span class="found">type to count</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// effect finds the marker of an effect, a comment that the browser reads and
// that shows nothing.
var effect = regexp.MustCompile(`<!--ts! \S+ `)

// TestEffectMarker: each effect is one marker, and writes nothing else.
func TestEffectMarker(t *testing.T) {
	if n := len(effect.FindAllString(serve(t, "/").Body, -1)); n != 2 {
		t.Errorf("%d effect markers, want 2", n)
	}
}

// TestCount: the page names the procedure its effect calls, and the
// procedure answers as the browser calls it: the words that hold the term,
// every word for the empty term, and none for a term longer than maxTerm,
// which it does not search.
func TestCount(t *testing.T) {
	if page := serve(t, "/").Body; !strings.Contains(page, "effects.count") {
		t.Errorf("the page does not name effects.count:\n%s", page)
	}
	c := uitest.New(t, Handler())
	for term, want := range map[string]int{
		"go":                    2,
		"S":                     4,
		"":                      8,
		strings.Repeat("g", 41): 0,
	} {
		answer := c.Call(count, term)
		if got := uitest.Value[int](answer); answer.Status != http.StatusOK || got != want {
			t.Errorf("%q: %d %d, want 200 %d", term, answer.Status, got, want)
		}
	}
}

// serve serves path and returns the page.
func serve(t *testing.T, path string) *uitest.Answer {
	t.Helper()
	page := uitest.New(t, Handler()).Get(path)
	if page.Status != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, page.Status)
	}
	return page
}
