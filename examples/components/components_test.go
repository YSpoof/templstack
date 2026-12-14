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
// markers: one capture list, such as [[0,"i","3"]], or [[0]] in a page with
// a signal table, per counter.
var signalOfCount = regexp.MustCompile(`<strong class="count"><!--ts\$ \S+ \S+ \[\[(\d+)[,\]]`)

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
