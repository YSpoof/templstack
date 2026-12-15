package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// The shards of the tests of a render again.
var (
	shardSame = NewShard2("uiShardTest.same", func(a, b rx.Signal[string]) templ.Component {
		return counted(text(map[bool]string{true: "same", false: "different"}[a == b]))
	})
	shardNested = NewShard1("uiShardTest.nested", func(q rx.Signal[string]) templ.Component {
		return shardNestedInner.Component(q)
	})
	shardNestedInner = NewShard1("uiShardTest.nestedInner", func(q rx.Signal[string]) templ.Component {
		return text(q.Get())
	})
	// shardMarked shows a signal of its own through a reactive text.
	shardMarked = NewShard0("uiShardTest.marked", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			n := rx.State(ctx, 1)
			return ref.TextRef("0000000a.1", n.Get(), n).Render(ctx, w)
		})
	})
)

// Scenarios "Search as you type", "Scalar argument kept", "Local state
// survives" and "Type changed by a new version of the code"; the table
// holds the shard's signal no marker captures ("Signals keep their values").
func TestShardRenderAgain(t *testing.T) {
	withTokens(t, false)
	query := rendertest.Signal(0, "t", "go")
	tests := []struct{ name, shard, body, want string }{
		{"signal argument of the page", "uiShardTest.signal", `{"instance":"1","args":[[0,"t","go"],"10"],"signals":{}}`, "go"},
		{"signal argument of another shard", "uiShardTest.signal", `{"instance":"2","args":[["1.3:4","t","gopher"],"10"],"signals":{}}`, "gopher"},
		{"one signal passed twice", "uiShardTest.same", `{"instance":"1","args":[[3,"t","a"],[3,"t","a"]],"signals":{}}`, "same"},
		{"two signals", "uiShardTest.same", `{"instance":"1","args":[[3,"t","a"],[4,"t","a"]],"signals":{}}`, "different"},
		{"nested shard", "uiShardTest.nested", `{"instance":"3","args":[[0,"t","go"]],"signals":{}}`,
			`<!--ts# uiShardTest.nestedInner 3.1 [` + query.Marker() + `]-->go<!--/ts#-->` + rendertest.Table("", query)},
		{"sent value restored", "uiShardTest.state", `{"instance":"1","args":[],"signals":{"1:0":["i","3"]}}`, "local 3" + rendertest.Table("", rendertest.Signal("1:0", "i", "3"))},
		{"deeper instance", "uiShardTest.state", `{"instance":"2.1","args":[],"signals":{"2.1:0":["i","-7"]}}`, "local -7" + rendertest.Table("", rendertest.Signal("2.1:0", "i", "-7"))},
		{"another type ignored", "uiShardTest.state", `{"instance":"1","args":[],"signals":{"1:0":["t","3"]}}`, "local 0" + rendertest.Table("", rendertest.Signal("1:0", "i", "0"))},
		{"a struct where an int was", "uiShardTest.state", `{"instance":"1","args":[],"signals":{"1:0":["{Name:t}",{"Name":"a"}]}}`, "local 0" + rendertest.Table("", rendertest.Signal("1:0", "i", "0"))},
		{"entries never used ignored", "uiShardTest.state", `{"instance":"1","args":[],"signals":{"1:1":["i","5"],"1.4:0":["t","x"]}}`, "local 0" + rendertest.Table("", rendertest.Signal("1:0", "i", "0"))},
	}
	for _, test := range tests {
		rw := postShard(test.shard, test.body, nil)
		if rw.Code != http.StatusOK || rw.Body.String() != test.want {
			t.Errorf("%s: status %d, body %q; want 200, %q", test.name, rw.Code, rw.Body, test.want)
		}
	}
}

// Scenario "Forged value": a sent value of a type it does not decode as
// fails the request before the component runs.
func TestShardSentValueChecked(t *testing.T) {
	for _, signals := range []string{
		`{"1:0":["i","x"]}`,
		`{"1:0":["i",3]}`,
		`{"1:0":["i",null]}`,
		`{"1:0":["[i]",["1",2]]}`,
		`{"1:0":["{Name:t}",{"Name":"a","Age":"1"}]}`,
		`{"1.2:0":["b","true"]}`,
		`{"1:0":["q","1"]}`,
		`{"1:0":["si","1"]}`,
		`{"1:0":["{` + strings.Repeat("A", 4096) + `:t}",{}]}`,
		`{"1:0":["{name:t}",{"Name":"a"}]}`,
		`{"1:0":["{A:t,A:t}",{"A":"a"}]}`,
		`{"1:0":["[[[[[[[[[i]]]]]]]]]",[]]}`,
		`{"1:0":["i","1"],"1:1":["t",1]}`,
	} {
		before := shardRuns.Load()
		rw := postShard("uiShardTest.state", `{"instance":"1","args":[],"signals":`+signals+`}`, nil)
		if rw.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400 (%s)", signals, rw.Code, rw.Body)
		}
		if shardRuns.Load() != before {
			t.Errorf("%s: the component ran", signals)
		}
	}
}

// Scenario "Content and token": the header names the token every marker of
// the content carries, and is absent when markers carry none.
func TestShardResponseToken(t *testing.T) {
	const body = `{"instance":"1","args":[],"signals":{}}`
	withTokens(t, true)
	first, second := postShard("uiShardTest.marked", body, nil), postShard("uiShardTest.marked", body, nil)
	token := first.Header().Get("X-Templstack-Token")
	if len(token) != 26 || token == second.Header().Get("X-Templstack-Token") {
		t.Errorf("tokens %q and %q, want two different ones of 26 characters", token, second.Header().Get("X-Templstack-Token"))
	}
	count := rendertest.Signal("1:0", "i", "1")
	if want := `<!--ts$ ` + token + ` 0000000a.1 [` + count.Marker() + `]-->1<!--/ts$ ` + token + `-->` + rendertest.Table(token, count); first.Code != http.StatusOK || first.Body.String() != want {
		t.Errorf("with tokens: %d %s, want %s", first.Code, first.Body, want)
	}
	withTokens(t, false)
	rw := postShard("uiShardTest.marked", body, nil)
	if _, ok := rw.Header()["X-Templstack-Token"]; ok {
		t.Errorf("without tokens: header %q", rw.Header().Get("X-Templstack-Token"))
	}
	if want := `<!--ts$ 0000000a.1 [` + count.Marker() + `]-->1<!--/ts$-->` + rendertest.Table("", count); rw.Body.String() != want {
		t.Errorf("without tokens: %s, want %s", rw.Body, want)
	}
}

// The page of the round trip: a signal, and the shard uiShardTest.trip
// placed twice with it, each holding a counter, a derived value and a
// nested shard.
var (
	tripPage = Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			q := rx.State(ctx, "go")
			return templ.Join(ref.TextRef("0000000a.0", q.Get(), q), shardTrip.Component(q, 3), shardTrip.Component(q, 5)).Render(ctx, w)
		})
	})
	shardTrip = NewShard2("uiShardTest.trip", func(q rx.Signal[string], limit int) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			seen := rx.State(ctx, 0)
			twice := ref.DerivedRef(ctx, "0000000a.2", seen.Get()*2, seen)
			return templ.Join(
				ref.TextRef("0000000a.1", q.Get()+strings.Repeat("!", limit), q),
				ref.TextRef("0000000a.3", seen.Get(), seen),
				ref.TextRef("0000000a.4", twice.Get(), twice),
				shardTripInner.Component(q),
			).Render(ctx, w)
		})
	})
	shardTripInner = NewShard1("uiShardTest.tripInner", func(q rx.Signal[string]) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			n := rx.State(ctx, len(q.Get()))
			return ref.TextRef("0000000a.5", n.Get(), n).Render(ctx, w)
		})
	})
)

// shardStart matches a shard's start comment: token, name, instance and
// payload.
var shardStart = regexp.MustCompile(`<!--ts# (?:([A-Z2-7]{26}) )?(\S+) (\S+) (.*?)-->`)

// shardContent returns the content of the shard whose start comment ends at
// from in page: everything up to its end comment, past nested shards.
func shardContent(t *testing.T, page string, from int) string {
	t.Helper()
	depth := 0
	for i := from; i < len(page); i++ {
		switch {
		case strings.HasPrefix(page[i:], "<!--ts# "):
			depth++
		case strings.HasPrefix(page[i:], "<!--/ts#") && depth == 0:
			return page[from:i]
		case strings.HasPrefix(page[i:], "<!--/ts#"):
			depth--
		}
	}
	t.Fatalf("no end comment after %d", from)
	return ""
}

// scopedEntry matches a signal entry of a shard scope in a payload.
var scopedEntry = regexp.MustCompile(`\["([0-9.]+:[0-9]+)","([a-z]+)",("[^"]*")\]`)

// TestShardRoundTrip renders a page, then asks for each shard instance as
// the browser does, with what the page's own start comment and markers say,
// and requires the content of the page again: the same identities and the
// same values, with tokens and without.
func TestShardRoundTrip(t *testing.T) {
	for _, on := range []bool{false, true} {
		withTokens(t, on)
		page := httptest.NewRecorder()
		tripPage.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
		html := rendertest.Inline(page.Body.String(), pageTokenOf(page.Body.String(), on))
		starts := shardStart.FindAllStringSubmatchIndex(html, -1)
		if len(starts) != 4 { // two instances, each with a nested one
			t.Fatalf("tokens %v: %d shard comments in %s", on, len(starts), html)
		}
		for _, m := range starts {
			name, instance, payload := html[m[4]:m[5]], html[m[6]:m[7]], html[m[8]:m[9]]
			pageToken := ""
			if m[2] >= 0 {
				pageToken = html[m[2]:m[3]]
			}
			if on != (pageToken != "") {
				t.Fatalf("tokens %v: start comment %s", on, html[m[0]:m[1]])
			}
			content := shardContent(t, html, m[1])
			var signals []string
			for _, e := range scopedEntry.FindAllStringSubmatch(content, -1) {
				if id := e[1]; strings.HasPrefix(id, instance+":") || strings.HasPrefix(id, instance+".") {
					signals = append(signals, `"`+id+`":["`+e[2]+`",`+e[3]+`]`)
				}
			}
			body := `{"instance":"` + instance + `","args":` + payload + `,"signals":{` + strings.Join(dedupe(signals), ",") + `}}`
			rw := postShard(name, body, nil)
			token := rw.Header().Get("X-Templstack-Token")
			want := content
			if on {
				want = strings.ReplaceAll(content, pageToken, token)
			}
			if got := rendertest.Inline(rw.Body.String(), token); rw.Code != http.StatusOK || got != want || (token != "") != on || (on && token == pageToken) {
				t.Errorf("tokens %v, instance %s: %d, token %q\n%s\nwant\n%s", on, instance, rw.Code, token, got, want)
			}
		}

		// The browser raised the first instance's counter to 3: its text and
		// its derived value start from there, the rest stays.
		m := starts[0]
		content := shardContent(t, html, m[1])
		raised := strings.ReplaceAll(content, `[["1:0","i","0"]]-->0<`, `[["1:0","i","3"]]-->3<`)
		raised = strings.ReplaceAll(raised, `[["1:1","=","0000000a.2",[["1:0","i","0"]]]]-->0<`, `[["1:1","=","0000000a.2",[["1:0","i","3"]]]]-->6<`)
		if raised == content {
			t.Fatalf("the test's replacement found nothing in %s", content)
		}
		body := `{"instance":"1","args":` + html[m[8]:m[9]] + `,"signals":{"1:0":["i","3"],"1.1:0":["i","2"]}}`
		rw := postShard("uiShardTest.trip", body, nil)
		if on {
			raised = strings.ReplaceAll(raised, html[m[2]:m[3]], rw.Header().Get("X-Templstack-Token"))
		}
		if got := rendertest.Inline(rw.Body.String(), rw.Header().Get("X-Templstack-Token")); got != raised {
			t.Errorf("tokens %v, raised counter:\n%s\nwant\n%s", on, got, raised)
		}
	}
}

// pageTokenOf returns the token of page's markers, "" without tokens.
func pageTokenOf(page string, on bool) string {
	if !on {
		return ""
	}
	return shardStart.FindStringSubmatch(page)[1]
}

// dedupe drops repeated strings, keeping the first of each.
func dedupe(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
