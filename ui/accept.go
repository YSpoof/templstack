package ui

import (
	"net/http"
	"strings"
)

// acceptsHTML reports whether h, a request's header, asks for an HTML
// document: one of the media ranges of its Accept lines, split on commas,
// is text/html or application/xhtml+xml,
// compared without case, with a quality above 0. A range that is not one of
// those two, as */*, text/* or application/json, or whose quality is no
// qvalue, asks for nothing here; so does a request without Accept, as Go's
// http.Client and other programs send it, and an empty Accept line, which
// net/http reads as one line "". Browsers name text/html for a document
// load, and the runtime for its fetches of a page. A quoted parameter value is not read as
// one: a comma inside it ends the range, so text/html;foo="a,b";q=0 names
// text/html; harmless, as one function decides every error answer from it,
// a guarded name's and an unknown one's alike. The work is one pass over
// the lines, without a copy, bounded by the size of the header the server
// admits (http.Server.MaxHeaderBytes).
func acceptsHTML(h http.Header) bool {
	for _, line := range h.Values("Accept") {
		for r := range strings.SplitSeq(line, ",") {
			if htmlRange(r) {
				return true
			}
		}
	}
	return false
}

// htmlRange reports whether r, one media range of Accept with its
// parameters, is text/html or application/xhtml+xml with a quality above
// 0: its first q parameter, 1 without one.
func htmlRange(r string) bool {
	media, params, _ := strings.Cut(r, ";")
	media = strings.TrimSpace(media)
	if !strings.EqualFold(media, "text/html") && !strings.EqualFold(media, "application/xhtml+xml") {
		return false
	}
	for p := range strings.SplitSeq(params, ";") {
		if name, value, ok := strings.Cut(p, "="); ok && strings.EqualFold(strings.TrimSpace(name), "q") {
			return positiveQuality(strings.TrimSpace(value))
		}
	}
	return true
}

// positiveQuality reports whether v is a qvalue (RFC 9110, 12.4.2: 0 or 1
// with at most three decimals, 1 only as 1.000) above 0.
func positiveQuality(v string) bool {
	whole, frac, _ := strings.Cut(v, ".")
	if len(frac) > 3 || strings.Trim(frac, "0123456789") != "" {
		return false
	}
	switch whole {
	case "1":
		return strings.Trim(frac, "0") == ""
	case "0":
		return strings.Trim(frac, "0") != ""
	}
	return false
}
