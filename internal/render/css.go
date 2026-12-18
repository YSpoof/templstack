package render

import (
	"regexp"
	"slices"
	"strings"
)

// The rules of class and style toggles, which rx applies at render and the
// generator at generation. They are the same in browser/bind.js; a change
// has to be made on both sides.
var (
	// propertyName is a CSS property name: a lower-case letter, then
	// lower-case letters, digits and hyphens; or a custom property, two
	// hyphens then ASCII letters of either case, digits, hyphens and
	// underscores. Custom properties are case-sensitive (--cardId and
	// --cardid are two), so the name is written and set as given; nothing
	// that could end the declaration (; : space, quotes) can appear.
	propertyName = regexp.MustCompile(`^(?:[a-z][a-z0-9-]*|--[A-Za-z0-9_-]+)$`)

	// styleValue is a reactive style value: letters, digits, space, dot,
	// percent, hash, plus, underscore and hyphen, at most 200 bytes. Without
	// parentheses there are no functions such as url( or var(; without
	// quotes, semicolons, commas, backslashes, slashes and angle brackets a
	// value cannot end its declaration or its attribute.
	styleValue = regexp.MustCompile(`^[A-Za-z0-9 .%#+_-]{1,200}$`)

	// staticStyleValue is a value in the static declarations, which are
	// template text: styleValue's alphabet plus ( ) and , for rgb(1, 2, 3)
	// or calc(1px + 2%), without the length limit; url( and parentheses
	// that do not balance are refused apart.
	staticStyleValue = regexp.MustCompile(`^[A-Za-z0-9 .%#+_(),-]+$`)
)

// ValidClassName reports whether name may be toggled or written by Class:
// a class name is printable ASCII (0x21 to 0x7E), as Tailwind's variants
// and arbitrary values use it ("2xl:flex", "[&>p]:mt-2"), without
// classNameRefused. Names are constants of the template, written with
// attribute escaping and applied with classList, never in a selector.
func ValidClassName(name string) bool {
	for i := range len(name) {
		if c := name[i]; c < 0x21 || c > 0x7e || strings.IndexByte(classNameRefused, c) >= 0 {
			return false
		}
	}
	return name != ""
}

// classNameRefused are quotes, backtick and backslash, which invite reading
// a name as a string literal, and <, which starts markup.
const classNameRefused = "\"'`\\<"

// StaticClasses splits the static part of Class into its names, and reports
// whether they are valid, distinct and separated by single spaces.
func StaticClasses(static string) ([]string, bool) {
	if static == "" {
		return nil, true
	}
	names := strings.Split(static, " ")
	for i, n := range names {
		if !ValidClassName(n) || slices.Contains(names[:i], n) {
			return nil, false
		}
	}
	return names, true
}

// ValidProperty reports whether name may be set by Style.
func ValidProperty(name string) bool { return propertyName.MatchString(name) }

// ValidStyleValue reports whether a reactive style value may be written;
// the empty value, which leaves the property out, is not checked here.
func ValidStyleValue(value string) bool { return styleValue.MatchString(value) }

// StaticDeclarations checks the static part of Style, name: value pairs
// separated by semicolons, and writes it as name:value; each. It reports
// the first declaration that breaks the rules. A value's parentheses have
// to balance, as browser/style.js requires of the server's form: a
// semicolon inside them, calc(1px; color: red), would otherwise be read
// one way by a browser and another by the runtime.
func StaticDeclarations(static string) (css, bad string) {
	for decl := range strings.SplitSeq(static, ";") {
		if strings.TrimSpace(decl) == "" {
			continue
		}
		name, value, ok := strings.Cut(decl, ":")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !ok || !propertyName.MatchString(name) || !staticStyleValue.MatchString(value) ||
			!balanced(value) || strings.Contains(strings.ToLower(value), "url(") {
			return "", decl
		}
		css += name + ":" + value + ";"
	}
	return css, ""
}

// balanced reports whether every parenthesis of value closes one opened
// before it, and every one opened is closed.
func balanced(value string) bool {
	depth := 0
	for _, c := range value {
		switch c {
		case '(':
			depth++
		case ')':
			if depth--; depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}
