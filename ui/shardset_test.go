package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// clampedText shows what p clamps to, 9 at most, and its own State, which it
// sets.
func clampedText(p rx.Signal[int]) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		own := rx.State(ctx, 1)
		own.Set(2)
		_, err := io.WriteString(w, "<p>"+strconv.Itoa(min(p.Get(), 9))+" "+strconv.Itoa(own.Get())+"</p>")
		return err
	})
}

// The shards of the tests below: one clamps into a local, the others Set
// their argument, in the function, in the render and through another shard.
var (
	setLocal    = NewShard1("uiSetTest.local", clampedText)
	setFunction = NewShard1("uiSetTest.function", func(p rx.Signal[int]) templ.Component {
		p.Set(9)
		return text("")
	})
	setRender = NewShard1("uiSetTest.render", func(p rx.Signal[int]) templ.Component {
		return templ.ComponentFunc(func(context.Context, io.Writer) error {
			p.Set(9)
			return nil
		})
	})
	setOuter = NewShard1("uiSetTest.outer", func(p rx.Signal[int]) templ.Component { return setRender.Component(p) })
)

// setPage is a page that gives place URL state (?p=) or a State.
func setPage(url bool, place func(p rx.Signal[int]) templ.Component) http.Handler {
	return servePage(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			p := rx.State(ctx, 99)
			if url {
				p = rx.Query(ctx, "p", 1)
			}
			return place(p).Render(ctx, w)
		})
	}, nil)
}

// A page whose shard Sets its argument while it renders fails, URL state and
// State alike, wherever the shard renders: placed in the page, and in the
// request of a shard placed or deferred, which is the deferred one's only
// render. The log names the shard.
func TestShardSetsItsArgument(t *testing.T) {
	for _, url := range []bool{false, true} {
		for name, shard := range map[string]Shard1[rx.Signal[int]]{"function": setFunction, "render": setRender, "outer": setOuter} {
			logged := captureCallLog(t)
			rec := httptest.NewRecorder()
			setPage(url, shard.Component).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x?p=99", nil))
			if rec.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), "rx.Signal.Set: ") {
				t.Errorf("%s, URL state %v: %d, log %s", name, url, rec.Code, logged.String())
			}
			for how, place := range map[string]func(p rx.Signal[int]) templ.Component{
				"Defer": func(p rx.Signal[int]) templ.Component { return shard.Defer(p, text("wait")) },
				"Lazy":  func(p rx.Signal[int]) templ.Component { return shard.Lazy(p, text("wait")) },
			} {
				rec := httptest.NewRecorder()
				setPage(url, place).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x?p=99", nil))
				if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "wait") {
					t.Errorf("%s with %s, URL state %v: %d %s", name, how, url, rec.Code, rec.Body)
				}
			}
			logged = captureCallLog(t)
			rw := postShard(shard.name, `{"instance":"1","args":[[0,"i","99"]],"signals":{}}`, nil)
			if rw.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), "an argument of the shard \\\"uiSetTest.") {
				t.Errorf("%s: the request answered %d %s, log %s", name, rw.Code, rw.Body, logged.String())
			}
		}
	}
}

// A shard that clamps its URL-state argument into a local shows the same on
// a load of an address and after a change in place to it, whose request
// carries the address's value; its own State is set in both.
func TestShardReadsItsURLState(t *testing.T) {
	withTokens(t, false)
	for _, value := range []string{"3", "99"} {
		rec := httptest.NewRecorder()
		setPage(true, func(p rx.Signal[int]) templ.Component { return setLocal.Component(p) }).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x?p="+value, nil))
		_, loaded, _ := strings.Cut(rec.Body.String(), "<!--ts# uiSetTest.local 1 ")
		_, loaded, _ = strings.Cut(loaded, "-->")
		loaded, _, _ = strings.Cut(loaded, "<!--/ts#")
		rw := postShard("uiSetTest.local", `{"instance":"1","args":[[0,"i","`+value+`"]],"signals":{}}`, nil)
		again, _, _ := strings.Cut(rw.Body.String(), "<!--ts@")
		if rec.Code != http.StatusOK || rw.Code != http.StatusOK || loaded == "" || !strings.HasPrefix(again, loaded) {
			t.Errorf("?p=%s: a load shows %q, a change in place %d %q", value, loaded, rw.Code, rw.Body)
		}
	}
}

// A shard that Set its argument and panicked, recovered by a component around
// it, holds the signal no more: the page sets it again.
func TestShardArgumentReleasedAfterAPanic(t *testing.T) {
	for name, shard := range map[string]Shard1[rx.Signal[int]]{"function": setFunction, "render": setRender, "outer": setOuter} {
		ctx := NewContext(context.Background())
		p := rx.State(ctx, 1)
		mustPanic(t, name, func() { _ = shard.Component(p).Render(ctx, io.Discard) }, "an argument of the shard")
		p.Set(2)
		if p.Get() != 2 {
			t.Errorf("%s: got %d", name, p.Get())
		}
	}
}
