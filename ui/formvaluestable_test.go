package ui

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// sharedValues is the input of the form of browser/testdata/formvalues.json:
// a field of each kind of control, one the option Sensitive names, a row's
// that the generated code registered as a password input (Pin), and two
// (Pass, Code) it did not.
type sharedValues struct {
	Name   string
	Age    int
	Rate   float64
	Seats  *int
	Agree  bool
	Tags   []string
	Sizes  []int
	Secret string
	Pass   string
	Items  []struct {
		Title string
		Qty   int
		Pin   string
		Code  string
	}
	Avatar *multipart.FileHeader
}

func init() { registerPasswords(map[any][]string{(*sharedValues)(nil): {"Items.0.Pin"}}) }

var formSharedValues = NewForm("uiFormValues.shared", func(cx *Cx, in sharedValues) error {
	if in.Name == "again" {
		in.Age++
		in.Secret = "hunter2"
		return errors.Join(Again(in), Invalid("Name", "again"))
	}
	return Invalid("Name", "is taken")
}, Sensitive("Secret"))

// valuesTable is browser/testdata/formvalues.json.
type valuesTable struct {
	Comment   string   `json:"comment"`
	Type      string   `json:"type"`
	Sensitive []string `json:"sensitive"`
	Secret    string   `json:"secret"`
	Cases     []struct {
		Name      string              `json:"name"`
		Passwords []string            `json:"passwords"`
		Body      [][]string          `json:"body"`
		Texts     map[string][]string `json:"texts"`
		Input     jsontext.Value      `json:"input"`
	} `json:"cases"`
}

// submitParts posts the pairs of body to target as multipart/form-data;
// values, when not "", is the header by which the runtime asks for them.
func submitParts(t *testing.T, h http.Handler, target string, body [][]string, runtime bool, values string) *httptest.ResponseRecorder {
	t.Helper()
	var b strings.Builder
	w := multipart.NewWriter(&b)
	for _, p := range body {
		var part io.Writer
		var err error
		if len(p) == 3 {
			part, err = w.CreateFormFile(p[0], p[2])
		} else {
			part, err = w.CreateFormField(p[0])
		}
		if err == nil {
			_, err = io.WriteString(part, p[1])
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return submit(h, target, b.String(), runtime, func(r *http.Request) {
		r.Header.Set("Content-Type", w.FormDataContentType())
		if values != "" {
			r.Header.Set("X-Templstack-Values", values)
		}
	})
}

// sameJSON reports whether a and b hold the same JSON value.
func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := errors.Join(json.Unmarshal(a, &x), json.Unmarshal(b, &y)); err != nil {
		t.Fatalf("%v: %s and %s", err, a, b)
	}
	return reflect.DeepEqual(x, y)
}

// Every case of the shared table: what the document's 422 page gives
// f.Values, and the 422 in place carries, on request, as member o: the
// texts and the input of the table, and the secret nowhere.
func TestFormValuesTable(t *testing.T) {
	var table valuesTable
	readShared(t, "formvalues.json", &table)
	if _, sensitive := render.FormSpec("uiFormValues.shared"); !reflect.DeepEqual(sensitive, table.Sensitive) {
		t.Errorf("sensitive fields %v, the table's %v", sensitive, table.Sensitive)
	}
	const target = "/p?_form=uiFormValues.shared"
	for _, c := range table.Cases {
		var given jsontext.Value
		page := Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				for _, path := range c.Passwords {
					ref.FormField(ctx, formSharedValues, path, "password", "")
				}
				in := ref.FormValues(ctx, formSharedValues, sharedValues{Name: "initial"})
				// What the page's template reads of a password no list names is
				// its author's: the browser gets it blank.
				if len(c.Passwords) > 0 {
					in.Pass = ""
					for i := range in.Items {
						in.Items[i].Code = ""
					}
				}
				var err error
				given, err = render.EncodeValue(reflect.ValueOf(in))
				return err
			})
		})
		if rw := submitParts(t, page, target, c.Body, false, ""); rw.Code != http.StatusUnprocessableEntity || !sameJSON(t, given, c.Input) {
			t.Errorf("%s: the page: %d, Values gives %s, want %s", c.Name, rw.Code, given, c.Input)
		}
		rw := submitParts(t, page, target, c.Body, true, strings.Join(append([]string{"1"}, c.Passwords...), " "))
		var answer struct {
			Errors map[string]string  `json:"errors"`
			O      [][]jsontext.Value `json:"o"`
		}
		if err := json.Unmarshal(rw.Body.Bytes(), &answer, json.RejectUnknownMembers(true)); err != nil || rw.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: in place: %d %v %s", c.Name, rw.Code, err, rw.Body)
			continue
		}
		texts, _ := json.Marshal(c.Texts)
		if len(answer.Errors) == 0 || len(answer.O) != 1 || len(answer.O[0]) != 4 || string(answer.O[0][0]) != `"uiFormValues.shared"` || string(answer.O[0][1]) != `""` ||
			!sameJSON(t, answer.O[0][2], texts) || !sameJSON(t, answer.O[0][3], c.Input) {
			t.Errorf("%s: in place: %s\nwant texts %s, input %s", c.Name, rw.Body, texts, c.Input)
		}
		if strings.Contains(rw.Body.String(), table.Secret) {
			t.Errorf("%s: the answer holds the secret: %s", c.Name, rw.Body)
		}
	}
}

// Without the header the answer in place is the errors alone, as before; a
// path of the header that names no field, or one longer than any, is left
// aside; the key of an instance is member o's.
func TestFormValuesAsked(t *testing.T) {
	page := emptyPage()
	body := [][]string{{"Name", "ann"}, {"Secret", "hunter2"}}
	if got := submitParts(t, page, "/p?_form=uiFormValues.shared", body, true, "").Body.String(); got != `{"errors":{"Name":"is taken"}}` {
		t.Errorf("not asked: %s", got)
	}
	got := submitParts(t, page, "/p?_form=uiFormValues.shared&_key=k+1", body, true, "1 Nope Items Items.Pin Items.9.Nope . Name.0 "+strings.Repeat("A", 300)).Body.String()
	if !strings.Contains(got, `"o":[["uiFormValues.shared","k 1",{"Name":["ann"]},{"Name":"ann",`) || strings.Contains(got, "hunter2") {
		t.Errorf("asked: %s", got)
	}
	// A field's text has no limit of its own: a submission over the limits is
	// refused whole, so no failure holds a text too long.
	long := [][]string{{"Name", strings.Repeat("a", render.FormBodyBytes+1)}}
	if rw := submitParts(t, page, "/p?_form=uiFormValues.shared", long, true, "1"); rw.Code != http.StatusRequestEntityTooLarge || strings.Contains(rw.Body.String(), "aaa") {
		t.Errorf("too long: %d %.80s", rw.Code, rw.Body)
	}
	// Only a failure carries it, and only one of the runtime's submissions:
	// a document's answer is the page.
	if got := submitParts(t, page, "/p?_form=uiFormValues.shared", body, false, "1").Body.String(); strings.Contains(got, `{"errors"`) {
		t.Errorf("a document submission: %s", got)
	}
}

// unencodableSeats is a named pointer type, which a form takes and the
// reactive values do not.
type unencodableSeats *int

var formUnencodable = NewForm("uiFormValues.unencodable", func(*Cx, struct {
	Name  string
	Seats unencodableSeats
}) error {
	return Invalid("Name", "is taken")
})

// An input that cannot be encoded travels as null beside the texts sent, on
// the document's 422 page, which renders, and in the answer in place.
func TestFormValuesUnencodableInput(t *testing.T) {
	withPageData(t)
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			in := ref.FormValues(ctx, formUnencodable, struct {
				Name  string
				Seats unencodableSeats
			}{})
			_, err := fmt.Fprintf(w, "<p>%s %d</p>", in.Name, *in.Seats)
			return err
		})
	})
	const target, body = "/p?_form=uiFormValues.unencodable", "Name=ann&Seats=2"
	const want = `"o":[["uiFormValues.unencodable","",{"Name":["ann"],"Seats":["2"]},null]]`
	if rw := submit(page, target, body, false, nil); rw.Code != http.StatusUnprocessableEntity || !strings.Contains(rw.Body.String(), "<p>ann 2</p>") || !strings.Contains(rw.Body.String(), want) {
		t.Errorf("the page: %d %s", rw.Code, rw.Body)
	}
	got := submit(page, target, body, true, func(r *http.Request) { r.Header.Set(valuesHeader, "1") }).Body.String()
	if got != `{"errors":{"Name":"is taken"},`+want+`}` {
		t.Errorf("in place: %s", got)
	}
}

// emptyPage is a page that shows nothing.
func emptyPage() http.Handler { return Page(func(*http.Request) templ.Component { return text("") }) }
