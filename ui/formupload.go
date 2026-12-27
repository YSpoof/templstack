package ui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"

	"github.com/yspoof/templstack/internal/render"
)

// File uploads (form-uploads): a form whose input has a file field is a
// multipart form, whose body is bounded by its upload limit.

// formSetting is the FormOption of UploadLimit, Direct and Sensitive.
type formSetting struct {
	uploadLimit int64
	direct      *DirectUpload
	sensitive   []string // non-nil for Sensitive
}

func (formSetting) formOption() {}

// formOptions marks the sensitive fields of the form name among fields
// (Sensitive, panicking as it says), and returns its upload limit
// (uploadLimit), its direct upload hooks, nil without them
// (directOption), and what it declares with Refreshes (declaredItems).
func formOptions(name string, fields map[string]render.FormField, opts []FormOption) (limit int64, direct *DirectUpload, refreshes func() declared) {
	var limits []formSetting
	var directs []*DirectUpload
	var declared []RefreshOption
	for _, o := range opts {
		switch o := o.(type) {
		case RefreshOption:
			declared = append(declared, o)
		case formSetting:
			switch {
			case o.sensitive != nil:
				if err := render.SetSensitive(fields, o.sensitive); err != nil {
					panic(fmt.Sprintf("ui: form %q: %v", name, err))
				}
			case o.direct != nil:
				directs = append(directs, o.direct)
			default:
				limits = append(limits, o)
			}
		}
	}
	return uploadLimit(name, fields, limits), directOption(name, fields, directs, len(limits) > 0), declaredItems("form", name, declared)
}

// UploadLimit sets the most bytes the body of a submission of a form with
// a file field may hold, files and text values together, instead of 8 MiB;
// a larger body is answered 413 and the runtime sends none. A limit that is
// not positive, given twice, or given to a form without a file field
// panics, naming the form. Check the size or the type of one file in the
// form's function, and return Invalid for it.
func UploadLimit(bytes int64) FormOption { return formSetting{uploadLimit: bytes} }

// uploadLimit returns the upload limit of the form name with fields: 0 for
// a form without a file field, else its option's or the default.
func uploadLimit(name string, fields map[string]render.FormField, opts []formSetting) int64 {
	files := render.HasFiles(fields)
	switch {
	case len(opts) > 1:
		panic(fmt.Sprintf("ui: form %q: ui.UploadLimit is given %d times", name, len(opts)))
	case len(opts) == 1 && opts[0].uploadLimit <= 0:
		panic(fmt.Sprintf("ui: form %q: ui.UploadLimit(%d) is not positive", name, opts[0].uploadLimit))
	case len(opts) == 1 && !files:
		panic(fmt.Sprintf("ui: form %q: ui.UploadLimit is given, and the input has no file field", name))
	case len(opts) == 1:
		return opts[0].uploadLimit
	case files:
		return render.FormUploadBytes
	}
	return 0
}

func init() {
	render.FormUpload = func(name string) (int64, bool) {
		if f := lookupForm(name); f != nil && f.limit > 0 {
			return f.limit, true
		}
		return 0, false
	}
	render.FormRefreshes = func(name string) (shards, resources []string) {
		if f := lookupForm(name); f != nil {
			d := f.refreshes()
			return d.shards, d.resources
		}
		return nil, nil
	}
	render.FormDirect = func(name string) []string {
		if f := lookupForm(name); f != nil && f.direct != nil {
			return render.StoredFields(f.fields)
		}
		return nil
	}
}

// Progress returns the share of the body of the submission under way that
// was sent, from 0 to 1, for a form with a file field; 0 while the size is
// not known. It stays until the submission ends, then is 0. The browser
// gives it its meaning; on the server it is always 0.
func (f Form[T]) Progress() float64 { return 0 }

// Sent returns the bytes of the body of the submission under way sent so
// far, for a form with a file field, as Progress. On the server it is
// always 0.
func (f Form[T]) Sent() int { return 0 }

// Total returns the bytes of the whole body of the submission under way,
// for a form with a file field: the files, the text values and a few
// hundred bytes of multipart framing. As Progress, on the server it is
// always 0.
func (f Form[T]) Total() int { return 0 }

// Cancel, as a statement of an event handler, stops the request of the
// submission of f under way, of any form: Pending() becomes false, Failed()
// stays empty and the errors shown stay. It does nothing when no request is
// under way, its answer arrived included. A body that reached the server
// whole may have run the form's function: cancelling does not undo it. The
// browser gives it its meaning; on the server it does nothing.
func (f Form[T]) Cancel() {}

// multipartBoundary returns the boundary of a multipart/form-data body of
// r.
func multipartBoundary(r *http.Request) (string, bool) {
	media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	boundary := params["boundary"]
	return boundary, err == nil && media == "multipart/form-data" && boundary != ""
}

// decodeBody reads the body of the submission r to f, which checkForm
// bounded by the form's limit, as its content type, which formBodyType
// checked, says. A multipart body a middleware parsed already
// (r.MultipartForm) is decoded from that parse, by the same rules; serveForm
// removes its files. A URL-encoded body is decoded as sent (sentBody).
// cleanup removes what the decoding stored.
func decodeBody(r *http.Request, f *form) (values render.FormValues, cleanup func(), err error) {
	if f.limit == 0 {
		body, err := sentBody(r)
		if err != nil {
			return render.FormValues{}, nil, err
		}
		values, err = render.DecodeForm(body, f.typ, f.fields)
		return values, func() {}, err
	}
	if r.MultipartForm != nil {
		values, err = render.DecodeMultipartForm(r.MultipartForm, f.typ, f.fields)
		return values, func() {}, err
	}
	boundary, _ := multipartBoundary(r)
	return render.DecodeMultipart(r.Body, boundary, f.typ, f.fields)
}

// sentBody returns the URL-encoded body of r to decode, whole, as the
// visitor sent it: the body as it is (keptBody: what the page's middleware
// read of it, then the rest); when the middleware left another reader in
// its place, that reader, which may bound the body or give other bytes on
// purpose (one that decompresses), unless it reads empty: then it was read
// to its end, and the body is what the framework kept, the bytes the
// visitor sent, which the form's rules decode or refuse. One that reads
// empty while the request declares a length or r.PostForm holds pairs was
// read by a handler before the page, which the framework did not see:
// errBodyRead. A parse may leave r.PostForm empty (no valid pair), so the
// length tells; a body of unknown length (chunked) read without a parse
// cannot be told from an empty one, and is one. It is never decoded from
// r.PostForm: net/http drops a malformed pair there, which the form refuses.
func sentBody(r *http.Request) (io.Reader, error) {
	kept, unwrapped := r.Body.(*keptBody)
	body := bufio.NewReader(r.Body)
	if unwrapped {
		body = bufio.NewReader(kept.sent())
	}
	_, err := body.Peek(1)
	if behind, ok := r.Context().Value(keptKey{}).(*keptBody); ok && !unwrapped && err == io.EOF {
		body = bufio.NewReader(behind.sent())
		_, err = body.Peek(1)
	}
	switch {
	case err == io.EOF && (r.ContentLength > 0 || len(r.PostForm) > 0):
		return nil, errBodyRead
	case err != nil && err != io.EOF:
		return nil, err // the reader's own, as the body's bound
	}
	return body, nil
}

// errBodyRead is sentBody's error for a URL-encoded body a handler before
// the page read (r.FormValue, r.ParseForm, the bytes): serveForm answers 400 and logs
// bodyReadMessage, the application's mistake.
var errBodyRead = errors.New("the body was read before the page")

const bodyReadMessage = "ui: a handler before the page read the form's body, so the submission is refused: the page must get the body unread: " +
	"serve the page through the route tree, whose middleware may read the body, or do not read it (r.FormValue, r.ParseForm) before the page"

// removeParsed returns next, a middleware with what it wraps, followed by
// the removal of the temporary files of a multipart body parsed on the
// request next got (r.FormValue, r.ParseMultipartForm), also when the
// middleware answered itself. That request is a copy the framework made,
// and net/http removes only the files of the request it made itself: a
// middleware that parses and then refuses would leave a file for every
// refused upload. Removing twice does nothing.
func removeParsed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll() // nothing to do about a file that stays
			}
		}()
		next.ServeHTTP(rw, r)
	})
}
