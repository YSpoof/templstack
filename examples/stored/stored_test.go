package main

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPages checks what the server renders: the initial state of every
// heart, whose entries carry the storage binding, a seen mark under a key
// computed per card, and the favourites grid
// deferred, so the browser's request brings the stored ids.
func TestPages(t *testing.T) {
	c := uitest.New(t, Handler())
	home := c.Get("/")
	page := html.UnescapeString(home.Body)
	for _, want := range []string{`["l","favorites"]`, `[0,"b",false,["t","stored:tipClosed"]]`, `"b",false,["t","stored:seen:p6"]]`, `aria-pressed="false"`} {
		if home.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("GET /: status %d, lacks %s:\n%s", home.Status, want, page)
		}
	}
	if n := strings.Count(page, `class="heart"`); n != 7 {
		t.Errorf("GET /: %d hearts in the initial state, want 7", n)
	}
	favorites := html.UnescapeString(c.Get("/favorites").Body)
	for _, want := range []string{`stored.grid 0.1 defer`, `class="loading"`} {
		if !strings.Contains(favorites, want) {
			t.Errorf("GET /favorites lacks %s:\n%s", want, favorites)
		}
	}
}

// TestTabs checks what the server renders of what the tabs share: the note's
// initial value and no lead, each entry with its binding.
func TestTabs(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/tabs")
	page := html.UnescapeString(answer.Body)
	for _, want := range []string{`["b","stored:note"]`, `"b",false,["e","stored:sync"]]`, `value="Hello"`, `Another tab leads`} {
		if answer.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("GET /tabs: status %d, lacks %s:\n%s", answer.Status, want, page)
		}
	}
	if strings.Contains(page, `class="work"`) {
		t.Errorf("GET /tabs: the server renders the leading tab's part:\n%s", page)
	}
}

// TestGrid asks for the grid as the browser does, with the stored ids: an
// unknown one is ignored, the order is the catalogue's.
func TestGrid(t *testing.T) {
	c := uitest.New(t, Handler())
	request := httptest.NewRequest(http.MethodPost, "/_templstack/shard/stored.grid", strings.NewReader(`{"instance":"1","args":[[0,"[t]",["p2","zz","p1"]]],"signals":{}}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Templstack-Request", "1")
	answer := c.Do(request)
	if answer.Status != http.StatusOK || !strings.Contains(answer.Body, `data-id="p1">Kettle`) || strings.Index(answer.Body, "Kettle") > strings.Index(answer.Body, "Teapot") {
		t.Errorf("status %d, body:\n%s", answer.Status, answer.Body)
	}
}

// TestSync sends ids as the button does; they are the visitor's input.
func TestSync(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, tc := range []struct {
		ids  []string
		want string
	}{
		{[]string{"p1", "p1", "zz"}, "Saved 1 favourites."},
		{make([]string, 101), "Too many favourites."},
	} {
		answer := c.Call(syncFavorites, tc.ids)
		if got := uitest.Value[string](answer); answer.Status != http.StatusOK || got != tc.want {
			t.Errorf("%d ids: %d %s, want %s", len(tc.ids), answer.Status, got, tc.want)
		}
	}
}
