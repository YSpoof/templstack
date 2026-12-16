package main

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

var inboxGeneration = regexp.MustCompile(` live\.inbox 1 live=([0-9]+) `)

// generationOf returns the inbox's generation on the page c gets now.
func generationOf(t *testing.T, c *uitest.Client) string {
	t.Helper()
	found := inboxGeneration.FindStringSubmatch(c.Get("/inbox").Body)
	if found == nil {
		t.Fatal("the page carries no generation of live.inbox")
	}
	return found[1]
}

// TestInbox: the form signs in, and its answer tells the page to make its
// live connection again; a message for ann moves the inbox's generation on
// ann's pages only, so only they render it again, and ann's shows it.
func TestInbox(t *testing.T) {
	known(t)
	ann, bob, nobody := uitest.New(t, Handler()), uitest.New(t, Handler()), uitest.New(t, Handler())
	for account, c := range map[string]*uitest.Client{"ann": ann, "bob": bob} {
		answer := c.Submit("/inbox", signIn, url.Values{"Account": {account}}, uitest.InPlace())
		if answer.Redirect() != "/inbox" || answer.Header.Get("X-Templstack-Live") != "reconnect" {
			t.Fatalf("sign in as %s: %d %v", account, answer.Status, answer.Header)
		}
	}
	if answer := nobody.Get("/inbox"); answer.Status != http.StatusOK || !strings.Contains(answer.Clean(), "Sign in to see an inbox.") {
		t.Errorf("a page of no one: %d\n%s", answer.Status, answer.Clean())
	}
	before := map[*uitest.Client]string{ann: generationOf(t, ann), bob: generationOf(t, bob), nobody: generationOf(t, nobody)}
	received := messages("ann")
	if answer := ann.Call(send, "ann"); uitest.Value[string](answer) != "" {
		t.Fatalf("send: %q", answer.Body)
	}
	if generationOf(t, ann) == before[ann] {
		t.Error("ann's inbox did not move")
	}
	if generationOf(t, bob) != before[bob] || generationOf(t, nobody) != before[nobody] {
		t.Error("the inbox of bob, or of no one, moved")
	}
	want := "ann: " + strconv.Itoa(received+1) + " messages"
	if page := ann.Get("/inbox").Clean(); !strings.Contains(page, want) {
		t.Errorf("ann's page lacks %q:\n%s", want, page)
	}
	if answer := ann.Submit("/inbox", signIn, url.Values{"Account": {"eve"}}); answer.Status != http.StatusUnprocessableEntity {
		t.Errorf("an unknown account: %d", answer.Status)
	}
}
