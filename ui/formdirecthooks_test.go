package ui

import (
	"cmp"
	"crypto/tls"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The hooks of direct uploads: the checks of a request, Begin's answer,
// sign, complete and abort.

// directHookTo posts body to target, a hook of a form of h, as the runtime does.
func directHookTo(h http.Handler, target, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return submit(h, target, body, true, func(r *http.Request) {
		r.Header.Set("Content-Type", "application/json")
		if edit != nil {
			edit(r)
		}
	})
}

// hook posts body to the hook word of the direct form, or of form.
func hook(word, body string, edit func(r *http.Request), form ...string) *httptest.ResponseRecorder {
	name := "formsDirect"
	if len(form) > 0 {
		name = form[0]
	}
	return directHookTo(directPage, "/forms/direct?_form="+name+"&_upload="+word, body, edit)
}

// begun begins file of size bytes for field of the direct form, or of
// form, and returns the answer.
func begun(t *testing.T, field, file string, size int, form ...string) (answer struct {
	Token    string            `json:"token"`
	PartSize int64             `json:"partSize"`
	Parts    int               `json:"parts"`
	URLs     []string          `json:"urls"`
	Header   map[string]string `json:"header"`
	Collect  string            `json:"collect"`
	Signs    bool              `json:"signs"`
	Failed   string            `json:"failed"`
}) {
	t.Helper()
	rw := hook("begin", fmt.Sprintf(`{"field":%q,"name":%q,"type":"image/png","size":%d}`, field, file, size), nil, form...)
	if rw.Code != http.StatusOK || rw.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("begin %s: %d %s", file, rw.Code, rw.Body)
	}
	if err := json.Unmarshal(rw.Body.Bytes(), &answer, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	return answer
}

// Requirements "Hook requests are form requests" and "Hook requests are
// the runtime's": every check, before any hook runs.
func TestDirectHookChecks(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	good := `{"field":"Cover","name":"a.png","type":"image/png","size":3}`
	refuser := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { http.Error(rw, "no", http.StatusUnauthorized) })
	}
	guarded := formPost(behind(&link.Middleware{Own: []func(http.Handler) http.Handler{refuser}}, directPage))
	nowhere := Page(func(*http.Request) templ.Component { return noPage })
	for name, test := range map[string]struct {
		h            http.Handler
		target, body string
		edit         func(r *http.Request)
		want         int
	}{
		"_upload twice":         {directPage, "/d?_form=formsDirect&_upload=begin&_upload=begin", good, nil, 400},
		"an unknown word":       {directPage, "/d?_form=formsDirect&_upload=start", good, nil, 400},
		"an empty word":         {directPage, "/d?_form=formsDirect&_upload=", good, nil, 400},
		"a form without it":     {tablePage, "/d?_form=formsTable&_upload=begin", good, nil, 404},
		"an unknown form":       {directPage, "/d?_form=formsNone&_upload=begin", good, nil, 404},
		"without the header":    {directPage, "/d?_form=formsDirect&_upload=begin", good, func(r *http.Request) { r.Header.Del(requestHeader) }, 403},
		"a form's type":         {directPage, "/d?_form=formsDirect&_upload=begin", good, func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") }, 415},
		"text":                  {directPage, "/d?_form=formsDirect&_upload=begin", good, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415},
		"cross-site":            {directPage, "/d?_form=formsDirect&_upload=begin", good, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403},
		"another build":         {directPage, "/d?_form=formsDirect&_upload=begin", good, func(r *http.Request) { r.Header.Set(pageHeader, "an old build") }, 412},
		"a bad key":             {directPage, "/d?_form=formsDirect&_key=&_upload=begin", good, nil, 400},
		"over 1 MiB":            {directPage, "/d?_form=formsDirect&_upload=begin", `{"field":"` + strings.Repeat("x", render.FormBodyBytes) + `"}`, nil, 413},
		"an unknown member":     {directPage, "/d?_form=formsDirect&_upload=begin", `{"field":"Cover","name":"a.png","size":3,"owner":"x"}`, nil, 400},
		"a member twice":        {directPage, "/d?_form=formsDirect&_upload=begin", `{"field":"Cover","field":"Cover","name":"a.png"}`, nil, 400},
		"no object":             {directPage, "/d?_form=formsDirect&_upload=begin", `["Cover"]`, nil, 400},
		"a string size":         {directPage, "/d?_form=formsDirect&_upload=begin", `{"field":"Cover","name":"a.png","size":"3"}`, nil, 400},
		"a fractional size":     {directPage, "/d?_form=formsDirect&_upload=begin", `{"field":"Cover","name":"a.png","size":3.5}`, nil, 400},
		"refused by middleware": {guarded, "/d?_form=formsDirect&_upload=begin", good, nil, 401},
		"a page that is none":   {nowhere, "/d?_form=formsDirect&_upload=begin", good, nil, 404},
	} {
		if rw := directHookTo(test.h, test.target, test.body, test.edit); rw.Code != test.want {
			t.Errorf("%s: %d %s, want %d", name, rw.Code, rw.Body, test.want)
		}
	}
	if len(directLog.begun) != 0 {
		t.Errorf("Begin ran for %v", directLog.begun)
	}
	if rw := hook("begin", good, nil); rw.Code != http.StatusOK || rw.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("the good request: %d %v", rw.Code, rw.Header())
	}
}

// Requirement "Begin": the request's checks, the answer, and each way the
// hook fails.
func TestDirectBegin(t *testing.T) {
	logged := captureCallLog(t)
	resetDirect()
	// Scenario "Begin succeeds".
	a := begun(t, "Cover", "photo.jpg", 20)
	if a.PartSize != 8 || a.Parts != 3 || len(a.URLs) != 3 || len(a.Header) != 0 || a.Collect != "ETag" || !a.Signs {
		t.Errorf("answer %+v", a)
	}
	if want := (FileInfo{Field: "Cover", Name: "photo.jpg", Type: "image/png", Size: 20}); !reflect.DeepEqual(directLog.begun, []FileInfo{want}) {
		t.Errorf("Begin got %+v", directLog.begun)
	}
	if t2, ok, _ := openToken(begunKey(), tokenScope("formsDirect", ""), a.Token); !ok || t2.Ref != "ref:photo.jpg" || t2.Parts != 3 || t2.PartSize != 8 || t2.Collect != "ETag" || t2.Field != "Cover" {
		t.Errorf("token %+v", t2)
	}
	if a := begun(t, "Files", "empty.txt", 0); a.Parts != 1 || len(a.URLs) != 1 {
		t.Errorf("an empty file: %+v", a)
	}
	if a := begun(t, "Cover", "a.png", 3, "formsDirectNoSign"); a.Signs {
		t.Error("signs without Sign")
	}
	// Scenario "Field that is no stored field", and the declared file's
	// rules no real file breaks (the others: formdirectnames_test.go).
	resetDirect()
	for name, body := range map[string]string{
		"a text field":      `{"field":"Title","name":"a.png","size":3}`,
		"no field":          `{"field":"Nope","name":"a.png","size":3}`,
		"a row of a field":  `{"field":"Files.0","name":"a.png","size":3}`,
		"no name":           `{"field":"Cover","name":"","size":3}`,
		"a control in type": `{"field":"Cover","name":"a.png","type":"image/\u0001","size":3}`,
		"a long type":       `{"field":"Cover","name":"a.png","type":"` + strings.Repeat("t", 256) + `","size":3}`,
		"a non-ASCII type":  `{"field":"Cover","name":"a.png","type":"imagé/png","size":3}`,
		"a slash in name":   `{"field":"Cover","name":"a/b.png","size":3}`,
		"a NUL in name":     `{"field":"Cover","name":"a\u0000.png","size":3}`,
		"a negative size":   `{"field":"Cover","name":"a.png","size":-1}`,
		"an unsafe size":    `{"field":"Cover","name":"a.png","size":9007199254740992}`,
		"an invalid UTF-8":  "{\"field\":\"Cover\",\"name\":\"a\xff.png\",\"size\":3}",
	} {
		if rw := hook("begin", body, nil); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, rw.Code, rw.Body)
		}
	}
	withBegin(t, func(*Cx, FileInfo) (Parts, error) { return Parts{Ref: "r"}, nil })
	if rw := hook("begin", `{"field":"Cover","name":"`+strings.Repeat("é", 127)+`","size":9007199254740991}`, nil); rw.Code != http.StatusOK {
		t.Errorf("a name of 254 bytes and the largest size: %d %s", rw.Code, rw.Body)
	}
	if len(directLog.begun) != 1 {
		t.Errorf("Begin ran for refused requests: %v", directLog.begun)
	}
	// Scenario "Begin refuses the file", and the other failures.
	for name, test := range map[string]struct {
		begin func(cx *Cx, f FileInfo) (Parts, error)
		code  int
		body  string
	}{
		"Invalid": {func(*Cx, FileInfo) (Parts, error) { return Parts{}, Invalid("Cover", "must be an image") }, 422, `{"errors":{"Cover":"must be an image"}}`},
		"Invalid joined": {func(*Cx, FileInfo) (Parts, error) {
			return Parts{}, errors.Join(Invalid("", "no"), Invalid("Cover", "x"))
		}, 422, `{"errors":{"":"no","Cover":"x"}}`},
		"cx.Fail":         {func(cx *Cx, _ FileInfo) (Parts, error) { cx.Fail(http.StatusForbidden); return Parts{}, nil }, 403, ""},
		"a panic":         {func(*Cx, FileInfo) (Parts, error) { panic("boom") }, 500, ""},
		"an error":        {func(*Cx, FileInfo) (Parts, error) { return Parts{}, errors.New("store down") }, 500, ""},
		"Again":           {func(*Cx, FileInfo) (Parts, error) { return Parts{}, Again(directInput{}) }, 500, ""},
		"Invalid text":    {func(*Cx, FileInfo) (Parts, error) { return Parts{}, Invalid("Cover", "bad\xff") }, 500, "500 internal server error\n"},
		"Invalid unknown": {func(*Cx, FileInfo) (Parts, error) { return Parts{}, Invalid("Nope", "x") }, 500, ""},
		"cx.Redirect":     {func(cx *Cx, f FileInfo) (Parts, error) { cx.Redirect("/x"); return defaultBegin(cx, f) }, 500, ""},
		"cx.Emit":         {func(cx *Cx, f FileInfo) (Parts, error) { cx.Emit("app:x", ""); return defaultBegin(cx, f) }, 500, ""},
		"cx.Refresh":      {func(cx *Cx, f FileInfo) (Parts, error) { cx.RefreshPage(); return defaultBegin(cx, f) }, 500, ""},
	} {
		withBegin(t, test.begin)
		rw := hook("begin", `{"field":"Cover","name":"a.png","type":"image/png","size":3}`, nil)
		if rw.Code != test.code || test.body != "" && rw.Body.String() != test.body {
			t.Errorf("%s: %d %s", name, rw.Code, rw.Body)
		}
	}
	if !strings.Contains(logged.String(), "direct upload begin: store down") || !strings.Contains(logged.String(), "boom") ||
		!strings.Contains(logged.String(), `direct upload begin: the error of field \"Cover\" holds text that is not valid UTF-8`) {
		t.Errorf("the failures are not logged:\n%s", logged)
	}
}

// Requirements "What Begin may return" and "URLs of the parts".
func TestDirectBeginAnswerChecked(t *testing.T) {
	captureCallLog(t)
	urls := func(n int, u string) []string { return slices.Repeat([]string{u}, n) }
	good := "https://store.example/a?X-Amz-Signature=1"
	tooMany := map[string][]string{}
	for i := range maxHeaders + 1 {
		tooMany[fmt.Sprintf("X-H%d", i)] = []string{"v"}
	}
	for name, test := range map[string]struct {
		parts Parts
		form  string // "" for formsDirect, with Sign
		tls   bool
		ok    bool
	}{
		"good":                         {Parts{Ref: "r", Size: 8, URLs: urls(3, good)}, "", false, true},
		"fewer URLs with Sign":         {Parts{Ref: "r", Size: 8, URLs: urls(1, good)}, "", false, true},
		"no URL with Sign":             {Parts{Ref: "r", Size: 8}, "", false, true},
		"one part of size 0":           {Parts{Ref: "r", URLs: urls(1, good)}, "formsDirectNoSign", false, true},
		"a header":                     {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"Content-Type": {"image/png"}, "x-amz-acl": {"private"}}}, "formsDirectNoSign", true, true},
		"http on a loopback host":      {Parts{Ref: "r", URLs: urls(1, "http://127.0.0.1:9000/a")}, "formsDirectNoSign", true, true},
		"http on localhost":            {Parts{Ref: "r", URLs: urls(1, "http://localhost:9000/a")}, "formsDirectNoSign", true, true},
		"http without TLS, undeclared": {Parts{Ref: "r", URLs: urls(1, "http://store.example/a")}, "formsDirectNoSign", false, false},
		"a part size near MaxInt64":    {Parts{Ref: "r", Size: math.MaxInt64, URLs: urls(1, good)}, "formsDirectNoSign", false, true},
		"a Ref of 1024 bytes":          {Parts{Ref: strings.Repeat("r", 1024), URLs: urls(1, good)}, "formsDirectNoSign", false, true},
		"no Ref":                       {Parts{URLs: urls(1, good)}, "formsDirectNoSign", false, false},
		"a Ref of 1025 bytes":          {Parts{Ref: strings.Repeat("r", 1025), URLs: urls(1, good)}, "formsDirectNoSign", false, false},
		"a Ref with a control":         {Parts{Ref: "a\nb", URLs: urls(1, good)}, "formsDirectNoSign", false, false},
		"a Ref not UTF-8":              {Parts{Ref: "a\xff", URLs: urls(1, good)}, "formsDirectNoSign", false, false},
		"a negative size":              {Parts{Ref: "r", Size: -1, URLs: urls(1, good)}, "", false, false},
		"10001 parts":                  {Parts{Ref: "r", Size: 1}, "", false, false},
		"fewer URLs without Sign":      {Parts{Ref: "r", Size: 8, URLs: urls(2, good)}, "formsDirectNoSign", false, false},
		"more URLs with Sign":          {Parts{Ref: "r", Size: 8, URLs: urls(4, good)}, "", false, false},
		"ftp":                          {Parts{Ref: "r", URLs: urls(1, "ftp://store.example/a")}, "formsDirectNoSign", false, false},
		"javascript":                   {Parts{Ref: "r", URLs: urls(1, "javascript:alert(1)")}, "formsDirectNoSign", false, false},
		"data":                         {Parts{Ref: "r", URLs: urls(1, "data:text/plain,x")}, "formsDirectNoSign", false, false},
		"a relative URL":               {Parts{Ref: "r", URLs: urls(1, "/store/a")}, "formsDirectNoSign", false, false},
		"a scheme-relative URL":        {Parts{Ref: "r", URLs: urls(1, "//store.example/a")}, "formsDirectNoSign", false, false},
		"user information":             {Parts{Ref: "r", URLs: urls(1, "https://user:pass@store.example/a")}, "formsDirectNoSign", false, false},
		"a fragment":                   {Parts{Ref: "r", URLs: urls(1, "https://store.example/a#x")}, "formsDirectNoSign", false, false},
		"a URL over 8 KiB":             {Parts{Ref: "r", URLs: urls(1, "https://store.example/?q="+strings.Repeat("q", 8<<10))}, "formsDirectNoSign", false, false},
		"http on an https page":        {Parts{Ref: "r", URLs: urls(1, "http://store.example/a")}, "formsDirectNoSign", true, false},
		"Cookie":                       {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"Cookie": {"a=b"}}}, "formsDirectNoSign", false, false},
		"Sec-Fetch-Mode":               {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"sec-fetch-mode": {"cors"}}}, "formsDirectNoSign", false, false},
		"Proxy-Authorization":          {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"Proxy-Authorization": {"x"}}}, "formsDirectNoSign", false, false},
		"X-Templstack-Request":         {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"X-Templstack-Request": {"1"}}}, "formsDirectNoSign", false, false},
		"x-templstack-page":            {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"x-templstack-page": {"b"}}}, "formsDirectNoSign", false, false},
		"Content-Length":               {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"Content-Length": {"3"}}}, "formsDirectNoSign", false, false},
		"a name that is no token":      {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"Bad Name": {"x"}}}, "formsDirectNoSign", false, false},
		"two values":                   {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"X-A": {"1", "2"}}}, "formsDirectNoSign", false, false},
		"a line break in a value":      {Parts{Ref: "r", URLs: urls(1, good), Header: http.Header{"X-A": {"1\r\nX-B: 2"}}}, "formsDirectNoSign", false, false},
		"33 names":                     {Parts{Ref: "r", URLs: urls(1, good), Header: tooMany}, "formsDirectNoSign", false, false},
		"Collect that is no token":     {Parts{Ref: "r", URLs: urls(1, good), Collect: "E Tag"}, "formsDirectNoSign", false, false},
		"Collect over 64 bytes":        {Parts{Ref: "r", URLs: urls(1, good), Collect: strings.Repeat("E", 65)}, "formsDirectNoSign", false, false},
	} {
		withBegin(t, func(*Cx, FileInfo) (Parts, error) { return test.parts, nil })
		form := cmp.Or(test.form, "formsDirect")
		size := 20
		if name == "10001 parts" {
			size = 20001
		}
		rw := hook("begin", fmt.Sprintf(`{"field":"Cover","name":"a.png","type":"image/png","size":%d}`, size), func(r *http.Request) {
			if test.tls {
				r.TLS = &tls.ConnectionState{}
			}
		}, form)
		want := map[bool]int{true: 200, false: 500}[test.ok]
		if name == "10001 parts" {
			want = http.StatusUnprocessableEntity // the visitor's claim, as a field error
		}
		if rw.Code != want {
			t.Errorf("%s: %d %s, want %d", name, rw.Code, rw.Body, want)
		}
	}
	withBegin(t, func(*Cx, FileInfo) (Parts, error) {
		return Parts{Ref: "r", URLs: []string{"https://s.example/a"}, Header: http.Header{"Content-Type": {"image/png"}}}, nil
	})
	if rw := hook("begin", `{"field":"Cover","name":"a.png","type":"image/png","size":20}`, nil, "formsDirectNoSign"); !strings.Contains(rw.Body.String(), `"header":{"Content-Type":"image/png"}`) || !strings.Contains(rw.Body.String(), `"collect":""`) || !strings.Contains(rw.Body.String(), `"partSize":0`) {
		t.Errorf("the header in the answer: %s", rw.Body)
	}
}

// An answer of Begin the framework refuses after the application created
// the upload is aborted once, when its Ref is one.
func TestDirectBeginRefusedIsAborted(t *testing.T) {
	logged := captureCallLog(t)
	for name, test := range map[string]struct {
		parts   Parts
		aborted []string
	}{
		"a bad URL":        {Parts{Ref: "made", URLs: []string{"ftp://s.example/a"}}, []string{"made"}},
		"too many parts":   {Parts{Ref: "made", Size: 1}, []string{"made"}},
		"a bad header":     {Parts{Ref: "made", URLs: []string{"https://s.example/a"}, Header: http.Header{"Cookie": {"a"}}}, []string{"made"}},
		"no Ref":           {Parts{URLs: []string{"https://s.example/a"}}, nil},
		"a Ref of control": {Parts{Ref: "a\nb", URLs: []string{"https://s.example/a"}}, nil},
	} {
		resetDirect()
		logged.Reset()
		withBegin(t, func(*Cx, FileInfo) (Parts, error) { return test.parts, nil })
		rw := hook("begin", `{"field":"Cover","name":"a.png","type":"image/png","size":20000}`, nil, "formsDirectNoSign")
		// The size is the visitor's claim: its refusal is not logged, the
		// application's mistakes are.
		if tooMany := name == "too many parts"; (logged.Len() == 0) != tooMany {
			t.Errorf("%s: logged %q", name, logged.String())
		}
		want := http.StatusInternalServerError
		if name == "too many parts" {
			want = http.StatusUnprocessableEntity
			if body := strings.TrimSpace(rw.Body.String()); body != `{"errors":{"Cover":"is too large"}}` {
				t.Errorf("%s: body %s", name, body)
			}
		}
		if rw.Code != want || !slices.Equal(directLog.aborted, test.aborted) {
			t.Errorf("%s: %d, Abort ran for %v, want %d and %v", name, rw.Code, directLog.aborted, want, test.aborted)
		}
	}
}

// A page is plain HTTP by the cookies' rule: development mode, or a request
// without TLS that ui.PlainHTTP let through. Behind a proxy that ends TLS a
// request without TLS is still an https page, which takes no http URL.
func TestDirectPlainPage(t *testing.T) {
	captureCallLog(t)
	withBegin(t, func(*Cx, FileInfo) (Parts, error) {
		return Parts{Ref: "r", URLs: []string{"http://store.example/a"}}, nil
	})
	body := `{"field":"Cover","name":"a.png","type":"image/png","size":3}`
	target := "/forms/direct?_form=formsDirectNoSign&_upload=begin"
	if rw := directHookTo(directPage, target, body, nil); rw.Code != http.StatusInternalServerError {
		t.Errorf("without TLS, not declared plain: %d", rw.Code)
	}
	if rw := directHookTo(PlainHTTP(directPage, "example.com"), target, body, nil); rw.Code != http.StatusOK {
		t.Errorf("without TLS behind ui.PlainHTTP: %d %s", rw.Code, rw.Body)
	}
	if rw := directHookTo(PlainHTTP(directPage, "example.com"), target, body, func(r *http.Request) { r.TLS = &tls.ConnectionState{} }); rw.Code != http.StatusInternalServerError {
		t.Errorf("with TLS behind ui.PlainHTTP: %d", rw.Code)
	}
	defer render.SwitchDev(true)()
	if rw := directHookTo(directPage, target, body, func(r *http.Request) { r.Host = "localhost" }); rw.Code != http.StatusOK {
		t.Errorf("in development mode: %d %s", rw.Code, rw.Body)
	}
}

// Requirement "Sign".
func TestDirectSign(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	a := begun(t, "Cover", "photo.jpg", 160) // 20 parts
	// Scenario "More URLs".
	rw := hook("sign", fmt.Sprintf(`{"token":%q,"parts":[17,18,19]}`, a.Token), nil)
	var answer struct {
		URLs []string `json:"urls"`
	}
	if rw.Code != http.StatusOK || json.Unmarshal(rw.Body.Bytes(), &answer, json.RejectUnknownMembers(true)) != nil || len(answer.URLs) != 3 || answer.URLs[2] != "https://store.example/signed?part=19" {
		t.Errorf("sign: %d %s", rw.Code, rw.Body)
	}
	if !reflect.DeepEqual(directLog.signed, [][]int{{17, 18, 19}}) {
		t.Errorf("Sign got %v", directLog.signed)
	}
	stored := storedToken("Cover", "ref:photo.jpg")
	// Scenario "Part out of range", and the token's rules.
	for name, body := range map[string]string{
		"no part":         fmt.Sprintf(`{"token":%q,"parts":[]}`, a.Token),
		"no parts member": fmt.Sprintf(`{"token":%q}`, a.Token),
		"part 0":          fmt.Sprintf(`{"token":%q,"parts":[0]}`, a.Token),
		"part 21":         fmt.Sprintf(`{"token":%q,"parts":[21]}`, a.Token),
		"a part twice":    fmt.Sprintf(`{"token":%q,"parts":[3,4,3]}`, a.Token),
		"101 parts":       fmt.Sprintf(`{"token":%q,"parts":[%s1]}`, a.Token, strings.Repeat("1,", 100)),
		"a forged token":  `{"token":"ts1.x.y","parts":[1]}`,
		"a stored token":  fmt.Sprintf(`{"token":%q,"parts":[1]}`, stored),
	} {
		if rw := hook("sign", body, nil); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, rw.Code, rw.Body)
		}
	}
	if len(directLog.signed) != 1 {
		t.Errorf("Sign ran for refused requests: %v", directLog.signed)
	}
	// Another form's token, a form without Sign.
	other := begun(t, "Cover", "a.png", 3, "formsDirectNoSign")
	if rw := hook("sign", fmt.Sprintf(`{"token":%q,"parts":[1]}`, other.Token), nil); rw.Code != http.StatusBadRequest {
		t.Errorf("another form's token: %d", rw.Code)
	}
	if rw := hook("sign", fmt.Sprintf(`{"token":%q,"parts":[1]}`, other.Token), nil, "formsDirectNoSign"); rw.Code != http.StatusNotFound {
		t.Errorf("a form without Sign: %d", rw.Code)
	}
	// Sign's answer: a count other than asked, a URL outside the rule.
	for _, file := range []string{"short.bin", "badsign.bin"} {
		a := begun(t, "Cover", file, 16)
		if rw := hook("sign", fmt.Sprintf(`{"token":%q,"parts":[1,2]}`, a.Token), nil); rw.Code != http.StatusInternalServerError {
			t.Errorf("%s: %d", file, rw.Code)
		}
	}
}

// Requirement "Complete".
func TestDirectComplete(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	a := begun(t, "Files", "photo.jpg", 20)
	tags := []string{`"9b2c"`, `"77aa"`, `"0f"`}
	body, _ := json.Marshal(map[string]any{"token": a.Token, "tags": tags})
	// Scenario "Complete succeeds".
	rw := hook("complete", string(body), nil)
	var answer struct {
		Stored  string `json:"stored"`
		Expires int64  `json:"expires"`
	}
	if rw.Code != http.StatusOK || json.Unmarshal(rw.Body.Bytes(), &answer, json.RejectUnknownMembers(true)) != nil {
		t.Fatalf("complete: %d %s", rw.Code, rw.Body)
	}
	if !reflect.DeepEqual(directLog.tags, [][]string{tags}) || !reflect.DeepEqual(directLog.completed, []string{"ref:photo.jpg"}) {
		t.Errorf("Complete got %v %v", directLog.completed, directLog.tags)
	}
	stored, ok, _ := openToken(storedKey(), tokenScope("formsDirect", ""), answer.Stored)
	if want := (uploadToken{Field: "Files", Ref: "ref:photo.jpg", Name: "photo.jpg", Type: "image/png", Size: 20, Expires: answer.Expires}); !ok || stored != want {
		t.Errorf("stored token %+v", stored)
	}
	if left := time.Until(time.Unix(answer.Expires, 0)); left < tokenLife-time.Minute || left > tokenLife {
		t.Errorf("expires in %v", left)
	}
	// Scenario "Tag count", the tags' rules and the token's.
	other := begun(t, "Cover", "a.png", 3, "formsDirectNoSign")
	for name, body := range map[string]string{
		"two tags":         fmt.Sprintf(`{"token":%q,"tags":["a","b"]}`, a.Token),
		"no tags":          fmt.Sprintf(`{"token":%q}`, a.Token),
		"a line break":     fmt.Sprintf(`{"token":%q,"tags":["a","b\n","c"]}`, a.Token),
		"a non-ASCII tag":  fmt.Sprintf(`{"token":%q,"tags":["a","é","c"]}`, a.Token),
		"a tag of 257":     fmt.Sprintf(`{"token":%q,"tags":["a",%q,"c"]}`, a.Token, strings.Repeat("t", 257)),
		"a stored token":   fmt.Sprintf(`{"token":%q,"tags":["a","b","c"]}`, answer.Stored),
		"another form's":   fmt.Sprintf(`{"token":%q,"tags":["a"]}`, other.Token),
		"a forged token":   `{"token":"ts1.e30.AAAA","tags":[]}`,
		"an empty tag":     fmt.Sprintf(`{"token":%q,"tags":["a","","c"]}`, a.Token),
		"a null tag":       fmt.Sprintf(`{"token":%q,"tags":["a",null,"c"]}`, a.Token),
		"a tags of object": fmt.Sprintf(`{"token":%q,"tags":{}}`, a.Token),
	} {
		if rw := hook("complete", body, nil); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, rw.Code, rw.Body)
		}
	}
	if len(directLog.completed) != 1 {
		t.Errorf("Complete ran for refused requests: %v", directLog.completed)
	}
	if rw := hook("complete", fmt.Sprintf(`{"token":%q,"tags":[%q,"b","c"]}`, a.Token, strings.Repeat("t", 256)), nil); rw.Code != http.StatusOK {
		t.Errorf("a tag of 256 bytes: %d", rw.Code)
	}
	// Without a collected header: no tags, and Complete gets nil.
	withBegin(t, func(cx *Cx, f FileInfo) (Parts, error) {
		return Parts{Ref: "ref:" + f.Name, URLs: []string{"https://s.example/a"}}, nil
	})
	plain := begun(t, "Cover", "plain.bin", 3)
	if rw := hook("complete", fmt.Sprintf(`{"token":%q,"tags":["x"]}`, plain.Token), nil); rw.Code != http.StatusBadRequest {
		t.Errorf("a tag without Collect: %d", rw.Code)
	}
	for _, body := range []string{fmt.Sprintf(`{"token":%q}`, plain.Token), fmt.Sprintf(`{"token":%q,"tags":[]}`, plain.Token)} {
		if rw := hook("complete", body, nil); rw.Code != http.StatusOK || directLog.tags[len(directLog.tags)-1] != nil {
			t.Errorf("no tags: %d %v", rw.Code, directLog.tags)
		}
	}
	// Scenario "Complete refuses".
	big := begun(t, "Cover", "big.bin", 3)
	if rw := hook("complete", fmt.Sprintf(`{"token":%q}`, big.Token), nil); rw.Code != http.StatusUnprocessableEntity || rw.Body.String() != `{"errors":{"Cover":"is too large"}}` {
		t.Errorf("Complete refuses: %d %s", rw.Code, rw.Body)
	}
	// An expired begun token.
	synctest.Test(t, func(t *testing.T) {
		late := begun(t, "Cover", "late.bin", 3)
		time.Sleep(tokenLife + time.Second)
		if rw := hook("complete", fmt.Sprintf(`{"token":%q}`, late.Token), nil); rw.Code != http.StatusBadRequest {
			t.Errorf("expired: %d", rw.Code)
		}
	})
}

// A token is bound to the form's instance: begun under one key, it is
// refused under another, and so is a stored token in a submission.
func TestDirectTokensOfAnInstance(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	at := func(word, key, body string) *httptest.ResponseRecorder {
		return directHookTo(directPage, "/forms/direct?_form=formsDirect&_key="+key+"&_upload="+word, body, nil)
	}
	rw := at("begin", "7", `{"field":"Cover","name":"a.png","type":"image/png","size":3}`)
	var answer struct {
		Token string `json:"token"`
	}
	if rw.Code != http.StatusOK || json.Unmarshal(rw.Body.Bytes(), &answer) != nil {
		t.Fatalf("begin: %d %s", rw.Code, rw.Body)
	}
	complete := fmt.Sprintf(`{"token":%q,"tags":["a"]}`, answer.Token)
	for _, test := range []struct {
		word, key string
		want      int
	}{{"complete", "8", 400}, {"sign", "8", 400}, {"complete", "", 400}, {"complete", "7", 200}} {
		body := complete
		if test.word == "sign" {
			body = fmt.Sprintf(`{"token":%q,"parts":[1]}`, answer.Token)
		}
		if test.key == "" {
			rw = hook(test.word, body, nil)
		} else {
			rw = at(test.word, test.key, body)
		}
		if rw.Code != test.want {
			t.Errorf("%s under key %q: %d, want %d", test.word, test.key, rw.Code, test.want)
		}
	}
	var stored struct {
		Stored string `json:"stored"`
	}
	_ = json.Unmarshal(rw.Body.Bytes(), &stored)
	runs := directLog.runs
	for key, want := range map[string]int{"8": http.StatusUnprocessableEntity, "": http.StatusUnprocessableEntity, "7": http.StatusNoContent} {
		target := "/forms/direct?_form=formsDirect"
		if key != "" {
			target += "&_key=" + key
		}
		if rw := submit(directPage, target, url.Values{"Cover": {stored.Stored}}.Encode(), true, nil); rw.Code != want {
			t.Errorf("submitted under key %q: %d %s, want %d", key, rw.Code, rw.Body, want)
		}
	}
	if directLog.runs != runs+1 {
		t.Errorf("the function ran %d times, want once", directLog.runs-runs)
	}
}

// Requirement "Abort".
func TestDirectAbort(t *testing.T) {
	logged := captureCallLog(t)
	resetDirect()
	withBegin(t, func(cx *Cx, f FileInfo) (Parts, error) {
		return Parts{Ref: "ref:" + f.Name, URLs: []string{"https://s.example/a"}}, nil
	})
	tokens := []string{begun(t, "Cover", "a.bin", 3).Token, "forged", storedToken("Cover", "ref:s.bin"), begun(t, "Cover", "panic.bin", 3).Token, begun(t, "Files", "c.bin", 3).Token}
	body, _ := json.Marshal(map[string]any{"tokens": tokens})
	// Scenario "Mixed tokens".
	if rw := hook("abort", string(body), nil); rw.Code != http.StatusNoContent {
		t.Errorf("abort: %d %s", rw.Code, rw.Body)
	}
	if want := []string{"ref:a.bin", "ref:panic.bin", "ref:c.bin"}; !reflect.DeepEqual(directLog.aborted, want) {
		t.Errorf("Abort ran for %v, want %v", directLog.aborted, want)
	}
	if !strings.Contains(logged.String(), "direct upload abort") || !strings.Contains(logged.String(), "boom") {
		t.Errorf("the panic is not logged:\n%s", logged)
	}
	many, _ := json.Marshal(map[string]any{"tokens": slices.Repeat([]string{"x"}, maxAbortTokens+1)})
	for name, body := range map[string]string{"no token": `{"tokens":[]}`, "no member": `{}`, "1001 tokens": string(many)} {
		if rw := hook("abort", body, nil); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, rw.Code)
		}
	}
	// A token repeated runs Abort once: at most one call per distinct
	// token, at most FormPairs tokens.
	repeated, _ := json.Marshal(map[string]any{"tokens": slices.Repeat([]string{begun(t, "Cover", "d.bin", 3).Token}, render.FormPairs)})
	if rw := hook("abort", string(repeated), nil); rw.Code != http.StatusNoContent || len(directLog.aborted) != 4 {
		t.Errorf("one token %d times: %d, Abort ran %d times", render.FormPairs, rw.Code, len(directLog.aborted)-3)
	}
	directLog.aborted = directLog.aborted[:3]
	other := begun(t, "Cover", "o.bin", 3, "formsDirectNoSign")
	if rw := hook("abort", fmt.Sprintf(`{"tokens":[%q]}`, other.Token), nil); rw.Code != http.StatusNoContent || len(directLog.aborted) != 3 {
		t.Errorf("another form's token: %d %v", rw.Code, directLog.aborted)
	}
}

// The upload hooks that write, begin, sign and complete, are refused for
// another visitor's page, as its submission is; abort, which only frees what
// the page's own sealed token names, runs and is marked.
func TestDirectHookVisitor(t *testing.T) {
	resetDirect()
	token := begun(t, "Cover", "a.png", 3).Token
	for word, c := range map[string]struct {
		body string
		runs func() int
	}{
		"begin":    {`{"field":"Cover","name":"a.png","type":"image/png","size":3}`, func() int { return len(directLog.begun) }},
		"sign":     {`{"token":"` + token + `","parts":[1]}`, func() int { return len(directLog.signed) }},
		"complete": {`{"token":"` + token + `","tags":["a"]}`, func() int { return len(directLog.completed) }},
	} {
		t.Run(word, func(t *testing.T) {
			testActVisitor(t, c.body, `{`, c.runs, func(body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
				return hook(word, body, edit)
			})
		})
	}
	t.Run("abort", func(t *testing.T) {
		testReadVisitor(t, http.StatusNoContent, func(edit func(r *http.Request)) (int, http.Header) {
			directLog.aborted = nil
			rw := hook("abort", `{"tokens":["`+token+`","`+token+`x"]}`, edit)
			if len(directLog.aborted) != 1 || directLog.aborted[0] != "ref:a.png" {
				t.Errorf("aborted %q", directLog.aborted)
			}
			return rw.Code, rw.Result().Header
		})
	})
}
