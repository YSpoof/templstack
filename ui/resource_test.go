package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// resourceRow is the result type of uiResourceTest.rows.
type resourceRow struct {
	ID    int
	Title string
}

// The resources of these tests, with names unique in the package's tests.
var (
	// resourceRuns counts the runs of the functions below.
	resourceRuns atomic.Int64

	// resourceRows returns n rows, whose titles need escaping in a comment.
	resourceRows = NewResource1("uiResourceTest.rows", func(cx *Cx, n int) ([]resourceRow, error) {
		resourceRuns.Add(1)
		rows := make([]resourceRow, n)
		for i := range rows {
			rows[i] = resourceRow{ID: i + 1, Title: "row " + strconv.Itoa(i+1) + " <-->"}
		}
		return rows, nil
	})

	// resourceHow does what its argument says, and returns it otherwise.
	resourceHow = NewResource1("uiResourceTest.how", func(cx *Cx, how string) (string, error) {
		resourceRuns.Add(1)
		switch how {
		case "redirect":
			cx.Redirect("/signin")
		case "fail":
			cx.Fail(http.StatusNotFound)
		case "bad status":
			cx.Fail(http.StatusOK)
		case "error":
			return "", errors.New("store down")
		case "panic":
			panic("secret resource panic")
		case "fail then redirect":
			cx.Fail(http.StatusGone)
			cx.Redirect("/signin")
		case "fail gone":
			cx.Fail(http.StatusGone)
		case "wait error":
			<-cx.Done()
			return "", cx.Err()
		case "wait panic":
			<-cx.Done()
			panic("secret late panic")
		case "fail and error":
			cx.Fail(http.StatusGone)
			return "", errors.New("store down")
		case "redirect and panic":
			cx.Redirect("/signin")
			panic("after the redirect")
		case "wait":
			<-cx.Done()
			return "late", nil
		case "path":
			return cx.Request().URL.Path, nil
		case "cookie":
			return Cookie(cx, "pref"), nil
		case "session":
			return Session(cx), nil
		case "render":
			return fmt.Sprint(render.From(cx) == nil, Request(cx) == nil), nil
		case "value":
			v, _ := cx.Value(resourceKey{}).(string)
			return v, nil
		}
		if write, ok := resourceWrites[how]; ok {
			write(cx)
			return "wrote", nil
		}
		return how, nil
	})

	// resourceWrites are the writes a resource's function may not make,
	// by the name its panic gives.
	resourceWrites = map[string]func(cx *Cx){
		"cx.Emit":        func(cx *Cx) { cx.Emit("app:x") },
		"cx.Refresh":     func(cx *Cx) { cx.Refresh(resourceShard) },
		"cx.RefreshPage": func(cx *Cx) { cx.RefreshPage() },
		"cx.Stay":        func(cx *Cx) { cx.Stay() },
		"ui.SetCookie":   func(cx *Cx) { SetCookie(cx, "pref", "1", 0) },
		// The request's context is the function's: no way around.
		"ui.SetCookie of the request": func(cx *Cx) { SetCookie(cx.Request().Context(), "pref", "1", 0) },
		"ui.Flash":                    func(cx *Cx) { Flash(cx, "info", "x") },
		"ui.StartSession":             func(cx *Cx) { StartSession(cx, 0) },
		"ui.EndSession":               func(cx *Cx) { EndSession(cx) },
		// Reading the flash consumes it: the answer deletes its cookie.
		"ui.Flashed": func(cx *Cx) { Flashed(cx) },
		// The visitor's tag is the page's: inline it would change it.
		"ui.SnapshotVisitor": func(cx *Cx) { SnapshotVisitor(cx, "someone") },
	}

	resourceDebounced = NewResource0("uiResourceTest.debounced", func(cx *Cx) (int, error) { return 1, nil }, Debounce(300*time.Millisecond))
)

// resourceKey is the context key of a value the middleware of a test sets.
type resourceKey struct{}

// withResourceChain serves resource name behind middleware for the rest of
// the test, and returns the chain.
func withResourceChain(t *testing.T, name string, middleware ...func(http.Handler) http.Handler) *link.Middleware {
	t.Helper()
	m := &link.Middleware{Package: "test " + name, Own: middleware}
	guards.Lock()
	defer guards.Unlock()
	it := item{resourceEndpoint.key, name}
	old := guards.items[it]
	guards.items[it] = &origin{chain: m}
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		guards.items[it] = old
	})
	return m
}

// Scenarios of "Declaring a resource": every mistake panics at
// declaration, naming the resource.
func TestResourceDeclarationPanics(t *testing.T) {
	ok := func(cx *Cx, n int) (int, error) { return n, nil }
	for _, c := range []struct {
		name  string
		f     func()
		wants []string
	}{
		{"bad name", func() { NewResource1("bad name", ok) }, []string{`resource name "bad name" is invalid`}},
		{"nil function", func() { NewResource1[int, int]("uiResourceTest.nil", nil) }, []string{`resource "uiResourceTest.nil" has a nil function`}},
		{"argument", func() {
			NewResource1("uiResourceTest.arg", func(cx *Cx, n int8) (int, error) { return 0, nil })
		}, []string{`resource "uiResourceTest.arg"`, "argument 1", "int8"}},
		{"result", func() {
			NewResource0("uiResourceTest.result", func(cx *Cx) (struct{ x int }, error) { return struct{ x int }{}, nil })
		}, []string{`resource "uiResourceTest.result"`, "the result"}},
		{"name of a procedure", func() { NewResource1("uiCallTest.count", ok) }, []string{`resource "uiCallTest.count" is created twice`, "resource names are unique"}},
		{"name of a resource", func() { NewResource1("uiResourceTest.rows", ok) }, []string{`resource "uiResourceTest.rows" is created twice`}},
		{"procedure with a resource's name", func() {
			NewProc0("uiResourceTest.how", func(cx *Cx) int { return 0 })
		}, []string{`procedure "uiResourceTest.how" is created twice`}},
		{"Every", func() { NewResource1("uiResourceTest.every", ok, Every(time.Second)) }, []string{`resource "uiResourceTest.every"`, "ui.Every belongs to shards", "ui.Invalidate"}},
		{"Live twice", func() { NewResource1("uiResourceTest.live", ok, Live(), Live()) }, []string{`resource "uiResourceTest.live"`, "given twice"}},
		{"Debounce twice", func() {
			NewResource1("uiResourceTest.twice", ok, Debounce(time.Second), Debounce(time.Second))
		}, []string{`resource "uiResourceTest.twice"`, "given twice"}},
	} {
		mustPanic(t, c.name, c.f, c.wants...)
		if lookupResource("uiResourceTest."+c.name) != nil {
			t.Errorf("%s: registered", c.name)
		}
	}
	if name, words, _ := render.ResourceOf(resourceDebounced); name != "uiResourceTest.debounced" || len(words) != 1 || words[0] != "debounce=300" {
		t.Errorf("debounced: %s %v", name, words)
	}
	// A resource is no procedure, and no procedure a resource.
	if lookupProc("uiResourceTest.rows") != nil || lookupResource("uiCallTest.count") != nil {
		t.Error("tables mixed")
	}
}

// Get outside a render, and Get or Refresh of a resource never created,
// panic with what to do; Refresh, Pending and Failed are the browser's.
func TestResourceOnTheServer(t *testing.T) {
	mustPanic(t, "Get outside a render", func() { resourceRows.Get(context.Background(), 1) },
		`resource "uiResourceTest.rows": Get needs the ctx of a component`)
	mustPanic(t, "never created", func() { Resource0[int]{}.Get(NewContext(context.Background())) }, "never created")
	mustPanic(t, "Refresh", func() { resourceRows.Refresh() }, "cx.Refresh")
	if resourceRows.Pending() || resourceRows.Failed() != "" {
		t.Error("Pending or Failed on the server")
	}
}

// The context of a resource's function holds no render, and its Cx no
// writes; a read of it works.
func TestResourceContext(t *testing.T) {
	ctx := NewContext(context.Background())
	if got := resourceHow.Get(ctx, "render"); got != "true true" {
		t.Errorf("render context in a resource: %s", got)
	}
	for what := range resourceWrites {
		if what == "ui.SetCookie of the request" {
			continue // no request outside HTTP
		}
		func() {
			defer func() {
				if s, ok := recover().(stopRender); !ok || !contains(s.err, `resource "uiResourceTest.how" only reads`) {
					t.Errorf("%s: stopped with %v", what, s.err)
				}
			}()
			resourceHow.Get(NewContext(context.Background()), what)
		}()
	}
}

// contains reports whether err's text holds s.
func contains(err error, s string) bool {
	return err != nil && strings.Contains(err.Error(), s)
}

// A stopRender that reaches recoverPanic outside a page or shard render
// (Get under ui.NewContext in a procedure) is a panic as any other: its
// stack is kept and it reads as the read's error.
func TestRecoverPanicStop(t *testing.T) {
	var err error
	func() {
		defer recoverPanic(&err)
		panic(stopRender{errors.New("stopped")})
	}()
	if p, ok := err.(*panicError); !ok || !strings.Contains(p.Error(), "panic: stopped") || p.stack == "" {
		t.Errorf("stopRender: %T %v", err, err)
	}
}
