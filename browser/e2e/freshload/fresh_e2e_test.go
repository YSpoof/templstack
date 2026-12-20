//go:build e2e

package freshload

import (
	_ "embed"
	"fmt"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

//go:embed freshloadE2e.js
var freshDriver string

// This test has a package of its own: the tree it serves would make the
// other tests of browser/e2e run in a program with a route tree.

// freshShot is what a visitor sees of a page (freshShot in the driver).
type freshShot struct {
	Address string   `json:"address"`
	Region  string   `json:"region"`
	Title   string   `json:"title"`
	Marks   []string `json:"marks"`
	Fields  []string `json:"fields"`
	Flash   []string `json:"flash"`
	Locals  []string `json:"locals"`
}

// freshStep is one interaction on a page.
type freshStep struct {
	name string
	// act is JavaScript run in the page: a statement.
	act string
	// wait is how the step settles (freshAct in the driver): "event", the
	// next templstack:navigate; "content", a change of the address and of
	// the region's text (back and forward within URL state alone dispatch
	// no event); "local", nothing to wait for. A step that navigates
	// ("event" or "content") is compared with a fresh load of the address
	// it ends at; a local one changes state that no address holds.
	wait string
	// load, when set, is an address the tab loads as a document instead of
	// act: the page then starts from the server's render.
	load string
}

// freshPage is a page of the tree and the interactions made on it after
// arriving by clicks.
type freshPage struct {
	name  string
	link  string // id of the navigation bar's link to the page
	steps []freshStep
	// check, when set, checks the shots of the click path, arrival
	// included, in the order of the steps.
	check func(t *testing.T, shots map[string]freshShot)
}

// click is a step that clicks the element of id and navigates.
func click(name, id string) freshStep {
	return freshStep{name: name, act: `document.getElementById(` + strconv.Quote(id) + `).click()`, wait: "event"}
}

// history is a step that goes back or forward (way) and waits as wait says.
func history(way, wait string) freshStep {
	return freshStep{name: way, act: `history.` + way + `()`, wait: wait}
}

// freshPages is the table: per page, what the click path does.
var freshPages = []freshPage{
	{name: "list", link: "toList", steps: []freshStep{
		{name: "more", act: `document.getElementById("listMore").click()`, wait: "local"},
		{name: "type a list note", act: `freshType("#listNote", "kept")`, wait: "local"},
		{name: "open the panel", act: `document.getElementById("panelToggle").click()`, wait: "local"},
		{name: "expand row 2", act: `document.querySelectorAll("main li button.row")[1].click()`, wait: "local"},
		click("pager 2", "page2"),
		click("pager 3", "page3"),
		history("back", "event"),
		history("forward", "event"),
		{name: "search e", act: `document.querySelector("#search input").value = "e"; document.getElementById("search").requestSubmit()`, wait: "event"},
		click("pager 2 of the search", "page2"),
		{name: "back to the search", act: `history.back()`, wait: "event"},
		// A page the server rendered, a pager link (a region swap), then a
		// write of another key by a bound control: the address keeps the
		// page the region shows.
		{name: "load page 1", load: "/list?page=1"},
		click("pager 2 after the load", "page2"),
		{name: "order Z to A", act: `const s = document.getElementById("sort"); s.value = "za"; s.dispatchEvent(new Event("input", { bubbles: true })); s.dispatchEvent(new Event("change", { bubbles: true }))`, wait: "content"},
	}, check: func(t *testing.T, shots map[string]freshShot) {
		// A navigation that changes a render key keeps the page's State,
		// but a State seeded from a key it changed, read or peeked
		// (docs/urlstate.md, "Render keys"); a load starts them all again.
		kept := func(draft string) []string {
			return []string{"listCount count 1", "listNote kept", strings.TrimSpace("listDraft draft " + draft), strings.TrimSpace("listPicked picked " + draft), "panelOpen panel true"}
		}
		for name, want := range map[string][]string{
			"open the panel": kept(""), "expand row 2": kept(""), "pager 2": kept(""), "pager 3": kept(""), "back": kept(""), "forward": kept(""),
			"search e": kept("e"), "pager 2 of the search": kept("e"), "back to the search": kept("e"),
			"load page 1": {"listCount count 0", "listNote ", "listDraft draft", "listPicked picked", "panelOpen panel false"},
		} {
			if got := shots[name].Locals; !slices.Equal(got, want) {
				t.Errorf("after %s the local state is %q, want %q", name, got, want)
			}
		}
		// A row's open State, in a loop, is never kept: page 2 shows no row
		// open (the fresh load's comparison says the same).
		if got := shots["expand row 2"].Region; strings.Count(got, "open true") != 1 {
			t.Errorf("after expand row 2 the region is %q, want one row open", got)
		}
		if got := shots["pager 2"].Region; strings.Contains(got, "open true") {
			t.Errorf("after pager 2 the region is %q, want no row open", got)
		}
	}},
	{name: "filter", link: "toFilter", steps: []freshStep{
		{name: "type a note", act: `freshType("#note", "kept")`, wait: "local"},
		{name: "more twice", act: `document.getElementById("more").click(); document.getElementById("more").click()`, wait: "local"},
		click("filter sweet", "tagSweet"),
		click("filter salty", "tagSalty"),
		history("back", "content"),
		history("forward", "content"),
		click("filter all", "tagAll"),
	}, check: func(t *testing.T, shots map[string]freshShot) {
		want := []string{"count 2", "note kept"}
		for _, name := range []string{"more twice", "filter sweet", "filter salty", "back", "forward", "filter all"} {
			if got, ok := shots[name]; ok && !slices.Equal(got.Locals, want) {
				t.Errorf("after %s the local state is %q, want %q: a change of URL state alone keeps it", name, got.Locals, want)
			}
		}
	}},
	{name: "wizard", link: "toWizard", steps: []freshStep{
		click("step 2", "step2"),
		click("step 3", "step3"),
		history("back", "event"),
		history("forward", "event"),
		click("step 1", "step1"),
	}},
	{name: "edit", link: "toEdit", steps: []freshStep{
		{name: "type a title", act: `freshType("#save input[name=Title]", "Second")`, wait: "local"},
		{name: "save", act: `document.getElementById("save").requestSubmit()`, wait: "event"},
		{name: "touch, redirected to the same address", act: `document.getElementById("touch").requestSubmit()`, wait: "event"},
		click("edit again", "again"),
		// Back to an entry shown with a flash, then a state entry before a
		// flash and back to it: no flash, as a fresh load shows.
		{name: "back to the touched entry", act: `history.back()`, wait: "content"},
		click("edit again, URL state alone", "again"),
		{name: "touch after the state entry", act: `document.getElementById("touch").requestSubmit()`, wait: "event"},
		{name: "back over the flash", act: `history.back()`, wait: "event"},
	}, check: func(t *testing.T, shots map[string]freshShot) {
		for name, want := range map[string]string{"save": "Saved version 2", "touch, redirected to the same address": "Touched version 3", "touch after the state entry": "Touched version 4"} {
			if got := shots[name].Flash; !slices.Equal(got, []string{want}) {
				t.Errorf("after %s the flash is %q, want one %q", name, got, want)
			}
		}
		for _, name := range []string{"edit again", "back to the touched entry", "edit again, URL state alone", "back over the flash"} {
			if got := shots[name].Flash; len(got) > 0 {
				t.Errorf("after %s the flash is %q, want none, as a fresh load shows", name, got)
			}
		}
	}},
	{name: "docs", link: "toDocs", steps: []freshStep{
		{name: "type a note", act: `freshType("#docNote", "draft")`, wait: "local"},
		click("to the list", "docTwo"),
		{name: "type a search", act: `freshType("#docSearch", "find")`, wait: "local"},
		click("to the note", "docOne"),
		{name: "type a search and a note", act: `freshType("#docSearch", "find"); freshType("#docNote", "mine")`, wait: "local"},
		click("to another note", "docThree"),
	}, check: func(t *testing.T, shots map[string]freshShot) {
		// A value moves only from a State to itself (docs/urlstate.md,
		// "Render keys"): the note under an if before the search never
		// gives its text to the search; the search whose place moved
		// starts again; between two notes the search keeps its text.
		for name, want := range map[string][]string{
			"type a note":              {"docNote draft", "docSearch "},
			"to the list":              {"docSearch ", "docPick "},
			"type a search":            {"docSearch find", "docPick "},
			"to the note":              {"docNote ", "docSearch "},
			"type a search and a note": {"docNote mine", "docSearch find"},
			"to another note":          {"docNote ", "docSearch find"},
		} {
			if got := shots[name].Locals; !slices.Equal(got, want) {
				t.Errorf("after %s the local state is %q, want %q", name, got, want)
			}
		}
	}},
	{name: "shelf", link: "toShelf", steps: []freshStep{
		{name: "type in row 2", act: `freshType("main li:nth-child(2) input.rowNote", "typed")`, wait: "local"},
		click("pager 2", "shelf2"),
		click("pager 1", "shelf1"),
	}, check: func(t *testing.T, shots map[string]freshShot) {
		// A row's note State made by a Go function is never kept: no row
		// shows a note after the pager (the fresh load's comparison says
		// the same).
		if got := shots["type in row 2"].Fields; !slices.Contains(got, "shelf1b typed") {
			t.Errorf("after type in row 2 the fields are %q, want shelf1b typed", got)
		}
		for _, name := range []string{"pager 2", "pager 1"} {
			for _, f := range shots[name].Fields {
				if strings.HasSuffix(f, " typed") {
					t.Errorf("after %s the fields are %q, want every note empty", name, shots[name].Fields)
				}
			}
		}
	}},
	{name: "detail", link: "toDetail", steps: []freshStep{
		{name: "open Details", act: `document.getElementById("toggleDetails").click()`, wait: "local"},
		{name: "type a draft", act: `freshType("#draft", "mine")`, wait: "local"},
		click("to document 2", "detail2"),
		{name: "open Details again", act: `document.getElementById("toggleDetails").click()`, wait: "local"},
		{name: "type a draft again", act: `freshType("#draft", "again")`, wait: "local"},
		click("to document 4", "detail4"),
	}, check: func(t *testing.T, shots map[string]freshShot) {
		// From a pinned document to an unpinned one keeping stops at the
		// pinned panel, the first State that differs: nothing is open and
		// the draft is empty. Between two unpinned documents Details is the
		// same panel and stays open; the Editor, given the document,
		// starts its draft again (docs/urlstate.md, "Render keys").
		for name, want := range map[string][]string{
			"type a draft":       {"openPin Pin false", "openDetails Details true", "openHistory History false", "draft mine"},
			"to document 2":      {"openDetails Details false", "openHistory History false", "draft "},
			"type a draft again": {"openDetails Details true", "openHistory History false", "draft again"},
			"to document 4":      {"openDetails Details true", "openHistory History false", "draft "},
		} {
			if got := shots[name].Locals; !slices.Equal(got, want) {
				t.Errorf("after %s the local state is %q, want %q", name, got, want)
			}
		}
	}},
	{name: "mixed", link: "toMixed", steps: []freshStep{
		click("b", "vB"),
		click("c", "vC"),
		history("back", "event"),
		history("forward", "event"),
		click("a", "vA"),
	}},
}

// arrival is how the click path reaches a page from /: through the
// navigation bar, home again, and the bar once more, since the first
// navigation in place to a page may only load its view module.
func arrival(link string) []freshStep {
	return []freshStep{
		click("arrive", link),
		click("home", "toHome"),
		click("arrive again", link),
	}
}

// TestFreshLoad checks the framework's promise that a navigation in place
// shows what a fresh load of the resulting address shows: for each page of
// the tree a tab arrives by clicks from / and interacts as a visitor does,
// and after each navigation the page's region text, title, current links
// and field values equal those of the address loaded fresh in a tab of its
// own browser context. Both with navigations rendered by the server (the
// default) and by the pages' views (ui.ServerNavigation(false)).
// It checks the feature render.KeepState turns on, off in every release:
// a navigation that changes a render key keeps the page's State.
func TestFreshLoad(t *testing.T) {
	t.Cleanup(render.SwitchKeepState(true))
	freshModes(t, freshPages)
}

// With render.KeepState off, as in every release, a navigation that
// changes a render key keeps nothing: the list's counter and panel, set
// before a pager link, are back at their seeds after it, as a fresh load
// shows them.
func TestFreshLoadKeepStateOff(t *testing.T) {
	t.Cleanup(render.SwitchKeepState(false))
	freshModes(t, []freshPage{{name: "list", link: "toList", steps: []freshStep{
		{name: "more", act: `document.getElementById("listMore").click()`, wait: "local"},
		{name: "open the panel", act: `document.getElementById("panelToggle").click()`, wait: "local"},
		click("pager 2", "page2"),
	}, check: func(t *testing.T, shots map[string]freshShot) {
		for name, want := range map[string][]string{
			"open the panel": {"listCount count 1", "listNote ", "listDraft draft", "listPicked picked", "panelOpen panel true"},
			"pager 2":        {"listCount count 0", "listNote ", "listDraft draft", "listPicked picked", "panelOpen panel false"},
		} {
			if got := shots[name].Locals; !slices.Equal(got, want) {
				t.Errorf("after %s the local state is %q, want %q", name, got, want)
			}
		}
	}}})
}

// freshModes runs the click path of each of pages, with navigations
// rendered by the server and by the pages' views.
func freshModes(t *testing.T, pages []freshPage) {
	for _, mode := range []struct {
		name   string
		server bool
	}{{"server", true}, {"views", false}} {
		t.Run(mode.name, func(t *testing.T) {
			ui.ServerNavigation(mode.server)
			defer ui.ServerNavigation(true)
			resetDraft()
			srv := httptest.NewServer(Handler())
			defer srv.Close()
			b := startBrowser(t, 80*time.Second)
			fresh := b.isolated(t)
			for _, page := range pages {
				t.Run(page.name, func(t *testing.T) {
					clicks := b.open(t, "", freshDriver)
					defer clicks.close(t)
					clicks.load(t, srv.URL, "/")
					shots := map[string]freshShot{}
					var path []string
					for _, step := range append(arrival(page.link), page.steps...) {
						path = append(path, step.name)
						// A step that ended the test (a navigation that did
						// not come) leaves the next steps nothing to do.
						ran := false
						t.Run(step.name, func(t *testing.T) {
							freshRun(t, b, clicks, fresh, srv.URL, step, strings.Join(path, " → "), func(shot freshShot) {
								shots[step.name], ran = shot, true
							})
						})
						if !ran {
							break
						}
					}
					var errors []string
					if err := clicks.evaluate(t, `freshErrors`, &errors); err != nil || len(errors) > 0 {
						t.Errorf("errors in the page: %q %v", errors, err)
					}
					if page.check != nil {
						page.check(t, shots)
					}
				})
			}
		})
	}
}

// freshRun runs step in the clicking tab and, for a step that navigates,
// compares the page with a fresh load of its address in a new tab of the
// isolated browser context. path names the steps so far, for the report;
// ran gets the clicking tab's shot once the step ran, whatever the
// comparison gives.
func freshRun(t *testing.T, b *browser, clicks *tab, isolated, base string, step freshStep, path string, ran func(freshShot)) {
	t.Helper()
	how := "document"
	if step.load != "" {
		clicks.load(t, base, step.load)
	} else if err := clicks.evaluate(t, `freshAct(`+strconv.Quote(step.name)+`, `+strconv.Quote(step.wait)+`, () => { `+step.act+` })`, &how); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	var shot freshShot
	if err := clicks.evaluate(t, `freshShot()`, &shot); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	ran(shot)
	if step.wait == "local" {
		return
	}
	loaded := b.open(t, isolated, freshDriver)
	defer loaded.close(t)
	loaded.load(t, base, shot.Address)
	var want freshShot
	if err := loaded.evaluate(t, `freshShot()`, &want); err != nil {
		t.Fatalf("%s: fresh load of %s: %v", path, shot.Address, err)
	}
	if diff := freshDiff(shot, want); diff != "" {
		t.Errorf("%s (%s), at %s, differs from its fresh load:\n%s", path, how, shot.Address, diff)
	}
}

// freshDiff describes what of got, the click path's shot, differs from
// want, the fresh load's: the region's text, the title, the current links
// and the fields; "" when they agree.
func freshDiff(got, want freshShot) string {
	var b strings.Builder
	for _, part := range []struct {
		name      string
		got, want any
	}{
		{"region", got.Region, want.Region},
		{"title", got.Title, want.Title},
		{"current links", got.Marks, want.Marks},
		{"fields", got.Fields, want.Fields},
	} {
		if !reflect.DeepEqual(part.got, part.want) {
			fmt.Fprintf(&b, "  %s: click path %q\n  %s  fresh load %q\n", part.name, part.got, strings.Repeat(" ", len(part.name)), part.want)
		}
	}
	return b.String()
}
