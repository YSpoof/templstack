package render

import "strings"

// The URL rule: which attributes hold a URL, by templ's classification
// (Classify in github.com/a-h/templ/internal/htmlattr, itself html/template's
// attrType), plus ping. The browser's runtime has the same rule
// (isUrlAttribute in browser/bind.js); browser/testdata/names.json pins both.
//
// What an unsafe value becomes: on the server, ref.AttrRef and
// ref.StaticAttr (rx.Attr as generated) write # for a URL attribute whose
// value fails SafeURL, and templ then sanitizes the value again by its own
// rules. In the browser, the first run
// keeps what the server wrote and each update applies both passes (# for a
// value SafeURL refuses, then templ's rule: applyAttribute). A srcset attribute
// may not be reactive: rx.Attr panics on the server, and the browser skips
// the binding and keeps the rendered value.

// urlAttrs are the names that hold one URL after attrLocalName.
var urlAttrs = map[string]bool{
	"action": true, "archive": true, "background": true, "cite": true, "classid": true,
	"codebase": true, "data": true, "formaction": true, "href": true, "icon": true,
	"longdesc": true, "manifest": true, "poster": true, "profile": true, "src": true,
	"usemap": true, "xmlns": true, "ping": true,
}

// srcsetAttrs are the names that hold a list of URLs after attrLocalName.
var srcsetAttrs = map[string]bool{"srcset": true, "imagesrcset": true}

// attrLocalName returns name in lower case without data- or a namespace
// prefix; any name with the prefix xmlns becomes xmlns. xlink:href is href.
func attrLocalName(name string) string {
	name = strings.ToLower(name)
	if after, ok := strings.CutPrefix(name, "data-"); ok {
		return after
	}
	if prefix, local, ok := strings.Cut(name, ":"); ok {
		if prefix == "xmlns" {
			return "xmlns"
		}
		return local
	}
	return name
}

// URLAttr reports whether the attribute name holds one URL, which the
// browser may load or navigate to: one of urlAttrs, or a name containing
// src, uri or url, after attrLocalName. Case is ignored.
func URLAttr(name string) bool {
	local := attrLocalName(name)
	return !srcsetAttrs[local] && (urlAttrs[local] ||
		strings.Contains(local, "src") || strings.Contains(local, "uri") || strings.Contains(local, "url"))
}

// SrcsetAttr reports whether the attribute name holds a list of URLs
// (srcsetAttrs), which may not be reactive.
func SrcsetAttr(name string) bool { return srcsetAttrs[attrLocalName(name)] }

// SrcdocAttr reports whether the attribute name holds a document after
// attrLocalName (srcdoc, data-srcdoc, x:srcdoc), whose value templ escapes
// twice: it may not be reactive.
func SrcdocAttr(name string) bool { return attrLocalName(name) == "srcdoc" }

// SafeURL reports whether u is a relative URL or has the scheme http,
// https, mailto or tel. It reads the scheme as browsers do: leading spaces
// and control characters are skipped, tabs and line breaks are ignored, and
// letters are compared without case. Otherwise "java\tscript:" would pass
// here and run in the browser.
func SafeURL(u string) bool {
	u = strings.TrimLeftFunc(u, func(r rune) bool { return r <= ' ' })
	var scheme strings.Builder
	for i := 0; i < len(u); i++ {
		c := u[i]
		switch {
		case c == '\t' || c == '\n' || c == '\r':
			continue
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z':
			scheme.WriteByte(c | 0x20) // ASCII lower case
		case scheme.Len() > 0 && ('0' <= c && c <= '9' || c == '+' || c == '-' || c == '.'):
			scheme.WriteByte(c)
		case c == ':' && scheme.Len() > 0:
			switch scheme.String() {
			case "http", "https", "mailto", "tel":
				return true
			}
			return false
		default:
			// A character that cannot be part of a scheme comes first, so
			// the URL has none: it is relative.
			return true
		}
	}
	return true
}
