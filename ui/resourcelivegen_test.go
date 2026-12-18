package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// bumpKey is the hub's key of uiLiveResTest.bump.
var bumpKey = liveResourceKey("uiLiveResTest.bump")

// liveResBump is a live resource whose every run changes its data: its
// generation moves during the run, past the rate rule.
var liveResBump = NewResource1("uiLiveResTest.bump", func(cx *Cx, s string) (string, error) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	hub.frame(hub.name(bumpKey), bumpKey)
	return s, nil
}, Live())

// bumpShard reads uiLiveResTest.bump for a, as a consumer.
var bumpShard = NewShard0("uiLiveResTest.bumpShard", func() templ.Component {
	return readText(func(ctx context.Context) string { return liveResBump.Get(render.WithConsumer(ctx), "a") })
})

// readsBump reads uiLiveResTest.bump for each of args, as a consumer.
func readsBump(args ...string) templ.Component {
	return readText(func(ctx context.Context) string {
		out := ""
		for _, a := range args {
			out += liveResBump.Get(render.WithConsumer(ctx), a)
		}
		return out
	})
}

// liveGenIn returns the generation of uiLiveResTest.bump the table of html
// with token holds, failing the test for none.
func liveGenIn(t *testing.T, html, token string) uint64 {
	t.Helper()
	gen, ok := render.TableLive(html, token, "uiLiveResTest.bump")
	if !ok {
		t.Fatalf("no generation of uiLiveResTest.bump in\n%s", html)
	}
	return gen
}

// A page holds the generation read before the first run of the resource:
// two sets run, each moving it, and the page holds the one from before
// both, so the page's connection is told of the change.
func TestLiveResourceGenerationBeforeRuns(t *testing.T) {
	before := hub.generation(bumpKey)
	body := getPage(pageOf(templ.Join(Scripts(), readsBump("a", "b", "a"))), "/", nil).Body.String()
	if got := liveGenIn(t, body, render.PageToken(body)); got != before {
		t.Errorf("the page holds %d, the generation before its reads %d", got, before)
	}
	if hub.generation(bumpKey) == before {
		t.Error("the runs did not move the generation")
	}
	// A read no consumer made carries no generation.
	plain := getPage(pageOf(templ.Join(Scripts(), readText(func(ctx context.Context) string { return liveResBump.Get(ctx, "a") }))), "/", nil).Body.String()
	if _, ok := render.TableLive(plain, render.PageToken(plain), "uiLiveResTest.bump"); ok {
		t.Errorf("a server-only read carries a generation:\n%s", plain)
	}
}

// A shard answer is its own render, with its own generation.
func TestLiveResourceGenerationShardAnswer(t *testing.T) {
	before := hub.generation(bumpKey)
	r := httptest.NewRequest(http.MethodPost, shardPath+"uiLiveResTest.bumpShard", nil)
	a, err := renderShardAnswer(r, "uiLiveResTest.bumpShard", lookupShard("uiLiveResTest.bumpShard"), shardInput{instance: "1"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := liveGenIn(t, string(a.html), a.token); got != before {
		t.Errorf("the answer holds %d, the generation before its read %d", got, before)
	}
}

// A view navigation runs its reads before the render: the frame document
// holds the generation read before them, also when a layout reads another
// set of the resource during the render.
func TestLiveResourceGenerationViewNavigation(t *testing.T) {
	withRouteView(t, viewIndex)
	withPageData(t)
	page := behind(&link.Middleware{Package: "test live"}, Page(func(r *http.Request) templ.Component {
		region := readsBump(r.PathValue("id"))
		return Wrap(layoutOf(shownFrame), templ.Join(readsBump("L"), PageRegion(region)))
	}))
	mux := http.NewServeMux()
	mux.Handle("GET /live/{id}", page)
	mux.Handle("POST /live/{id}", formPost(page))
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
	_, frame := navigation(h, "/live/3", nil)
	if frame == "" {
		t.Fatal("no frame digest")
	}
	before := hub.generation(bumpKey)
	rw := postView(h, "/live/3", `[["uiLiveResTest.bump",["3"]]]`, frame, "", nil)
	body := rw.Body.String()
	if rw.Header().Get(viewHeader) != "1" || !strings.Contains(body, `["uiLiveResTest.bump",["3"],"t","3"]`) {
		t.Fatalf("no frame document: %d %v\n%s", rw.Code, rw.Header(), body)
	}
	if got := liveGenIn(t, body, render.PageToken(body)); got != before {
		t.Errorf("the frame document holds %d, the generation before its reads %d", got, before)
	}
}
