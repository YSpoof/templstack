package uitest

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// SubmitOption is an option of Client.Submit: InPlace, InPlaceValues, File,
// FileType, Direct, Stored, StoredExpired or StoredAsText.
type SubmitOption struct {
	apply func(*submission)
}

// submission is what the options of one Submit say.
type submission struct {
	inPlace bool
	// values says that InPlaceValues was given, passwords the paths it names.
	values    bool
	passwords []string
	files     []upload
	stored    []stored // direct.go
}

// upload is a file of a submission.
type upload struct {
	field, filename, contentType string
	content                      []byte
}

// InPlace submits the form as the runtime does, with JavaScript: a success
// answers with the runtime's 204 redirect or a stay, a failure with 422 and
// the field errors, which Answer.FormErrors reads. The errors are all a
// browser gets on a page where the application's code renders no form; one
// that renders forms or their values in the browser gets the texts sent
// too: InPlaceValues.
func InPlace() SubmitOption {
	return SubmitOption{func(s *submission) { s.inPlace = true }}
}

// InPlaceValues is InPlace from a page where the application's code renders
// a form or its values in the browser, as f.Field and f.Values in a
// reactive block do: the runtime then asks for what was sent too
// (X-Templstack-Values), and the 422 of a refused submission gives it back
// beside the errors, which Answer.SentBack reads. The server leaves out the
// fields it knows as secrets: those of ui.Sensitive, the password inputs of
// the templates, files and stored files. passwords are the field paths of
// the password inputs it does not know, of raw HTML or of a name computed
// at run time (Items.0.Pin for a row's, once for every row), which the
// runtime names in the request and the answer leaves out as well. Name only
// inputs the page shows as type="password": the browser names no other, so
// a field named here and shown as text would be withheld in the test alone.
func InPlaceValues(passwords ...string) SubmitOption {
	return SubmitOption{func(s *submission) {
		s.inPlace, s.values = true, true
		s.passwords = append(s.passwords, passwords...)
	}}
}

// File adds the file filename holding content to the file field field, its
// content type as mime.TypeByExtension gives it for the file name's
// extension, application/octet-stream when that gives none. Give it
// several times for a field of several files.
func File(field, filename string, content []byte) SubmitOption {
	return FileType(field, filename, typeOf(filename), content)
}

// typeOf returns the content type of a file named filename, as File and
// Direct state it.
func typeOf(filename string) string {
	if contentType := mime.TypeByExtension(path.Ext(filename)); contentType != "" {
		return contentType
	}
	return "application/octet-stream"
}

// FileType is File with the content type stated.
func FileType(field, filename, contentType string, content []byte) SubmitOption {
	f := upload{field: field, filename: filename, contentType: contentType, content: content}
	return SubmitOption{func(s *submission) { s.files = append(s.files, f) }}
}

// Submit posts values to the URL the form declared as form posts to from
// page, a path with an optional query, as a browser without JavaScript does,
// or with InPlace or InPlaceValues as the runtime does. Field names are those of the form,
// rows included (Items.0.Description); values may hold what the form's
// input cannot, such as "abc" for an int. A form with a file field is sent
// as multipart/form-data, a file field without File as the empty part a
// browser sends; any other form URL-encoded. A stored file field (ui.Direct)
// without Direct, Stored, StoredExpired or StoredAsText is not sent, as
// the runtime sends no file chosen. form may be an instance,
// f.At(key): the submission carries its key.
func (c *Client) Submit(page string, form any, values url.Values, options ...SubmitOption) *Answer {
	c.t.Helper()
	c.checkPath("uitest.Submit", page)
	target, name, err := link.FormTarget(page, form)
	if err != nil {
		c.t.Fatalf("uitest.Submit: %v", err)
	}
	var s submission
	for _, o := range options {
		if o.apply == nil {
			c.t.Fatalf("uitest.Submit: an option not made by InPlace, InPlaceValues, File, FileType, Direct, Stored, StoredExpired or StoredAsText")
		}
		o.apply(&s)
	}
	fileFields := link.FormFiles(name)
	for _, f := range s.files {
		if !slices.Contains(fileFields, f.field) {
			c.t.Fatalf("uitest.Submit: %q is no file field of form %s", f.field, name)
		}
	}
	for _, path := range s.passwords {
		if path == "" || strings.ContainsFunc(path, unicode.IsSpace) {
			c.t.Fatalf("uitest.InPlaceValues: %q is no field path", path)
		}
	}
	// The placements of Showing and the sets of ShowingResources, checked
	// before any request.
	var pairs url.Values
	if len(c.showing)+len(c.showingResources) > 0 {
		if !s.inPlace {
			c.t.Fatalf("uitest.Submit: Showing and ShowingResources need InPlace: a document submission carries no shard or resource")
		}
		if pairs, err = link.FormRiders(name, c.riders("uitest.Submit"), c.reads()); err != nil {
			c.t.Fatalf("uitest.Submit: %v", err)
		}
	}
	values, refused := c.withStored(values, target, name, s)
	if refused != nil {
		return refused
	}
	for pair, value := range pairs {
		values[pair] = value // withStored returned a copy
	}
	kind := link.Submission
	if s.inPlace {
		kind = link.SubmissionInPlace
	}
	contentType, body := "application/x-www-form-urlencoded", []byte(browserValues(values).Encode())
	if len(fileFields) > 0 {
		contentType, body = multipartBody(values, fileFields, s.files)
	}
	r := c.request(http.MethodPost, target, kind, contentType, body)
	if s.values {
		r.Header.Set("X-Templstack-Values", strings.Join(append([]string{"1"}, s.passwords...), " "))
	}
	a := c.serve(r)
	a.sent = c.readKeys("uitest.Submit")
	return a
}

// browserLines writes the line breaks of a form's names and values as a
// browser's form data holds them: CRLF (browser/testdata/forms.json,
// entries).
var browserLines = strings.NewReplacer("\r\n", "\r\n", "\r", "\r\n", "\n", "\r\n")

// dispositionEscaper escapes a name or a file name in a part's
// Content-Disposition as browsers do: percent-encoded quote, CR and LF; a
// backslash stays.
var dispositionEscaper = strings.NewReplacer("\n", "%0A", "\r", "%0D", `"`, "%22")

// browserValues returns values with the line breaks a browser sends.
func browserValues(values url.Values) url.Values {
	out := url.Values{}
	for key, list := range values {
		for _, v := range list {
			out.Add(browserLines.Replace(key), browserLines.Replace(v))
		}
	}
	return out
}

// multipartBody returns the content type and the body of a multipart
// submission as a browser sends it: the text values, then each file field
// with its files, or with the empty part of no file chosen.
func multipartBody(values url.Values, fileFields []string, files []upload) (contentType string, body []byte) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	// A bytes.Buffer does not fail, so neither do the writes.
	values = browserValues(values)
	for _, key := range slices.Sorted(maps.Keys(values)) {
		for _, v := range values[key] {
			writePart(w, key, nil, "", []byte(v))
		}
	}
	for _, field := range fileFields {
		chosen := false
		for _, f := range files {
			if f.field == field {
				writePart(w, field, &f.filename, f.contentType, f.content)
				chosen = true
			}
		}
		if !chosen {
			empty := ""
			writePart(w, field, &empty, "application/octet-stream", nil)
		}
	}
	_ = w.Close()
	return w.FormDataContentType(), buf.Bytes()
}

// writePart writes the part of the field name holding content: a file
// named *filename of contentType, or a text value without a file name.
func writePart(w *multipart.Writer, name string, filename *string, contentType string, content []byte) {
	disposition := `form-data; name="` + dispositionEscaper.Replace(browserLines.Replace(name)) + `"`
	h := textproto.MIMEHeader{}
	if filename != nil {
		disposition += `; filename="` + dispositionEscaper.Replace(browserLines.Replace(*filename)) + `"`
		h.Set("Content-Type", contentType)
	}
	h.Set("Content-Disposition", disposition)
	part, _ := w.CreatePart(h)
	_, _ = part.Write(content)
}

// FormErrors returns the field errors of the 422 answer to a submission in
// place, keyed by field path (Address.City, Items.1.Description), "" for the
// form's own error; an empty map when there are none, and nil for any other
// answer. A submission without JavaScript gets the page again instead, which
// Answer.Clean shows.
func (a *Answer) FormErrors() map[string]string {
	a.t.Helper()
	errs, err := link.ReadFormErrors(a.Status, a.Header, []byte(a.Body))
	if err != nil {
		a.t.Fatalf("uitest.FormErrors: %v", err)
	}
	return errs
}

// SentBack returns the texts that the 422 answer to a submission in place
// gives back to the browser beside the errors, by field path
// (Items.1.Description), for a submission with InPlaceValues: what the
// visitor sent or, after ui.Again, the texts of the input the function gave.
// A test that a secret does not come back asserts that its path is not among
// them, and that Body holds no text of it: Body also carries the input as
// values. It fails the test for an answer that gives no values back, as one
// to InPlace alone, one without JavaScript or a success: a secret missing
// there proves nothing.
func (a *Answer) SentBack() url.Values {
	a.t.Helper()
	errs, err := link.ReadFormErrors(a.Status, a.Header, []byte(a.Body))
	if err != nil {
		a.t.Fatalf("uitest.SentBack: %v", err)
	}
	var answer struct {
		Outcome jsontext.Value `json:"o"`
	}
	if errs != nil {
		_ = json.Unmarshal([]byte(a.Body), &answer) // ReadFormErrors read it
	}
	texts, ok := render.ReadOutcome(answer.Outcome)
	if !ok {
		a.t.Fatalf("uitest.SentBack: the answer, of status %d, gives no values back: only a refused submission with InPlaceValues gets them", a.Status)
	}
	return texts
}

// Stayed reports whether the answer is a success that stays on the page, as
// a form's function asks with cx.Stay for a submission in place, and whether
// the controls keep their values, cx.Stay(ui.KeepValues).
func (a *Answer) Stayed() (stayed, keepValues bool) {
	a.t.Helper()
	return link.ReadStay(a.Status, a.Header)
}

// Flash returns the kind and the text of the flash the answer delivers:
// by the cookie of a redirect, in the form of the client's requests (for a
// NewPlain client of a local host, whichever form the handler wrote), which
// the client keeps for the destination's render, or by the header of an
// answer that does not navigate. It returns two empty strings when the
// answer delivers none.
func (a *Answer) Flash() (kind, text string) {
	a.t.Helper()
	kind, text = link.ReadFlash(a.Status, a.Header, a.plain)
	if kind == "" && a.local {
		return link.ReadFlash(a.Status, a.Header, true)
	}
	return kind, text
}
