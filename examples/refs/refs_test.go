package main

import (
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestRefs checks the markers of the references: Attr names an element by
// the number of its ref, and a handler that calls a method of a ref carries
// that number after the signals it captures.
func TestRefs(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	// Character references resolved, so a marker reads as the runtime reads it.
	page := html.UnescapeString(answer.Body)
	for class, want := range map[string]string{
		"name":   `data-ts-ref="\S+ 0:0"`,
		"dialog": `data-ts-ref="\S+ 0:1"`,
		// Edit calls Focus and Select on ref 0: no signal, only the ref.
		"edit": `data-ts-[^=]+="\S+ e click \["0:0"\]"`,
	} {
		pattern := regexp.MustCompile(`class="` + class + `"[^>]* ` + want)
		if !pattern.MatchString(page) {
			t.Errorf("class %s: no %s in the page:\n%s", class, want, page)
		}
	}
	for class, want := range map[string]struct{ payload, captures string }{
		// Open sets the state (the signal) and shows ref 1 as a modal.
		"open": {`\[\[[^\]]*\],"0:1"\]`, `^\["0:\d+","b",false\] "0:1"$`},
		// Close closes ref 1 and sets the state.
		"close": {`\["0:1",\[[^\]]*\]\]`, `^"0:1" \["0:\d+","b",false\]$`},
	} {
		m := regexp.MustCompile(`class="` + class + `"[^>]* data-ts-[^=]+="(\S+) e click (` + want.payload + `)"`).FindStringSubmatch(page)
		if m == nil {
			t.Errorf("class %s: no handler in the page:\n%s", class, page)
			continue
		}
		if captures := strings.Join(rendertest.Captures(page, m[1], m[2]), " "); !regexp.MustCompile(want.captures).MatchString(captures) {
			t.Errorf("class %s: the handler captures %s, want %s", class, captures, want.captures)
		}
	}
	// Escape closes a dialog without its button: the event is bound.
	if !regexp.MustCompile(`class="dialog"[^>]* data-ts-[^=]+="\S+ e close `).MatchString(page) {
		t.Errorf("the dialog has no handler for its close event:\n%s", page)
	}
}
