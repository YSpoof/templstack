// Package freshload is the route tree of fresh_e2e_test.go: pages written
// as an application writes them, with URL state read in markup and in
// statements, a paginated list, filters, a wizard and forms that redirect.
// The data are in-memory slices.
package freshload

import (
	"strconv"
	"strings"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// names are the recipes the list pages through.
var names = strings.Fields(`apple-pie banana-bread carrot-cake date-loaf eclair fig-tart ginger-snap
honey-cake ice-cream jam-roll key-lime-pie lemon-tart mango-mousse nut-brittle oat-cookie
pear-crumble quince-jelly rice-pudding scone toffee upside-down-cake vanilla-slice waffle
yogurt-cake zucchini-bread`)

// perPage is how many recipes a page of the list shows: five pages in all.
const perPage = 5

// Listed is a page of the recipes that contain Q.
type Listed struct {
	Rows  []string
	Q     string
	Page  int
	Pages int
}

// recipes finds the recipes that contain q and returns the page-th page;
// it clamps page itself, since a resource never sees the page's URL.
var recipes = ui.NewResource2("freshload.recipes", func(cx *ui.Cx, q string, page int) (Listed, error) {
	var all []string
	for _, n := range names {
		if strings.Contains(n, strings.ToLower(q)) {
			all = append(all, n)
		}
	}
	pages := max(1, (len(all)+perPage-1)/perPage)
	page = min(max(page, 1), pages)
	return Listed{Rows: all[min((page-1)*perPage, len(all)):min(page*perPage, len(all))], Q: q, Page: page, Pages: pages}, nil
})

// Step is what a step of the wizard shows.
type Step struct {
	Heading string
	Body    string
}

// wizardStep returns step n of the wizard, the first for a number out of
// range.
func wizardStep(n int) Step {
	switch n {
	case 2:
		return Step{Heading: "Address", Body: "Where the parcel goes."}
	case 3:
		return Step{Heading: "Confirm", Body: "Check and send."}
	}
	return Step{Heading: "Name", Body: "Who you are."}
}

// Draft is the stored draft the edit page shows and its save form sends.
type Draft struct {
	Title   string
	Version int
}

// Touch is what the touch form sends.
type Touch struct {
	Why string
}

// stored is the draft, a stand-in for a database.
var stored struct {
	sync.Mutex
	draft Draft
}

// resetDraft sets the draft back to its first version.
func resetDraft() {
	stored.Lock()
	defer stored.Unlock()
	stored.draft = Draft{Title: "First", Version: 1}
}

func init() { resetDraft() }

// draft reads the stored draft.
var draft = ui.NewResource0("freshload.draft", func(cx *ui.Cx) (Draft, error) {
	stored.Lock()
	defer stored.Unlock()
	return stored.draft, nil
})

// save stores the title as a new version, sets a flash and redirects to
// the page with saved=1.
var save = ui.NewForm("freshload.save", func(cx *ui.Cx, in Draft) error {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return ui.Invalid("Title", "is required")
	}
	stored.Lock()
	stored.draft = Draft{Title: title, Version: stored.draft.Version + 1}
	version := stored.draft.Version
	stored.Unlock()
	ui.Flash(cx, "success", "Saved version "+strconv.Itoa(version))
	cx.Redirect("/edit?saved=1")
	return nil
})

// touch makes a new version of the same title, sets a flash and redirects
// to /edit?saved=1, the address it is submitted from in the test.
var touch = ui.NewForm("freshload.touch", func(cx *ui.Cx, in Touch) error {
	stored.Lock()
	stored.draft.Version++
	version := stored.draft.Version
	stored.Unlock()
	ui.Flash(cx, "info", "Touched version "+strconv.Itoa(version))
	cx.Redirect("/edit?saved=1")
	return nil
})

// docKind is the kind of the document id: a note for an odd id, a list
// for an even one.
func docKind(id int) string {
	if id%2 == 0 {
		return "list"
	}
	return "note"
}

// shelfRows are the three rows of a page of the shelf.
func shelfRows(page int) []string {
	return []string{"shelf" + strconv.Itoa(page) + "a", "shelf" + strconv.Itoa(page) + "b", "shelf" + strconv.Itoa(page) + "c"}
}

// DetailDoc is a document of the detail page.
type DetailDoc struct {
	Title  string
	Pinned bool
}

// detailDoc is the document id: pinned for an odd id.
func detailDoc(id int) DetailDoc {
	return DetailDoc{Title: "Document " + strconv.Itoa(id), Pinned: id%2 == 1}
}
