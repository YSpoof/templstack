package render

import (
	"regexp"
	"strconv"
	"strings"
)

// DestinationForm is what the destination rule makes of a redirect
// destination by its form alone. browser/testdata/redirects.json pins it for
// this package and for the browser's runtime (navigate.js).
type DestinationForm int

const (
	// Refused is every destination of another form.
	Refused DestinationForm = iota
	// Path is a path that starts with exactly one "/", with its query and
	// fragment.
	Path
	// Absolute is an absolute http or https URL, which is a destination
	// only for an origin ui.AllowRedirect admitted.
	Absolute
)

// MaxDestination is the length in bytes of the longest destination the rule
// accepts, as written: a longer Location or X-Templstack-Redirect header is
// one that browsers or proxies may refuse.
const MaxDestination = 4096

var (
	// absoluteForm is an absolute URL: the scheme in lower case, a host
	// (a name, or an IPv6 address in brackets) without user information,
	// an optional port (its digits the second group, which portFits
	// checks), then nothing or a path, query or fragment.
	absoluteForm = regexp.MustCompile(`^(https?://(?:[A-Za-z0-9.-]+|\[[0-9A-Fa-f:.]+\])(?::([0-9]{1,5}))?)(?:[/?#].*)?$`)
	// originForm is an origin alone.
	originForm = regexp.MustCompile(`^https?://(?:[A-Za-z0-9.-]+|\[[0-9A-Fa-f:.]+\])(?::([0-9]{1,5}))?$`)
)

// portFits reports whether port, the digits of an optional port, names one
// that exists: none, or at most 65535. A browser refuses a URL with a
// larger one.
func portFits(port string) bool {
	n, err := strconv.Atoi(port)
	return port == "" || err == nil && n <= 65535
}

// printable reports whether every byte of s is printable ASCII other than
// the backslash: no space, no control character, nothing a Location header
// or a header the browser reads would carry as other bytes than written.
func printable(s string) bool {
	for i := range len(s) {
		if c := s[i]; c <= ' ' || c >= 0x7f || c == '\\' {
			return false
		}
	}
	return true
}

// RedirectForm returns the form of the destination to and, for an absolute
// URL, its origin in lower case, as AllowRedirect keeps them.
func RedirectForm(to string) (form DestinationForm, origin string) {
	if len(to) > MaxDestination {
		return Refused, ""
	}
	return FormOfAnyLength(to)
}

// FormOfAnyLength is RedirectForm without the length limit, for telling a
// destination refused for its length alone.
func FormOfAnyLength(to string) (form DestinationForm, origin string) {
	if !printable(to) {
		return Refused, ""
	}
	if strings.HasPrefix(to, "/") {
		if strings.HasPrefix(to, "//") {
			return Refused, ""
		}
		return Path, ""
	}
	if m := absoluteForm.FindStringSubmatch(to); m != nil && portFits(m[2]) {
		return Absolute, strings.ToLower(m[1])
	}
	return Refused, ""
}

// Origin returns s in lower case when it is an origin of the form
// http://host or https://host, a port up to 65535 allowed, and false
// otherwise.
func Origin(s string) (string, bool) {
	if m := originForm.FindStringSubmatch(s); m == nil || !portFits(m[1]) {
		return "", false
	}
	return strings.ToLower(s), true
}
