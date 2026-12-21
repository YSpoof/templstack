package ui

import (
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// Direct uploads (direct-uploads): the option, the sealed tokens and the
// submission; the hooks are in formdirecthooks_test.go.

type directInput struct {
	Title string
	Cover StoredFile
	Files []StoredFile
}

// directRecord is what the hooks and the function of the test forms saw.
type directRecord struct {
	begun     []FileInfo
	signed    [][]int
	completed []string
	tags      [][]string
	aborted   []string
	runs      int
	got       directInput
}

// directLog records the hooks' calls and the last input of the function.
var directLog directRecord

// directBegin is the Begin of the test forms, which a test replaces
// (withBegin): by default parts of 8 bytes, a URL each, ETag collected.
var directBegin = defaultBegin

func defaultBegin(cx *Cx, f FileInfo) (Parts, error) {
	urls := make([]string, max(1, (f.Size+7)/8))
	for i := range urls {
		urls[i] = fmt.Sprintf("https://store.example/%s?part=%d", url.PathEscape(f.Name), i+1)
	}
	return Parts{Ref: "ref:" + f.Name, Size: 8, URLs: urls, Collect: "ETag"}, nil
}

// withBegin makes begin the tests forms' Begin until the test ends.
func withBegin(t *testing.T, begin func(cx *Cx, f FileInfo) (Parts, error)) {
	directBegin = begin
	t.Cleanup(func() { directBegin = defaultBegin })
}

var directHooks = DirectUpload{
	Begin: func(cx *Cx, f FileInfo) (Parts, error) {
		directLog.begun = append(directLog.begun, f)
		return directBegin(cx, f)
	},
	Sign: func(cx *Cx, ref string, parts []int) ([]string, error) {
		directLog.signed = append(directLog.signed, parts)
		urls := make([]string, len(parts))
		for i, n := range parts {
			urls[i] = fmt.Sprintf("https://store.example/signed?part=%d", n)
		}
		switch ref {
		case "ref:short.bin":
			return urls[1:], nil
		case "ref:badsign.bin":
			urls[0] = "ftp://store.example/a"
		}
		return urls, nil
	},
	Complete: func(cx *Cx, ref string, tags []string) error {
		directLog.completed = append(directLog.completed, ref)
		directLog.tags = append(directLog.tags, tags)
		if ref == "ref:big.bin" {
			return Invalid("Cover", "is too large")
		}
		return nil
	},
	Abort: func(cx *Cx, ref string) {
		directLog.aborted = append(directLog.aborted, ref)
		if ref == "ref:panic.bin" {
			panic("boom")
		}
	},
}

// saveDirect records the input; Title says what it returns.
func saveDirect(cx *Cx, in directInput) error {
	directLog.runs++
	directLog.got = in
	switch in.Title {
	case "invalid":
		return Invalid("Title", "is taken")
	case "again":
		return Again(in)
	}
	return nil
}

var (
	formDirect       = NewForm("formsDirect", saveDirect, Direct(directHooks))
	formDirectNoSign = NewForm("formsDirectNoSign", saveDirect, Direct(DirectUpload{Begin: directHooks.Begin, Complete: directHooks.Complete, Abort: directHooks.Abort}))
)

// directPage shows the direct form's error of Cover and the Ref of the
// Cover of its values.
var directPage = Page(func(*http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		v := ref.FormValues(ctx, formDirect, directInput{})
		_, err := fmt.Fprintf(w, "<p>%s|%s</p>", ref.FormError(ctx, formDirect, "Cover"), v.Cover.Ref)
		return err
	})
})

// resetDirect clears directLog.
func resetDirect() { directLog = directRecord{} }

// Requirement "The direct upload option": every refused combination
// panics at start, naming the form.
func TestDirectOptionPanics(t *testing.T) {
	type cover struct{ Cover StoredFile }
	type mixed struct {
		Cover  StoredFile
		Avatar *multipart.FileHeader
	}
	ok := func(*Cx, cover) error { return nil }
	for _, test := range []struct {
		name string
		make func(name string)
		want string
	}{
		{"noOption", func(n string) { NewForm(n, ok) }, "the stored file field Cover needs the option ui.Direct"},
		{"noField", func(n string) {
			NewForm(n, func(*Cx, struct{ Title string }) error { return nil }, Direct(directHooks))
		}, "ui.Direct is given, and the input has no ui.StoredFile field"},
		{"twice", func(n string) { NewForm(n, ok, Direct(directHooks), Direct(directHooks)) }, "ui.Direct is given 2 times"},
		{"limit", func(n string) {
			NewForm(n, func(*Cx, mixed) error { return nil }, Direct(directHooks), UploadLimit(1<<20))
		}, "ui.Direct and ui.UploadLimit are given"},
		{"fileField", func(n string) { NewForm(n, func(*Cx, mixed) error { return nil }, Direct(directHooks)) }, "beside the *multipart.FileHeader field Avatar"},
		{"noBegin", func(n string) {
			NewForm(n, ok, Direct(DirectUpload{Complete: directHooks.Complete, Abort: directHooks.Abort}))
		}, "ui.Direct: Begin, Complete and Abort are required"},
		{"noComplete", func(n string) {
			NewForm(n, ok, Direct(DirectUpload{Begin: directHooks.Begin, Abort: directHooks.Abort}))
		}, "ui.Direct: Begin, Complete and Abort are required"},
		{"noAbort", func(n string) {
			NewForm(n, ok, Direct(DirectUpload{Begin: directHooks.Begin, Complete: directHooks.Complete}))
		}, "ui.Direct: Begin, Complete and Abort are required"},
		{"row", func(n string) {
			NewForm(n, func(*Cx, struct{ Items []struct{ Cover StoredFile } }) error { return nil }, Direct(directHooks))
		}, "a row holds no struct"},
	} {
		name := "formsDirectPanic." + test.name
		msg := mustPanic(t, test.name, func() { test.make(name) })
		if !strings.Contains(msg, fmt.Sprintf("form %q", name)) || !strings.Contains(msg, test.want) {
			t.Errorf("%s: %s, want %q", test.name, msg, test.want)
		}
	}
}

// Requirement "Sealed references": a token opens only for its own form
// and kind, with its tag intact, and says when it expired.
func TestDirectTokens(t *testing.T) {
	payload := uploadToken{Field: "Cover", Ref: "asset-1", Name: "a.png", Type: "image/png", Size: 3, PartSize: 8, Parts: 1, Collect: "ETag"}
	token, _ := sealToken(begunKey(), tokenScope("formsDirect", ""), payload)
	got, ok, expired := openToken(begunKey(), tokenScope("formsDirect", ""), token)
	payload.Expires = got.Expires
	if !ok || expired || got != payload {
		t.Fatalf("open %v %v %+v", ok, expired, got)
	}
	if !strings.HasPrefix(token, "ts1.") || strings.Count(token, ".") != 2 || strings.ContainsAny(token, "=+/") {
		t.Errorf("token %q: not ts1.PAYLOAD.TAG in unpadded base64url", token)
	}
	body := token[:strings.LastIndexByte(token, '.')]
	tag := token[len(body)+1:]
	other, _ := json.Marshal(uploadToken{Field: "Cover", Ref: "asset-2", Expires: got.Expires})
	changed := "ts1." + base64.RawURLEncoding.EncodeToString(other) + "." + tag
	flipped := body + "." + string(tag[0]^1) + tag[1:]
	long := "ts1." + base64.RawURLEncoding.EncodeToString([]byte(`{"r":"`+strings.Repeat("x", maxToken)+`"}`))
	for name, test := range map[string]struct {
		key        []byte
		form, text string
	}{
		"a changed tag":        {begunKey(), tokenScope("formsDirect", ""), flipped},
		"a changed payload":    {begunKey(), tokenScope("formsDirect", ""), changed},
		"another form":         {begunKey(), tokenScope("formsDirectNoSign", ""), token},
		"another instance":     {begunKey(), tokenScope("formsDirect", "7"), token},
		"a begun as stored":    {storedKey(), tokenScope("formsDirect", ""), token},
		"no tag":               {begunKey(), tokenScope("formsDirect", ""), body},
		"another prefix":       {begunKey(), tokenScope("formsDirect", ""), "ts2" + token[3:]},
		"too long, well-made":  {begunKey(), tokenScope("formsDirect", ""), long + "." + tokenTag(begunKey(), tokenScope("formsDirect", ""), long)},
		"a file name":          {begunKey(), tokenScope("formsDirect", ""), "photo.jpg"},
		"empty":                {begunKey(), tokenScope("formsDirect", ""), ""},
		"a payload not base64": {begunKey(), tokenScope("formsDirect", ""), "ts1.!!." + tokenTag(begunKey(), tokenScope("formsDirect", ""), "ts1.!!")},
	} {
		if _, ok, _ := openToken(test.key, test.form, test.text); ok {
			t.Errorf("%s opens", name)
		}
	}
	stored, _ := sealToken(storedKey(), tokenScope("formsDirect", ""), uploadToken{Field: "Cover", Ref: "a"})
	if _, ok, _ := openToken(begunKey(), tokenScope("formsDirect", ""), stored); ok {
		t.Error("a stored token opens as begun")
	}
	// The longest token the rules allow fits maxToken.
	worst, _ := sealToken(begunKey(), tokenScope("formsDirect", ""), uploadToken{
		Field: strings.Repeat("A", render.FormNameBytes), Ref: strings.Repeat(`"`, maxRefBytes), Name: strings.Repeat("\x01", render.FormFileNameBytes),
		Type: strings.Repeat(`"`, maxFileType), Size: maxSafeInt, PartSize: maxSafeInt, Parts: maxParts, Collect: strings.Repeat("X", maxCollectBytes),
	})
	if len(worst) > maxToken {
		t.Errorf("the worst token is %d bytes, over %d", len(worst), maxToken)
	}
	if _, ok, _ := openToken(begunKey(), tokenScope("formsDirect", ""), worst); !ok {
		t.Error("the worst token does not open")
	}
	// Scenario "Expired": 24 hours, then no more.
	synctest.Test(t, func(t *testing.T) {
		token, _ := sealToken(storedKey(), tokenScope("formsDirect", ""), uploadToken{Field: "Cover", Ref: "a"})
		time.Sleep(tokenLife)
		if _, ok, expired := openToken(storedKey(), tokenScope("formsDirect", ""), token); !ok || expired {
			t.Errorf("at 24 h: %v %v", ok, expired)
		}
		time.Sleep(time.Second)
		if _, ok, expired := openToken(storedKey(), tokenScope("formsDirect", ""), token); !ok || !expired {
			t.Errorf("after 24 h: %v %v", ok, expired)
		}
	})
}

// Scenario "Shared secret": replicas that share ui.Secret open each
// other's tokens; a process's own random secret opens none of another's.
func TestDirectTokensAcrossReplicas(t *testing.T) {
	saved := secretKeys.Load()
	t.Cleanup(func() { secretKeys.Store(saved) })
	shared := []byte(strings.Repeat("s", minSecret))
	if err := Secret(shared); err != nil {
		t.Fatal(err)
	}
	token, _ := sealToken(begunKey(), tokenScope("formsDirect", ""), uploadToken{Field: "Cover", Ref: "a"})
	_ = Secret(shared) // the other replica, started with the same secret
	if _, ok, _ := openToken(begunKey(), tokenScope("formsDirect", ""), token); !ok {
		t.Error("a replica with the same secret does not open it")
	}
	_ = Secret([]byte(strings.Repeat("r", minSecret))) // a replica of its own random secret
	if _, ok, _ := openToken(begunKey(), tokenScope("formsDirect", ""), token); ok {
		t.Error("a replica with another secret opens it")
	}
}

// postDirect submits body to the direct form, as the runtime when runtime
// is set.
func postDirect(t *testing.T, body string, runtime bool) (code int, text string) {
	t.Helper()
	rw := submit(directPage, "/forms/direct?_form=formsDirect", body, runtime, nil)
	return rw.Code, rw.Body.String()
}

// storedToken seals a stored token of the direct form.
func storedToken(field, ref string) string {
	token, _ := sealToken(storedKey(), tokenScope("formsDirect", ""), uploadToken{Field: field, Ref: ref, Name: ref + ".png", Type: "image/png", Size: 3})
	return token
}

// Requirements "Stored file fields", "Stored tokens in a submission" and
// "Stored files without JavaScript".
func TestDirectSubmission(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	// Scenarios "One stored file", "Several files".
	values := url.Values{"Title": {"x"}, "Cover": {storedToken("Cover", "a")}, "Files": {storedToken("Files", "b"), storedToken("Files", "c")}}
	if code, body := postDirect(t, values.Encode(), true); code != http.StatusNoContent {
		t.Fatalf("stored tokens: %d %s", code, body)
	}
	want := directInput{Title: "x", Cover: StoredFile{Ref: "a", Name: "a.png", Type: "image/png", Size: 3}, Files: []StoredFile{
		{Ref: "b", Name: "b.png", Type: "image/png", Size: 3}, {Ref: "c", Name: "c.png", Type: "image/png", Size: 3},
	}}
	if !reflect.DeepEqual(directLog.got, want) {
		t.Errorf("input %+v\nwant %+v", directLog.got, want)
	}
	// Scenarios "No file chosen", "Nothing chosen without JavaScript".
	for _, runtime := range []bool{true, false} {
		if code, _ := postDirect(t, "Title=x&Cover=&Files=", runtime); code >= 400 || directLog.got.Cover != (StoredFile{}) || directLog.got.Files == nil || len(directLog.got.Files) != 0 {
			t.Errorf("empty, runtime %v: %d %+v", runtime, code, directLog.got)
		}
	}
	runs := directLog.runs
	// Scenario "File chosen without JavaScript", and every value that is
	// no stored token of this form and field.
	begun, _ := sealToken(begunKey(), tokenScope("formsDirect", ""), uploadToken{Field: "Cover", Ref: "a"})
	other, _ := sealToken(storedKey(), tokenScope("formsDirectNoSign", ""), uploadToken{Field: "Cover", Ref: "a"})
	for name, value := range map[string]string{
		"a file name": "photo.jpg", "a begun token": begun, "another field's": storedToken("Files", "a"), "another form's": other,
	} {
		code, body := postDirect(t, url.Values{"Cover": {value}}.Encode(), false)
		if code != http.StatusUnprocessableEntity || body != "<p>"+render.UploadNeedsScript.String()+"|</p>" {
			t.Errorf("%s, document: %d %s", name, code, body)
		}
		code, body = postDirect(t, url.Values{"Cover": {value}}.Encode(), true)
		if code != http.StatusUnprocessableEntity || body != `{"errors":{"Cover":"needs JavaScript to upload"}}` {
			t.Errorf("%s, runtime: %d %s", name, code, body)
		}
	}
	if code, body := postDirect(t, url.Values{"Files": {storedToken("Files", "a"), "photo.jpg"}}.Encode(), true); code != http.StatusUnprocessableEntity || !strings.Contains(body, `"Files":"needs JavaScript to upload"`) {
		t.Errorf("one bad of several: %d %s", code, body)
	}
	// One reference twice in a submission, in one field or two.
	same := storedToken("Files", "a")
	for name, values := range map[string]url.Values{
		"one field":  {"Files": {same, same}},
		"two fields": {"Cover": {storedToken("Cover", "a")}, "Files": {storedToken("Files", "b"), same}},
	} {
		if code, body := postDirect(t, values.Encode(), true); code != http.StatusUnprocessableEntity || !strings.Contains(body, `"Files":"needs JavaScript to upload"`) {
			t.Errorf("a reference twice, %s: %d %s", name, code, body)
		}
	}
	if code, _ := postDirect(t, url.Values{"Cover": {storedToken("Cover", "a"), storedToken("Cover", "b")}}.Encode(), true); code != http.StatusBadRequest {
		t.Errorf("one stored file given twice: %d", code)
	}
	if directLog.runs != runs {
		t.Errorf("the function ran %d times for refused files", directLog.runs-runs)
	}
	// The page shown again shows no stored file, of the input or of an
	// Again's.
	if code, body := postDirect(t, url.Values{"Title": {"again"}, "Cover": {storedToken("Cover", "a")}}.Encode(), false); code != http.StatusUnprocessableEntity || body != "<p>|</p>" {
		t.Errorf("shown again: %d %s", code, body)
	}
	// Scenario "Expired".
	synctest.Test(t, func(t *testing.T) {
		token := storedToken("Cover", "a")
		time.Sleep(tokenLife + time.Second)
		if code, body := postDirect(t, url.Values{"Cover": {token}}.Encode(), true); code != http.StatusUnprocessableEntity || body != `{"errors":{"Cover":"expired: choose the file again"}}` {
			t.Errorf("expired: %d %s", code, body)
		}
	})
}

// sharedDirect is browser/testdata/direct.json; the browser's limits are
// the runtime's alone (browser/test/form.direct.test.mjs).
type sharedDirect struct {
	Messages map[string]string `json:"messages"`
	Limits   map[string]int    `json:"limits"`
	Browser  map[string]int    `json:"browser"`
}

// Requirement "Shared limits of direct uploads": the server's side.
func TestDirectSharedTable(t *testing.T) {
	var table sharedDirect
	readShared(t, "direct.json", &table)
	if want := map[string]string{"needsScript": render.UploadNeedsScript.String(), "expired": render.UploadExpired.String(), "failed": render.UploadFailed.String()}; !reflect.DeepEqual(table.Messages, want) {
		t.Errorf("messages %v, want %v", table.Messages, want)
	}
	for name, want := range map[string]int{
		"hookBytes": render.FormBodyBytes, "parts": maxParts, "signParts": maxSignParts, "abortTokens": maxAbortTokens,
		"refBytes": maxRefBytes, "tagBytes": maxTagBytes, "urlBytes": maxPartURL, "tokenBytes": maxToken, "tokenSeconds": int(tokenLife / time.Second),
	} {
		if got, ok := table.Limits[name]; !ok || got != want {
			t.Errorf("limit %s: %d, want %d", name, got, want)
		}
	}
}
