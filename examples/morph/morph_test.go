package main

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui/uitest"
)

// rowKeys finds the keys of the rows of a page or an answer, in order. The
// keys are framework attributes, so they are read from Body, not Clean.
var rowKeys = regexp.MustCompile(`<li data-templstack-key="([^"]*)">[^<]*<input class="note" placeholder="Note"></li>`)

func keysOf(page string) []string {
	var keys []string
	for _, found := range rowKeys.FindAllStringSubmatch(page, -1) {
		keys = append(keys, found[1])
	}
	return keys
}

// TestPage renders the page: the shard holds the search field and the keyed
// rows, and takes the query and the two row signals as its arguments.
func TestPage(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	page := answer.Body
	query, version, flag := rendertest.Signal("0:0", "t", ""), rendertest.Signal("0:1", "i", "0"), rendertest.Signal("0:2", "b", false)
	want := `morph.rows 0.1 [` + query.Marker() + `,` + version.Marker() + `,` + flag.Marker() + `]-->` +
		`<input type="search" class="query" placeholder="Filter the rows" value="" data-ts-model=`
	if answer.Status != http.StatusOK || !strings.Contains(page, want) {
		t.Errorf("status %d; the page lacks %s:\n%s", answer.Status, want, page)
	}
	if keys := keysOf(page); !slices.Equal(keys, []string{"apple", "bread", "cheese", "dates", "eggs", "flour"}) {
		t.Errorf("the page's rows: %q", keys)
	}
}

// TestRenderAgain asks for the shard as the browser does: filtered, with
// rows added at the top, reversed. The field is part of every answer, so the
// browser can compare it with the one on the page and keep it.
func TestRenderAgain(t *testing.T) {
	c := uitest.New(t, Handler())
	placed := c.Get("/").Shard(rows, 1)
	for _, tc := range []struct {
		query   string
		added   int
		reverse bool
		want    []string
	}{
		{"ea", 0, false, []string{"bread"}},
		{"", 2, false, []string{"new2", "new1", "apple", "bread", "cheese", "dates", "eggs", "flour"}},
		{"NEW", 2, true, []string{"new1", "new2"}},
	} {
		answer := c.Refresh(placed, tc.query, tc.added, tc.reverse)
		if keys := keysOf(answer.Body); answer.Status != http.StatusOK || !slices.Equal(keys, tc.want) {
			t.Errorf("%q %d %v: status %d, rows %q, want %q", tc.query, tc.added, tc.reverse, answer.Status, keys, tc.want)
		}
		if !strings.Contains(answer.Body, `<input type="search" class="query"`) {
			t.Errorf("%q %d %v: the field is not in the shard:\n%s", tc.query, tc.added, tc.reverse, answer.Body)
		}
	}
}

// TestAddedRowsClamped: the number of added rows comes from the browser and
// is kept between 0 and maxAdded.
func TestAddedRowsClamped(t *testing.T) {
	for added, want := range map[int]int{-3: 6, 0: 6, 2: 8, maxAdded: 6 + maxAdded, 1 << 40: 6 + maxAdded} {
		if got := len(rowsFor(added, false)); got != want {
			t.Errorf("rowsFor(%d): %d rows, want %d", added, got, want)
		}
	}
}
