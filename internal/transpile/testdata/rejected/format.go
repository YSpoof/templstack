package rejected

import (
	"net/url"
	"strings"

	"github.com/yspoof/templstack/format"
)

// Format lists calls of package format with a constant that none of its
// constants holds, and standard calls next to the mapped ones that stay out.
var Format = []any{
	func() string { return format.Date(n, "02 Jan", 0) },                    // want "format.Date: \"02 Jan\" is not one of the constants of format.Layout"
	func() string { return format.Date(n, format.Layout("dmy "), 0) },       // want "format.Date: \"dmy \" is not one of the constants of format.Layout"
	func() string { return format.Number(n, "pt-BR") },                      // want "format.Number: \"pt-BR\" is not one of the constants of format.Style"
	func() string { return format.Fixed(f, 2, format.Style("PT")) },         // want "format.Fixed: \"PT\" is not one of the constants of format.Style"
	func() string { return format.Money(n, "eur") },                         // want "format.Money: \"eur\" is not one of the constants of format.Currency"
	func() string { return format.Money(n, format.BRL) + strings.Title(s) }, // want "calling strings.Title is not supported"
	func() bool { return strings.EqualFold(s, "a") },                        // want "calling strings.EqualFold is not supported"
	func() string { return url.Values{}.Encode() },                          // want "url.Values"
}
