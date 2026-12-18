package main

import (
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestMarkers checks what each element carries on the wire: the event and
// its options, in the form the runtime reads. Options follow the event after
// a slash; a binding's options follow its signals.
func TestMarkers(t *testing.T) {
	page := get(t, "/")
	for class, want := range map[string]string{
		"send":         "e submit/prevent",
		"inner":        "e click/stop",
		"once":         "e click/once",
		"backdrop":     "e click/self",
		"capture":      "e click/capture",
		"captureInner": "e click",
		"enter":        "e keydown/prevent,keys:enter",
		"typed":        "e input/debounce:300",
		"throttled":    "e click/throttle:1000",
		"menu":         "e click/outside",
		"toggle":       "e click",
		// A handler that calls e.PreventDefault() gets active: a listener
		// that is not passive, which prevents nothing by itself.
		"pick":   "e keydown/active,keys:enter",
		"reopen": "e click",
		// The field and the button share choose; each row has its pick.
		"draft":  "e keydown/prevent,keys:enter",
		"choose": "e click",
		"row":    "e click",
	} {
		pattern := regexp.MustCompile(`class="` + class + `"[^>]* data-ts-[^=]+="\S+ (e \S+) `)
		match := pattern.FindStringSubmatch(page)
		if match == nil || match[1] != want {
			t.Errorf("class %s: marker %q, want %q", class, match, want)
		}
	}
}

// TestBindingOptions checks the options of Bind, after the signal's value.
func TestBindingOptions(t *testing.T) {
	page := get(t, "/")
	for class, want := range map[string]string{
		"live": ` debounce:300"`,
		"lazy": ` lazy"`,
	} {
		pattern := regexp.MustCompile(`class="` + class + `"[^>]* data-ts-model=[^>]*`)
		if marker := pattern.FindString(page); !strings.HasSuffix(marker, want) {
			t.Errorf("class %s: binding %q, want it to end in %s", class, marker, want)
		}
	}
}

// TestStartingState checks what the server renders before any handler runs:
// the counts at zero and the menu hidden.
func TestStartingState(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<span class="sent">0</span>`,
		`<span class="onceCount">0</span>`,
		`<ul class="items" hidden`,
		`<span class="pickedCount">0</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// TestPickerSubmits checks where Enter with the list hidden takes the
// picker's form: /picked shows what was submitted.
func TestPickerSubmits(t *testing.T) {
	if page := get(t, "/"); !strings.Contains(page, `<form class="picker" action="/picked"`) {
		t.Errorf("the picker's form does not submit to /picked:\n%s", page)
	}
	if page := get(t, "/picked?pick=red"); !regexp.MustCompile(`<span class="submitted">(<!--[^>]*-->)?red(<!--[^>]*-->)?</span>`).MatchString(page) {
		t.Errorf("/picked does not show the submitted text:\n%s", page)
	}
}

// get serves path and returns the page with its character references
// resolved, so a marker reads as the runtime reads it.
func get(t *testing.T, path string) string {
	t.Helper()
	page := uitest.New(t, Handler()).Get(path)
	if page.Status != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, page.Status)
	}
	return html.UnescapeString(page.Body)
}
