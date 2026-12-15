package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// A shard inside <textarea> or <title>, where the generator wraps the
// content in ref.PlainChildren, fails the render with an error that says so.
func TestShardInsidePlainText(t *testing.T) {
	placed := NewShard0(uniqueShardName("plain"), func() templ.Component { return text("x") })
	inPlainText := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return ref.PlainChildren().Render(templ.WithChildren(ctx, placed.Component()), w)
	})
	err := inPlainText.Render(NewContext(context.Background()), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "<textarea> or <title>") {
		t.Errorf("error %v", err)
	}
	if render.PlainText(NewContext(context.Background())) {
		t.Error("a plain context counts as plain text")
	}
}

// shardLabel creates a string signal where an earlier version of the code
// may have had another type.
var shardLabel = NewShard0("uiShardTest.label", func() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, rx.State(ctx, "start").Get())
		return err
	})
})

// Scenario "Type changed by a new version of the code": State asks for a
// string where the browser sent an int, and starts from its initial value;
// the answer's table holds the signal, which no marker captures, with its
// value (requirement "Signals keep their values").
func TestShardStateOfAnotherType(t *testing.T) {
	withTokens(t, false)
	for signals, want := range map[string]string{
		`{"1:0":["i","3"]}`:           "start",
		`{"1:0":["[t]",["a"]]}`:       "start",
		`{"1:0":["t","kept"]}`:        "kept",
		`{"1:0":["{A:t}",{"A":"x"}]}`: "start",
	} {
		rw := postShard("uiShardTest.label", `{"instance":"1","args":[],"signals":`+signals+`}`, nil)
		want += rendertest.Table("", rendertest.Signal("1:0", "t", want))
		if rw.Code != http.StatusOK || rw.Body.String() != want {
			t.Errorf("%s: %d %q, want %q", signals, rw.Code, rw.Body, want)
		}
	}
}

// wideForm has one field more than a shard request carries in a struct.
type wideForm struct{ F00, F01, F02, F03, F04, F05, F06, F07, F08, F09, F10, F11, F12, F13, F14, F15, F16, F17, F18, F19, F20, F21, F22, F23, F24, F25, F26, F27, F28, F29, F30, F31, F32, F33, F34, F35, F36, F37, F38, F39, F40, F41, F42, F43, F44, F45, F46, F47, F48, F49, F50, F51, F52, F53, F54, F55, F56, F57, F58, F59, F60, F61, F62, F63, F64 int }

// shardWide holds state that a shard request could not carry back.
var shardWide = NewShard0("uiShardTest.wide", func() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rx.State(ctx, wideForm{})
		return nil
	})
})

// State that no render again could restore fails the first render, with a
// message that names the type and the limit; page state is not limited.
func TestShardStateBeyondLimits(t *testing.T) {
	log := captureShardLog(t)
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			rx.State(ctx, wideForm{})
			return shardWide.Component().Render(ctx, w)
		})
	})
	rec := httptest.NewRecorder()
	page.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rec.Code)
	}
	for _, want := range []string{"ui.wideForm", "64 fields", "shard instance 1"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log does not hold %q: %s", want, log)
		}
	}
}

// shardLeaf creates count signals; shardTree places it twice.
var (
	shardLeaf = NewShard1("uiShardTest.leaf", func(count int) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for range count {
				rx.State(ctx, 0)
			}
			return nil
		})
	})
	shardTree = NewShard0("uiShardTest.tree", func() templ.Component {
		return templ.Join(shardLeaf.Component(2100), shardLeaf.Component(2100))
	})
)

// More than 4096 signals spread over nested shards, no one of which passes
// the limit alone, fail the first render, naming the top instance: its
// request would carry them all.
func TestShardTreeBeyondSignalLimit(t *testing.T) {
	log := captureShardLog(t)
	page := Page(func(*http.Request) templ.Component { return shardTree.Component() })
	rec := httptest.NewRecorder()
	page.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rec.Code)
	}
	if want := "shard instance 1 creates more than 4096 signals"; !strings.Contains(log.String(), want) {
		t.Errorf("log does not hold %q: %s", want, log)
	}
}
