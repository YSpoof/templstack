package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestFailuresListed: a page that fails and a procedure that panics answer
// without detail and are listed on /failures, with kind, name, status and
// the error's text, never the stack; a status the page chose and an
// unknown path are not.
func TestFailuresListed(t *testing.T) {
	c := uitest.New(t, Handler())
	if answer := c.Get("/broken"); answer.Status != http.StatusInternalServerError ||
		strings.Contains(answer.Body, "stock service") {
		t.Errorf("/broken: %d\n%s", answer.Status, answer.Body)
	}
	if answer := c.Get("/refused"); answer.Status != http.StatusForbidden {
		t.Errorf("/refused: %d", answer.Status)
	}
	if answer := c.Get("/nowhere"); answer.Status != http.StatusNotFound {
		t.Errorf("/nowhere: %d", answer.Status)
	}
	answer := c.Call(explode)
	if answer.Status != http.StatusInternalServerError || strings.Contains(answer.Body, "counter") {
		t.Errorf("explode: %d %q", answer.Status, answer.Body)
	}

	page := c.Get("/failures").Body
	for _, want := range []string{
		`<td class="kind">procedure</td><td class="name">errorhook.explode</td><td class="status">500</td><td class="request">POST /_templstack/call/errorhook.explode</td><td class="error">panic: the counter went below zero</td>`,
		`<td class="kind">page</td><td class="name"></td><td class="status">500</td><td class="request">GET /broken</td><td class="error">the stock service did not answer</td>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("/failures does not hold\n%s\n%s", want, page)
		}
	}
	if strings.Contains(page, "/refused") || strings.Contains(page, "/nowhere") || strings.Contains(page, ".go:") {
		t.Errorf("/failures holds a chosen status, an unknown path or a stack:\n%s", page)
	}
	if strings.Index(page, "errorhook.explode") > strings.Index(page, "/broken") {
		t.Errorf("not the newest first:\n%s", page)
	}
}
