package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPolicies checks that the page tells the browser the policy of each
// procedure: it is in the page's payload, beside the procedure's name. The
// default, Overlap, is the bare name.
func TestPolicies(t *testing.T) {
	c := uitest.New(t, Handler())
	response := c.Get("/")
	if response.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", response.Status)
	}
	page := response.Body
	for _, want := range []string{
		`,&#34;procpolicy.like&#34;]`,
		`[&#34;procpolicy.pay&#34;,&#34;drop&#34;]`,
		`[&#34;procpolicy.search&#34;,&#34;latest&#34;]`,
		`[&#34;procpolicy.save&#34;,&#34;queue&#34;]`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
	if strings.Contains(page, `procpolicy.like&#34;,`) {
		t.Errorf("the page gives a policy to the default procedure:\n%s", page)
	}
}

// TestServerServesEveryCall shows that the policy is the browser's: the
// server answers each call it receives, two payments in a row included.
func TestServerServesEveryCall(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, call := range []struct {
		name string
		send func() (status int, value any)
		want any
	}{
		{"pay", func() (int, any) { a := c.Call(pay); return a.Status, uitest.Value[int](a) }, 1},
		{"pay", func() (int, any) { a := c.Call(pay); return a.Status, uitest.Value[int](a) }, 1},
		{"search ab", func() (int, any) { a := c.Call(search, "ab"); return a.Status, uitest.Value[string](a) }, "AB"},
		{"save 3", func() (int, any) { a := c.Call(save, 3); return a.Status, uitest.Value[int](a) }, 3},
	} {
		status, answer := call.send()
		if status != http.StatusOK || answer != call.want {
			t.Errorf("%s: %d %v, want 200 %v", call.name, status, answer, call.want)
		}
	}
}
