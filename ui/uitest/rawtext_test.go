package uitest

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// The answers of Clean, Shard and the token an answer is read with come
// from render.StripFramework, render.ShardStarts and render.PageToken. A
// browser with scripting on, the only one the runtime runs in, parses ten
// elements as text: what stands in noscript, xmp, noembed, noframes, iframe
// and after plaintext is text to it, never a comment, a start tag or an
// attribute. The runtime walks the DOM, so it binds none of it, and a
// visitor reads the text of xmp and plaintext as written: the client
// answers the same.

// rawTextPage returns a page whose runtime script announces the token of
// a new render, with body made by fn from that render's context.
func rawTextPage(fn func(ctx context.Context) string) *Answer {
	ctx := render.With(context.Background(), &render.Context{})
	page := "<html><head>" + render.PlainRuntimeScriptStart + render.TokenAttribute(ctx) + "></script></head><body>" + fn(ctx) + "</body></html>"
	return &Answer{Status: http.StatusOK, Header: http.Header{}, Body: page}
}

// A shard placed in an element the browser parses as text is no shard to
// the runtime: Shard must not find it, or Refresh and Live answer for an
// instance no page holds.
func TestRawTextShardIsNoPlacement(t *testing.T) {
	for _, element := range []string{"noscript", "xmp", "noembed", "noframes", "iframe"} {
		t.Run(element, func(t *testing.T) {
			a := rawTextPage(func(ctx context.Context) string {
				start, end := render.ShardComments(ctx, "fixture.results", "1", nil, `["go","10"]`)
				return "<" + element + ">" + start + "<ul></ul>" + end + "</" + element + ">"
			})
			if got := failing(t, func(ft testing.TB) { a.with(ft).Shard(fixture.Results, 1) }); !strings.Contains(got, "the answer holds 0") {
				t.Errorf("Shard found a placement inside <%s>, which a browser parses as text (failure %q)", element, got)
			}
		})
	}
	t.Run("plaintext", func(t *testing.T) {
		a := rawTextPage(func(ctx context.Context) string {
			start, end := render.ShardComments(ctx, "fixture.results", "1", nil, `["go","10"]`)
			return "<plaintext>" + start + "<ul></ul>" + end
		})
		if got := failing(t, func(ft testing.TB) { a.with(ft).Shard(fixture.Results, 1) }); !strings.Contains(got, "the answer holds 0") {
			t.Errorf("Shard found a placement after <plaintext> (failure %q)", got)
		}
	})
}

// Clean must return what a visitor reads: markup shown as text in xmp
// keeps its framework attributes, its script element and its marker
// comments, which are characters on the screen.
func TestRawTextCleanKeepsVisibleText(t *testing.T) {
	for name, sample := range map[string]func(ctx context.Context) string{
		"an attribute of the framework": func(context.Context) string { return `<li data-templstack-key="a">row</li>` },
		"the runtime's script element":  func(context.Context) string { return render.PlainRuntimeScriptStart + `></script>after` },
		"a marker comment with the token": func(ctx context.Context) string {
			start, end := render.ShardComments(ctx, "fixture.results", "1", nil, `["go","10"]`)
			return start + "content" + end
		},
	} {
		t.Run(name, func(t *testing.T) {
			var shown string
			a := rawTextPage(func(ctx context.Context) string {
				shown = sample(ctx)
				return "<xmp>" + shown + "</xmp>"
			})
			a.t = t
			if clean := a.Clean(); !strings.Contains(clean, "<xmp>"+shown+"</xmp>") {
				t.Errorf("Clean removed text a visitor reads:\nshown %s\nclean %s", shown, clean)
			}
		})
	}
}

// The token of a page is the one its runtime script element announces: a
// script start tag shown as text before it announces nothing. Read from
// the text, every marker of the page is of "another token": Shard finds
// none and Clean keeps them all.
func TestRawTextTokenIsNotThePagesToken(t *testing.T) {
	ctx := render.With(context.Background(), &render.Context{})
	start, end := render.ShardComments(ctx, "fixture.results", "1", nil, `["go","10"]`)
	sample := "<xmp>" + render.PlainRuntimeScriptStart + ` data-templstack-token="sample"></script></xmp>`
	page := "<html><head></head><body>" + sample + start + "<ul></ul>" + end + render.PlainRuntimeScriptStart + render.TokenAttribute(ctx) + "></script></body></html>"
	a := &Answer{Status: http.StatusOK, Header: http.Header{}, Body: page, t: t}
	if got := failing(t, func(ft testing.TB) { a.with(ft).Shard(fixture.Results, 1) }); got != "" {
		t.Errorf("Shard read the token of a script tag shown as text: %s", got)
	}
	if clean := a.Clean(); strings.Contains(clean, "<!--ts# ") {
		t.Errorf("Clean kept the page's own markers:\n%s", clean)
	}
}
