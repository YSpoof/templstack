package pages_test

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/coherence/payload"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/templgen"
	"github.com/yspoof/templstack/ui"
)

//go:embed driver.js
var driver string

// paths are the case pages, with hostile and edge parameters.
var paths = []string{
	"/", "/state", "/blocks", "/components", "/resources", "/procedures",
	"/params/plain/0", "/params/a%26b%3Cc%3E/7/x/y%26z", "/params/%C3%A9%F0%9F%98%80/-3/one",
	"/params/javascript:alert(1)/9223372036854775807/a/b/c",
	// An optional string: absent, present, escaped, non-ASCII, a scheme
	// and dots (optional.templ).
	"/optional", "/optional/en", "/optional/a%3Cb%3E%26%22'%3F%23%25%2B%20", "/optional/caf%C3%A9%F0%9F%98%80",
	"/optional/javascript:alert(1)", "/optional/...",
	"/reads", "/readsbranch", "/readsrow", "/readshandler", "/readseffect", "/readsdependent", "/readsstate", "/others",
	"/statements", "/formats", "/head", "/headtitle",
	"/children", "/refs", "/spreads", "/streams",
	"/query", "/query?q=go+lang&n=7&f=-0.25&on=true&all", "/query?q=%C3%A9t%C3%A9&n=9223372036854775807&f=1e400&on=1&all=",
	"/query?q=a;b&n=1&n=2&f=NaN&on=TRUE", "/query?%EF%BB%BFq=x&q=%3Cb%3E%26%22&n=%ZZ&n=-3&all&all", "/storage", "/islands",
	// Page signals written where they are used: absent, present, escaped,
	// a default read from another key, a value not of the type
	// (inlinequery.templ).
	"/inlinequery", "/inlinequery?page=7&q=%3Cb%3E%26%22&all&base=5", "/inlinequery?page=x&from=9&base=4&all=",
	"/inlinequery?inner=3&chosen=-2&tab=2&rows=3", "/inlinequery?outer=8&inner=x&tab=1&rows=-1",
	// Islands of a shard another package of the module exports, its
	// name and option words read from that package, an argument a
	// signal's value and one the query's q: absent, present, escaped
	// (foreignislands.templ).
	"/foreignislands", "/foreignislands?q=go", "/foreignislands?q=%3Cb%3E%26%22%C3%A9",
	// A shard of a package behind guarded's middleware, placed from
	// behind it (guarded/inside.templ).
	"/guarded/inside",
	"/forms", "/raw",
	// Structured data: a data block a resource returns whole, with hostile
	// data (structureddata.templ).
	"/structureddata",
	// Failed submissions: the page shown again with the errors and the
	// texts sent, of the form, of an instance, and after ui.Again.
	"POST /forms?_form=pages.profile Name=&Age=x&Agree=true&Tags=a&Tags=b%26c&Role=boss&Secret=hunter2&Items.0.Title=%3Cb%3E&Items.1.Title=two",
	"POST /forms?q=1&_form=pages.profile&_key=x+y Name=&Role=user",
	"POST /forms?_form=pages.profile Name=&Role=gold",
	"POST /forms?_form=pages.again Count=7&Agree=true&Picks=1&Note=%22n%22",
	// Optional values: a form's choices that must be made, given back
	// after a failed submission as nil, false, true and numbers, a
	// resource's result holding them, a State of one (choices.templ).
	"/choices",
	"POST /choices?_form=pages.choices Title=a&News=&Seats=&Rate=&Pin=1234",
	"POST /choices?_form=pages.choices Title=b&News=false&Seats=0&Rate=1.5&Pin=",
	"POST /choices?_form=pages.choices Title=c&News=true&Seats=-1&Rate=0.5",
	// A form a component reads as a handle of its package, shown again.
	"POST /formhandles?_form=pages.profile Name=&Role=user",
	// Fields described by hints (ui.DescribedBy), without and with errors,
	// of the form and of an instance (formhints.templ).
	"/formhints",
	"POST /formhints?_form=pages.profile Name=&Role=boss&Items.0.Title=x&Items.1.Title=y",
	"POST /formhints?_form=pages.profile&_key=h+k Name=&Role=user",
	// What a failed submission gives back in blocks and in texts beside
	// state (failedvalues.templ, failedvalues_test.go).
	"/failedvalues", "/failedvalues?s=!&open=false", "/derivedvalues", "POST /derivedvalues?s=!&_form=pages.entry Name=ann",
	"POST /failedvalues?s=!&_form=pages.entry Name=ann&Seats=x&Secret=hunter2&Lines.0.Title=a&Lines.0.Pin=hunter2",
	// A page that decides from its read that it shows nothing: 404.
	"404 /notfound",
	// A state that only components' arguments read, then one a text shows
	// (argstate.templ).
	"/argstate",
	// A render key: the table lists the region's States, which the view's
	// list equals (keepsites.templ).
	"/keepsites?page=2",
	// Every form of control flow a view runs, each holding States
	// (keepforms.templ, keepsites_test.go keepForms).
	"/keepforms?page=2",
	// The reads of the components a page renders at page level, of its
	// package and another, nested (compreads.templ).
	"/compreads",
	// Files of sets: the addresses the view writes come from its module and
	// exprs.js, which the server writes them into (files.templ).
	"/files",
	// A component that reads another package's exported handle.
	"/foreignhandles",
	// Function values given to a component of another package, with and
	// without URL state.
	"/funcargs", "/funcargs?page=4",
	// A generic field helper over two form types, and the page shown again
	// after a failed submission of each.
	"/genericforms",
	"POST /genericforms?_form=pages.profile Name=&Role=boss",
	"POST /genericforms?_form=pages.plan Plan=x%26y&Seats=2&Code=hunter2",
	// Components that read handles of their packages, and attributes passed
	// on.
	"/formhandles", "/attrargs",
	// A procedure whose declaration reads a shard assigned by a later
	// file's init (latecapture.templ).
	"/latecapture",
	// Field bindings, the leave guard and the triggers on.Leave, on.Flash
	// and on.Failure (markers.templ).
	"/markers",
	// Rows of another package's components: a row inserted before the
	// others, one removed, the rows reordered (rowkeys.templ).
	"/rowkeys", "/rowkeys?n=x+a+b+c", "/rowkeys?n=a+c", "/rowkeys?n=c+a+b", "/rowkeys?n=",
	// Server events by their handles, at page level and in a block
	// (serverevents.templ).
	"/serverevents",
	// Shard handles a view holds; options structs holding components.
	"/shardhandles", "/structs",
	// Stateful siblings in a block, at each step of steps_test.go, and
	// with keys that hold the names of a state's scopes (siblings.templ).
	"/siblings", "/siblings?y=7", "/siblings?a=false&y=7", "/siblings?y=7&editing=5", "/siblings?y=7&editing=5&todo=6&done=5",
	"/siblings?y=7&n=77", "/siblings?a=false&y=7&n=77", "/siblings?todo=a+a%5D%230+ri0b0+i0b0+l0+c0+r&done=a+r+l0",
	// A tagless switch over a State and a followed resource read, at each
	// step of steps_test.go (switches.templ).
	"/switches", "/switches?x=7", "/switches?phase=matched&x=7", "/switches?phase=matched&x=7&y=9", "/switches?phase=idle&x=7&y=9",
	// Controls bound to URL state, the query absent, present, empty and
	// hostile; a search page's shape; storage signals and states from
	// expressions (bindquery.templ).
	"/bindquery", "/bindquery?q=test&t=x&n=7&f=-0.25&on=true&all&size=big", "/bindquery?q=&t=&n=&f=&on=&all=&size=",
	"/bindquery?q=%22%3E%3Cb%3E%26amp;%C3%A9t%C3%A9+a%20b%2B&t=%3C/textarea%3E&size=%22", "/bindquery?q=1&q=2&n=x&f=NaN&size=big&size=small",
	"/bindsearch", "/bindsearch?q=test", "/bindsearch?q=", "/bindsearch?q=%22%3E%3C/input%3E+%26",
	"/bindstorage",
	// Islands behind a hidden attribute that follows state, the tab docs,
	// files, neither and hostile (islandhidden.templ), and the step of
	// steps_test.go.
	"/islandhidden", "/islandhidden?tab=files", "/islandhidden?tab=other", "/islandhidden?tab=%22%3E%3Cb%3E%26+%C3%A9",
	// A derived value over a resource that only a block over state shows,
	// closed and open (derivedhidden.templ).
	"/derivedhidden", "/derivedhidden?shown=true",
	// Values derived from a form and from an instance of it, fresh and
	// after a failed submission of each (derivedforms.templ).
	"/derivedforms",
	"POST /derivedforms?_form=pages.profile Name=&Role=user",
	"POST /derivedforms?_form=pages.profile&_key=x+y Name=&Role=boss",
	// An Effect's value over a read with an argument from state, and a
	// leave guard's condition over a read (effectsreads.templ).
	"/effectsreads",
	// A Memory signal its layout declares too, with a derived label and
	// rows that mark the track that plays (player/tracks.templ).
	"/player/tracks",
	// The same through a handle of another package, which the layout uses
	// too, and a read whose argument is a handle's value
	// (stored/tracks.templ).
	"/stored/tracks",
}

// serverNavigation are the case pages whose views navigate through the
// server: their reads are null; every other page's reads list what the
// server's render read.
var serverNavigation = map[string]bool{
	"/readsbranch": true, "/readsrow": true, "/readsdependent": true, "/readsstate": true,
	"/switches": true, "/switches?x=7": true, "/switches?phase=matched&x=7": true, "/switches?phase=matched&x=7&y=9": true, "/switches?phase=idle&x=7&y=9": true,
}

// page is a case page as the server answered it in development mode: the
// address it was asked at, its table when it carries forms (members d and
// o, which the view's forms read), its render's token, the markup of its page region, member v of its table
// (the view's module, its captures' payload, the region's reads), the
// region's state identities the table and the block comments name, and
// the region's reads, "NAME ARGS", in the server's order (Order) and
// sorted (Sets).
type page struct {
	Path    string         `json:"path"`
	Target  string         `json:"target"`
	Table   string         `json:"table"`
	Token   string         `json:"token"`
	File    string         `json:"file"`
	Payload jsontext.Value `json:"payload"`
	Reads   jsontext.Value `json:"reads"`
	Region  string         `json:"region"`
	// Head is the head region of the page's document, merged; Before and
	// After the two parts of its frame document's, null for a page whose
	// view navigates through the server.
	Head   string   `json:"-"`
	Before *string  `json:"before"`
	After  *string  `json:"after"`
	IDs    []string `json:"-"`
	// Keep is member k of the table, "" without it.
	Keep string `json:"-"`
	// Derived are the identities of the derived values of the page's table.
	Derived []string `json:"-"`
	Order   []string `json:"-"`
	Sets    []string `json:"-"`
}

var (
	regionRe = regexp.MustCompile(`(?s)<!--ts& (\w+) page-->(.*)<!--/ts& (\w+)-->`)
	tableRe  = regexp.MustCompile(`<!--ts= (\w+) (\{.*?\})-->`)
	runtime  = regexp.MustCompile(`/_templstack/runtime-[0-9a-f]+/`)
	endIDs   = regexp.MustCompile(`<!--/ts% \w+ (\[[^\]]*\])-->`)
	refIDs   = regexp.MustCompile(`data-ts-ref="(?:\S+ )?([^" ]+)"`)
	regionID = regexp.MustCompile(`^0:[0-9]+$`)
	headRe   = regexp.MustCompile(`(?s)<!--ts\^ (\w+)-->(.*?)<!--/ts\^ (\w+)-->`)
	splitRe  = regexp.MustCompile(`(?s)<!--ts\^ (\w+)-->(.*?)<!--ts\^ (\w+) page-->(.*?)<!--/ts\^ (\w+)-->`)
	frameRe  = regexp.MustCompile(` data-templstack-frame="([0-9a-f]{32})"`)
)

// frameHead returns the two parts of the head region of the frame
// document the server answers a view navigation to path with: the page
// data request of reads, member v's, from a page of doc's frame.
func frameHead(t *testing.T, h http.Handler, path, doc string, reads [][]jsontext.Value) (before, after string) {
	t.Helper()
	ui.ServerNavigation(false)
	defer ui.ServerNavigation(true)
	frame := frameRe.FindStringSubmatch(doc)
	if frame == nil {
		t.Fatalf("%s: no frame digest", path)
	}
	body := []jsontext.Value{}
	for _, r := range reads {
		pair, err := json.Marshal([]jsontext.Value{r[0], r[1]})
		if err != nil {
			t.Fatal(err)
		}
		body = append(body, pair)
	}
	text, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(text))
	for name, value := range map[string]string{
		"Content-Type": "application/json", "X-Templstack-Request": "1", "Origin": "http://localhost", "Sec-Fetch-Site": "same-origin",
		"X-Templstack-Data": "1", "X-Templstack-Navigate": "1", "X-Templstack-Frame": frame[1], "X-Templstack-Visitor": "",
	} {
		r.Header.Set(name, value)
	}
	r.Host = "localhost"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	m := splitRe.FindStringSubmatch(w.Body.String())
	if w.Code != http.StatusOK || w.Header().Get("X-Templstack-View") != "1" || m == nil {
		t.Fatalf("%s: no frame document with a head region in two parts: %d %v %s", path, w.Code, w.Header(), w.Body)
	}
	return m[2], m[4]
}

// get answers path from h in development mode, from localhost; a path
// "POST TARGET BODY" posts the form BODY to TARGET, URL-encoded, or as
// multipart/form-data when BODY starts with "multipart ", a failed submission
// whose page comes back with 422, never with the password hunter2 that
// BODY sends, in the page or in its table; and "404 PATH" wants that
// status.
func get(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	method, body, want := http.MethodGet, "", http.StatusOK
	if rest, ok := strings.CutPrefix(path, "POST "); ok {
		method, want = http.MethodPost, http.StatusUnprocessableEntity
		path, body, _ = strings.Cut(rest, " ")
	} else if rest, ok := strings.CutPrefix(path, "404 "); ok {
		path, want = rest, http.StatusNotFound
	}
	contentType := "application/x-www-form-urlencoded"
	if rest, ok := strings.CutPrefix(body, "multipart "); ok {
		body, contentType = multipartBody(t, rest)
	}
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if method == http.MethodPost {
		r.Header.Set("Content-Type", contentType)
	}
	r.Host = "localhost"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s: %d %s", path, w.Code, w.Body)
	}
	if strings.Contains(body, "hunter2") && strings.Contains(w.Body.String(), "hunter2") {
		t.Errorf("%s: the page gives the password back: %s", path, w.Body)
	}
	return w.Body.String()
}

// multipartBody returns the URL-encoded values of query as a
// multipart/form-data body, without files, and its content type.
func multipartBody(t *testing.T, query string) (body, contentType string) {
	t.Helper()
	values, err := url.ParseQuery(query)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	w := multipart.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(values)) {
		for _, v := range values[name] {
			if err := w.WriteField(name, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String(), w.FormDataContentType()
}

// target returns the address of path as get requests it.
func target(path string) string {
	if rest, ok := strings.CutPrefix(path, "POST "); ok {
		path, _, _ = strings.Cut(rest, " ")
	}
	return strings.TrimPrefix(path, "404 ")
}

// moduleValue returns X of a module "import * as $ from "./expr.js";
// export default X;", the form of exprs.js and the start of a view's
// module, whose other exports follow; the imports of the builder's modules
// loaded on demand (ui/assets.go builderImports) may stand between, and the
// driver imports those modules itself.
func moduleValue(t *testing.T, text string) string {
	t.Helper()
	body, ok := strings.CutPrefix(text, "import * as $ from \"./expr.js\";\n")
	for ok && strings.HasPrefix(body, "import \"./") {
		_, body, ok = strings.Cut(body, "\n")
	}
	body, ok = strings.CutPrefix(body, "export default ")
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
	codes := map[string]string{} // the code modules views import, by name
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
			K jsontext.Value   `json:"k"`
		}
		if err := json.Unmarshal([]byte(table[2]), &members); err != nil || len(members.V) != 3 {
			t.Fatalf("%s: member v of %s: %v", path, table[2], err)
		}
		p := page{Path: path, Target: target(path), Token: region[1], Payload: members.V[1], Reads: members.V[2], Region: region[2]}
		if strings.Contains(table[2], `"d":`) {
			p.Table = table[2]
		}
		if err := json.Unmarshal(members.V[0], &p.File); err != nil {
			t.Fatal(err)
		}
		p.IDs = serverIDs(t, members.S, region[2])
		p.Keep = string(members.K)
		p.Derived = derivedIDs(members.S)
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
		if m := headRe.FindStringSubmatch(doc); m != nil && !serverNavigation[path] {
			before, after := frameHead(t, h, p.Target, doc, reads)
			p.Head, p.Before, p.After = m[2], &before, &after
		}
		if _, ok := views[p.File]; !ok {
			module := get(t, h, runtime.FindString(doc)+p.File)
			views[p.File], readsOf[p.File] = moduleValue(t, module), moduleReads(t, module)
			// The code module of a directory behind middleware that the
			// view names, which the browser merges into the table before
			// it renders (browser/code.js).
			if m := codeExport.FindStringSubmatch(module); m != nil {
				if _, ok := codes[m[1]]; !ok {
					codes[m[1]] = moduleValue(t, get(t, h, runtime.FindString(doc)+m[1]))
				}
			}
		}
		pages = append(pages, p)
	}
	tables := []string{moduleValue(t, get(t, h, "/_templstack/exprs.js"))}
	for _, name := range slices.Sorted(maps.Keys(codes)) {
		tables = append(tables, codes[name])
	}
	return pages, views, readsOf, "Object.assign({}, " + strings.Join(tables, ", ") + ")"
}

// codeExport matches the code module a view's module names.
var codeExport = regexp.MustCompile(`(?m)^export const code = "(code-[0-9a-f]+\.js)";$`)

// serverIDs returns the State and Ref identities of the page region the
// server wrote, each once, in call order: its table's state entries, its
// blocks' end comments and its refs' attributes. A derived entry,
// [id, "=", ...], is left out, as the view's pageSlots ids leave out its
// Derived calls: they list what a block's end comment lists.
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
		var id, kind string
		if json.Unmarshal(e, &entry) != nil || len(entry) == 0 || json.Unmarshal(entry[0], &id) != nil {
			continue
		}
		if len(entry) > 1 && json.Unmarshal(entry[1], &kind) == nil && kind == "=" {
			continue
		}
		add(id)
	}
	for _, m := range refIDs.FindAllStringSubmatch(region, -1) {
		add(m[1])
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

// sameIDs returns why the identities the view took, view, in call order,
// differ from those the server's region lists, server, or "". Both
// renderers take an identity at each declaration of state (rx State,
// b.state), shown or not; the server's region lists only those something
// shows (a marker's payload, a block's end comment, a ref), so the view's
// list may hold more: each such identity must be one nothing the view
// wrote shows, neither the signals its markers capture, shown, nor its
// markup, html; and every identity the server lists must be among the
// view's. It tests membership only, never the count or the order. A
// counter one apart on either side breaks one of the two; two states that
// took each other's identity break neither, and markerSignals tells them
// apart, marker by marker.
func sameIDs(view, server, shown []string, html string) string {
	for _, id := range server {
		if !slices.Contains(view, id) {
			return id + " is the server's only"
		}
	}
	for _, id := range view {
		if !slices.Contains(server, id) && (slices.Contains(shown, id) || strings.Contains(html, `"`+id+`"`)) {
			return id + " is shown by the view but not listed by the server"
		}
	}
	return ""
}

// ordinal returns N of the region identity "0:N".
func ordinal(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "0:"))
	return n
}

// normalized returns html without what differs by design between the
// server's markup and the view's: markers' payloads, a block's start
// payload and its end comment's identities, a list's start comment and a
// field marker's capture.
func normalized(html string) string {
	return payload.Strip(html, payload.Markers, payload.Blocks, payload.Fields)
}

// result is a view's render in Node: its markup, state identities and
// reads, sorted, and the sets its reads export listed, in order, each
// once, or nil for a view whose reads are null.
type result struct {
	HTML string `json:"html"`
	// Server is the server's page region with the islands set aside as
	// HTML is (browser/blockIsland.js islandsAside).
	Server string   `json:"server"`
	Head   string   `json:"head"`
	IDs    []string `json:"ids"`
	Shown  []string `json:"shown"`
	// Signals are, for each marker of HTML whose payload is @N, in order,
	// the identities of the signals its entry captures, sorted.
	Signals [][]string `json:"signals"`
	Reads   []string   `json:"reads"`
	Listed  *[]string  `json:"listed"`
	// Keep is the view's list of the region's States, as member k writes
	// them (browser/regionState.js viewStates).
	Keep  jsontext.Value `json:"keep"`
	Error string         `json:"error"`
}

// TestPagesCoherence renders every case page on the server in development
// mode and its view in Node with the captures and reads of member v, and
// compares the page region byte for byte, payloads and the content of
// islands, which only the server renders, aside; the document's
// head region with the one the browser merges from the frame document's
// two parts and the view's ui.Head blocks (browser/viewHead.js); then, apart, the
// view's state identities with the region's and its reads with the
// server's; and the reads its module lists before rendering with the
// server's, in order, or null for a page that navigates through the
// server.
func TestPagesCoherence(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	pages, views, reads, exprs := load(t, view.Handler())
	results := runNode(t, pages, views, reads, exprs)
	heads := 0
	for i, p := range pages {
		got := results[i]
		switch {
		case got.Error != "":
			t.Errorf("%s: the view failed: %s", p.Path, got.Error)
			continue
		case normalized(got.HTML) != normalized(got.Server):
			t.Errorf("%s:\nserver %q\nview   %q", p.Path, normalized(got.Server), normalized(got.HTML))
		}
		if p.Before != nil {
			heads++
		}
		if p.Before != nil && got.Head != p.Head {
			t.Errorf("%s: head region:\nserver %q\nview   %q", p.Path, p.Head, got.Head)
		}
		if p.Keep != "" && p.Keep != string(got.Keep) {
			t.Errorf("%s: the region's States: view %s, server %s", p.Path, got.Keep, p.Keep)
		}
		if why := sameIDs(got.IDs, p.IDs, got.Shown, got.HTML); why != "" {
			t.Errorf("%s: identities: view %v, server %v: %s", p.Path, got.IDs, p.IDs, why)
		}
		if server, err := markerSignals(got.Server, p.Derived); err != nil || !reflect.DeepEqual(server, got.Signals) {
			t.Errorf("%s: the signals of each marker, in order: view %v, server %v (%v)", p.Path, got.Signals, server, err)
		}
		if !slices.Equal(got.Reads, p.Sets) {
			t.Errorf("%s: reads: view %v, server %v", p.Path, got.Reads, p.Sets)
		}
		switch {
		case got.Listed == nil != serverNavigation[p.Path]:
			t.Errorf("%s: reads export %v, server navigation %v", p.Path, got.Listed, serverNavigation[p.Path])
		case got.Listed != nil && !slices.Equal(*got.Listed, p.Order):
			t.Errorf("%s: reads export lists %v, server %v", p.Path, *got.Listed, p.Order)
		}
	}
	t.Logf("%d pages compared, %d with their head regions", len(pages), heads)
}

// The generated Go of the cases is what the generator writes now.
func TestPagesCasesCurrent(t *testing.T) {
	dir, _ := filepath.Abs("view")
	files, _, err := templgen.New().RootPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		have, err := os.ReadFile(filepath.Join("view", name))
		if err != nil || !bytes.Equal(have, want) {
			t.Errorf("view/%s is stale (%v): run templstack generate internal/coherence/pages/view", name, err)
		}
	}
}

// A page that calls a component of another file whose body the browser
// cannot render has no view: its table has no member v, and the server
// renders it.
func TestPagesWithoutView(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	doc := get(t, view.Handler(), "/otherstops")
	if !regionRe.MatchString(doc) {
		t.Fatalf("no page region in %s", doc)
	}
	for _, m := range tableRe.FindAllStringSubmatch(doc, -1) {
		if strings.Contains(m[2], `"v":`) {
			t.Errorf("/otherstops has a view: %s", m[2])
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
	for name, file := range map[string]string{"expr": "expr.js", "render": "blockRender.js", "island": "blockIsland.js", "wire": "wire.js", "wireValues": "wireValues.js", "reactive": "reactive.js", "resource": "resource.js", "head": "viewHead.js",
		"forms": "formRender.js", "table": "signalTable.js", "dom": "test/fakeDom.mjs"} {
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
