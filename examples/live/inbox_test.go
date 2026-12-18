package main

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

var inboxGeneration = regexp.MustCompile(` live\.inbox 0\.1 live=([0-9]+) `)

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

// TestInboxToast: the inbox page listens to the server event arrived; a
// message for ann reaches ann's live connection only, as a toast's text.
func TestInboxToast(t *testing.T) {
	known(t)
	ann, bob := uitest.New(t, Handler()), uitest.New(t, Handler())
	for account, c := range map[string]*uitest.Client{"ann": ann, "bob": bob} {
		c.Submit("/inbox", signIn, url.Values{"Account": {account}}, uitest.InPlace())
	}
	annLive, bobLive := ann.Live(ann.Get("/inbox")), bob.Live(bob.Get("/inbox"))
	if !slices.Equal(annLive.Events(), []string{"live:arrived"}) || !slices.Equal(annLive.Shards(), []string{"live.inbox"}) {
		t.Fatalf("kept %q and %q", annLive.Shards(), annLive.Events())
	}
	emits := uitest.RecordEmits(t)
	uitest.Value[string](bob.Call(send, "ann"))
	if got := emits.Taken(); len(got) != 1 || got[0] != (uitest.ServerEvent{Name: "live:arrived", Audience: "ann", Detail: "A message for ann arrived."}) {
		t.Errorf("emitted %+v", got)
	}
	// Two sources, in either order: the rate rule may hold the refresh.
	frames := []uitest.LiveFrame{annLive.Next(), annLive.Next()}
	slices.SortFunc(frames, func(a, b uitest.LiveFrame) int { return strings.Compare(a.Kind, b.Kind) })
	want := []uitest.LiveFrame{{Kind: "event", Name: "live:arrived", Detail: "A message for ann arrived."}, {Kind: "refresh", Name: "live.inbox"}}
	if !slices.Equal(frames, want) {
		t.Errorf("ann's frames %+v", frames)
	}
	bobLive.Close()
}

// TestProgressStream: the inbox's restarting stream rides the page's live
// connection: the job's progress at once, then at each move.
func TestProgressStream(t *testing.T) {
	known(t)
	c := uitest.New(t, Handler())
	live := c.Live(c.Get("/inbox"))
	if a, id := live.Attach(progress); a.Status != http.StatusOK || id != 1 {
		t.Fatalf("attach: %d %d", a.Status, id)
	}
	if f := live.Next(); f.Kind != "attach" {
		t.Fatalf("frame %+v", f)
	}
	_, now := snapshot()
	if f := live.Next(); uitest.LiveValue[int](live, f) != now {
		t.Errorf("first value %+v, want %d", f, now)
	}
	job.Lock()
	job.progress = 35
	job.Unlock()
	moved()
	for f := live.Next(); f.Kind != "value" || uitest.LiveValue[int](live, f) != 35; f = live.Next() {
		if f.Kind != "refresh" && f.Kind != "value" {
			t.Fatalf("frame %+v", f)
		}
	}
}
