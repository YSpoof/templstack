package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
)

// leftOutValues is the input of a form with a text field, a stored file
// field and a sensitive field.
type leftOutValues struct {
	Title string
	Cover StoredFile
	Pass  string
}

// leftOutGot is the input the function of the form got last.
var leftOutGot leftOutValues

// saveLeftOut records its input, then refuses Title "invalid" with a field error and shows the
// input again for "again"; any other title is accepted.
func saveLeftOut(cx *Cx, in leftOutValues) error {
	leftOutGot = in
	switch in.Title {
	case "invalid":
		return Invalid("Title", "is taken")
	case "again":
		return Again(in)
	}
	return nil
}

var formLeftOut = NewForm("formsLeftOutValues", saveLeftOut, Direct(directHooks), Sensitive("Pass"))

// leftOutInitial is what the page gives Values as the initial input: every
// field set, the stored reference included.
var leftOutInitial = leftOutValues{Title: "t0", Cover: StoredFile{Ref: "ref-0", Name: "c.png", Type: "image/png", Size: 3}, Pass: "p0"}

// leftOutPage writes the fields of the values the form gives: Title, the
// Ref and Name of Cover, and Pass.
var leftOutPage = Page(func(*http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		v := ref.FormValues(ctx, formLeftOut, leftOutInitial)
		_, err := fmt.Fprintf(w, "<p>%s|%s|%s|%s</p>", v.Title, v.Cover.Ref, v.Cover.Name, v.Pass)
		return err
	})
})

// The server's Values gives the input whole where no submission was
// refused: the initial value with its text, its stored reference and its
// sensitive field. After a refused submission it gives the input as the
// page shows it again (Shown): the text comes back, and the stored file
// and the sensitive field are zero, whichever the submission said: the
// function got them (the stored file's reference and the password), the
// page does not give them back.
func TestFormValuesOfAFormWithFilesAndSecrets(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	target := "/forms/leftout?_form=formsLeftOutValues"
	token, _ := sealToken(storedKey(), tokenScope("formsLeftOutValues", ""), uploadToken{Field: "Cover", Ref: "sent", Name: "sent.png", Type: "image/png", Size: 3})
	if got := get(leftOutPage, http.MethodGet).Body.String(); got != "<p>t0|ref-0|c.png|p0</p>" {
		t.Errorf("no submission: %q", got)
	}
	for _, k := range []struct {
		title   string
		runtime bool
		status  int
		body    string
	}{
		{"invalid", false, http.StatusUnprocessableEntity, "<p>invalid|||</p>"},
		{"again", false, http.StatusUnprocessableEntity, "<p>again|||</p>"},
	} {
		values := url.Values{"Title": {k.title}, "Pass": {"hunter2"}, "Cover": {token}}
		rw := submit(leftOutPage, target, values.Encode(), k.runtime, nil)
		if rw.Code != k.status || rw.Body.String() != k.body {
			t.Errorf("%s: %d %q, want %d %q", k.title, rw.Code, rw.Body, k.status, k.body)
		}
		if want := (leftOutValues{Title: k.title, Cover: StoredFile{Ref: "sent", Name: "sent.png", Type: "image/png", Size: 3}, Pass: "hunter2"}); leftOutGot != want {
			t.Errorf("%s: the function got %+v, want %+v", k.title, leftOutGot, want)
		}
	}
}
