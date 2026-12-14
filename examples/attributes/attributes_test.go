package main

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page and checks the attributes it starts from; the
// browser takes over from these values.
func TestStart(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<button aria-expanded="false">`,
		`<div class="body" hidden>`,
		`viewBox="0 0 100 100"`,
		`<button class="zoom">`,
		`<button class="whole" disabled>`,
		`<source media="(min-width: 800px)" srcset="/pictures/wide.png">`,
		`<img class="picture" alt="a picture" width="40" height="40" src="/pictures/small.png">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// TestWire checks what a reactive attribute writes for the browser: a
// marker right after the attribute, with the kind of the attribute (b) and
// its exact name, so the capital B of viewBox survives.
func TestWire(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Body
	for _, want := range []string{
		`viewBox="0 0 100 100" data-ts-`,
		`hidden data-ts-`,
		`src="/pictures/small.png" data-ts-`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
	if !regexp.MustCompile(`viewBox="0 0 100 100" data-ts-\S+="\S+ b viewBox \[\[`).MatchString(page) {
		t.Errorf("no marker names the attribute viewBox:\n%s", page)
	}
}

// TestPictureSource renders the image with an accepted and a refused
// source: a source that is not relative, http or https is written as #.
func TestPictureSource(t *testing.T) {
	for initial, want := range map[string]string{
		"/pictures/small.png":       `src="/pictures/small.png"`,
		"https://example.com/a.png": `src="https://example.com/a.png"`,
		"javascript:alert(1)":       `src="#"`,
		" JavaScript:alert(1)":      `src="#"`,
	} {
		var b strings.Builder
		if err := Picture(initial).Render(ui.NewContext(context.Background()), &b); err != nil {
			t.Fatal(err)
		}
		if src := regexp.MustCompile(`<img [^>]*?src="[^"]*"`).FindString(b.String()); !strings.HasSuffix(src, want) {
			t.Errorf("%q: %s, want %s", initial, b.String(), want)
		}
	}
}
