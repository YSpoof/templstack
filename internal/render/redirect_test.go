package render

import (
	"strings"
	"testing"
)

// sharedRedirects is browser/testdata/redirects.json, which pins the
// destination rule for this package and for the browser's runtime
// (browser/test/shared.test.mjs). admitted is the origins ui/shared_test.go
// admits before it checks the server's verdict.
type sharedRedirects struct {
	MaxBytes     int      `json:"maxBytes"`
	Admitted     []string `json:"admitted"`
	Destinations []struct {
		Value string `json:"value"`
		Form  string `json:"form"`
	} `json:"destinations"`
}

func TestSharedRedirectForms(t *testing.T) {
	var table sharedRedirects
	readShared(t, "redirects.json", &table)
	names := map[DestinationForm]string{Refused: "refused", Path: "path", Absolute: "absolute"}
	counts := map[string]int{}
	for _, c := range table.Destinations {
		form, origin := RedirectForm(c.Value)
		if names[form] != c.Form {
			t.Errorf("%q: the server says %s, the table %s", c.Value, names[form], c.Form)
		}
		if (form == Absolute) != (origin != "") {
			t.Errorf("%q: form %s with origin %q", c.Value, names[form], origin)
		}
		counts[c.Form]++
	}
	for _, form := range names {
		if counts[form] < 8 {
			t.Errorf("%s: %d cases", form, counts[form])
		}
	}
}

// A destination is at most the table's maxBytes long, as written, in either
// form.
func TestSharedRedirectLength(t *testing.T) {
	var table sharedRedirects
	readShared(t, "redirects.json", &table)
	if table.MaxBytes != MaxDestination {
		t.Fatalf("the table says %d bytes, the server %d", table.MaxBytes, MaxDestination)
	}
	for _, c := range []struct {
		prefix string
		form   DestinationForm
	}{{"/", Path}, {"/signin?next=", Path}, {"https://pay.example/", Absolute}} {
		long := func(n int) string { return c.prefix + strings.Repeat("a", n-len(c.prefix)) }
		if form, _ := RedirectForm(long(table.MaxBytes)); form != c.form {
			t.Errorf("%s at the limit: form %d, want %d", c.prefix, form, c.form)
		}
		if form, _ := RedirectForm(long(table.MaxBytes + 1)); form != Refused {
			t.Errorf("%s over the limit: form %d", c.prefix, form)
		}
	}
}

func TestRedirectFormOrigin(t *testing.T) {
	for to, want := range map[string]string{
		"https://PAY.example/a?b#c":  "https://pay.example",
		"http://localhost:3000":      "http://localhost:3000",
		"https://[::1]:8443/x":       "https://[::1]:8443",
		"https://pay.example:443/x":  "https://pay.example:443",
		"https://pay.example?x=//a/": "https://pay.example",
	} {
		if _, got := RedirectForm(to); got != want {
			t.Errorf("%q: origin %q, want %q", to, got, want)
		}
	}
}

func TestOrigin(t *testing.T) {
	for in, want := range map[string]string{
		"https://pay.example":    "https://pay.example",
		"HTTPS://Pay.Example":    "",
		"https://Pay.Example":    "https://pay.example",
		"http://localhost:3000":  "http://localhost:3000",
		"http://a.example:65535": "http://a.example:65535",
		"http://a.example:65536": "",
		"http://a.example:99999": "",
		"https://pay.example/":   "",
		"https://pay.example/a":  "",
		"https://pay.example?q":  "",
		"https://pay.example#f":  "",
		"https://u@pay.example":  "",
		"ftp://pay.example":      "",
		"pay.example":            "",
		"":                       "",
	} {
		got, ok := Origin(in)
		if got != want || ok != (want != "") {
			t.Errorf("Origin(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}
