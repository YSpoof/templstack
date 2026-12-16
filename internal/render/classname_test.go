package render

import (
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
)

// validClassNameBefore is ValidClassName as it was before it checked the
// bytes itself: a regular expression. TestValidClassName compares the two.
func validClassNameBefore(name string) bool {
	return regexp.MustCompile(`^[\x21-\x7E]+$`).MatchString(name) && !strings.ContainsAny(name, classNameRefused)
}

// ValidClassName accepts what the regular expression accepted: every
// single byte, and strings of printable ASCII, refused characters, space,
// non-ASCII and ill-formed UTF-8.
func TestValidClassName(t *testing.T) {
	check := func(name string) {
		if got, want := ValidClassName(name), validClassNameBefore(name); got != want {
			t.Fatalf("%q: %v, before %v", name, got, want)
		}
	}
	check("")
	for c := range 256 {
		check(string([]byte{byte(c)}))
		check("a" + string([]byte{byte(c)}) + "b")
	}
	parts := []string{"a", "Z", "2xl:flex", "[&>p]:mt-2", " ", "\t", "\"", "'", "`", "\\", "<", ">", "~", "\x7f", "\x20", "\x21", "é", "\u2028", "\xff", "\xe2\x82"}
	rng := rand.New(rand.NewPCG(3, 4))
	for range 5000 {
		var b strings.Builder
		for range rng.IntN(6) {
			b.WriteString(parts[rng.IntN(len(parts))])
		}
		check(b.String())
	}
}

// StaticClasses splits and checks a static part as before: names distinct
// and separated by single spaces, without allocating a set of them.
func TestStaticClasses(t *testing.T) {
	for static, want := range map[string]string{
		"": "[] true", "a": "[a] true", "a b c": "[a b c] true", "a b a": "[] false", "a  b": "[] false",
		" a": "[] false", "a ": "[] false", "a b<": "[] false", "x\xff": "[] false",
	} {
		names, ok := StaticClasses(static)
		if got := strings.Join([]string{"[" + strings.Join(names, " ") + "]", map[bool]string{true: "true", false: "false"}[ok]}, " "); got != want {
			t.Errorf("%q: %s, want %s", static, got, want)
		}
	}
	if n := testing.AllocsPerRun(10, func() { StaticClasses("a b c d e f g h") }); n > 1 {
		t.Errorf("%v allocations", n)
	}
}
