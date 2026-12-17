package pages_test

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/templgen"
)

//go:embed driver.js
var driver string

// paths are the case pages, with hostile and edge parameters.
var paths = []string{
	"/", "/state", "/blocks", "/components", "/resources", "/procedures",
	"/params/plain/0", "/params/a%26b%3Cc%3E/7/x/y%26z", "/params/%C3%A9%F0%9F%98%80/-3/one",
	"/params/javascript:alert(1)/9223372036854775807/a/b/c",
	"/reads", "/readsbranch", "/readsrow", "/readshandler", "/readseffect", "/readsdependent", "/readsstate",
}

// serverNavigation are the case pages whose views navigate through the
// server: their reads are null; every other page's reads list what the
// server's render read.
var serverNavigation = map[string]bool{
	"/readsbranch": true, "/readsrow": true, "/readsdependent": true, "/readsstate": true,
}

// boundReads are the sets the server reads while rendering a case page
// and its view only once the page is bound: an Effect's value, which the
// view's render does not evaluate. Its reads export lists them, so that
// a navigation's answer carries them.
var boundReads = map[string][]string{"/readseffect": {"pages.count []"}}

// page is a case page as the server answered it in development mode: its
// render's token, the markup of its page region, member v of its table
// (the view's module, its captures' payload, the region's reads), the
// region's state identities the table and the block comments name, and
// the region's reads, "NAME ARGS", in the server's order (Order) and
// sorted (Sets).
type page struct {
	Path    string         `json:"path"`
	Token   string         `json:"token"`
	File    string         `json:"file"`
	Payload jsontext.Value `json:"payload"`
	Reads   jsontext.Value `json:"reads"`
	Region  string         `json:"-"`
	IDs     []string       `json:"-"`
	Order   []string       `json:"-"`
	Sets    []string       `json:"-"`
}

var (
	regionRe = regexp.MustCompile(`(?s)<!--ts& (\w+) page-->(.*)<!--/ts& (\w+)-->`)
	tableRe  = regexp.MustCompile(`<!--ts= (\w+) (\{.*?\})-->`)
	runtime  = regexp.MustCompile(`/_templstack/runtime-[0-9a-f]+/`)
	endIDs   = regexp.MustCompile(`<!--/ts% \w+ (\[[^\]]*\])-->`)
	regionID = regexp.MustCompile(`^0:[0-9]+$`)
)

// get answers path from h in development mode, from localhost.
func get(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.Host = "localhost"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.String()
}

// moduleValue returns X of a module "import * as $ from "./expr.js";
// export default X;", the form of exprs.js and the start of a view's
// module, whose other exports follow.
func moduleValue(t *testing.T, text string) string {
	t.Helper()
	body, ok := strings.CutPrefix(text, "import * as $ from \"./expr.js\";\nexport default ")
	if !ok {
		t.Fatalf("not a module of the expected form: %.80q", text)
	}
	body, _, _ = strings.Cut(body, ";\nexport const handles = ")
	return strings.TrimSuffix(body, ";\n")
}

// moduleReads returns R of a view's module, whose last export is
// "export const reads = R;".
func moduleReads(t *testing.T, text string) string {
	t.Helper()
	_, reads, ok := strings.Cut(text, ";\nexport const reads = ")
	if !ok || !strings.HasSuffix(reads, ";\n") {
		t.Fatalf("a view's module without reads: %q", text)
	}
	return strings.TrimSuffix(reads, ";\n")
}

// load answers every case page and reads what the comparison needs: the
// pages, each view's default export and reads by module name, and the
// expression tables.
func load(t *testing.T, h http.Handler) (pages []page, views, readsOf map[string]string, exprs string) {
	t.Helper()
	views, readsOf = map[string]string{}, map[string]string{}
	for _, path := range paths {
		doc := get(t, h, path)
		region := regionRe.FindStringSubmatch(doc)
		var table []string
		for _, m := range tableRe.FindAllStringSubmatch(doc, -1) {
			if strings.Contains(m[2], `"v":`) {
				table = m
			}
		}
		if region == nil || table == nil || region[1] != region[3] {
			t.Fatalf("%s: no region or table in %s", path, doc)
		}
		var members struct {
			S []jsontext.Value `json:"s"`
			V []jsontext.Value `json:"v"`
		}
		if err := json.Unmarshal([]byte(table[2]), &members); err != nil || len(members.V) != 3 {
			t.Fatalf("%s: member v of %s: %v", path, table[2], err)
		}
		p := page{Path: path, Token: region[1], Payload: members.V[1], Reads: members.V[2], Region: region[2]}
		if err := json.Unmarshal(members.V[0], &p.File); err != nil {
			t.Fatal(err)
		}
		p.IDs = serverIDs(t, members.S, region[2])
		var reads [][]jsontext.Value
		if err := json.Unmarshal(p.Reads, &reads); err != nil {
			t.Fatal(err)
		}
		for _, r := range reads {
			// The arguments as JSON.stringify writes them: the server
			// escapes what HTML would read.
			var name string
			var args any
			if err := json.Unmarshal(r[0], &name); err != nil || json.Unmarshal(r[1], &args) != nil {
				t.Fatalf("%s: read %s", path, r)
			}
			text, err := json.Marshal(args)
			if err != nil {
				t.Fatal(err)
			}
			p.Order = append(p.Order, name+" "+string(text))
		}
		p.Sets = slices.Sorted(slices.Values(p.Order))
		if _, ok := views[p.File]; !ok {
			module := get(t, h, runtime.FindString(doc)+p.File)
			views[p.File], readsOf[p.File] = moduleValue(t, module), moduleReads(t, module)
		}
		pages = append(pages, p)
	}
	return pages, views, readsOf, moduleValue(t, get(t, h, "/_templstack/exprs.js"))
}

// serverIDs returns the state identities of the page region the server
// wrote: its table's entries and its blocks' end comments, each once, in
// order.
func serverIDs(t *testing.T, entries []jsontext.Value, region string) []string {
	t.Helper()
	var ids []string
	add := func(id string) {
		if regionID.MatchString(id) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, e := range entries {
		var entry []jsontext.Value
		var id string
		if json.Unmarshal(e, &entry) == nil && len(entry) > 0 && json.Unmarshal(entry[0], &id) == nil {
			add(id)
		}
	}
	for _, m := range endIDs.FindAllStringSubmatch(region, -1) {
		var list []string
		if err := json.Unmarshal([]byte(m[1]), &list); err != nil {
			t.Fatal(err)
		}
		for _, id := range list {
			add(id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int { return cmp.Compare(ordinal(a), ordinal(b)) })
	return ids
}

// ordinal returns N of the region identity "0:N".
func ordinal(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "0:"))
	return n
}

// payloads matches what differs by design between the server's markup and
// the view's: markers' payloads (JSON on the server, @N in the browser), a
// block's start payload and its end comment's identities, and a list's
// start comment.
var payloads = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`<!--ts\$ ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts$ $1 $2 P-->"},
	{regexp.MustCompile(`<!--ts! ([^ ]+) ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts! $1 $2 $3 P-->"},
	{regexp.MustCompile(`<!--ts% ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts% $1 $2 P-->"},
	{regexp.MustCompile(`<!--/ts% ([^ ]+?)(?: [^>]*)?-->`), "<!--/ts% $1-->"},
	{regexp.MustCompile(`<!--ts%r ([^ ]+) [^>]*-->`), "<!--ts%r $1 -->"},
	{regexp.MustCompile(`(data-ts-[0-9a-f]+\.[0-9]+="[^ "]+ [^ "]+ [^ "]+) [^"]*"`), `$1 P"`},
	{regexp.MustCompile(`(data-ts-model="[^ "]+) [^"]*?((?: (?:lazy|debounce:[0-9]+))?)"`), `$1 P$2"`},
}

func normalized(html string) string {
	for _, p := range payloads {
		html = p.re.ReplaceAllString(html, p.with)
	}
	return html
}

// result is a view's render in Node: its markup, state identities and
// reads, sorted, and the sets its reads export listed, in order, each
// once, or nil for a view whose reads are null.
type result struct {
	HTML   string    `json:"html"`
	IDs    []string  `json:"ids"`
	Reads  []string  `json:"reads"`
	Listed *[]string `json:"listed"`
	Error  string    `json:"error"`
}

// TestPagesCoherence renders every case page on the server in development
// mode and its view in Node with the captures and reads of member v, and
// compares the page region byte for byte, payloads aside; then, apart, the
// view's state identities with the region's and its reads with the
// server's; and the reads its module lists before rendering with the
// server's, in order, or null for a page that navigates through the
// server.
func TestPagesCoherence(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	pages, views, reads, exprs := load(t, view.Handler())
	results := runNode(t, pages, views, reads, exprs)
	for i, p := range pages {
		got := results[i]
		switch {
		case got.Error != "":
			t.Errorf("%s: the view failed: %s", p.Path, got.Error)
			continue
		case normalized(got.HTML) != normalized(p.Region):
			t.Errorf("%s:\nserver %q\nview   %q", p.Path, normalized(p.Region), normalized(got.HTML))
		}
		if !slices.Equal(got.IDs, p.IDs) {
			t.Errorf("%s: identities: view %v, server %v", p.Path, got.IDs, p.IDs)
		}
		if rendered := slices.Sorted(slices.Values(append(got.Reads, boundReads[p.Path]...))); !slices.Equal(rendered, p.Sets) {
			t.Errorf("%s: reads: view %v, server %v", p.Path, got.Reads, p.Sets)
		}
		switch {
		case got.Listed == nil != serverNavigation[p.Path]:
			t.Errorf("%s: reads export %v, server navigation %v", p.Path, got.Listed, serverNavigation[p.Path])
		case got.Listed != nil && !slices.Equal(*got.Listed, p.Order):
			t.Errorf("%s: reads export lists %v, server %v", p.Path, *got.Listed, p.Order)
		}
	}
	t.Logf("%d pages compared", len(pages))
}

// The generated Go of the cases is what the generator writes now.
func TestPagesCasesCurrent(t *testing.T) {
	dir, _ := filepath.Abs("view")
	files, _, err := templgen.New().RootPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"state_templ.go", "blocks_templ.go", "components_templ.go", "resources_templ.go", "procedures_templ.go", "reads_templ.go",
		"readsbranch_templ.go", "readsrow_templ.go", "readshandler_templ.go", "readseffect_templ.go", "readsdependent_templ.go", "readsstate_templ.go", "routes_templstack.go"} {
		have, err := os.ReadFile(filepath.Join("view", name))
		if err != nil || !bytes.Equal(have, files[name]) {
			t.Errorf("view/%s is stale (%v): run templstack generate internal/coherence/pages/view", name, err)
		}
	}
}

// templ's version pins the builder's rules: an upgrade must run this suite
// on purpose.
func TestTemplVersion(t *testing.T) {
	if v := templ.Version(); v != "v0.3.1118" {
		t.Fatalf("templ changed from v0.3.1118 to %s: check the page builder's rules", v)
	}
}

// runNode runs the driver for pages and returns one result per page.
func runNode(t *testing.T, pages []page, views, reads map[string]string, exprs string) []result {
	t.Helper()
	urls := map[string]string{}
	for name, file := range map[string]string{"expr": "expr.js", "render": "blockRender.js", "wire": "wire.js", "reactive": "reactive.js", "resource": "resource.js"} {
		abs, _ := filepath.Abs(filepath.Join("../../../browser", file))
		urls[name] = (&url.URL{Scheme: "file", Path: abs}).String()
	}
	planJSON, err := json.Marshal(pages)
	if err != nil {
		t.Fatal(err)
	}
	urlsJSON, _ := json.Marshal(urls)
	var b strings.Builder
	b.WriteString("const urls = " + string(urlsJSON) + ";\nconst $ = await import(urls.expr);\nconst exprs = " + exprs + ";\nconst views = {\n")
	for _, file := range slices.Sorted(maps.Keys(views)) {
		quoted, _ := json.Marshal(file)
		b.WriteString(string(quoted) + ": " + views[file] + ",\n")
	}
	b.WriteString("};\nconst readsOf = {\n")
	for _, file := range slices.Sorted(maps.Keys(reads)) {
		quoted, _ := json.Marshal(file)
		b.WriteString(string(quoted) + ": " + reads[file] + ",\n")
	}
	b.WriteString("};\nconst plan = " + string(planJSON) + ";\n" + driver)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is not installed; the coherence suite needs it and never skips: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(b.String())
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("node failed: %v\n%s", err, stderr.String())
	}
	var results []result
	for line := range strings.Lines(stdout.String()) {
		var r result
		if err := json.Unmarshal([]byte(line), &r, jsontext.AllowInvalidUTF8(true)); err != nil {
			t.Fatalf("decoding %.200q: %v", line, err)
		}
		results = append(results, r)
	}
	if len(results) != len(pages) {
		t.Fatalf("%d results for %d pages:\n%s", len(results), len(pages), stderr.String())
	}
	return results
}
