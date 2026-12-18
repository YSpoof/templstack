package templgen

import (
	"slices"
	"strings"
	"testing"
)

// A field a binding names, BindAt's (with the row's Key, which it binds
// by) or BindField's, is read: the browser reads and writes it. Only the
// field no binding names and nothing reads is warned of.
func TestBindingsReadFields(t *testing.T) {
	_, warnings := generateIn(t, New(), "testdata/bindreads")
	want := []string{"note.templ:9:21: the resource note is read by the view of page Jot, so its whole result reaches the browser on a navigation: field Note.Extra is read nowhere by the page; return a view type that holds only what the page shows"}
	var unread []string
	for _, w := range warnings {
		if strings.Contains(w, "read nowhere") {
			unread = append(unread, w)
		}
	}
	if !slices.Equal(unread, want) {
		t.Errorf("unread-field warnings\n%s\nwant\n%s", strings.Join(unread, "\n"), strings.Join(want, "\n"))
	}
}
