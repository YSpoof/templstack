package blocks_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view/hostile"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/templgen"
	"github.com/yspoof/templstack/ui"
)

// hostileKeys are row keys from data: what ends an attribute or a string,
// the separator and the prefixes of the browser's slots (blockRender.js
// blockState), an empty key, a key twice.
var hostileKeys = [][]string{
	nil, {"a"}, {`"`, `'`, `\`, "</li>", "a\x00b0", "a", "r", "", " ", "0", "b0", "#0", "a#0", hostile.Hostile}, {"a", "a"},
}

// TestHostileCoherence renders the hostile cases (view/hostile): constant
// text, comments, names, attribute values and Go constants that would end a
// JavaScript string, a template literal, a comment or a script element;
// locals named as JavaScript's reserved words; every spelling of a URL
// attribute; row keys from data. The table of the cases is JavaScript the
// browser parses (the driver evaluates it), and each block's markup is the
// server's, byte for byte.
func TestHostileCoherence(t *testing.T) {
	cases := map[string][]templ.Component{"Static": {hostile.Static()}}
	for i, s := range append(texts, hostile.Hostile) {
		cases["Constants"] = append(cases["Constants"], hostile.Constants(s))
		cases["Contexts"] = append(cases["Contexts"], hostile.Contexts(s, ints[i%len(ints)]))
		cases["Names"] = append(cases["Names"], hostile.Names(s))
	}
	for _, keys := range hostileKeys {
		cases["Keys"] = append(cases["Keys"], hostile.Keys(keys))
		cases["RowsInChildren"] = append(cases["RowsInChildren"], hostile.RowsInChildren(keys))
	}
	var plan []region
	for name, list := range cases {
		for _, c := range list {
			ctx := ui.NewContext(context.Background())
			var b bytes.Buffer
			if err := c.Render(ctx, &b); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			found := regions(t, name, b.String(), render.From(ctx).Token())
			if len(found) != 1 {
				t.Fatalf("%s: %d blocks in %s", name, len(found), b.String())
			}
			plan = append(plan, found...)
		}
	}
	failures := 0
	for i, got := range runNode(t, plan) {
		r := plan[i]
		switch {
		case got.Error != "":
			t.Errorf("%s: block %s failed in the browser: %s", r.Case, r.Ref, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%s: block %s:\nserver  %q\nbrowser %q", r.Case, r.Ref, normalized(r.Body), normalized(got.HTML))
		case !signalsMatch(r.Body, got.Signals):
			t.Errorf("%s: block %s: the signals of its markers: browser %s, server %s", r.Case, r.Ref, got.Signals, serverSignalsText(r.Body))
		default:
			continue
		}
		if failures++; failures > 20 {
			t.Fatal("too many failures")
		}
	}
	t.Logf("%d blocks compared", len(plan))
}

// The hostile cases all build: none is rendered once by the server, which
// would compare nothing.
func TestHostileCasesBuildAndAreCurrent(t *testing.T) {
	dir, _ := filepath.Abs("view/hostile")
	files, warnings, err := templgen.New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Errorf("view/hostile: %v", w)
	}
	for name, want := range files {
		have, err := os.ReadFile(filepath.Join("view/hostile", name))
		if err != nil || !bytes.Equal(have, want) {
			t.Errorf("view/hostile/%s is stale (%v): run templstack generate internal/coherence/blocks/view/hostile", name, err)
		}
	}
	// The table is served as a module of its own; its text is ASCII, so no
	// character of a template ends a line or a string of it.
	for name, source := range files {
		if !strings.HasSuffix(name, "_templ.go") {
			continue
		}
		for _, line := range strings.Split(string(source), "\n") {
			if !strings.Contains(line, "RegisterScript(") {
				continue
			}
			for _, r := range line {
				if r < 0x20 && r != '\t' || r >= 0x7f {
					t.Fatalf("view/hostile/%s: the table holds %U outside a string escape", name, r)
				}
			}
		}
	}
}
