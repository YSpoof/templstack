package uitest

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// StoredExpired and StoredAsText: the field errors a stored file field gets
// before the form's function, UploadExpired and UploadNeedsScript, worded
// by ui.ProblemText.

// problemCall is a call of the function of wordUploads.
type problemCall struct {
	field string
	p     ui.Problem
}

// wordUploads sets, until the test ends, a ProblemText function that words
// UploadExpired and UploadNeedsScript with the field, and returns its calls.
func wordUploads(t *testing.T) *[]problemCall {
	calls := &[]problemCall{}
	ui.ProblemText(func(_ *ui.Cx, field string, p ui.Problem) string {
		*calls = append(*calls, problemCall{field, p})
		switch p {
		case ui.UploadExpired:
			return "expirou: " + field
		case ui.UploadNeedsScript:
			return "precisa de JavaScript: " + field
		}
		return ""
	})
	t.Cleanup(func() { ui.ProblemText(nil) })
	return calls
}

// A token whose life ended: the field error UploadExpired, the function not
// run, in place and as a document; a fresh token beside it is no error.
func TestStoredExpired(t *testing.T) {
	startDirect(t)
	calls := wordUploads(t)
	c := New(t, fixture.App())
	a := c.Submit("/signup", fixture.Direct, nil, InPlace(), StoredExpired("Cover", "asset-1", "a.png", "image/png", 3))
	if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || !maps.Equal(errs, map[string]string{"Cover": "expirou: Cover"}) {
		t.Errorf("in place: %d %v", a.Status, errs)
	}
	a = c.Submit("/signup", fixture.Direct.At("7"), nil, InPlace(), Stored("Cover", "asset-2", "b.png", "image/png", 3), StoredExpired("Files", "asset-3", "c.png", "image/png", 4))
	if errs := a.FormErrors(); !maps.Equal(errs, map[string]string{"Files": "expirou: Files"}) {
		t.Errorf("an instance, beside a fresh one: %d %v", a.Status, errs)
	}
	*calls = nil
	if a := c.Submit("/signup", fixture.Direct, nil, StoredExpired("Cover", "asset-1", "a.png", "image/png", 3)); a.Status != http.StatusUnprocessableEntity ||
		!slices.Equal(*calls, []problemCall{{"Cover", ui.UploadExpired}}) {
		t.Errorf("document: %d, calls %v", a.Status, *calls)
	}
	if fixture.DirectSeen.Runs != 0 {
		t.Errorf("the function ran %d times", fixture.DirectSeen.Runs)
	}
	mustFail(t, func(ft testing.TB) {
		New(ft, fixture.App()).Submit("/signup", fixture.Direct, nil, StoredExpired("Title", "a", "a.png", "image/png", 3))
	}, "uitest.StoredExpired", `"Title" is no stored file field of form fixture.direct`)
}

// A stored file field posted as the chosen file's name, as a browser
// without JavaScript does: the field error UploadNeedsScript, the function
// not run.
func TestStoredAsText(t *testing.T) {
	startDirect(t)
	calls := wordUploads(t)
	c := New(t, fixture.App())
	a := c.Submit("/signup", fixture.Direct, url.Values{"Title": {"Hi"}}, InPlace(), StoredAsText("Cover", "photo.jpg"))
	if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || !maps.Equal(errs, map[string]string{"Cover": "precisa de JavaScript: Cover"}) {
		t.Errorf("in place: %d %v", a.Status, errs)
	}
	a = c.Submit("/signup", fixture.Direct, nil, InPlace(), StoredAsText("Files", "a.png"), StoredAsText("Files", "b.png"))
	if errs := a.FormErrors(); !maps.Equal(errs, map[string]string{"Files": "precisa de JavaScript: Files"}) {
		t.Errorf("several files: %d %v", a.Status, errs)
	}
	*calls = nil
	if a := c.Submit("/signup", fixture.Direct, nil, StoredAsText("Cover", "photo.jpg")); a.Status != http.StatusUnprocessableEntity ||
		!slices.Equal(*calls, []problemCall{{"Cover", ui.UploadNeedsScript}}) {
		t.Errorf("document: %d, calls %v", a.Status, *calls)
	}
	if fixture.DirectSeen.Runs != 0 {
		t.Errorf("the function ran %d times", fixture.DirectSeen.Runs)
	}
	mustFail(t, func(ft testing.TB) {
		New(ft, fixture.App()).Submit("/signup", fixture.Direct, nil, StoredAsText("Title", "photo.jpg"))
	}, "uitest.StoredAsText", `"Title" is no stored file field of form fixture.direct`)
}
