package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPanel checks that the panel wraps both counters, and that each
// counter renders its own start.
func TestPanel(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<section class="panel"><h2>Two counters</h2>`,
		`<div class="counter" id="first"><p>Counter from 3: <strong class="count">3</strong></p>`,
		`<div class="counter" id="second"><p>Counter from -2: <strong class="count">-2</strong></p>`,
		`<button class="reset" disabled>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
	if strings.Index(page, `id="second"`) > strings.Index(page, `</section>`) {
		t.Errorf("a counter is outside the panel:\n%s", page)
	}
}

// signalOfCount finds the signal behind each counter's number in the
// markers: one capture list, such as [["0:0","i","3"]], or [["0:0"]] in a page with
// a signal table, per counter (signals of the page region).
var signalOfCount = regexp.MustCompile(`<strong class="count"><!--ts\$ \S+ \S+ \[\["0:(\d+)"[,\]]`)

// TestOneSignalPerCall: the two calls of Counter hold two signals, with
// two identities, though they come from one component.
func TestOneSignalPerCall(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	signals := signalOfCount.FindAllStringSubmatch(answer.Body, -1)
	if len(signals) != 2 || signals[0][1] == signals[1][1] {
		t.Errorf("signals of the two counters: %q, want two different", signals)
	}
}

// TestSharedComponents: the shared Button and Dialog of package kit carry
// the markers this page forwards: each button its click handler, beside the
// marker of its busy class, the dialog the page's ref and its close handler,
// beside the components' own attributes.
func TestSharedComponents(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Body
	buttons := regexp.MustCompile(`<button type="button" class="btn" data-ts-[0-9a-f]+\.\d+="[^"]* c btn-busy [^"]*" data-ts-[0-9a-f]+\.\d+="[^"]* click [^"]*">(Add|Open)</button>`).FindAllStringSubmatch(page, -1)
	if len(buttons) != 2 || buttons[0][1] != "Add" || buttons[1][1] != "Open" {
		t.Errorf("buttons %q in:\n%s", buttons, page)
	}
	if !regexp.MustCompile(`<dialog class="dialog" data-ts-ref="[^"]+" data-ts-[0-9a-f]+\.\d+="[^"]* close [^"]*">`).MatchString(page) {
		t.Errorf("the dialog lacks the page's ref or its close handler:\n%s", page)
	}
}
