package pages_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/render"
)

// Upload widgets generic over their form's input, of the page's package and
// of kit, for two forms of different input types, and the page shown again
// after a refused submission of each, and of a form with a file field,
// whose text f.Values gives back (genericuploads.templ).
func init() {
	paths = append(paths, "/genericuploads",
		"POST /genericuploads?_form=pages.photo Caption=a%26b",
		"POST /genericuploads?_form=pages.doc Title=x%26y",
		"POST /genericuploads?_form=pages.avatar multipart Name=a%3Cb")
}

// A refused submission of a form whose input has a stored file field or a
// file field gives the visitor's text back through f.Values on the server,
// and its outcome carries the text for the view (TestPagesCoherence
// compares the two).
func TestValuesBackBesideFiles(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	for path, want := range map[string]string{
		"POST /genericuploads?_form=pages.photo Caption=a%26b":         `<p class="echo">a&amp;b</p>`,
		"POST /genericuploads?_form=pages.doc Title=x%26y":             `<p class="echo">x&amp;y</p>`,
		"POST /genericuploads?_form=pages.avatar multipart Name=a%3Cb": `<p class="echo">a&lt;b</p>`,
	} {
		if doc := get(t, view.Handler(), path); !strings.Contains(doc, want) {
			t.Errorf("%s: no %s in\n%s", path, want, doc)
		}
	}
}
