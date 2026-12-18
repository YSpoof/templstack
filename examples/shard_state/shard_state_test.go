package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestPage renders the page: the shard starts from the page's name, and its
// counter at zero. The comments name the shard, its instance, the name as the
// page's signal "0:0", and the counter as signal 0 of the instance ("0.1:0").
func TestPage(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	// The comments are the point, so they are read from Body.
	name, count := rendertest.Signal("0:0", "t", "world"), rendertest.Signal("0.1:0", "i", "0")
	body := rendertest.MaskTokens(answer.Body)
	for _, want := range []string{
		`shardstate.card 0.1 [` + name.Marker() + `]-->`,
		`[` + count.Marker() + `]-->0<!--`,
		rendertest.Table(rendertest.Placeholder, name, count),
	} {
		if answer.Status != http.StatusOK || !strings.Contains(body, want) {
			t.Errorf("status %d; the page lacks %s:\n%s", answer.Status, want, body)
		}
	}
	if page := answer.Clean(); !strings.Contains(page, `<p class="greeting">Hello, world!</p>`) {
		t.Errorf("the page lacks the greeting:\n%s", page)
	}
}

// cardRequest is the runtime's request for the card shard with the body: the
// tests below send scoped signal values, which Client.Refresh sends empty.
func cardRequest(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/_templstack/shard/shardstate.card", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	return r
}

// TestCounterSurvives: the name changed to Ada, and the visitor had liked
// three times. The browser sends both; the card greets Ada and starts the
// counter from three, so the renders keep it.
func TestCounterSurvives(t *testing.T) {
	answer := uitest.New(t, Handler()).Do(cardRequest(`{"instance":"1","args":[[0,"t","Ada"]],"signals":{"1:0":["i","3"]}}`))
	count := rendertest.Signal("1:0", "i", "3")
	for _, want := range []string{`[` + count.Marker() + `]-->3<!--`, rendertest.Table(rendertest.Placeholder, rendertest.Signal(0, "t", "Ada"), count)} {
		if body := rendertest.MaskTokens(answer.Body); answer.Status != http.StatusOK || !strings.Contains(body, want) {
			t.Errorf("status %d; the card lacks %s:\n%s", answer.Status, want, body)
		}
	}
	if want := `<p class="greeting">Hello, Ada!</p>`; !strings.Contains(answer.Clean(), want) {
		t.Errorf("the card lacks %s:\n%s", want, answer.Body)
	}
}

// TestSentState: the counter's value comes from the browser. One of another
// type than the code declares is ignored and the counter starts again from
// zero; one that does not decode is refused with 400.
func TestSentState(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Do(cardRequest(`{"instance":"1","args":[[0,"t","Ada"]],"signals":{"1:0":["t","three"]}}`))
	if want := `[` + rendertest.Signal("1:0", "i", "0").Marker() + `]-->0<!--`; answer.Status != http.StatusOK || !strings.Contains(answer.Body, want) {
		t.Errorf("a value of another type: status %d; the card lacks %s:\n%s", answer.Status, want, answer.Body)
	}
	answer = c.Do(cardRequest(`{"instance":"1","args":[[0,"t","Ada"]],"signals":{"1:0":["i","three"]}}`))
	if answer.Status != http.StatusBadRequest {
		t.Errorf("a value that does not decode: status %d, want 400", answer.Status)
	}
}
