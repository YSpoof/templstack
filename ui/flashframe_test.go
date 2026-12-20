package ui

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/a-h/templ"
)

// flashLayout is a layout that shows the flash, as docs/sessions.md
// writes it, around the page region.
var flashLayout = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	kind, text := Flashed(ctx)
	io.WriteString(w, `<!DOCTYPE html><html><head><meta charset="utf-8">`)
	if err := Scripts().Render(ctx, w); err != nil {
		return err
	}
	io.WriteString(w, `</head><body><nav><a href="/items">Items</a></nav>`)
	if text != "" {
		io.WriteString(w, `<p class="flash flash-`+kind+`" role="status">`+templ.EscapeString(text)+`</p>`)
	}
	if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</body></html>`)
	return err
})

// flashedMark is the attribute of a page whose render got a flash.
const flashedMark = " data-templstack-flashed"

// runtimeScript is the framework's script element of a page.
var runtimeScript = regexp.MustCompile(`<script type="module"[^>]*>`)

// scriptOf returns the framework's script element of page, for a report.
func scriptOf(page string) string { return runtimeScript.FindString(page) }

// A page whose render got a flash says so on the framework's script
// element, and its frame differs from the one the next render of the same
// address has: the runtime fetches the next navigation from such a page,
// one within its URL state too, and replaces its layouts. A page that got
// none is not marked, nor one whose render showed no flash because none
// waited; a flash read in the region alone marks the page too.
func TestFlashedPageMarked(t *testing.T) { synctest.Test(t, testFlashedPageMarked) }

func testFlashedPageMarked(t *testing.T) {
	setDev(t, true)
	region := func(read bool) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if read {
				_, text := Flashed(ctx)
				io.WriteString(w, `<p class="flash">`+templ.EscapeString(text)+`</p>`)
			}
			_, err := io.WriteString(w, "<main>items</main>")
			return err
		})
	}
	page := func(layout templ.Component, read bool) http.Handler {
		return Page(func(*http.Request) templ.Component { return Wrap(layout, PageRegion(region(read))) })
	}
	cookie := sealed("flash", "success%3ASaved")
	flashed := getWith(page(flashLayout, false), cookie).Body.String()
	plain := getWith(page(flashLayout, false), "").Body.String()
	if !strings.Contains(flashed, `role="status">Saved</p>`) || !strings.Contains(flashed, flashedMark) {
		t.Errorf("a layout's flash: not shown or not marked: %s", scriptOf(flashed))
	}
	if strings.Contains(plain, flashedMark) || frameOf(plain) == "" || frameOf(plain) == frameOf(flashed) {
		t.Errorf("the next render: marked, or the same frame %q as the flashed one's %q", frameOf(plain), frameOf(flashed))
	}
	bare := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		io.WriteString(w, `<!DOCTYPE html><html><head><meta charset="utf-8">`)
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		io.WriteString(w, `</head><body>`)
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, `</body></html>`)
		return err
	})
	if inRegion := getWith(page(bare, true), cookie).Body.String(); !strings.Contains(inRegion, flashedMark) {
		t.Errorf("a region's flash: not marked: %s", scriptOf(inRegion))
	}
	if none := getWith(page(bare, true), "").Body.String(); strings.Contains(none, flashedMark) {
		t.Errorf("no flash waited: marked: %s", scriptOf(none))
	}
}
