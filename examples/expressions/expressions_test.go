package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page and checks the values the browser starts from:
// 64-bit integers exact, floats in their text form, division truncated, and
// the bytes of the text.
func TestStart(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<code class="big">9223372036854775806</code>`,
		`<code class="exact">9007199254740993</code>`,
		`<span class="halves">7 / 2 = 3, remainder 1, as a float 3.5</span>`,
		`<span class="parity">odd</span>`,
		`<code class="price">19.99</code> × 7 =`,
		`<strong class="total">139.92999999999998</strong>`,
		`<code class="small">0.000001</code>`,
		`<span class="bytes">10</span> bytes in UTF-8`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// fused finds the reactive text of a*b - c and its payload, whose captures
// are the signals it reads.
var fused = regexp.MustCompile(`<strong class="fused"><!--ts\$ (\S+) \S+ (\[[^>]*\])-->([^<]*)<`)

// fusedSignals matches the captures of a*b - c, each ["0:N", TYPE, value] (signals of the page region).
var fusedSignals = regexp.MustCompile(`^\["0:\d+","f","0.1"\] \["0:\d+","f","10"\] \["0:\d+","f","1"\]$`)

// TestFusedProduct: a*b - c renders 0, as the browser computes it, not the
// 5.551115123125783e-17 of a fused multiply and subtract. The three values it
// reads are captured as floats.
func TestFusedProduct(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	m := fused.FindStringSubmatch(answer.Body)
	if m == nil || m[3] != "0" {
		t.Fatalf("fused product: %q", m)
	}
	if captures := strings.Join(rendertest.Captures(answer.Body, m[1], m[2]), " "); !fusedSignals.MatchString(captures) {
		t.Errorf("fused product reads %s", captures)
	}
}
