//go:build e2e

package e2e_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// classKey is the script key of this test's expression table.
const classKey = "e2ec1a55"

// classExpressions is the table: 0 flips the signal, 1 to n are the
// conditions of the toggles, one per name, since an element carries one
// marker per reference.
func classExpressions() string {
	table := `[[(on) => () => { on.set(!on.get()); }, "s"]`
	for range tailwindNames {
		table += `,[(on) => on.get(), "s"]`
	}
	return table + `]`
}

// tailwindNames are toggled in the browser: Tailwind's variants and
// arbitrary values, and one name per character the class-name rule added.
var tailwindNames = append([]string{
	"md:hover:bg-red-500/50", "2xl:flex", "data-[state=open]:block", "bg-[#fff]",
	"w-[calc(100%-1rem)]", "!p-4", "*:p-2", "@md:flex", "[&>p]:mt-2", "1a", "-1a",
}, strings.Split("a! a# a$ a& a( a) a* a+ a, a; a= a> a? a@ a^ a{ a| a} a~", " ")...)

// classMarker writes data-ts-KEY.INDEX="TOKEN KIND NAME PAYLOAD" for this
// test's table.
func classMarker(index, kind, name, payload string) string {
	return ` data-ts-` + classKey + `.` + index + `="` + html.EscapeString(pageToken+" "+kind+" "+name+" "+payload) + `"`
}

func classPage() string {
	toggles := ""
	for i, name := range tailwindNames {
		toggles += classMarker(strconv.Itoa(i+1), "c", name, `[[0,"b",false]]`)
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Classes</title>` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="classes1"></script></head><body>` +
		`<button id="flip"` + classMarker("0", "e", "click", `[[0,"b",false]]`) + `>flip</button>` +
		`<p id="target" class="box"` + toggles + `>target</p>` +
		`<script type="module" src="/e2e/classes.js"></script></body></html>`
}

// classDriver flips the signal twice and writes the class list each time.
const classDriver = `const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
const ready = await e2eReady();
const target = document.querySelector("#target");
const seen = { ready, before: [...target.classList] };
document.querySelector("#flip").click();
await wait(0);
seen.on = [...target.classList];
document.querySelector("#flip").click();
await wait(0);
seen.off = [...target.classList];
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
`

func TestClassNamesInTheBrowser(t *testing.T) {
	gen.RegisterScript(classKey, classExpressions())
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	for path, body := range map[string]string{"/e2e/recorder.js": recorder, "/e2e/classes.js": classDriver} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		})
	}
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(classPage()))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	on := []any{"box"}
	for _, name := range tailwindNames {
		on = append(on, name)
	}
	want := map[string]any{"ready": true, "before": []any{"box"}, "on": on, "off": []any{"box"}}
	for key, value := range want {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
		}
	}
	if errors, _ := seen["errors"].([]any); len(errors) != 0 {
		t.Errorf("console errors: %v (%d names)", errors, len(tailwindNames))
	}
}
