package render

import (
	"strings"
	"testing"
)

// TestDestinationsThatNameAnotherHost: forms a browser would take to
// another host than the one the rule reads, or that carry bytes a header
// may not: each is refused, or reads the very host the browser goes to.
// (browser/testdata/redirects.json pins the common ones for both sides.)
func TestDestinationsThatNameAnotherHost(t *testing.T) {
	for _, to := range []string{
		// Scheme-relative and backslash forms, also behind tabs and line
		// breaks, which a browser drops before it reads the URL.
		"//evil.example", `/\evil.example`, `\/evil.example`, `\\evil.example`, "/\t/evil.example", "/\n/evil.example",
		"\t//evil.example", "/\r\\evil.example", " //evil.example", "\x00//evil.example", "/\x00/evil.example",
		// User information, in every place a host could hide behind it.
		"https://pay.example@evil.example", "https://pay.example:443@evil.example", "https://pay.example:x@evil.example/",
		`https://pay.example\@evil.example`, "https://pay.example%40evil.example", "https://pay.example%2f@evil.example",
		"https://@evil.example", "https://:@evil.example",
		// Hosts a browser maps to other ASCII: full stops, full-width
		// letters, percent escapes, a port that is none.
		"https://pay.example\u3002evil.example", "https://pay\uff0eexample", "https://p%61y.example", "https://pay.example:", "https://pay.example:/x",
		"https://pay.example:0x50/", "https://pay.example:+80/", "https://pay.example:-1/", "https://[::1", "https://::1]/", "https://[::1]x/",
		"https://pay.example /", "https://pay.example\t/", "https://pay.example\r\n/", "https://pay.example/a b", "https://pay.example/\u00e9",
		// Other schemes, also with the case and the white space a browser
		// forgives.
		"Https://pay.example", "https:\\\\pay.example", "https:/\\pay.example", "http:///pay.example", "java\tscript:alert(1)", " javascript:alert(1)",
		"data:text/html,x", "blob:https://pay.example/x", "view-source:https://pay.example", "ws://pay.example", "file:///etc/passwd",
	} {
		if form, origin := RedirectForm(to); form != Refused || origin != "" {
			t.Errorf("RedirectForm(%q) = %d, %q; want refused", to, form, origin)
		}
		if origin, ok := Origin(to); ok {
			t.Errorf("Origin(%q) = %q; want none", to, origin)
		}
	}
	// What follows the origin never changes it.
	for to, want := range map[string]string{
		"https://pay.example/@evil.example":         "https://pay.example",
		"https://pay.example?@evil.example":         "https://pay.example",
		"https://pay.example#@evil.example":         "https://pay.example",
		"https://pay.example/?next=//evil.example":  "https://pay.example",
		"https://pay.example.evil.example/":         "https://pay.example.evil.example",
		"https://pay.example./":                     "https://pay.example.",
		"https://PAY.EXAMPLE:8443/https://evil.com": "https://pay.example:8443",
	} {
		if form, origin := RedirectForm(to); form != Absolute || origin != want {
			t.Errorf("RedirectForm(%q) = %d, %q; want absolute, %q", to, form, origin, want)
		}
	}
	// The rule is one pass over the destination: a long one costs its length.
	long := "https://" + strings.Repeat("a.", MaxDestination) + "example/" + strings.Repeat("?#", MaxDestination)
	if form, _ := FormOfAnyLength(long); form != Absolute {
		t.Errorf("a long destination: form %d", form)
	}
}
