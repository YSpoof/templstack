package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPageSpeaksTheCookiesLanguage renders the page with and without the
// choice: the html element's lang, the title and the texts follow it, and
// a value that names no language reads as English.
func TestPageSpeaksTheCookiesLanguage(t *testing.T) {
	for _, c := range []struct {
		cookie string
		want   []string
	}{
		{"", []string{`<html lang="en">`, "<title>Your profile</title>", "Hello, !", `<button class="en" disabled`}},
		{"__Host-lang=pt", []string{`<html lang="pt">`, "<title>Seu perfil</title>", "Olá, !", `<button class="pt" disabled`}},
		{"__Host-lang=xx", []string{`<html lang="en">`, "<title>Your profile</title>"}},
	} {
		cookie, want := c.cookie, c.want
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		if cookie != "" {
			request.Header.Set("Cookie", cookie)
		}
		answer := uitest.New(t, Handler()).Do(request)
		page := answer.Clean()
		for _, w := range want {
			if answer.Status != http.StatusOK || !strings.Contains(page, w) {
				t.Errorf("Cookie %q: %d, the page lacks %s:\n%s", cookie, answer.Status, w, page)
			}
		}
	}
}

// TestSetLanguage calls the procedure as the browser does: a language the
// page speaks sets the cookie and asks the browser to refresh the page;
// another changes nothing.
func TestSetLanguage(t *testing.T) {
	c := uitest.New(t, Handler())
	if answer := c.Call(setLanguage, "pt"); !answer.RefreshesPage() || c.Cookie("lang") != "pt" {
		t.Errorf("pt: refreshes the page %v, cookie %q", answer.RefreshesPage(), c.Cookie("lang"))
	}
	if page := c.Get("/").Clean(); !strings.Contains(page, `<html lang="pt">`) {
		t.Errorf("the next render is not in Portuguese:\n%s", page)
	}
	if answer := c.Call(setLanguage, "xx"); answer.RefreshesPage() || c.Cookie("lang") != "pt" {
		t.Errorf("xx: refreshes the page %v, cookie %q", answer.RefreshesPage(), c.Cookie("lang"))
	}
}

// TestRemoveFirst removes the tasks one by one: each answer refreshes the
// page, which lists the rest, each box with the id of its task.
func TestRemoveFirst(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, want := range [][]string{{"task-2", "task-3"}, {"task-3"}, {}, {}} {
		if answer := c.Call(removeFirst); !answer.RefreshesPage() {
			t.Fatalf("the answer does not refresh the page")
		}
		page := c.Get("/").Clean()
		for _, id := range []string{"task-1", "task-2", "task-3"} {
			if strings.Contains(page, `id="`+id+`"`) != slices.Contains(want, id) {
				t.Errorf("after a removal the page should list %v:\n%s", want, page)
			}
		}
	}
}

// TestSaveNoteBoundsTheNote: the note comes from the visitor and goes into a
// cookie, which has a size limit ui.SetCookie enforces by panicking: a note
// longer than maxNote is refused by the procedure, a 200 that changes
// nothing, never a 500.
func TestSaveNoteBoundsTheNote(t *testing.T) {
	c := uitest.New(t, Handler())
	if answer := c.Call(saveNote, "buy tea"); answer.Status != http.StatusOK || !answer.RefreshesPage() || c.Cookie("note") != "buy tea" {
		t.Fatalf("a short note: %d, refreshes the page %v, cookie %q", answer.Status, answer.RefreshesPage(), c.Cookie("note"))
	}
	for _, long := range []string{strings.Repeat("a", maxNote+1), strings.Repeat("a", 5000), strings.Repeat("é", maxNote+1)} {
		if answer := c.Call(saveNote, long); answer.Status != http.StatusOK || answer.RefreshesPage() || c.Cookie("note") != "buy tea" {
			t.Errorf("a note of %d bytes: %d, refreshes the page %v, cookie of %d bytes", len(long), answer.Status, answer.RefreshesPage(), len(c.Cookie("note")))
		}
	}
}
