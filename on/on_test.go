package on_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/templgen"
	"github.com/yspoof/templstack/on"
)

// TestGeneratedFileIsCurrent requires events_gen.go to be what the event
// table gives: run go generate ./on after changing the table.
func TestGeneratedFileIsCurrent(t *testing.T) {
	got, err := os.ReadFile("events_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, templgen.OnSource()) {
		t.Error("events_gen.go is not current: run go generate ./on")
	}
}

func TestUnrewrittenFails(t *testing.T) {
	for name, a := range map[string]func() any{
		"on.Click":      func() any { return on.Click(func() {}).Items() },
		"on.Event":      func() any { return on.Event("my-event", func() {}).Items() },
		"on.Window":     func() any { return on.Window(on.KeyDown(func() {})).Items() },
		"on.Document":   func() any { return on.Document(on.VisibilityChange(func() {})).Items() },
		"on.PopState":   func() any { return on.PopState(func() {}).Items() },
		"on.Visible":    func() any { return on.Visible(func() {}).Items() },
		"on.SizeChange": func() any { return on.SizeChange(func(int, int) {}).Items() },
		"on.Interval":   func() any { return on.Interval(time.Second, func() {}).Items() },
		"on.Leave":      func() any { return on.Leave(func() {}).Items() },
		"on.Mount":      func() any { return on.Mount(func() {}).Items() },
		"on.Flash":      func() any { return on.Flash(func(on.FlashMessage) {}).Items() },
		"on.Failure":    func() any { return on.Failure(func(on.RequestFailure) {}).Items() },
	} {
		func() {
			defer func() {
				msg, _ := recover().(string)
				if !strings.HasPrefix(msg, name+":") || !strings.Contains(msg, "templstack generate") {
					t.Errorf("%s: panic %q", name, msg)
				}
			}()
			a()
		}()
	}
}

// notEvents are the exported functions of package on that bind no event of
// the tables: custom events, the wrappers, the options and the triggers.
var notEvents = []string{"Event", "Window", "Document", "Debounce", "Throttle", "Keys", "Visible", "SizeChange", "Interval", "Leave", "Mount", "Flash", "Failure"}

// TestExportedFunctionsAreTheTable parses the package's source: its
// exported functions are Event, Window and Document plus one per entry of
// the event tables, and none stands for a name outside the tables or an
// event without a handler form. The tables are read from the generator's
// own source, where each entry is {"name", "GoName"} or, for the window and
// the document, {"name", "GoName", target}.
func TestExportedFunctionsAreTheTable(t *testing.T) {
	table, err := os.ReadFile("../internal/templgen/events.go")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{} // Go name -> event
	read := func(start string, entry *regexp.Regexp) int {
		from := bytes.Index(table, []byte(start))
		if from < 0 {
			t.Fatalf("no %s", start)
		}
		end := bytes.Index(table[from:], []byte("\n}\n"))
		found := entry.FindAllSubmatch(table[from:from+end], -1)
		for _, m := range found {
			want[string(m[2])] = string(m[1])
		}
		return len(found)
	}
	elements := read("var events = []event{", regexp.MustCompile(`\{"([a-z]+)", "([A-Za-z]+)"\}`))
	pages := read("var pageEvents = []pageEvent{", regexp.MustCompile(`\{"([a-z]+)", "([A-Za-z]+)", on(?:Window|Document)\}`))
	if elements < 100 || pages < 15 {
		t.Fatalf("read %d element and %d window or document entries", elements, pages)
	}

	files, _ := filepath.Glob("*.go")
	fset := token.NewFileSet()
	got := map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				got[fn.Name.Name] = true
			}
		}
	}
	for name := range got {
		if _, inTable := want[name]; !inTable && !slices.Contains(notEvents, name) {
			t.Errorf("on.%s is not in the event tables", name)
		}
	}
	for name := range want {
		if !got[name] {
			t.Errorf("the tables have %s but package on has no function for it", name)
		}
	}
	for _, name := range []string{"PopState", "HashChange", "Storage", "Message", "Online", "Unload", "VisibilityChange", "Window", "Document"} {
		if !got[name] {
			t.Errorf("on.%s is missing", name)
		}
	}
	for _, name := range []string{"BeforeUnload", "DOMContentLoaded", "DomContentLoaded", "ReadyStateChange", "Clik"} {
		if got[name] {
			t.Errorf("on.%s exists", name)
		}
	}
}
