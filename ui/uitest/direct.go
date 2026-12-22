package uitest

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Direct uploads (ui.Direct): the options that put a stored file in a
// submission, by uploading it as the runtime does or by sealing its token.

// stored is a stored file of a submission: a file to upload (Direct), one
// uploaded already (Stored, StoredExpired), or the text a browser without
// JavaScript sends (StoredAsText).
type stored struct {
	option string // its name, for a failure
	field  string
	file   *upload // Direct's
	// The others'.
	ref, name, typ string
	size           int64
	expires        time.Time // StoredExpired's; zero for a fresh token
	text           *string   // StoredAsText's
}

// Direct uploads the file filename holding content to the stored file
// field field (ui.StoredFile, []ui.StoredFile) of a form with ui.Direct, as
// the runtime does before Submit sends the form: the begin hook, a PUT of
// each part to its URL over a plain HTTP client (no cookies, the client's
// Origin, no redirect followed), sign for the parts without a URL, the
// complete hook; the stored token then goes in the submission as the
// field's value. The content type is mime.TypeByExtension's for the file
// name's extension, application/octet-stream when that gives none. A begin
// or complete refused with field errors (422) is the answer Submit
// returns, FormErrors reading them, and no submission is sent; any other
// failure fails the test, naming the step. The URLs are real: serve them
// from the test, such as with an httptest.Server, which a testing/synctest
// bubble does not reach. Give it several times for a field of several
// files.
func Direct(field, filename string, content []byte) SubmitOption {
	f := stored{field: field, file: &upload{field: field, filename: filename, contentType: typeOf(filename), content: content}}
	return SubmitOption{func(s *submission) { s.stored = append(s.stored, f) }}
}

// Stored puts in the submission the stored token of the stored file field
// field as the framework seals one once Complete accepted ref, for a file
// named name of type typ and size bytes: the form's function receives
// them, and no hook runs. A field that is no stored file field of the form
// fails the test.
func Stored(field, ref, name, typ string, size int64) SubmitOption {
	return storedOption(stored{option: "uitest.Stored", field: field, ref: ref, name: name, typ: typ, size: size})
}

// StoredExpired is Stored with a token whose life has ended: the
// submission gets the field error ui.UploadExpired, worded by
// ui.ProblemText, and the form's function does not run.
func StoredExpired(field, ref, name, typ string, size int64) SubmitOption {
	return storedOption(stored{option: "uitest.StoredExpired", field: field, ref: ref, name: name, typ: typ, size: size, expires: time.Unix(1, 0)})
}

// StoredAsText puts text in the submission as the value of the stored file
// field field, as a browser without JavaScript sends the chosen file's
// name: the submission gets the field error ui.UploadNeedsScript, worded
// by ui.ProblemText, and the form's function does not run. A field that is
// no stored file field of the form fails the test.
func StoredAsText(field, text string) SubmitOption {
	return storedOption(stored{option: "uitest.StoredAsText", field: field, text: &text})
}

// storedOption returns the option that adds f to a submission.
func storedOption(f stored) SubmitOption {
	return SubmitOption{func(s *submission) { s.stored = append(s.stored, f) }}
}

// withStored returns a copy of values with the value of each stored file
// of s added, for the form name, which posts to target, or the answer of a
// hook that refused one with field errors.
func (c *Client) withStored(values url.Values, target, name string, s submission) (url.Values, *Answer) {
	c.t.Helper()
	out := url.Values{}
	for key, list := range values {
		out[key] = slices.Clone(list)
	}
	key := ""
	if u, err := url.Parse(target); err == nil {
		key = u.Query().Get("_key")
	}
	for _, f := range s.stored {
		var value string
		if f.file != nil {
			if a := c.uploadDirect(target, f, &value); a != nil {
				return nil, a
			}
		} else {
			// Sealing checks the field, StoredAsText's too.
			token, err := link.SealStored(name, key, f.field, f.ref, f.name, f.typ, f.size, f.expires)
			if err != nil {
				c.t.Fatalf("%s: %v", f.option, err)
			}
			value = token
			if f.text != nil {
				value = *f.text
			}
		}
		out.Add(f.field, value)
	}
	return out, nil
}

// begunUpload is the answer of the begin hook.
type begunUpload struct {
	Token    string            `json:"token"`
	PartSize int64             `json:"partSize"`
	Parts    int               `json:"parts"`
	URLs     []string          `json:"urls"`
	Header   map[string]string `json:"header"`
	Collect  string            `json:"collect"`
	Signs    bool              `json:"signs"`
}

// uploadDirect uploads the file of f through the hooks of the form at
// target and sets token to its stored token, or returns the answer of a
// hook that refused it with field errors.
func (c *Client) uploadDirect(target string, f stored, token *string) *Answer {
	c.t.Helper()
	content := f.file.content
	var begun begunUpload
	if a := c.hook(target, "begin", map[string]any{"field": f.field, "name": f.file.filename, "type": f.file.contentType, "size": len(content)}, &begun); a != nil {
		return a
	}
	tags := []string{}
	for n := 1; n <= begun.Parts; n++ {
		if n > len(begun.URLs) {
			parts := []int{}
			for p := n; p <= begun.Parts && len(parts) < 100; p++ {
				parts = append(parts, p)
			}
			var signed struct {
				URLs []string `json:"urls"`
			}
			c.hook(target, "sign", map[string]any{"token": begun.Token, "parts": parts}, &signed)
			begun.URLs = append(begun.URLs, signed.URLs...)
		}
		start, end := min(int64(n-1)*begun.PartSize, int64(len(content))), int64(len(content))
		if begun.PartSize > 0 {
			end = min(int64(n)*begun.PartSize, end)
		}
		tags = append(tags, c.putPart(begun, n, f.file.filename, content[start:end]))
	}
	body := map[string]any{"token": begun.Token}
	if begun.Collect != "" {
		body["tags"] = tags
	}
	var completed struct {
		Stored  string `json:"stored"`
		Expires int64  `json:"expires"`
	}
	if a := c.hook(target, "complete", body, &completed); a != nil {
		return a
	}
	*token = completed.Stored
	return nil
}

// hook sends the hook word of the form at target with body, as the
// runtime does, and decodes its 200 answer into out. It returns the answer
// of a 422 of begin or complete, and fails the test for any other status.
func (c *Client) hook(target, word string, body any, out any) *Answer {
	c.t.Helper()
	payload, _ := json.Marshal(body) // strings, numbers and slices: cannot fail
	a := c.send(http.MethodPost, target+"&_upload="+word, link.CallRequest, "application/json", payload)
	switch {
	case a.Status == http.StatusUnprocessableEntity && word != "sign":
		return a
	case a.Status != http.StatusOK:
		c.t.Fatalf("uitest.Direct: %s: status %d: %s", word, a.Status, a.Body)
	}
	if err := json.Unmarshal([]byte(a.Body), out); err != nil {
		c.t.Fatalf("uitest.Direct: the answer of %s: %v", word, err)
	}
	return nil
}

// putPart sends part n of the upload begun, its bytes content, to its URL
// as the browser does, and returns the collected header of its answer, ""
// without one.
func (c *Client) putPart(begun begunUpload, n int, filename string, content []byte) string {
	c.t.Helper()
	r, err := http.NewRequest(http.MethodPut, begun.URLs[n-1], bytes.NewReader(content))
	if err != nil {
		c.t.Fatalf("uitest.Direct: part %d of %s: %v", n, filename, err)
	}
	for name, value := range begun.Header {
		r.Header.Set(name, value)
	}
	r.Header.Set("Origin", c.origin.String())
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(r)
	if err != nil {
		c.t.Fatalf("uitest.Direct: part %d of %s: %v", n, filename, err)
	}
	_ = res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		c.t.Fatalf("uitest.Direct: part %d of %s: status %d", n, filename, res.StatusCode)
	}
	if begun.Collect == "" {
		return ""
	}
	tags := res.Header.Values(begun.Collect)
	if len(tags) == 0 {
		c.t.Fatalf("uitest.Direct: part %d of %s: the answer has no %s header", n, filename, begun.Collect)
	}
	return tags[0]
}
