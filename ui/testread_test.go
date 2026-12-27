package ui

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// readSharedLoose reads the members of a table of browser/testdata that
// into holds, ignoring the others.
func readSharedLoose(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile("../browser/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// The declarations of the readers' tests.
var (
	_ = NewForm("uiReadTest.stay", func(cx *Cx, in struct{ Keep bool }) error {
		if in.Keep {
			cx.Stay(KeepValues)
		} else {
			cx.Stay()
		}
		return nil
	})
	_ = NewStream0("uiReadTest.three", func(cx *Cx, send func(int) error) error {
		for i := 1; i <= 3; i++ {
			if err := send(i); err != nil {
				return err
			}
		}
		return nil
	})
	_ = NewStream0("uiReadTest.broken", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		return errors.New("broken")
	})
)

// TestReadRedirect: the destination of a page's 303, of the runtime's 204
// and of a call's 204, none of a 200.
func TestReadRedirect(t *testing.T) {
	for _, navigate := range []bool{false, true} {
		r := httptest.NewRequest(http.MethodGet, "/members", nil)
		if navigate {
			r.Header.Set(navigateHeader, "1")
		}
		rw := httptest.NewRecorder()
		answerPageRedirect(rw, r, "/signin", http.StatusSeeOther, "B")
		if got := readRedirect(rw.Code, rw.Header()); got != "/signin" {
			t.Errorf("navigate %v: %d %q", navigate, rw.Code, got)
		}
	}
	if got := readRedirect(http.StatusOK, http.Header{"Location": {"/x"}}); got != "" {
		t.Errorf("200: %q", got)
	}
}

// TestReadRefreshAndEmits: the shards and the events a procedure's answer
// names, in order, a missing detail as "".
func TestReadRefreshAndEmits(t *testing.T) {
	cx := &Cx{ctx: context.Background()}
	cx.Refresh(wireShard, shardNone, wireShard)
	h := http.Header{}
	writeRefresh(h, cx)
	if got := readRefresh(h); !slices.Equal(got, []string{"uiWireTest.shard", "uiShardTest.none"}) {
		t.Errorf("readRefresh = %v", got)
	}
	if got := readRefresh(http.Header{}); got != nil {
		t.Errorf("no refresh: %v", got)
	}
	cx.Emit("app:toast", "saved: milk ✓")
	cx.Emit("app:done")
	rw := httptest.NewRecorder()
	if !writeEmits(rw, httptest.NewRequest(http.MethodPost, "/", nil), cx.emits, procEndpoint, "p") {
		t.Fatal("writeEmits refused")
	}
	got, err := readEmits(rw.Header())
	if err != nil || !reflect.DeepEqual(got, [][2]string{{"app:toast", "saved: milk ✓"}, {"app:done", ""}}) {
		t.Errorf("readEmits = %v %v", got, err)
	}
	if got, err := readEmits(http.Header{}); got != nil || err != nil {
		t.Errorf("no events: %v %v", got, err)
	}
	if _, err := readEmits(http.Header{emitHeader: {"[1]"}}); err == nil {
		t.Error("a malformed header passed")
	}
}

// TestReadStayAndFlash: the stay of a submission in place, with and
// without its values, and the flash by header or by the cookie of a
// redirect, in both modes.
func TestReadStayAndFlash(t *testing.T) {
	setDev(t, true)
	for keep, body := range map[bool]string{false: "", true: "Keep=on"} {
		rw := submit(editPage(false), "/items?_form=uiReadTest.stay", body, true, func(r *http.Request) { r.Host = "localhost" })
		if stayed, kept := readStay(rw.Code, rw.Header()); !stayed || kept != keep {
			t.Errorf("keep %v: %d %v → %v %v", keep, rw.Code, rw.Header(), stayed, kept)
		}
	}
	rw := submitFlash("stay", true)
	if kind, text := readFlash(rw.Code, rw.Header(), false); kind != "success" || text != "Saved" {
		t.Errorf("flash in place: %q %q", kind, text)
	}
	if stayed, _ := readStay(http.StatusOK, rw.Header()); stayed {
		t.Error("a 200 stays")
	}
	for _, dev := range []bool{true, false} {
		setDev(t, dev)
		rw := submit(editPage(false), "/items?_form=uiFlashTest.save", "Case=redirect", false, func(r *http.Request) { r.Host = "localhost" })
		if kind, text := readFlash(rw.Code, rw.Header(), false); rw.Code != http.StatusSeeOther || kind != "success" || text != "Saved" {
			t.Errorf("dev %v: flash of the redirect %d: %q %q", dev, rw.Code, kind, text)
		}
		if kind, text := readFlash(http.StatusOK, rw.Header(), false); kind != "" || text != "" {
			t.Errorf("dev %v: the cookie of a 200 read: %q %q", dev, kind, text)
		}
	}
}

// TestReadFormErrors: the errors of a 422 in place, an empty map for
// none, nil for any other answer.
func TestReadFormErrors(t *testing.T) {
	setDev(t, true)
	rw := submitFlash("invalid", true)
	got, err := readFormErrors(rw.Code, rw.Header(), rw.Body.Bytes())
	if err != nil || !reflect.DeepEqual(got, map[string]string{"Name": "is taken"}) {
		t.Errorf("422: %v %v", got, err)
	}
	h := http.Header{"Content-Type": {"application/json"}}
	if got, err := readFormErrors(422, h, []byte(`{"errors":{}}`)); err != nil || got == nil || len(got) != 0 {
		t.Errorf("no errors: %#v %v", got, err)
	}
	if got, err := readFormErrors(422, h, []byte(`{"errors":{"Items.1.Description":"is required"}}`)); err != nil || got["Items.1.Description"] != "is required" {
		t.Errorf("row key: %v %v", got, err)
	}
	if got, err := readFormErrors(http.StatusOK, h, []byte(`{"errors":{}}`)); got != nil || err != nil {
		t.Errorf("200: %v %v", got, err)
	}
	if _, err := readFormErrors(422, h, []byte(`{"errors":1}`)); err == nil {
		t.Error("malformed errors passed")
	}
	// Member o, what was sent, as the runtime reads it (parseOutcome in
	// browser/signalTable.js): exactly one outcome.
	for member, ok := range map[string]bool{
		`"o":[["f","",{"Name":["ann"]},null]]`:    true,
		`"o":[["f","7",{},{"Name":"ann"}]]`:       true,
		`"o":[]`:                                  false,
		`"o":null`:                                false,
		`"o":{}`:                                  false,
		`"o":[["f","",{"Name":"ann"},null]]`:      false,
		`"o":[["f","",{"Name":[1]},null]]`:        false,
		`"o":[["","",{},null]]`:                   false,
		`"o":[["f","",{}]]`:                       false,
		`"o":[["f","",{},null],["f","",{},null]]`: false,
		`"o":[["f","",{},null]],"x":1`:            false,
	} {
		got, err := readFormErrors(422, h, []byte(`{"errors":{"Name":"is taken"},`+member+`}`))
		if (err == nil) != ok || ok && got["Name"] != "is taken" {
			t.Errorf("%s: %v %v", member, got, err)
		}
	}
}

// TestReadResult: the result a call wrote reads back as its type; another
// type, a redirect or a failure is an error that names the status.
func TestReadResult(t *testing.T) {
	rw := postAssets(callPath+"uiCallTest.string", `["olá"]`, "")
	v, err := readResult(rw.Code, rw.Header(), rw.Body.Bytes(), reflect.TypeFor[string]())
	if err != nil || v.Interface() != "olá" {
		t.Errorf("string: %v %v", v, err)
	}
	if _, err := readResult(rw.Code, rw.Header(), rw.Body.Bytes(), reflect.TypeFor[bool]()); err == nil {
		t.Error("a string read as a bool")
	}
	rw = postAssets(callPath+"uiCallTest.bool", `[true]`, "")
	if v, err := readResult(rw.Code, rw.Header(), rw.Body.Bytes(), reflect.TypeFor[bool]()); err != nil || v.Interface() != false {
		t.Errorf("bool: %v %v", v, err)
	}
	if _, err := readResult(http.StatusNoContent, http.Header{}, nil, reflect.TypeFor[bool]()); err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("204: %v", err)
	}
	_, err = readResult(http.StatusInternalServerError, http.Header{}, []byte("db down"+strings.Repeat("x", 1000)), reflect.TypeFor[bool]())
	if err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "db down") || len(err.Error()) > 400 {
		t.Errorf("500: %v", err)
	}
}

// TestReadFrames: the values of a stream that ended and of one that
// failed; an answer that is no stream or lacks its last frame is an error.
func TestReadFrames(t *testing.T) {
	for name, want := range map[string]bool{"uiReadTest.three": false, "uiReadTest.broken": true} {
		rw := postAssets(streamPath+name, "[]", "")
		values, failed, err := readFrames(rw.Code, rw.Header(), rw.Body.Bytes(), reflect.TypeFor[int](), false)
		var got []int
		for _, v := range values {
			got = append(got, v.Interface().(int))
		}
		wantValues := []int{1, 2, 3}
		if want {
			wantValues = []int{1}
		}
		if err != nil || failed != want || !slices.Equal(got, wantValues) {
			t.Errorf("%s: %v %v %v", name, got, failed, err)
		}
	}
	h := http.Header{"Content-Type": {"application/x-ndjson"}}
	for _, body := range []string{`["value","i","1"]` + "\n", `["end"]` + "\n" + `["end"]` + "\n", "x\n", `["value","t","x"]` + "\n" + `["end"]` + "\n"} {
		if _, _, err := readFrames(200, h, []byte(body), reflect.TypeFor[int](), false); err == nil {
			t.Errorf("%q passed", body)
		}
	}
	if _, _, err := readFrames(200, http.Header{"Content-Type": {"application/json"}}, nil, reflect.TypeFor[int](), false); err == nil {
		t.Error("a result read as a stream")
	}
}

// TestTestCookie: in both modes, a cookie planted as testCookie writes it
// is the one Cookie reads, and decodeCookie reads what SetCookie wrote;
// the reserved names may be planted, the prefixes may not.
func TestTestCookie(t *testing.T) {
	const value = "a b;c=ç"
	for _, dev := range []bool{true, false} {
		setDev(t, dev)
		c, err := testCookie("theme", value, false)
		if err != nil {
			t.Fatal(err)
		}
		var read string
		page := Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				read = Cookie(ctx, "theme")
				SetCookie(ctx, "theme", value+"!", 0)
				return nil
			})
		})
		r := localRequest(http.MethodGet, "/")
		r.AddCookie(c)
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		if read != value {
			t.Errorf("dev %v: Cookie read %q of %v", dev, read, c)
		}
		written := rw.Result().Cookies()
		wire, _ := testCookieName("theme", false)
		if len(written) != 1 || written[0].Name != wire {
			t.Fatalf("dev %v: %v", dev, written)
		}
		if got, ok := decodeCookie(written[0].Value); !ok || got != value+"!" {
			t.Errorf("dev %v: decodeCookie = %q %v", dev, got, ok)
		}
		if wire, err := testCookieName("session", false); err != nil || wire != wireName(render.Dev, sessionCookie) {
			t.Errorf("dev %v: session: %q %v", dev, wire, err)
		}
	}
	for _, name := range []string{"__Host-x", "a b", ""} {
		if _, err := testCookieName(name, false); err == nil {
			t.Errorf("%q passed", name)
		}
	}
}

// TestReadToken: a shard's content names its token in a header; a page
// announces it.
func TestReadToken(t *testing.T) {
	if got := readToken(http.Header{tokenHeader: {"T1"}}, ""); got != "T1" {
		t.Errorf("header: %q", got)
	}
	if got := readToken(http.Header{}, runtimeScriptStart()+` data-templstack-token="T2"></script>`); got != "T2" {
		t.Errorf("page: %q", got)
	}
}
