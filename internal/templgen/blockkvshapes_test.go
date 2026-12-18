package templgen

import (
	"path/filepath"
	"regexp"
	"testing"
)

// templ.KV and templ.Classes written with explicit type arguments or through
// a dot import of templ build the block as the plain templ.KV(n, on) does:
// the browser's function of each block of testdata/golden/kvshapes is the
// same source, and none of them stops.
func TestBlockKVShapes(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/kvshapes")
	files, warnings, err := New().Package(dir)
	if err != nil || len(warnings) > 0 {
		t.Fatalf("%v %v", err, warnings)
	}
	src := string(files["kvshapes_templ.go"])
	functions := regexp.MustCompile(`(?s)\(c0, c1\) => \(b\) => \{.*?return o;\\n\}`).FindAllString(src, -1)
	if len(functions) != 3 {
		t.Fatalf("%d block functions, want those of Plain, Explicit and Dot:\n%s", len(functions), src)
	}
	for i, name := range []string{"Explicit", "Dot"} {
		if functions[i+1] != functions[0] {
			t.Errorf("the block of %s:\n%s\ndiffers from Plain's:\n%s", name, functions[i+1], functions[0])
		}
	}
	for _, call := range []string{"b.cls([", `\" title=\\\"\"`} {
		if !regexp.MustCompile(regexp.QuoteMeta(call)).MatchString(functions[0]) {
			t.Errorf("no %s in the block's function:\n%s", call, functions[0])
		}
	}
}
