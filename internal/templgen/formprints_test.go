package templgen

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// fingerprintMap returns the entries of the map literal that follows call(
// in src, after skip maps: RegisterForms's only map, or RegisterUses's
// fingerprints, its second.
func fingerprintMap(t *testing.T, src, call string, skip int) map[string]string {
	t.Helper()
	_, rest, ok := strings.Cut(src, call+"(")
	if !ok {
		t.Fatalf("no %s in\n%s", call, src)
	}
	maps := regexp.MustCompile(`map\[[a-z]+\][a-z\[\]]+\{((?:[^{}]|\{[^{}]*\})*)\}`).FindAllStringSubmatch(rest, skip+1)
	if len(maps) <= skip {
		t.Fatalf("%s has no map %d", call, skip)
	}
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`"([^"]+)":\s*"([^"]+)"`).FindAllStringSubmatch(maps[skip][1], -1) {
		out[m[1]] = m[2]
	}
	return out
}

// refused returns the components of other packages that the start-up check
// of RegisterUses refuses: those whose fingerprint in uses differs from the
// one in forms, or that forms lacks.
func refused(forms, uses map[string]string) []string {
	var out []string
	for key, print := range uses {
		if strings.Contains(key, ".") && forms[key] != print {
			out = append(out, key[strings.LastIndex(key, "/")+1:])
		}
	}
	slices.Sort(out)
	return out
}

// TestFormPrints copies the packages of testdata/foreign, generates both,
// then changes kit.templ and generates kit alone, as a run over kit only
// does: page's copied forms are checked at start-up against the
// fingerprints kit's templstack_forms_templ.go registers. A markup change
// of kit.Badge, whose form page's block copied, is refused; a change of
// kit.PersonName, whose form only a stopped block copied, and of kit.Greet,
// which has no form, is not; everything generated again passes.
func TestFormPrints(t *testing.T) {
	const root = "testdata/tmpformprints"
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	copyPkg := func(name string, edit func(string) string) {
		t.Helper()
		for _, file := range []string{name + ".templ", map[string]string{"kit": "kit.go", "page": "data.go"}[name]} {
			src, err := os.ReadFile(filepath.Join(foreignDir, name, file))
			if err != nil {
				t.Fatal(err)
			}
			text := strings.ReplaceAll(string(src), "testdata/foreign/", "testdata/tmpformprints/")
			if strings.HasSuffix(file, ".templ") {
				text = edit(text)
			}
			if err := os.MkdirAll(filepath.Join(root, name), 0o777); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, name, file), []byte(text), 0o666); err != nil {
				t.Fatal(err)
			}
		}
	}
	same := func(s string) string { return s }
	copyPkg("kit", same)
	copyPkg("page", same)
	files, _ := generateIn(t, NewRun(), root+"/kit", root+"/page")
	uses := fingerprintMap(t, string(files["page_templ.go"]), "RegisterUses", 1)
	kit, _, err := NewRun().Package(root + "/kit")
	if err != nil {
		t.Fatal(err)
	}
	forms := fingerprintMap(t, string(kit[FormsFile]), "RegisterForms", 0)
	if got := refused(forms, uses); len(got) > 0 {
		t.Errorf("everything generated: refused %v", got)
	}
	for _, c := range []struct {
		name, from, to string
		want           []string
	}{
		{"copied markup", `<b class="badge">{ s }</b>`, `<b class="badge new">{ s }</b>`, []string{"kit.Badge"}},
		{"copied by a stopped block", `templ PersonName(p Person) {
	<b>{ p.Name }</b>`, `templ PersonName(p Person) {
	<em>{ p.Name }</em>`, nil},
		{"no form", `<p>{ viewer(ctx) }</p>`, `<p class="x">{ viewer(ctx) }</p>`, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			copyPkg("kit", func(s string) string {
				if !strings.Contains(s, c.from) {
					t.Fatalf("kit.templ has no %q", c.from)
				}
				return strings.Replace(s, c.from, c.to, 1)
			})
			kit, _, err := NewRun().Package(root + "/kit")
			if err != nil {
				t.Fatal(err)
			}
			if got := refused(fingerprintMap(t, string(kit[FormsFile]), "RegisterForms", 0), uses); !slices.Equal(got, c.want) {
				t.Errorf("kit alone generated again: refused %v, want %v", got, c.want)
			}
		})
	}
}
