// Package rendertest helps tests compare rendered pages whose markers
// carry the render's random token.
package rendertest

import (
	"regexp"
	"strings"
)

// Placeholder is what MaskTokens writes in place of the token.
const Placeholder = "TOKEN"

// tokenPlaces finds a token where the framework writes one: after the kind
// of a marker comment (an end comment and the signal table too), at the start of a marker
// attribute's value, and in the announcement.
var tokenPlaces = regexp.MustCompile(`(<!--/?ts[$!#=] |data-ts-[^=\s]+="|data-templstack-token=")([A-Z2-7]{26})`)

// MaskTokens replaces the token of the page in html with Placeholder. Only
// the first token found is replaced, everywhere, so a marker that carries
// another token, or a token found nowhere else, stays visible and fails
// the comparison.
func MaskTokens(html string) string {
	m := tokenPlaces.FindStringSubmatch(html)
	if m == nil {
		return html
	}
	return strings.ReplaceAll(html, m[2], Placeholder)
}
