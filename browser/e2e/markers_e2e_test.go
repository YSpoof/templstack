//go:build e2e

package e2e_test

import (
	"fmt"
	"html"

	"github.com/a-h/templ"
)

// The markers a page written by hand carries, as the server's renderer
// writes them, for the table registered under key and the page's token.

// markerOf writes data-ts-KEY.INDEX="TOKEN KIND NAME PAYLOAD".
func markerOf(key, index, kind, name, payload string) string {
	return ` data-ts-` + key + `.` + index + `="` + html.EscapeString(pageToken+" "+kind+" "+name+" "+payload) + `"`
}

// textMarkerOf wraps text in the comments of the reactive text INDEX.
func textMarkerOf(key, index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + key + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

// attributes writes the attributes a, as templ writes a spread.
func attributes(a templ.Attributer) string {
	s := ""
	for _, kv := range a.Items() {
		if b, ok := kv.Value.(bool); ok {
			if b {
				s += " " + kv.Key
			}
			continue
		}
		s += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
	}
	return s
}
