package render

import (
	"regexp"
	"strings"
)

// The rules of class and style toggles, which rx applies at render and the
// generator at generation. They are the same in browser/bind.js; a change
// has to be made on both sides.
var (
	// className is a class name: printable ASCII (0x21 to 0x7E), as
	// Tailwind's variants and arbitrary values use it ("2xl:flex",
	// "[&>p]:mt-2"); classNameRefused are the characters left out of it.
	// Names are constants of the template, written with attribute escaping
	// and applied with classList, never in a selector.
	className = regexp.MustCompile(`^[\x21-\x7E]+$`)

	// propertyName is a CSS property name: lower-case letters, then
	// lower-case letters, digits and hyphens, optionally after the two
	// hyphens of a custom property. Upper case is refused: custom properties
	// are case-sensitive, and templ lowercases names.
	propertyName = regexp.MustCompile(`^(--)?[a-z][a-z0-9-]*$`)

	// styleValue is a reactive style value: letters, digits, space, dot,
	// percent, hash, plus, underscore and hyphen, at most 200 bytes. Without
	// parentheses there are no functions such as url( or var(; without
	// quotes, semicolons, commas, backslashes, slashes and angle brackets a
	// value cannot end its declaration or its attribute.
	styleValue = regexp.MustCompile(`^[A-Za-z0-9 .%#+_-]{1,200}$`)

	// staticStyleValue is a value in the static declarations, which are
	// template text: styleValue's alphabet plus ( ) and , for rgb(1, 2, 3)
	// or calc(1px + 2%), without the length limit; url( is refused apart.
	staticStyleValue = regexp.MustCompile(`^[A-Za-z0-9 .%#+_(),-]+$`)
)

// ValidClassName reports whether name may be toggled or written by Class.
func ValidClassName(name string) bool {
	return className.MatchString(name) && !strings.ContainsAny(name, classNameRefused)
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
	given := map[string]bool{}
	for _, n := range names {
		if !ValidClassName(n) || given[n] {
			return nil, false
		}
		given[n] = true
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
// the first declaration that breaks the rules.
func StaticDeclarations(static string) (css, bad string) {
	for decl := range strings.SplitSeq(static, ";") {
		if strings.TrimSpace(decl) == "" {
			continue
		}
		name, value, ok := strings.Cut(decl, ":")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !ok || !propertyName.MatchString(name) || !staticStyleValue.MatchString(value) ||
			strings.Contains(strings.ToLower(value), "url(") {
			return "", decl
		}
		css += name + ":" + value + ";"
	}
	return css, ""
}
