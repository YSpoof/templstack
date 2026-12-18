package ref_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// The islands of browser/testdata/islands.json: shards placed in a page
// region, as templ's generated code places them. The browser's render of
// the same placements (browser/test/blockIsland.test.mjs) writes the same
// bytes for Defer and Lazy, and for Component the comments with defer and
// no content (the case's "browser").

var (
	islandCards = ui.NewShard2("twin.cards", func(q rx.Signal[string], n int) templ.Component { return raw("<b>cards</b>") })
	islandFeed  = ui.NewShard0("twin.feed", func() templ.Component { return raw("<b>feed</b>") }, ui.Debounce(200*time.Millisecond), ui.Every(10*time.Second))
	islandPlain = ui.NewShard3("twin.plain", func(s string, ok bool, f float64) templ.Component { return raw("") })
	islandFav   = ui.NewShard1("twin.fav", func(fav rx.Signal[string]) templ.Component { return raw("") })
	islandCount = ui.NewShard1("twin.count", func(n rx.Signal[int]) templ.Component { return raw("<b>count</b>") })
	islandNote  = ui.NewShard1("twin.note", func(n islandNoteValue) templ.Component { return raw("") })
)

// islandNoteValue is a struct as an island's argument: scalar fields, a
// nested struct and a slice field.
type islandNoteValue struct {
	Title string
	Count int
	Ratio float64
	On    bool
	Tags  []string
	Inner islandInner
}

type islandInner struct {
	Name  string
	Items []int
}

// raw is markup written as it is.
func raw(html string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, html)
		return err
	})
}

// stateFallback is a fallback that declares state v before its markup.
func stateFallback(v int) templ.ComponentFunc {
	return func(ctx context.Context, w io.Writer) error {
		rx.State(ctx, v)
		_, err := io.WriteString(w, "<i>wait</i>")
		return err
	}
}

var islandBodies = map[string]templ.ComponentFunc{
	"Defer": func(ctx context.Context, w io.Writer) error {
		q := rx.State(ctx, "go")
		return seq(ctx, w, "<p>", islandCards.Defer(q, 10, raw("<i>Loading</i>")), "</p>")
	},
	"DeferNil": func(ctx context.Context, w io.Writer) error {
		q := rx.State(ctx, "")
		return seq(ctx, w, islandCards.Defer(q, -3, nil))
	},
	"LazyWords": func(ctx context.Context, w io.Writer) error {
		return seq(ctx, w, islandFeed.Lazy(raw(`<div class="h"></div>`)))
	},
	"Component": func(ctx context.Context, w io.Writer) error {
		q := rx.State(ctx, "x")
		return seq(ctx, w, "<p>", islandCards.Component(q, 1), "</p>")
	},
	"ComponentWords": func(ctx context.Context, w io.Writer) error {
		return seq(ctx, w, islandFeed.Component())
	},
	"PlainValues": func(ctx context.Context, w io.Writer) error {
		return seq(ctx, w, islandPlain.Defer("a-b<c>&\"d'", true, 1.5, nil), islandPlain.Lazy("", false, 2, nil), islandPlain.Defer("é ", false, 1e21, nil))
	},
	"Numbering": func(ctx context.Context, w io.Writer) error {
		a := rx.State(ctx, 1)
		if err := seq(ctx, w, islandCount.Defer(a, stateFallback(7))); err != nil {
			return err
		}
		z := rx.State(ctx, 2)
		return seq(ctx, w, islandFeed.Lazy(nil), islandCount.Component(z), islandCount.Defer(z, nil))
	},
	"StructValue": func(ctx context.Context, w io.Writer) error {
		return seq(ctx, w, islandNote.Defer(islandNoteValue{Title: "a", Count: 3, Ratio: 1.5, On: true, Tags: []string{"x", "y"}, Inner: islandInner{Name: "in", Items: []int{1, 2}}}, nil))
	},
	"StructZero": func(ctx context.Context, w io.Writer) error {
		return seq(ctx, w, islandNote.Defer(islandNoteValue{}, nil))
	},
	"StructEscaped": func(ctx context.Context, w io.Writer) error {
		return seq(ctx, w, islandNote.Lazy(islandNoteValue{Title: "a-b<c>&\"d'\\\n é\u2028", Tags: []string{"<", "-1"}, Inner: islandInner{Name: "-", Items: []int{-3}}}, nil))
	},
	"Storage": func(ctx context.Context, w io.Writer) error {
		fav := rx.LocalStorage(ctx, "fav", "x")
		return seq(ctx, w, islandFav.Defer(fav, nil), islandFav.Lazy(fav, nil))
	},
}

func TestIslandsTwins(t *testing.T) {
	checkTwins(t, "islands.json", islandBodies)
}
