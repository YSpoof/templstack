package uitest

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// bodySpy is a spy that also keeps the body of each request.
type bodySpy struct {
	spy
	bodies [][]byte
}

func (s *bodySpy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.bodies = append(s.bodies, body)
	s.mu.Unlock()
	r.Body = io.NopCloser(bytes.NewReader(body))
	s.spy.ServeHTTP(w, r)
}

// Requirement "Submitting a form", without JavaScript, and scenario "Flash
// before a redirect": the body sent decodes with render.DecodeForm.
func TestSubmit(t *testing.T) {
	inModes(t, func(t *testing.T) {
		s := &bodySpy{spy: spy{h: fixture.App()}}
		c := New(t, s)
		a := c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}, "Age": {"42"}})
		if a.Status != http.StatusSeeOther || a.Redirect() != "/welcome" {
			t.Errorf("success: %d %q", a.Status, a.Redirect())
		}
		if kind, text := a.Flash(); kind != "success" || text != "Saved" {
			t.Errorf("flash: %q %q", kind, text)
		}
		r := s.last()
		if r.URL.RequestURI() != "/signup?_form=fixture.signUp" || r.Header.Get("Origin") != "https://localhost" || r.Header.Values("X-Templstack-Request") != nil {
			t.Errorf("request: %s %v", r.URL, r.Header)
		}
		fields, _ := render.FormFields(reflect.TypeFor[fixture.SignUpInput]())
		got, err := render.DecodeForm(bytes.NewReader(s.bodies[len(s.bodies)-1]), reflect.TypeFor[fixture.SignUpInput](), fields)
		if err != nil || got.Input.Interface() != (fixture.SignUpInput{Name: "linus", Age: 42}) {
			t.Errorf("DecodeForm: %v %v", got.Input, err)
		}
		if page := c.Get("/welcome"); !strings.Contains(page.Clean(), `<p class="flash flash-success">Saved</p>`) {
			t.Errorf("the destination's flash:\n%s", page.Body)
		}
		a = c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}, "Age": {"12"}})
		if a.Status != http.StatusUnprocessableEntity || !strings.Contains(a.Clean(), `<span class="age-error">must be 13 or older</span>`) || a.FormErrors() != nil {
			t.Errorf("failure: %d\n%s", a.Status, a.Clean())
		}
		// An instance (Form.At) posts with its key: its failure is not the
		// page's keyless form's.
		a = c.Submit("/signup", fixture.SignUp.At("7"), url.Values{"Name": {"linus"}, "Age": {"12"}})
		if r := s.last(); r.URL.RequestURI() != "/signup?_form=fixture.signUp&_key=7" || a.Status != http.StatusUnprocessableEntity || strings.Contains(a.Clean(), "must be 13 or older") {
			t.Errorf("instance: %s %d\n%s", r.URL, a.Status, a.Clean())
		}
		a = c.Submit("/signup", fixture.SignUp.At("7"), url.Values{"Name": {"linus"}, "Age": {"12"}}, InPlace())
		if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || errs["Age"] != "must be 13 or older" {
			t.Errorf("instance in place: %d %v", a.Status, errs)
		}
	})
}

// Scenarios "Rows" and "Row error": a form's rows are sent by their names;
// the error of a row's field comes under its full path, in place and in the
// page rendered again.
func TestSubmitRows(t *testing.T) {
	c := New(t, fixture.App())
	a := c.Submit("/signup", fixture.Order, url.Values{"Items.0.Description": {"Pump"}, "Items.1.Description": {"Hose"}}, InPlace())
	if stayed, _ := a.Stayed(); !stayed || !reflect.DeepEqual(fixture.LastItems(), []fixture.OrderItem{{Description: "Pump"}, {Description: "Hose"}}) {
		t.Errorf("two rows: %d, rows %v", a.Status, fixture.LastItems())
	}
	missing := url.Values{"Items.0.Key": {"1"}, "Items.0.Description": {"Pump"}, "Items.1.Key": {"2"}, "Items.1.Description": {""}}
	a = c.Submit("/signup", fixture.Order, missing, InPlace())
	if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || !reflect.DeepEqual(errs, map[string]string{"Items.1.Description": "is required"}) {
		t.Errorf("row error in place: %d %v", a.Status, errs)
	}
	a = c.Submit("/signup", fixture.Order, missing)
	if want := `<input name="Items.1.Description" value=""> <span class="row-error">is required</span>`; a.Status != http.StatusUnprocessableEntity || !strings.Contains(a.Clean(), want) {
		t.Errorf("row error: %d, no %s in\n%s", a.Status, want, a.Clean())
	}
}

// Requirement "Answers to a submission", in place, and scenario "Flash in
// place".
func TestSubmitInPlace(t *testing.T) {
	c := New(t, fixture.App())
	a := c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"ada"}, "Age": {"42"}}, InPlace())
	if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || !reflect.DeepEqual(errs, map[string]string{"": "This name is taken: try another."}) {
		t.Errorf("name taken: %d %v", a.Status, errs)
	}
	a = c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}, "Age": {"42"}}, InPlace())
	if a.Status != http.StatusNoContent || a.Redirect() != "/welcome" || a.FormErrors() != nil {
		t.Errorf("success in place: %d %q", a.Status, a.Redirect())
	}
	if stayed, _ := a.Stayed(); stayed {
		t.Error("a redirect stays")
	}
	for keep, values := range map[bool]url.Values{false: {"Note": {"x"}}, true: {"Note": {"x"}, "Keep": {"on"}}} {
		a := c.Submit("/signup", fixture.Dialog, values, InPlace())
		stayed, kept := a.Stayed()
		kind, text := a.Flash()
		if a.Status != http.StatusNoContent || !stayed || kept != keep || kind != "info" || text != "Noted" {
			t.Errorf("stay, keep %v: %d %v %v %q %q", keep, a.Status, stayed, kept, kind, text)
		}
	}
}

// Wrong values fail the test before any request.
func TestSubmitRefused(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	mustFail(t, func(ft testing.TB) { c.With(ft).Submit("/signup", fixture.Greet, nil) }, "uitest.Submit", "is no form")
	mustFail(t, func(ft testing.TB) { c.With(ft).Submit("signup", fixture.SignUp, nil) }, "uitest.Submit", `"signup"`)
	mustFail(t, func(ft testing.TB) { c.With(ft).Submit("/signup", fixture.SignUp, nil, SubmitOption{}) }, "uitest.Submit", "an option")
	mustFail(t, func(ft testing.TB) {
		c.With(ft).Submit("/signup", fixture.SignUp, nil, File("Name", "a.png", nil))
	}, "uitest.Submit", `"Name" is no file field of form fixture.signUp`)
	if s.count() != 0 {
		t.Errorf("%d requests sent", s.count())
	}
}

// The multipart body of a submission is the one a browser sends: the text
// values, each file with its name and type, and the empty part of a file
// field with no file chosen; mime/multipart reads it back.
func TestMultipartBody(t *testing.T) {
	values := url.Values{"Name": {"ana"}, "Tags": {"a", "b"}}
	files := []upload{
		File("Avatar", "a.png", []byte("PNG")).file(),
		File("Docs", "notes.zzz", []byte("1")).file(),
		FileType("Docs", "b.bin", "application/x-b", []byte("2")).file(),
	}
	contentType, body := multipartBody(values, []string{"Avatar", "Docs", "Empty"}, files)
	media, params, err := mime.ParseMediaType(contentType)
	if err != nil || media != "multipart/form-data" {
		t.Fatalf("content type %q: %v", contentType, err)
	}
	type part struct{ name, filename, contentType, content string }
	var got []part
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	for {
		p, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(p)
		got = append(got, part{p.FormName(), p.FileName(), p.Header.Get("Content-Type"), string(content)})
		if p.FormName() == "Empty" && !strings.Contains(p.Header.Get("Content-Disposition"), `filename=""`) {
			t.Errorf("the empty part: %v", p.Header)
		}
	}
	want := []part{
		{"Name", "", "", "ana"},
		{"Tags", "", "", "a"},
		{"Tags", "", "", "b"},
		{"Avatar", "a.png", "image/png", "PNG"},
		{"Docs", "notes.zzz", "application/octet-stream", "1"},
		{"Docs", "b.bin", "application/x-b", "2"},
		{"Empty", "", "application/octet-stream", ""},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parts:\n got %v\nwant %v", got, want)
	}
	form, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(1 << 20)
	if err != nil || len(form.File["Docs"]) != 2 || form.File["Avatar"][0].Filename != "a.png" || form.Value["Name"][0] != "ana" {
		t.Errorf("ReadForm: %v %v", form, err)
	}
}

// file returns the upload an option of File or FileType adds.
func (o SubmitOption) file() upload {
	var s submission
	o.apply(&s)
	return s.files[0]
}

// Requirement "Files": a file with its name, type and content; no file
// chosen arrives as nil.
func TestSubmitFiles(t *testing.T) {
	s := &bodySpy{spy: spy{h: fixture.App()}}
	c := New(t, s)
	data := []byte("\x89PNG")
	if a := c.Submit("/signup", fixture.Avatar, url.Values{}, File("Avatar", "a.png", data), File("Photos", "b.jpg", nil), File("Photos", "c.jpg", nil)); a.Status != http.StatusSeeOther {
		t.Fatalf("upload: %d %s", a.Status, a.Body)
	}
	_, params, _ := mime.ParseMediaType(s.last().Header.Get("Content-Type"))
	typ := reflect.TypeFor[fixture.AvatarInput]()
	fields, _ := render.FormFields(typ)
	decoded, cleanup, err := render.DecodeMultipart(bytes.NewReader(s.bodies[len(s.bodies)-1]), params["boundary"], typ, fields)
	if err != nil {
		t.Fatalf("DecodeMultipart: %v", err)
	}
	defer cleanup()
	if in := decoded.Input.Interface().(fixture.AvatarInput); in.Avatar == nil || in.Avatar.Filename != "a.png" || len(in.Photos) != 2 {
		t.Errorf("DecodeMultipart: %+v", in)
	}
	if got := fixture.LastAvatar(); got != (fixture.AvatarReceived{Chosen: true, Name: "a.png", Type: "image/png", Content: string(data), Photos: 2}) {
		t.Errorf("upload: %+v", got)
	}
	if a := c.Submit("/signup", fixture.Avatar, nil, InPlace()); a.Status != http.StatusNoContent || fixture.LastAvatar() != (fixture.AvatarReceived{}) {
		t.Errorf("no file chosen: %d %+v", a.Status, fixture.LastAvatar())
	}
}

// The entries of browser/testdata/forms.json: a value's line breaks are
// sent as CRLF in both encodings, a file's name too, escaped in its part
// as browsers escape it.
func TestBrowserEntries(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Entries []struct {
			Typed string `json:"typed"`
			File  bool   `json:"file"`
			Sent  string `json:"sent"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(data, &table); err != nil || len(table.Entries) < 3 {
		t.Fatalf("forms.json: %v", err)
	}
	for _, e := range table.Entries {
		values, files, fileFields := url.Values{"Note": {e.Typed}}, []upload(nil), []string{"Doc"}
		if e.File {
			values, files = url.Values{}, []upload{File("Doc", e.Typed, []byte("x")).file()}
		} else if got, _ := url.ParseQuery(browserValues(values).Encode()); got.Get("Note") != e.Sent {
			t.Errorf("%q URL-encoded: %q, want %q", e.Typed, got.Get("Note"), e.Sent)
		}
		contentType, body := multipartBody(values, fileFields, files)
		_, params, _ := mime.ParseMediaType(contentType)
		form, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(1 << 20)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case e.File && form.File["Doc"][0].Filename != dispositionEscaper.Replace(e.Sent):
			t.Errorf("file %q: %q", e.Typed, form.File["Doc"][0].Filename)
		case !e.File && form.Value["Note"][0] != e.Sent:
			t.Errorf("%q multipart: %q, want %q", e.Typed, form.Value["Note"][0], e.Sent)
		}
	}
}

// What the server decodes: a quote in a file's name percent-encoded, as
// from a browser, and a value's line break as CRLF, in both encodings.
func TestSubmitBrowserText(t *testing.T) {
	c := New(t, fixture.App())
	c.Submit("/signup", fixture.Avatar, url.Values{"Title": {"one\ntwo"}}, File("Avatar", `a"b\c.png`, []byte("x")))
	if got := fixture.LastAvatar(); got.Name != `a%22b\c.png` || got.Title != "one\r\ntwo" {
		t.Errorf("multipart: %+v", got)
	}
	c.Submit("/signup", fixture.Dialog, url.Values{"Note": {"one\ntwo"}}, InPlace())
	if got := fixture.LastNote(); got != "one\r\ntwo" {
		t.Errorf("URL-encoded: %q", got)
	}
}
