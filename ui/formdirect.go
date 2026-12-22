package ui

import (
	"crypto/hmac"
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Direct uploads (direct-uploads): the browser uploads the files of a
// form's stored file fields straight to storage, through URLs the
// application presigns in its hooks (formdirecthooks.go), and submits the
// form with a sealed token per file instead of its bytes.

// StoredFile is a file uploaded straight to storage, the value of a stored
// file field of a form's input (NewForm). Ref is what Begin returned, and
// Complete accepted: the framework vouches for it. Name, Type and Size are
// what the browser declared to Begin, untrusted: check the real size at
// the store. The zero value is no file chosen; a []StoredFile with none
// chosen is empty, not nil.
type StoredFile = render.StoredFile

// FileInfo is a file the browser is about to upload, as it declares it:
// Field the field path ("Cover", "Files"), Name its file name, Type its
// content type, Size its bytes. Every one but Field is the visitor's
// claim.
type FileInfo struct {
	Field string
	Name  string
	Type  string
	Size  int64
}

// Parts is an upload Begin prepared at the store. Ref is the application's
// reference of it, 1 to 1024 bytes of UTF-8 without control characters,
// which the framework seals and gives back to the hooks. Size is the bytes
// of each part, the last part taking the rest; 0 makes one part of the
// whole file; a file makes at most 10000 parts, and one that would make
// more is the field error UploadTooLarge ("is too large" by default), after Abort. URLs are the
// presigned URLs of parts 1, 2, ... in order: all of them, or the first
// ones when Sign is set. Each is https (http for a loopback host, or on a plain HTTP page:
// development mode, or without TLS through PlainHTTP), at most 8 KiB,
// without user information or fragment.
// Header is sent with every PUT, one value per name, at most 32 names, none
// a browser forbids. Collect is the response header kept of each part, such
// as "ETag", given to Complete; "" keeps none and Complete gets nil.
type Parts struct {
	Ref     string
	Size    int64
	URLs    []string
	Header  http.Header
	Collect string
}

// DirectUpload holds the hooks of a form's direct uploads (Direct). Each
// runs as a request to the form's own page, behind its middleware, with a
// Cx whose FormKey, cookies and session work; cx.Fail answers its status,
// and Redirect, Stay, Emit or Refresh in a hook is a 500, logged.
type DirectUpload struct {
	// Begin runs once per chosen file, before any byte is sent: authorize,
	// create the upload at the store, presign. An error made of Invalid is
	// a field error shown at once (it fails the file); any other error, or
	// a panic, is a 500, logged. An answer the framework refuses (Parts' rules) is a 500,
	// logged, after one call of Abort for its Ref when the Ref itself is
	// valid: the upload may exist at the store.
	Begin func(cx *Cx, f FileInfo) (Parts, error)
	// Sign, optional, returns the URLs of the parts asked for (numbers
	// from 1), in that order: for the parts Begin gave no URL, and once
	// again for a part whose URL answered 403 (expired). An error made of
	// Invalid fails the file; any other is a 500, logged.
	Sign func(cx *Cx, ref string, parts []int) ([]string, error)
	// Complete runs once every part answered 2xx; tags are the collected
	// header of each part in part order, nil without Collect. Check the
	// real size at the store here. An error made of Invalid is a field
	// error; any other a 500, logged.
	Complete func(cx *Cx, ref string, tags []string) error
	// Abort is best effort: on Cancel, a part that failed for good, or the
	// page left. It can arrive for an upload already completed (a cancel
	// that crosses complete, a visitor replaying the request): do nothing
	// unless the upload is still pending. A panic is logged.
	Abort func(cx *Cx, ref string)
	// HookLimit is how long the browser waits for the answer of each
	// begin, sign and complete: 0 for the default 30 seconds, NoLimit for
	// none, else from 1ms to about 24.8 days in whole milliseconds, as
	// TimeLimit takes it (another value panics, naming the form). A hook
	// without an answer within it fails its file, as a part that failed for
	// good does. The abort, sent with keepalive, has no limit.
	HookLimit time.Duration
}

// Direct makes the stored file fields of a form's input (StoredFile,
// []StoredFile) upload straight from the browser to storage, through the
// hooks of d; the page needs JavaScript to upload. A form with a stored
// file field needs it, and one without such a field, with a
// *multipart.FileHeader field or with UploadLimit may not have it: those,
// Direct given twice, and a nil Begin, Complete or Abort panic, naming the
// form.
func Direct(d DirectUpload) FormOption { return formSetting{direct: &d} }

// directOption returns the hooks of the form name, given as directs, after
// the checks of Direct; limited reports an UploadLimit.
func directOption(name string, fields map[string]render.FormField, directs []*DirectUpload, limited bool) *DirectUpload {
	stored := render.StoredFields(fields)
	fail := func(format string, args ...any) {
		panic(fmt.Sprintf("ui: form %q: ", name) + fmt.Sprintf(format, args...))
	}
	switch {
	case len(directs) > 1:
		fail("ui.Direct is given %d times", len(directs))
	case len(directs) == 0 && stored != nil:
		fail("the stored file field %s needs the option ui.Direct", stored[0])
	case len(directs) == 0:
		return nil
	case stored == nil:
		fail("ui.Direct is given, and the input has no ui.StoredFile field")
	case limited:
		fail("ui.Direct and ui.UploadLimit are given: the files go straight to storage, not through the server")
	case render.HasFiles(fields):
		fail("ui.Direct is given beside the *multipart.FileHeader field %s: a form's files go through the server or straight to storage", render.FileFields(fields)[0])
	}
	d := directs[0]
	if d.Begin == nil || d.Complete == nil || d.Abort == nil {
		fail("ui.Direct: Begin, Complete and Abort are required, Sign is optional")
	}
	return d
}

// hookMillis returns the hook limit of d, the hooks of the form name, as
// it travels (limitAsSent), 0 for the default and without d.
func (d *DirectUpload) hookMillis(name string) int64 {
	if d == nil || d.HookLimit == 0 {
		return 0
	}
	return limitAsSent(d.HookLimit, "form", name, "ui.DirectUpload's HookLimit "+d.HookLimit.String())
}

// Sealed tokens: "ts1." + the payload's JSON in unpadded base64url + "." +
// the tag, HMAC-SHA256 under the key of the token's kind of the token's
// scope (tokenScope), a line break and the text before the tag, in
// unpadded base64url. The form and its instance are in the tag only: a
// token opens for its own. A begun token travels between the hooks, a
// stored one in the submission.
const (
	tokenPrefix = "ts1."
	// maxToken bounds a token before it is hashed. A token made under the
	// rules of Begin's answer and of FileInfo fits it.
	maxToken = 8 << 10
	// tokenLife is how long a token opens after it was sealed.
	tokenLife = 24 * time.Hour
)

// uploadToken is the payload of a sealed token. A stored token leaves
// PartSize, Parts and Collect zero.
type uploadToken struct {
	Field    string `json:"p"`
	Ref      string `json:"r"`
	Name     string `json:"n"`
	Type     string `json:"t"`
	Size     int64  `json:"s"`
	PartSize int64  `json:"z,omitzero"`
	Parts    int    `json:"c,omitzero"`
	Collect  string `json:"h,omitzero"`
	Expires  int64  `json:"x"`
}

// begunKey and storedKey return the keys of the two kinds of token.
func begunKey() []byte  { return secretKeys.Load().begun }
func storedKey() []byte { return secretKeys.Load().stored }

// tokenScope returns the scope of the tokens of the instance key ("" for
// the form itself) of the form name: their name and key on two lines. A
// form's name holds no control character (namePattern, checked by NewForm),
// nor does an instance's key (render.ValidFormKey, checked by Form.At and
// by checkForm for a request's _key), so the scope reads one way only.
func tokenScope(name, key string) string { return name + "\n" + key }

// sealToken returns t sealed under key for scope (tokenScope), and its
// expiry, tokenLife from now in unix seconds.
func sealToken(key []byte, scope string, t uploadToken) (token string, expires int64) {
	return sealUntil(key, scope, t, time.Now().Add(tokenLife))
}

// sealUntil is sealToken for a token that expires at expires.
func sealUntil(key []byte, scope string, t uploadToken, expires time.Time) (token string, _ int64) {
	t.Expires = expires.Unix()
	payload, _ := json.Marshal(t) // strings and numbers: cannot fail
	body := tokenPrefix + base64.RawURLEncoding.EncodeToString(payload)
	return body + "." + tokenTag(key, scope, body), t.Expires
}

// openToken returns the payload of raw, a token sealed under key for
// scope, and whether it opens: at most maxToken bytes, before any
// hashing, its tag the one sealToken writes, and its payload decodes.
// expired reports a token whose life ended.
func openToken(key []byte, scope, raw string) (t uploadToken, ok, expired bool) {
	at := strings.LastIndexByte(raw, '.')
	if len(raw) > maxToken || !strings.HasPrefix(raw, tokenPrefix) || at < len(tokenPrefix) {
		return uploadToken{}, false, false
	}
	if !hmac.Equal([]byte(raw[at+1:]), []byte(tokenTag(key, scope, raw[:at]))) {
		return uploadToken{}, false, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(raw[len(tokenPrefix):at])
	if err != nil || json.Unmarshal(payload, &t) != nil {
		return uploadToken{}, false, false
	}
	return t, true, time.Now().Unix() > t.Expires
}

// tokenTag returns the tag of body, a token without its tag, for scope.
func tokenTag(key []byte, scope, body string) string { return sealTag(key, scope+"\n"+body) }

// openStored fills the stored file fields of values, a decoded submission
// of the form's instance of scope (tokenScope), from their tokens: each
// value that opens as a stored token of this instance and field is a file,
// in order; an expired one is the
// field error UploadExpired, any other UploadNeedsScript, as a browser
// without JavaScript sends a file's name; so is a reference given a second
// time in the submission, the fields taken in order of their paths. The
// first error of a field wins.
func openStored(values render.FormValues, f *form, scope string) {
	refs := map[string]bool{} // of the submission: each once
	for _, path := range slices.Sorted(maps.Keys(values.Stored)) {
		var files []StoredFile
		for _, raw := range values.Stored[path] {
			t, ok, expired := openToken(storedKey(), scope, raw)
			var problem render.Problem
			switch {
			case !ok || t.Field != path || refs[t.Ref]:
				problem = render.UploadNeedsScript
			case expired:
				problem = render.UploadExpired
			default:
				refs[t.Ref] = true
				files = append(files, StoredFile{Ref: t.Ref, Name: t.Name, Type: t.Type, Size: t.Size})
				continue
			}
			if _, set := values.Problems[path]; !set {
				values.Problems[path] = problem
			}
		}
		render.SetStored(values.Input, f.fields, path, files)
	}
}

func init() {
	link.SealStored = func(form, key, field, ref, name, typ string, size int64, expires time.Time) (string, error) {
		f := lookupForm(form)
		switch {
		case f == nil:
			return "", fmt.Errorf("the form %s was never created", form)
		case f.direct == nil || !isStored(f, field):
			return "", fmt.Errorf("%q is no stored file field of form %s", field, form)
		}
		if expires.IsZero() {
			expires = time.Now().Add(tokenLife)
		}
		token, _ := sealUntil(storedKey(), tokenScope(form, key), uploadToken{Field: field, Ref: ref, Name: name, Type: typ, Size: size}, expires)
		return token, nil
	}
}
