package blocks_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/ui"
)

// The server's 422 page shows each kind of control of a sensitive field,
// at the top and in a row, as its author wrote it, whatever was sent: a
// text input its own value, a password input none, a textarea its text,
// radios and a select and a multiple select the author's choice; but a
// checkbox written with Field, which the page shows unchecked
// (CheckboxInitialRef: the page shows an outcome of its form). The runtime
// restores the same state in place (browser/test/form.field.test.mjs).
func TestSecretKinds422Page(t *testing.T) {
	page := ui.Page(func(*http.Request) templ.Component { return view.FormSecretKinds() })
	sent := "Text=t&Pass=p&Note=n&Mode=x&Plan=a&Tags=a"
	r := httptest.NewRequest(http.MethodPost, "/?_form=blocks.secrets", strings.NewReader(sent+"&"+rowOf(sent)))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	rw := httptest.NewRecorder()
	page.ServeHTTP(rw, r)
	if rw.Code != http.StatusUnprocessableEntity {
		t.Fatalf("%d %s", rw.Code, rw.Body)
	}
	want := []string{`Text value "mine"`, `Pass value ""`, `Note text "author"`, `Agree=true unchecked`, `Mode=x unchecked`, `Mode=y checked`, `Plan selects ["b"]`, `Tags selects ["b"]`}
	var rows []string
	for _, s := range want {
		rows = append(rows, "Users.0."+s)
	}
	if got := controlStates(rw.Body.String()); !slices.Equal(got, append(want, rows...)) {
		t.Errorf("the 422 page shows\n%q\nwant\n%q", got, append(want, rows...))
	}
}

// rowOf returns the pairs of the URL-encoded body sent as the fields of row
// 0 of Users.
func rowOf(sent string) string {
	return "Users.0." + strings.ReplaceAll(sent, "&", "&Users.0.")
}

var (
	controlTag  = regexp.MustCompile(`(?s)<(input)\b([^>]*)>()|<(textarea|select)\b([^>]*)>(.*?)</(?:textarea|select)>`)
	selectedOpt = regexp.MustCompile(`<option value="([^"]*)"[^>]*\bselected\b`)
)

// attrValue returns the value of the attribute name among attrs, a tag's,
// and whether it is there.
func attrValue(attrs, name string) (string, bool) {
	m := regexp.MustCompile(`(?:^|\s)` + name + `(?:="([^"]*)")?(?:\s|/|$)`).FindStringSubmatch(attrs)
	if m == nil {
		return "", false
	}
	return html.UnescapeString(m[1]), true
}

// controlStates returns what each control of the form fields of body
// shows, in order: an input's value, or for a checkbox or radio NAME=VALUE
// and whether it is checked; a textarea's text; a select's selected values.
func controlStates(body string) []string {
	var states []string
	for _, m := range controlTag.FindAllStringSubmatch(body, -1) {
		if m[1] == "" {
			m = m[3:] // a textarea or a select
		}
		name, ok := attrValue(m[2], "name")
		if !ok {
			continue
		}
		switch typ, _ := attrValue(m[2], "type"); {
		case m[1] == "textarea":
			text := strings.TrimPrefix(m[3], "\n")
			states = append(states, name+` text "`+html.UnescapeString(text)+`"`)
		case m[1] == "select":
			marked := []string{}
			for _, o := range selectedOpt.FindAllStringSubmatch(m[3], -1) {
				marked = append(marked, `"`+o[1]+`"`)
			}
			states = append(states, name+" selects ["+strings.Join(marked, " ")+"]")
		case typ == "checkbox" || typ == "radio":
			value, _ := attrValue(m[2], "value")
			state := "unchecked"
			if _, on := attrValue(m[2], "checked"); on {
				state = "checked"
			}
			states = append(states, name+"="+value+" "+state)
		default:
			value, _ := attrValue(m[2], "value")
			states = append(states, name+` value "`+value+`"`)
		}
	}
	return states
}
