package blocks_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view/kvshapes"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/templgen"
	"github.com/yspoof/templstack/ui"
)

// TestKVShapesCoherence renders the blocks of package kvshapes, templ.KV
// and templ.Classes written plainly, with explicit type arguments and
// through a dot import of templ, for every text and both values of the
// flag: each block builds, the browser's markup and the signals of its
// markers equal the server's, and the three shapes write the same markup.
func TestKVShapesCoherence(t *testing.T) {
	shapes := []struct {
		name string
		make func(n string, start bool) templ.Component
	}{{"Plain", kvshapes.Plain}, {"Explicit", kvshapes.Explicit}, {"Dot", kvshapes.Dot}}
	var plan []region
	for _, n := range texts {
		for _, start := range []bool{true, false} {
			for _, shape := range shapes {
				ctx := ui.NewContext(context.Background())
				var b bytes.Buffer
				if err := shape.make(n, start).Render(ctx, &b); err != nil {
					t.Fatalf("%s: %v", shape.name, err)
				}
				found := regions(t, shape.name, b.String(), render.From(ctx).Token())
				if len(found) != 1 {
					t.Fatalf("%s(%q, %v): %d blocks in %s", shape.name, n, start, len(found), b.String())
				}
				plan = append(plan, found...)
			}
		}
	}
	for i, got := range runNode(t, plan) {
		r := plan[i]
		switch {
		case got.Error != "":
			t.Errorf("%s: block %d failed in the browser: %s", r.Case, i, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%s: block %d:\nserver  %q\nbrowser %q", r.Case, i, normalized(r.Body), normalized(got.HTML))
		case !signalsMatch(r.Body, got.Signals):
			t.Errorf("%s: block %d: the signals of its markers: browser %s, server %s", r.Case, i, got.Signals, serverSignalsText(r.Body))
		}
		if plain := plan[i-i%len(shapes)]; r.Body != plain.Body {
			t.Errorf("%s: block %d:\nserver %q\nPlain  %q", r.Case, i, r.Body, plain.Body)
		}
	}
	t.Logf("%d blocks compared", len(plan))
}

// The generated Go of package kvshapes is what the generator writes now.
func TestKVShapesCurrent(t *testing.T) {
	dir, _ := filepath.Abs("view/kvshapes")
	files, warnings, err := templgen.New().Package(dir)
	if err != nil || len(warnings) > 0 {
		t.Fatalf("%v %v", err, warnings)
	}
	for name, want := range files {
		have, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(have, want) {
			t.Errorf("view/kvshapes/%s is stale (%v): run templstack generate internal/coherence/blocks/view/kvshapes", name, err)
		}
	}
}
