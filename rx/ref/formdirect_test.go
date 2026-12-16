package ref_test

import (
	"testing"

	"github.com/yspoof/templstack/ui"
)

type refDirectInput struct {
	Title string
	Files []ui.StoredFile
	Cover ui.StoredFile
}

var refDirect = ui.NewForm("refForm.direct", func(*ui.Cx, refDirectInput) error { return nil }, ui.Direct(ui.DirectUpload{
	Begin:    func(*ui.Cx, ui.FileInfo) (ui.Parts, error) { return ui.Parts{}, nil },
	Complete: func(*ui.Cx, string, []string) error { return nil },
	Abort:    func(*ui.Cx, string) {},
}))

// Requirement "Stored file fields", scenario "No enctype": the marker
// [NAME, 0, KEY, FIELDS], KEY "" for the form itself, the fields sorted.
func TestFormRefDirect(t *testing.T) {
	for form, want := range map[any]string{
		refDirect:         ` method="post" action="?_form=refForm.direct" data-ts-form="[&#34;refForm.direct&#34;,0,&#34;&#34;,[&#34;Cover&#34;,&#34;Files&#34;]]"`,
		refDirect.At("7"): ` method="post" action="?_form=refForm.direct&amp;_key=7" data-ts-form="[&#34;refForm.direct&#34;,0,&#34;7&#34;,[&#34;Cover&#34;,&#34;Files&#34;]]"`,
	} {
		if got := attrsHTML(t, form); got != want {
			t.Errorf("direct form:\n%s\nwant\n%s", got, want)
		}
	}
}
