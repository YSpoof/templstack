package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStartAgrees: every field is written from the same initial value as
// its signal, the textarea's content and the selected option included, and
// the summary shows the same values.
func TestStartAgrees(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<input type="text" class="name" value="Ada">`,
		`<textarea class="note">` + "\n" + `first line</textarea>`,
		`<input type="checkbox" class="news" checked>`,
		`<input type="number" class="age" value="36">`,
		`<input type="range" class="volume" min="0" max="1" step="0.25" value="0.5">`,
		`<option value="red">red</option><option value="green" selected>green</option><option value="blue">blue</option>`,
		`<input type="radio" name="size" class="size-small" value="small">`,
		`<input type="radio" name="size" class="size-medium" value="medium" checked>`,
		`<input type="radio" name="size" class="size-large" value="large">`,
		`<input type="text" class="carModel" value="Golf">`,
		`<input type="number" class="carYear" value="2020">`,
		`<span class="sName">Ada</span>`,
		`<span class="sNote">first line</span>`,
		`<span class="sNews">news</span>`,
		`<span class="sAge">36</span>`,
		`<span class="sVolume">0.5</span>`,
		`<span class="sColor">green</span>`,
		`<span class="sSize">medium</span>`,
		`<span class="sCar">Golf 2020</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// model finds the marker of a binding, which each field and each radio
// button carries.
var model = regexp.MustCompile(` data-ts-model="`)

// TestBindings: the six fields, the three radio buttons and the two fields
// of the car carry a binding marker for the browser.
func TestBindings(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	if n := len(model.FindAllString(answer.Body, -1)); n != 6+3+2 {
		t.Errorf("%d binding markers, want 11: six fields, three radio buttons and two fields of the car", n)
	}
}
