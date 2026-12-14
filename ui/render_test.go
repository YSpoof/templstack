package ui_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// T is the token placeholder of rendertest.MaskTokens, which the helpers
// below apply to what they render.
const T = rendertest.Placeholder

// raw is a component that writes s.
func raw(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

// render renders c outside HTTP and fails the test on an error.
func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	if err := c.Render(ui.NewContext(context.Background()), &buf); err != nil {
		t.Fatalf("Render: %v", err)
	}
	return rendertest.MaskTokens(buf.String())
}

// attrs renders a as templ renders spread attributes on a p element.
func attrs(t *testing.T, a templ.Attributer) string {
	t.Helper()
	var buf bytes.Buffer
	if err := templruntime.RenderAttributes(context.Background(), &buf, &buf, "p", a); err != nil {
		t.Fatalf("RenderAttributes: %v", err)
	}
	return rendertest.MaskTokens(buf.String())
}

// mustPanic runs f and returns its panic message, failing the test when f
// does not panic.
func mustPanic(t *testing.T, f func()) (message string) {
	t.Helper()
	defer func() {
		switch p := recover().(type) {
		case nil:
			t.Error("no panic")
		case error:
			message = p.Error()
		case string:
			message = p
		}
	}()
	f()
	return ""
}

// captureLog sends slog output to a buffer for the rest of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func serve(handler http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/page?x=1", nil))
	return rec
}

// Scenario "Successful page": signals, the request and the text marker.
func TestPageSuccess(t *testing.T) {
	handler := ui.Page(func(r *http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			count := rx.State(ctx, 1)
			if ui.Request(ctx) != r {
				t.Error("ui.Request does not return the page's request")
			}
			if _, err := io.WriteString(w, "<p>"); err != nil {
				return err
			}
			if err := ref.TextRef("0000000a.0", count.Get(), count).Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, templ.EscapeString(ui.Request(ctx).URL.Query().Get("x"))+"</p>")
			return err
		})
	})
	rec := serve(handler)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type %q", got)
	}
	body := rendertest.MaskTokens(rec.Body.String())
	count := rendertest.Signal(0, "i", "1")
	if want := `<p><!--ts$ ` + T + ` 0000000a.0 [` + count.Marker() + `]-->1<!--/ts$ ` + T + `-->1</p>` + rendertest.Table(T, count); body != want {
		t.Errorf("body %q, want %q", body, want)
	}
	// Scenario "Two renders": the second request gets its own context, so
	// its signal starts again at identity 0 with its own value, and a token
	// of its own.
	again := serve(handler).Body.String()
	if rendertest.MaskTokens(again) != body || again == rec.Body.String() {
		t.Errorf("second render %q is not the first with another token", again)
	}
}

// Scenario "Failing component", and panics in the page function or in a
// component.
func TestPageFailure(t *testing.T) {
	tests := map[string]func(r *http.Request) templ.Component{
		"error": func(*http.Request) templ.Component {
			return templ.Join(raw("<p>secret page</p>"), templ.ComponentFunc(func(context.Context, io.Writer) error {
				return errors.New("boom")
			}))
		},
		"panic in page function": func(*http.Request) templ.Component { panic("boom") },
		"panic in component": func(*http.Request) templ.Component {
			return templ.Join(raw("<p>secret page</p>"), templ.ComponentFunc(func(context.Context, io.Writer) error {
				panic(errors.New("boom"))
			}))
		},
		"unrewritten marker": func(*http.Request) templ.Component {
			return templ.Join(raw("<p>secret page</p>"), rx.Text(1), raw("boom"))
		},
		"nil component": func(*http.Request) templ.Component { return nil },
	}
	for name, page := range tests {
		log := captureLog(t)
		rec := serve(ui.Page(page))
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: status %d, want 500", name, rec.Code)
		}
		if body := rec.Body.String(); strings.Contains(body, "secret") || strings.Contains(body, "<") {
			t.Errorf("%s: body %q holds page HTML", name, body)
		}
		if !strings.Contains(log.String(), "/page") || !strings.Contains(log.String(), "error=") {
			t.Errorf("%s: log %q does not hold the error and path", name, log.String())
		}
	}
}

// panicWith panics in a frame that a stack with argument words writes as
// panicWith(0x...).
//
//go:noinline
func panicWith(n int) templ.Component { panic(fmt.Sprint("boom ", n > 0)) }

// The log of a page that panics holds the stack as function and file:line,
// without argument words, which may be user data or secrets.
func TestPagePanicStackWithoutArguments(t *testing.T) {
	log := captureLog(t)
	serve(ui.Page(func(*http.Request) templ.Component { return panicWith(0x5eed) }))
	if got := log.String(); !strings.Contains(got, "panicWith") || !strings.Contains(got, "render_test.go") || strings.Contains(got, "panicWith(") {
		t.Errorf("log %q: want the stack without argument words", got)
	}
}

func TestPageRepanicsAbortHandler(t *testing.T) {
	defer func() {
		if p := recover(); p != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", p)
		}
	}()
	serve(ui.Page(func(*http.Request) templ.Component { panic(http.ErrAbortHandler) }))
}

// The not-found answer without a component, 404 and no body, is
// TestWalkEmptyNotFoundHeader.
func TestPageNotFound(t *testing.T) {
	page := templ.Join(raw("<main>"), ui.NotFound(raw("<p>missing</p>")), raw("</main>"))
	rec := serve(ui.Page(func(*http.Request) templ.Component { return page }))
	if want := "<main><p>missing</p></main>"; rec.Code != http.StatusNotFound || rec.Body.String() != want {
		t.Errorf("%d %q, want 404 %q", rec.Code, rec.Body.String(), want)
	}
}

func TestNotFoundOutsideHTTPRenders(t *testing.T) {
	if got := render(t, ui.NotFound(raw("<p>x</p>"))); got != "<p>x</p>" {
		t.Errorf("got %q", got)
	}
}

func TestRequestOutsideHTTP(t *testing.T) {
	if r := ui.Request(ui.NewContext(context.Background())); r != nil {
		t.Errorf("Request = %v, want nil outside HTTP", r)
	}
	if r := ui.Request(context.Background()); r != nil {
		t.Errorf("Request = %v, want nil without a render context", r)
	}
}

// layout is a component that places its children between two tags, as a
// layout written in templ does with { children... }.
func layout(name string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<"+name+">"); err != nil {
			return err
		}
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</"+name+">")
		return err
	})
}

func TestWrap(t *testing.T) {
	page := ui.Wrap(layout("outer"), ui.Wrap(layout("inner"), raw("<p>page</p>")))
	if got, want := render(t, page), "<outer><inner><p>page</p></inner></outer>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// The page's status reaches the response through the layouts.
	rec := serve(ui.Page(func(*http.Request) templ.Component {
		return ui.Wrap(layout("main"), ui.NotFound(raw("<p>missing</p>")))
	}))
	if rec.Code != http.StatusNotFound || rec.Body.String() != "<main><p>missing</p></main>" {
		t.Errorf("%d %q, want 404 inside the layout", rec.Code, rec.Body.String())
	}
	// Signals created in the page and in a layout share one render.
	rec = serve(ui.Page(func(*http.Request) templ.Component {
		signal := func(name string) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				return ref.TextRef("0000000a.0", name, rx.State(ctx, name)).Render(ctx, w)
			})
		}
		return ui.Wrap(templ.Join(signal("a"), layout("l")), signal("b"))
	}))
	a, b := rendertest.Signal(0, "t", "a"), rendertest.Signal(1, "t", "b")
	want := `<!--ts$ ` + T + ` 0000000a.0 [` + a.Marker() + `]-->a<!--/ts$ ` + T + `--><l><!--ts$ ` + T + ` 0000000a.0 [` + b.Marker() + `]-->b<!--/ts$ ` + T + `--></l>` + rendertest.Table(T, a, b)
	if body := rendertest.MaskTokens(rec.Body.String()); body != want {
		t.Errorf("body %q, want %q", body, want)
	}
}

// An error of the page inside its layouts fails the render: 500 and none of
// the page.
func TestWrapInnerError(t *testing.T) {
	log := captureLog(t)
	rec := serve(ui.Page(func(*http.Request) templ.Component {
		failing := templ.ComponentFunc(func(context.Context, io.Writer) error { return errors.New("inner boom") })
		return ui.Wrap(layout("outer"), ui.Wrap(layout("inner"), failing))
	}))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "<outer>") {
		t.Errorf("%d %q, want 500 without the layout", rec.Code, rec.Body.String())
	}
	if !strings.Contains(log.String(), "inner boom") {
		t.Errorf("log %q does not hold the inner error", log.String())
	}
}

// A layout that does not place its children renders alone: the page is not
// rendered, so its status does not reach the response either.
func TestWrapLayoutWithoutChildren(t *testing.T) {
	rendered := false
	page := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rendered = true
		return ui.NotFound(raw("<p>page</p>")).Render(ctx, w)
	})
	rec := serve(ui.Page(func(*http.Request) templ.Component { return ui.Wrap(raw("<header>only</header>"), page) }))
	if rec.Code != http.StatusOK || rec.Body.String() != "<header>only</header>" || rendered {
		t.Errorf("%d %q (page rendered: %v), want 200 and the layout alone", rec.Code, rec.Body.String(), rendered)
	}
}
