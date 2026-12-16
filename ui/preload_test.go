package ui

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// importForm finds, in a test's own reading, a relative specifier after
// `from` or inside `import(`.
var importForm = regexp.MustCompile(`(?:\bfrom\s*|\bimport\(\s*)["']\./([^"']+)["']`)

// bfs walks the test's own reading of files from runtime.js, breadth-first,
// as the spec defines the start-up graph.
func bfs(files map[string]*asset) []string {
	edges := func(name string) (static, dynamic []string) {
		file := files[name]
		if file == nil {
			return nil, nil
		}
		for line := range strings.SplitSeq(string(file.body), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			for _, m := range importForm.FindAllStringSubmatch(line, -1) {
				if strings.Contains(m[0], "import(") {
					dynamic = append(dynamic, m[1])
				} else {
					static = append(static, m[1])
				}
			}
		}
		return static, dynamic
	}
	seen := map[string]bool{"runtime.js": true}
	var order []string
	walk := func(queue []string) {
		for ; len(queue) > 0; queue = queue[1:] {
			if seen[queue[0]] {
				continue
			}
			seen[queue[0]] = true
			order = append(order, queue[0])
			static, _ := edges(queue[0])
			queue = append(queue, static...)
		}
	}
	static, dynamic := edges("runtime.js")
	walk(static)
	walk(slices.DeleteFunc(dynamic, func(name string) bool {
		return slices.Contains([]string{"dev.js", "workerRegister.js", "exprs.js", "pages.js"}, name)
	}))
	return order
}

func TestPreloadList(t *testing.T) {
	got := preloads()
	if want := bfs(staticAssets()); !slices.Equal(got, want) {
		t.Errorf("preloads\n%v\nwant\n%v", got, want)
	}
	// exprs.js and pages.js load under the names the page gives them
	// (generatedNames), which Scripts preloads.
	for _, name := range []string{"runtime.js", "dev.js", "debug.js", "workerRegister.js", "workerCache.js", "workerRemove.js", "exprs.js", "pages.js"} {
		if slices.Contains(got, name) {
			t.Errorf("preloads hold %s", name)
		}
	}
	for _, name := range []string{"dom.js", "navigate.js"} {
		if !slices.Contains(got, name) {
			t.Errorf("preloads lack %s", name)
		}
	}
}

// The reader finds every import statement a module has: as many as its
// `from "./` and `import("./` outside comments, so an import written
// another way (across lines) cannot drop a link silently.
func TestPreloadReaderFindsEveryImport(t *testing.T) {
	occurrence := regexp.MustCompile(`from\s*"\./|import\("\./`)
	for name, file := range staticAssets() {
		static, dynamic := imports(string(file.body))
		if want := len(occurrence.FindAllString(withoutComments(string(file.body)), -1)); len(static)+len(dynamic) != want {
			t.Errorf("%s: %d imports read, %d in the source", name, len(static)+len(dynamic), want)
		}
	}
}

func TestPreloadFollowsTheFiles(t *testing.T) {
	files := maps.Clone(staticAssets())
	files["bind.js"] = newAsset([]byte("// import { x } from \"./ghost.js\";\n/* export { y } from \"./ghost2.js\"; */\nconst url = \"https://site.test/\"; // from \"./ghost3.js\"\n" + string(files["bind.js"].body)))
	got := startupModules(files)
	for _, ghost := range []string{"ghost.js", "ghost2.js", "ghost3.js"} {
		if slices.Contains(got, ghost) {
			t.Errorf("a comment added %s", ghost)
		}
	}
	files["bind.js"] = newAsset([]byte("import { z } from \"./newModule.js\";\n" + string(files["bind.js"].body)))
	files["newModule.js"] = newAsset([]byte("export const z = 1;\n"))
	if got := startupModules(files); !slices.Contains(got, "newModule.js") {
		t.Errorf("a new import of bind.js is not preloaded: %v", got)
	}
	// An import that spans lines is read too.
	files["bind.js"] = newAsset([]byte("import {\n  w,\n} from \"./wide.js\";\n" + string(files["bind.js"].body)))
	if got := startupModules(files); !slices.Contains(got, "wide.js") {
		t.Errorf("an import across lines is not read: %v", got)
	}
}

// importTable is browser/testdata/imports.json: the relative names each
// embedded module imports, statically and dynamically, in order. The node
// suite (browser/test/imports.test.mjs) reads every module with a tokenizer of
// its own and requires the same table, so a module the regular expressions
// of preload.go misread (an unusual comment, a string holding "from") fails
// a test instead of dropping a preload link. UPDATE_GOLDEN=1 rewrites the
// table from the modules.
type importTable map[string]struct {
	Static  []string `json:"static"`
	Dynamic []string `json:"dynamic"`
}

func TestPreloadImportsTable(t *testing.T) {
	want := importTable{}
	for name, file := range staticAssets() {
		static, dynamic := imports(string(file.body))
		entry := want[name]
		entry.Static, entry.Dynamic = append([]string{}, static...), append([]string{}, dynamic...)
		want[name] = entry
	}
	data, err := os.ReadFile("../browser/testdata/imports.json")
	var got importTable
	if err == nil {
		err = json.Unmarshal(data, &got)
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		body, _ := json.Marshal(want, json.Deterministic(true), jsontext.WithIndentPrefix(""), jsontext.WithIndent("  "))
		if os.Getenv("UPDATE_GOLDEN") == "1" {
			if err := os.WriteFile("../browser/testdata/imports.json", append(body, '\n'), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
		t.Errorf("browser/testdata/imports.json (%v) is not what preload.go reads (UPDATE_GOLDEN=1 rewrites it); it should be:\n%s", err, body)
	}
}
