package templgen

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The package othercomponents of testdata/golden calls components of other
// files of the package from blocks and from a page's view.

var (
	// tableRefs matches the references into tables, whose keys follow the
	// file names.
	tableRefs = regexp.MustCompile(`([0-9a-f]{8})\.([0-9]+)`)
	// stateSites matches the sites of State calls, which follow the
	// package's import path, so its directory (statekeys.go seedSite).
	stateSites = regexp.MustCompile(`[0-9a-f]{8}:([0-9]+)`)
	// registrations matches the key and the source of a table, or of a
	// view, as the file's init registers it.
	registrations = regexp.MustCompile(`templstackui\.Register(Script|View)\(("[^"]*"), ("(?:[^"\\]|\\.)*")`)
	// preamble matches a template's package clause and imports.
	preamble = regexp.MustCompile(`(?s)^package \w+\n\n(?:import (?:\([^)]*\)|[^\n]*)\n)?`)
)

// tableKey returns the key of the table the generated file src registers,
// or "".
func tableKey(src []byte) string {
	for _, m := range registrations.FindAllSubmatch(src, -1) {
		if string(m[1]) == "Script" {
			return strings.Trim(string(m[2]), `"`)
		}
	}
	return ""
}

// registered returns the sources the generated file src registers, each
// reference KEY.N into a table written KEY.(N+shift[KEY]); a key that
// shift lacks is written KEY. A State's site HASH:N is written SITE:N.
func registered(src []byte, shift map[string]int) []string {
	var out []string
	for _, m := range registrations.FindAllSubmatch(src, -1) {
		out = append(out, tableRefs.ReplaceAllStringFunc(stateSites.ReplaceAllString(string(m[3]), "SITE:$1"), func(ref string) string {
			key, n, _ := strings.Cut(ref, ".")
			i, _ := strconv.Atoi(n)
			return "KEY." + strconv.Itoa(i+shift[key])
		}))
	}
	return out
}

// copyPackage writes the files of othercomponents into a new directory
// under testdata, each renamed by rename, or dropped when it returns "",
// plus the extra files; it returns the directory's absolute path.
func copyPackage(t *testing.T, rename func(string) string, extra map[string]string) string {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "tmpothercomponents")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for _, name := range []string{"people.go", "list.templ", "rows.templ", "label.templ"} {
		if rename(name) == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join("testdata/golden/othercomponents", name))
		if err != nil {
			t.Fatal(err)
		}
		extra[rename(name)] = string(data)
	}
	for name, data := range extra {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	abs, _ := filepath.Abs(dir)
	return abs
}

// A block or a view builds a component of another file as if it were in
// its own file: with every template in one file, the file's table is the
// tables of rows.templ and list.templ joined, the markers first, and the
// view the same, references aside.
func TestOtherFileAsOneFile(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/othercomponents")
	split, _, err := New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	body.WriteString("package othercomponents\n\nimport (\n\t\"github.com/yspoof/templstack/on\"\n\t. \"github.com/yspoof/templstack/rx\"\n)\n")
	for _, name := range []string{"list.templ", "rows.templ", "label.templ"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		body.WriteString(preamble.ReplaceAllString(string(data), "\n"))
	}
	one := copyPackage(t, func(name string) string {
		if name == "people.go" {
			return name
		}
		return ""
	}, map[string]string{"all.templ": body.String()})
	merged, _, err := New().Package(one)
	if err != nil {
		t.Fatal(err)
	}
	// In one file the table holds the two markers of row first, then what
	// list.templ's table holds.
	shift := map[string]int{tableKey(split["list_templ.go"]): 2}
	list, rows, all := registered(split["list_templ.go"], shift), registered(split["rows_templ.go"], nil), registered(merged["all_templ.go"], nil)
	if len(list) != 2 || len(rows) != 1 || len(all) != 2 {
		t.Fatalf("registered sources: list %d, rows %d, all %d", len(list), len(rows), len(all))
	}
	// The tables as Go strings: "[A, B]" and "[C, D]" joined are
	// "[C, D, A, B]".
	joined := rows[0][:len(rows[0])-2] + ", " + list[0][2:]
	if all[0] != joined {
		t.Errorf("the table of one file:\n%s\ndiffers from the tables of rows.templ and list.templ joined:\n%s", all[0], joined)
	}
	if all[1] != list[1] {
		t.Errorf("the view of one file:\n%s\ndiffers from the view of list.templ:\n%s", all[1], list[1])
	}
}

// The order in which the files of a package are rewritten changes
// nothing: list.templ renamed to sort last gives the same tables and view.
func TestOtherFileOrder(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/othercomponents")
	first, warns, err := New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	last := copyPackage(t, func(name string) string {
		if name == "list.templ" {
			return "zlist.templ"
		}
		return name
	}, map[string]string{})
	again, againWarns, err := New().Package(last)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"list_templ.go": "zlist_templ.go", "rows_templ.go": "rows_templ.go", "label_templ.go": "label_templ.go"} {
		if a, b := registered(first[name], nil), registered(again[want], nil); strings.Join(a, "\n") != strings.Join(b, "\n") {
			t.Errorf("%s, rewritten first and last:\n%s\n%s", name, a, b)
		}
	}
	if len(warns) != len(againWarns) {
		t.Errorf("warnings: %v, then %v", warns, againWarns)
	}
	for i := range warns {
		if w, a := warns[i].Msg, againWarns[i].Msg; strings.ReplaceAll(a, "zlist.templ", "list.templ") != w {
			t.Errorf("warning %q, then %q", w, a)
		}
	}
}
