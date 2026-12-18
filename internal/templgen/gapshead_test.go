package templgen

import (
	"cmp"
	"strings"
	"testing"
)

// gapStops generates the package in dir with every stop collected and
// returns, by the page's name in that package, its verdict's stop and the
// classes of its stops (pagestops.go).
func gapStops(t *testing.T, dir string) (stops map[string]string, classes map[string][]string) {
	t.Helper()
	g := New()
	g.CollectStops()
	if _, _, err := g.Package(dir); err != nil {
		t.Fatal(err)
	}
	stops, classes = map[string]string{}, map[string][]string{}
	for component, v := range g.Verdicts() {
		name := component[strings.LastIndexByte(component, '.')+1:]
		stops[name] = v.Stop
		for _, s := range g.Stops(component) {
			classes[name] = append(classes[name], s.Class)
		}
	}
	return stops, classes
}

// The head digest's conditions at generation: each element of ui.Head's
// children the server refuses at render because it counts toward the
// digest stops the page's view with that reason, class headChild, and each
// it accepts builds one (ui/pageheadtwin_test.go TestPageHeadDigestTwin,
// the same cases by name). HeadEntity is the one difference, on the safe
// side: the server decodes the reference and accepts the meta, the view
// stops (stopHeadEntity), so the page is rendered by the server alone.
func TestHeadDigestAgrees(t *testing.T) {
	stops, classes := gapStops(t, "testdata/gapshead")
	const counts = ", which counts toward the head digest, so pages would load as documents; put it in the layout's head"
	const dataBlock = ", a data block; put it in the page's body: a head that differs from page to page makes every navigation a document load"
	want := map[string]string{
		"PreloadStyle":       `calls ui.Head with <link rel="preload">` + counts + " (at head.templ:10:3)",
		"PreloadStyleSpaced": `calls ui.Head with <link rel="preload">` + counts + " (at head.templ:19:3)",
		"LinkOnload":         `calls ui.Head with <link rel="icon">` + counts + " (at head.templ:28:3)",
		"LinkOnloadCapitals": `calls ui.Head with <link rel="icon">` + counts + " (at head.templ:37:3)",
		"MetaViewport":       `calls ui.Head with <meta name="viewport">` + counts + " (at head.templ:46:3)",
		"MetaThemeProperty":  `calls ui.Head with <meta property="theme-color">` + counts + " (at head.templ:56:3)",
		"MetaCharset":        "calls ui.Head with <meta> without name, property or itemprop" + counts + " (at head.templ:65:3)",
		"MetaContentOnly":    "calls ui.Head with <meta> without name, property or itemprop" + counts + " (at head.templ:74:3)",
		"MetaItemprop":       "",
		"PreloadScript":      "",
		"MetaDescribedTwice": "",
		"HeadEntityContent":  "",
		// The stops of what ui.Head's children may not hold besides.
		"HeadText":        "calls ui.Head with text; it may hold only title, meta and link elements (at children.templ:16:3)",
		"HeadString":      "calls ui.Head with text; it may hold only title, meta and link elements (at children.templ:25:5)",
		"HeadCall":        "calls ui.Head with @headTitle among its children; write the head elements themselves (at children.templ:34:4)",
		"HeadSpread":      "calls ui.Head with a spread of attributes among its children; write the head elements themselves (at children.templ:44:3)",
		"HeadConditional": "calls ui.Head with a conditional attribute among its children; write the head elements themselves (at children.templ:54:3)",
		"HeadEntity":      "calls ui.Head with <meta name> whose name holds a character reference: write the character itself (at children.templ:68:3)",
		// A data block, structured data, belongs in the page's body; any
		// other script keeps the stop of a script element.
		"HeadDataBlock":       `calls ui.Head with <script type="application/ld+json">` + dataBlock + " (at children.templ:87:3)",
		"HeadDataBlockSpaced": `calls ui.Head with <script type="application/json">` + dataBlock + " (at children.templ:97:3)",
		"HeadScript":          "writes a <script> element (at children.templ:106:3)",
	}
	wantClass := map[string]string{"HeadScript": "script"}
	if len(stops) != len(want) {
		t.Errorf("%d pages, want %d", len(stops), len(want))
	}
	for name, stop := range want {
		got, ok := stops[name]
		switch {
		case !ok:
			t.Errorf("%s: no verdict", name)
		case got != stop:
			t.Errorf("%s: stop %q\nwant %q", name, got, stop)
		case stop == "" && len(classes[name]) != 0:
			t.Errorf("%s: stops %v", name, classes[name])
		case stop != "" && (len(classes[name]) != 1 || classes[name][0] != cmp.Or(wantClass[name], "headChild")):
			t.Errorf("%s: classes %v, want [%s]", name, classes[name], cmp.Or(wantClass[name], "headChild"))
		}
	}
}
