// Package markform_test proves that //templstack:server changes nothing a
// form page does on the server: the route trees plain and marked are the
// same page with the same form, marked beside its page directive in
// marked. Regenerate their Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/markform/plain ui/uitest/internal/markform/marked
package markform_test

import (
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
	"github.com/yspoof/templstack/ui/uitest/internal/markform/marked"
	"github.com/yspoof/templstack/ui/uitest/internal/markform/plain"
)

// formOf returns the form element of a page, with what differs between
// the two trees or between two answers replaced: the package's name, the
// ids of the generated text references, the page's token.
func formOf(body, pkg string) string {
	form := regexp.MustCompile(`(?s)<form.*</form>`).FindString(body)
	form = strings.ReplaceAll(form, pkg+".join", "PKG.join")
	form = regexp.MustCompile(`[0-9a-f]{8}\.(\d)`).ReplaceAllString(form, "ID.$1")
	return regexp.MustCompile(`\b[A-Z0-9]{26}\b`).ReplaceAllString(form, "TOKEN")
}

// A page that holds a form and carries //templstack:server posts and
// renders its failed submission (422, the errors next to the fields, the
// value sent) as the same page does without the mark.
func TestMarkedFormPagePosts(t *testing.T) {
	form := url.Values{"Name": {"al"}}
	plainAnswer := uitest.New(t, plain.Handler()).Submit("/", plain.Join, form)
	markedClient := uitest.New(t, marked.Handler())
	markedAnswer := markedClient.Submit("/", marked.Join, form)
	plainForm, markedForm := formOf(plainAnswer.Body, "plain"), formOf(markedAnswer.Body, "marked")
	if plainAnswer.Status != http.StatusUnprocessableEntity || !strings.Contains(plainForm, `"]-->is at least 3 characters<!--`) ||
		!strings.Contains(plainForm, `value="al"`) {
		t.Fatalf("without the mark: %d\n%s", plainAnswer.Status, plainAnswer.Body)
	}
	if markedAnswer.Status != plainAnswer.Status || markedForm != plainForm {
		t.Errorf("marked: %d\n%s\nwithout the mark: %d\n%s", markedAnswer.Status, markedForm, plainAnswer.Status, plainForm)
	}
	if a := markedClient.Submit("/", marked.Join, url.Values{"Name": {"ada"}}); a.Redirect() != "/" || markedClient.Get("/").Status != http.StatusOK {
		t.Errorf("marked, a valid submission: %d to %q", a.Status, a.Redirect())
	}
}

// The forms file registers the fingerprint of a form page's browser forms;
// a page marked //templstack:server has none, as no browser render copies
// them: the marked tree has no forms file.
func TestMarkedFormPageForms(t *testing.T) {
	content, err := os.ReadFile("plain/templstack_forms_templ.go")
	if err != nil || !regexp.MustCompile(`"github.com/yspoof/templstack/ui/uitest/internal/markform/plain.Home": "[0-9a-f]{8}"`).Match(content) {
		t.Errorf("plain: %v\n%s", err, content)
	}
	if _, err := os.Stat("marked/templstack_forms_templ.go"); !os.IsNotExist(err) {
		t.Errorf("marked has a forms file: %v", err)
	}
}
