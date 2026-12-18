package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestLeaveMarker checks that the note's form carries the marker of its
// leave handler, which names the procedure it calls, and that the other page
// has none.
func TestLeaveMarker(t *testing.T) {
	c := uitest.New(t, Handler())
	home := c.Get("/")
	for _, want := range []string{`<form class="note" data-ts-`, ` t leave [`, `leave.saveDraft`, `<textarea class="text"`} {
		if home.Status != http.StatusOK || !strings.Contains(home.Body, want) {
			t.Errorf("GET /: status %d, lacks %s:\n%s", home.Status, want, home.Body)
		}
	}
	other := c.Get("/other")
	if other.Status != http.StatusOK || strings.Contains(other.Body, " t leave ") {
		t.Errorf("GET /other: status %d, has a leave handler or is missing:\n%s", other.Status, other.Body)
	}
}

// TestDraft calls the procedure as the leave handler does; the note starts
// from the draft when the visitor comes back. A draft longer than maxDraft
// is not kept.
func TestDraft(t *testing.T) {
	c := uitest.New(t, Handler())
	for draft, want := range map[string]bool{
		"half a sentence":               true,
		strings.Repeat("x", maxDraft+1): false,
	} {
		answer := c.Call(saveDraft, draft)
		if got := uitest.Value[bool](answer); answer.Status != http.StatusOK || got != want {
			t.Errorf("%.30s: %d %v, want 200 %v", draft, answer.Status, got, want)
		}
	}
	// The field's signal starts from the draft; the runtime fills the
	// textarea from it.
	draft := rendertest.Signal("0:0", "t", "half a sentence") // of the page region
	if page := rendertest.MaskTokens(c.Get("/").Body); !strings.Contains(page, `[`+draft.Attr()) || !strings.Contains(page, rendertest.Table(rendertest.Placeholder, rendertest.Signal("0:1", "b", false), draft)) {
		t.Errorf("the note does not start from the draft:\n%s", page)
	}
}

// TestPublish: publishing answers with the redirect to the other page,
// which shows the note, and drops the draft; the leave handler the redirect
// runs skips the draft while publishing shows true, which the click
// handler's optimistic layer makes it while the call is under way.
func TestPublish(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Call(publish, "the whole sentence")
	if answer.Status != http.StatusNoContent || answer.Redirect() != "/other" {
		t.Errorf("publish: %d to %q, want 204 to /other", answer.Status, answer.Redirect())
	}
	// The published text sits between the markers of its resource read.
	if page := c.Get("/other"); !strings.Contains(page.Body, `Published: <!--ts$`) || !strings.Contains(page.Body, `-->the whole sentence<!--/ts$`) {
		t.Errorf("the other page does not show the note:\n%.600s", page.Body)
	}
	if home := c.Get("/").Body; strings.Contains(home, "the whole sentence</textarea>") || strings.Contains(home, `"t","the whole sentence"`) {
		t.Errorf("the draft stayed after publishing:\n%.600s", home)
	}
	exprs := c.Get("/_templstack/exprs.js").Body
	for _, want := range []string{
		`if ((!publishing.get())) { (await saveDraft.call(text.get())); }`,
		`publishing.optimistic(true, run$)`,
	} {
		if !strings.Contains(exprs, want) {
			t.Errorf("exprs.js lacks %s", want)
		}
	}
}

// TestPages: the pages are followed in place, so leaving the note for the
// other page runs its leave handler.
func TestPages(t *testing.T) {
	list := uitest.New(t, Handler()).Get("/_templstack/pages.js").Body
	for _, want := range []string{`"/"`, `"/other"`, `"/steps"`} {
		if !strings.Contains(list, want) {
			t.Errorf("pages.js does not list %s: %s", want, list)
		}
	}
}

// TestSteps: the steps page's leave handler has on.BeforeFetch, which its
// marker carries; once keepStep kept a name, the page, fetched again by
// the navigation that left it, offers it.
func TestSteps(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/steps")
	for _, want := range []string{`<form class="step" data-ts-`, ` t leave/beforeFetch [`, `leave.keepStep`} {
		if page.Status != http.StatusOK || !strings.Contains(page.Body, want) {
			t.Errorf("GET /steps: status %d, lacks %s:\n%s", page.Status, want, page.Body)
		}
	}
	if strings.Contains(page.Body, `class="kept"`) {
		t.Errorf("GET /steps offers a kept creation before any was kept:\n%s", page.Body)
	}
	if answer := c.Call(keepStep, "a lamp"); answer.Status != http.StatusOK || !uitest.Value[bool](answer) {
		t.Errorf("keepStep: %d, want 200 true", answer.Status)
	}
	if page := c.Get("/steps"); !strings.Contains(page.Body, `Continue the kept creation? a lamp`) {
		t.Errorf("GET /steps does not offer the kept creation:\n%s", page.Body)
	}
}
