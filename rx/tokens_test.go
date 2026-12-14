package rx_test

import (
	"context"
	"testing"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// withTokens switches render.MarkerTokens for the rest of the test. Tests
// that use it must not run in parallel: the switch is package state.
func withTokens(t *testing.T, on bool) {
	old := internalrender.MarkerTokens
	internalrender.MarkerTokens = on
	t.Cleanup(func() { internalrender.MarkerTokens = old })
}

// TestMarkerTokens renders each marker of rx with tokens and without.
func TestMarkerTokens(t *testing.T) {
	for _, on := range []bool{false, true} {
		withTokens(t, on)
		ctx := ui.NewContext(context.Background())
		s, size := rx.State(ctx, 1), rx.State(ctx, "m")
		lead, tail := "", ""
		if on {
			lead, tail = rendertest.Placeholder+" ", " "+rendertest.Placeholder
		}
		const one, m = `[[0,&#34;i&#34;,&#34;1&#34;]]`, `[[1,&#34;t&#34;,&#34;m&#34;]`
		for _, tc := range []struct{ name, got, want string }{
			{"text", render(t, ctx, ref.TextRef("0000000a.1", 1, s)),
				`<!--ts$ ` + lead + `0000000a.1 [[0,"i","1"]]-->1<!--/ts$` + tail + `-->`},
			{"effect", render(t, ctx, ref.EffectRef("0000000a.1", "0000000a.2", nil, func(int) {}, []any{s}, nil)),
				`<!--ts! ` + lead + `0000000a.1 0000000a.2 [[[0,"i","1"]],[]]-->`},
			{"attribute", attrsIn(t, ctx, ref.AttrRef(ctx, "title", "0000000a.3", 1, s)),
				` title="1" data-ts-0000000a.3="` + lead + `b title ` + one + `"`},
			{"handler", attrsIn(t, ctx, ref.OnRef(ctx, "click", "0000000a.4", func() {})),
				` data-ts-0000000a.4="` + lead + `e click []"`},
			{"class", attrsIn(t, ctx, ref.ClassRef(ctx, "", ref.Toggle("a", "0000000a.5", true, s))),
				` class="a" data-ts-0000000a.5="` + lead + `c a ` + one + `"`},
			{"style", attrsIn(t, ctx, ref.StyleRef(ctx, "", ref.Prop("width", "0000000a.6", "1px", s))),
				` style="width:1px;" data-ts-0000000a.6="` + lead + `y width ` + one + `"`},
			{"bind", attrsIn(t, ctx, ref.BindRef(ctx, s)), ` value="1" data-ts-model="` + lead + one + `"`},
			{"bind group", attrsIn(t, ctx, ref.BindGroupRef(ctx, size, "m")),
				` value="m" checked data-ts-model="` + lead + m + `,&#34;m&#34;]"`},
		} {
			if tc.got != tc.want {
				t.Errorf("%s, tokens %v:\ngot  %s\nwant %s", tc.name, on, tc.got, tc.want)
			}
		}
	}
}
