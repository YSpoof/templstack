package ui

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The shards, procedures and forms of the single-flight tests, with names
// unique in the package's tests.
var (
	// flightRuns counts the runs of the functions of uiFlightTest.add and
	// uiFlightTest.addItem, flightRenders the renders of the shards.
	flightRuns, flightRenders, flightCount atomic.Int64

	flightList = NewShard0("uiFlightTest.list", func() templ.Component {
		flightRenders.Add(1)
		return text(fmt.Sprintf("<ul>%d</ul>", flightCount.Load()))
	})
	flightRow = NewShard1("uiFlightTest.row", func(n int) templ.Component {
		flightRenders.Add(1)
		return text(fmt.Sprintf("<li>%d</li>", n))
	})
	flightPoll = NewShard0("uiFlightTest.poll", func() templ.Component {
		flightRenders.Add(1)
		return templ.Join(PollIn(5*time.Second), text("polled"))
	}, Every(time.Second))
	// flightBroken fails as its argument says.
	flightBroken = NewShard1("uiFlightTest.broken", func(how string) templ.Component {
		flightRenders.Add(1)
		switch how {
		case "panic":
			panic("secret broken")
		case "fail":
			return Fail(http.StatusForbidden)
		case "redirect":
			return Redirect("/elsewhere")
		case "flash":
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				Flash(ctx, "info", "from a shard")
				return nil
			})
		case "nesting":
			return flightList.Component()
		}
		return text("fine")
	})
	// flightSeen is the request the shard uiFlightTest.request saw.
	flightSeen    *http.Request
	flightRequest = NewShard0("uiFlightTest.request", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			flightSeen = Request(ctx)
			return nil
		})
	})

	flightShards = Refreshes(flightList, flightRow, flightPoll, flightBroken, flightRequest)

	// flightAdd does what its argument says, then, unless it returned,
	// adds one and refreshes every shard above.
	flightAdd = NewProc1("uiFlightTest.add", func(cx *Cx, what string) string {
		flightRuns.Add(1)
		switch what {
		case "none":
			return "nothing changed"
		case "redirect":
			cx.Redirect("/done")
		case "fail":
			cx.Fail(http.StatusConflict)
		case "panic":
			panic("function panic")
		case "page":
			cx.RefreshPage()
		case "flash":
			Flash(cx, "success", "Added.")
		case "list":
			flightCount.Add(1)
			cx.Refresh(flightList)
			return ""
		}
		flightCount.Add(1)
		cx.Refresh(flightList, flightRow, flightPoll, flightBroken, flightRequest)
		return ""
	}, flightShards)
	// flightPlain refreshes the list without declaring it.
	flightPlain = NewProc0("uiFlightTest.plain", func(cx *Cx) int { flightRuns.Add(1); cx.Refresh(flightList); return 1 })

	_ = NewForm("uiFlightTest.addItem", func(cx *Cx, in struct{ Case string }) error {
		flightRuns.Add(1)
		switch in.Case {
		case "redirect":
			cx.Redirect("/done")
		case "invalid":
			return Invalid("Case", "is wrong")
		case "fail":
			cx.Fail(http.StatusConflict)
		case "keep":
			cx.Stay(KeepValues)
		default:
			cx.Stay()
		}
		cx.Refresh(flightList)
		return nil
	}, Refreshes(flightList))
	_ = NewForm("uiFlightTest.upload", func(cx *Cx, in struct {
		Note string
		Doc  *multipart.FileHeader
	}) error {
		flightRuns.Add(1)
		cx.Refresh(flightList)
		cx.Stay()
		return nil
	}, Refreshes(flightList))
	_ = NewForm("uiFlightTest.undeclared", func(cx *Cx, in struct{ Case string }) error {
		flightRuns.Add(1)
		cx.Refresh(flightList)
		cx.Stay()
		return nil
	})
)

// rider returns the JSON of a rider of shard name, instance, with the
// arguments args and digest ("" for none).
func riderJSON(name, instance, args, digest string) string {
	d := ""
	if digest != "" {
		d = `,"digest":"` + digest + `"`
	}
	return `{"name":"` + name + `"` + d + `,"request":{"instance":"` + instance + `","args":` + args + `,"signals":{}}}`
}

// envelope returns the body of a call with args and riders.
func envelope(args string, riders ...string) string {
	return `{"args":` + args + `,"shards":[` + strings.Join(riders, ",") + `]}`
}

// flightCall posts body to the procedure name through the program's
// assets handler, which installs the request record (a flash needs it).
func flightCall(name, body string) *httptest.ResponseRecorder {
	return postCallTo(Assets(), name, body, nil)
}

// callEnvelope decodes the envelope answer of a call.
func callEnvelope(t *testing.T, rw *httptest.ResponseRecorder) (result string, entries []inlineEntry) {
	t.Helper()
	var answer struct {
		Result jsontext.Value `json:"result"`
		Shards []inlineEntry  `json:"shards"`
	}
	if rw.Code != http.StatusOK || rw.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("status %d, type %q, body %q", rw.Code, rw.Header().Get("Content-Type"), rw.Body)
	}
	if err := json.Unmarshal(rw.Body.Bytes(), &answer, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("the envelope %q does not decode: %v", rw.Body, err)
	}
	return string(answer.Result), answer.Shards
}

// Scenarios "Undeclared shard", "Seventeen entries" and "Object body
// without a declaration": each is a 400 before the function runs.
func TestSingleFlightBound(t *testing.T) {
	list := riderJSON("uiFlightTest.list", "1", "[]", "")
	many := make([]string, maxRiders+1)
	for i := range many {
		many[i] = riderJSON("uiFlightTest.row", fmt.Sprint(i+1), `["1"]`, "")
	}
	for _, c := range []struct{ name, proc, body string }{
		{"undeclared shard", "uiFlightTest.add", envelope(`["x"]`, riderJSON("uiShardTest.none", "1", "[]", ""))},
		{"unknown shard", "uiFlightTest.add", envelope(`["x"]`, riderJSON("nowhere", "1", "[]", ""))},
		{"17 riders", "uiFlightTest.add", envelope(`["x"]`, many...)},
		{"repeated instance", "uiFlightTest.add", envelope(`["x"]`, list, list)},
		{"bad digest", "uiFlightTest.add", envelope(`["x"]`, riderJSON("uiFlightTest.list", "1", "[]", "short"))},
		{"digest not a string", "uiFlightTest.add", envelope(`["x"]`, `{"name":"uiFlightTest.list","digest":1,"request":{"instance":"1","args":[],"signals":{}}}`)},
		{"no shards", "uiFlightTest.add", envelope(`["x"]`)},
		{"object without a declaration", "uiFlightTest.plain", envelope(`[]`, list)},
		{"missing shards", "uiFlightTest.add", `{"args":["x"]}`},
		{"missing args", "uiFlightTest.add", `{"shards":[` + list + `]}`},
		{"unknown member", "uiFlightTest.add", `{"args":["x"],"shards":[` + list + `],"more":1}`},
		{"rider without request", "uiFlightTest.add", envelope(`["x"]`, `{"name":"uiFlightTest.list"}`)},
		{"rider with another member", "uiFlightTest.add", envelope(`["x"]`, `{"name":"uiFlightTest.list","request":{"instance":"1","args":[],"signals":{}},"x":1}`)},
		{"request its shard refuses", "uiFlightTest.add", envelope(`["x"]`, riderJSON("uiFlightTest.row", "1", `["x"]`, ""))},
		{"instance of another form", "uiFlightTest.add", envelope(`["x"]`, riderJSON("uiFlightTest.list", "01", "[]", ""))},
		{"wrong argument count", "uiFlightTest.add", envelope(`[]`, list)},
		{"data after the object", "uiFlightTest.add", envelope(`["x"]`, list) + " []"},
	} {
		before := flightRuns.Load()
		rw := flightCall(c.proc, c.body)
		if rw.Code != http.StatusBadRequest || flightRuns.Load() != before {
			t.Errorf("%s: %d %q, runs %d; want 400 and no run", c.name, rw.Code, rw.Body, flightRuns.Load()-before)
		}
	}
	// The whole body stays under the call's limit.
	big := envelope(`["`+strings.Repeat("x", maxBody)+`"]`, list)
	if rw := flightCall("uiFlightTest.add", big); rw.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("over 1 MiB: %d", rw.Code)
	}
	// 16 riders pass.
	if rw := flightCall("uiFlightTest.add", envelope(`["list"]`, many[:maxRiders]...)); rw.Code != http.StatusOK {
		t.Errorf("16 riders: %d %q", rw.Code, rw.Body)
	}
}

// Scenarios "Refreshed and rendered", "Declared but not refreshed" and
// "Call body": the entries come in request order, only for refreshed
// shards; a call that refreshes nothing it was sent answers as before.
func TestSingleFlightRenders(t *testing.T) {
	withTokens(t, false)
	body := envelope(`["list"]`, riderJSON("uiFlightTest.row", "2", `["7"]`, ""), riderJSON("uiFlightTest.list", "1", "[]", ""), riderJSON("uiFlightTest.list", "3.1", "[]", ""))
	rw := flightCall("uiFlightTest.add", body)
	result, entries := callEnvelope(t, rw)
	if result != `["t",""]` || len(entries) != 2 || rw.Header().Get(refreshHeader) != "uiFlightTest.list" {
		t.Fatalf("%s %+v %v", result, entries, rw.Header())
	}
	want := fmt.Sprintf("<ul>%d</ul>", flightCount.Load())
	for i, instance := range []string{"1", "3.1"} {
		e := entries[i]
		if e.Name != "uiFlightTest.list" || e.Instance != instance || e.HTML == nil || *e.HTML != want || !riderDigest.MatchString(e.Digest) || e.Poll != nil || e.Token != "" {
			t.Errorf("entry %d: %+v", i, e)
		}
	}
	// Declared, sent, not refreshed: nothing renders, the plain answer.
	renders := flightRenders.Load()
	rw = flightCall("uiFlightTest.add", envelope(`["none"]`, riderJSON("uiFlightTest.list", "1", "[]", "")))
	if rw.Code != http.StatusOK || rw.Body.String() != `["t","nothing changed"]` || flightRenders.Load() != renders {
		t.Errorf("not refreshed: %d %q, renders %d", rw.Code, rw.Body, flightRenders.Load()-renders)
	}
	// The plain array still works for a declared procedure.
	if rw := flightCall("uiFlightTest.add", `["list"]`); rw.Code != http.StatusOK || rw.Body.String() != `["t",""]` || rw.Header().Get(refreshHeader) != "uiFlightTest.list" {
		t.Errorf("plain array: %d %q", rw.Code, rw.Body)
	}
}

// The request an inline render sees is the call's, which the chain handed
// on.
func TestSingleFlightRequest(t *testing.T) {
	flightSeen = nil
	rw := flightCall("uiFlightTest.add", envelope(`["x"]`, riderJSON("uiFlightTest.request", "1", "[]", "")))
	if _, entries := callEnvelope(t, rw); len(entries) != 1 || flightSeen == nil || flightSeen.URL.Path != callPath+"uiFlightTest.add" {
		t.Errorf("entries %+v, request %v", entries, flightSeen)
	}
}

// Scenarios "Unchanged content" and "Poll asked".
func TestSingleFlightDigestAndPoll(t *testing.T) {
	poll := riderJSON("uiFlightTest.poll", "1", "[]", "")
	_, entries := callEnvelope(t, flightCall("uiFlightTest.add", envelope(`["x"]`, poll)))
	if len(entries) != 1 || entries[0].Poll == nil || *entries[0].Poll != 5000 || entries[0].HTML == nil || *entries[0].HTML != "polled" {
		t.Fatalf("poll: %+v", entries)
	}
	// The digest of the content shown: an entry without html or token.
	_, entries = callEnvelope(t, flightCall("uiFlightTest.add", envelope(`["x"]`, riderJSON("uiFlightTest.poll", "1", "[]", entries[0].Digest))))
	if len(entries) != 1 || entries[0].HTML != nil || entries[0].Token != "" || entries[0].Digest == "" {
		t.Errorf("unchanged: %+v", entries)
	}
	// The wire: no html member at all, "html":"" for empty content.
	rw := flightCall("uiFlightTest.add", envelope(`["x"]`, riderJSON("uiFlightTest.poll", "1", "[]", entries[0].Digest), riderJSON("uiFlightTest.request", "1", "[]", "")))
	if strings.Count(rw.Body.String(), `"html"`) != 1 || !strings.Contains(rw.Body.String(), `"html":""`) {
		t.Errorf("wire: %s", rw.Body)
	}
}

// Scenarios "A failing render" and "Flash in a render": a render that
// fails in any way is left out, the others and the result stand; a 500 is
// logged.
func TestSingleFlightRenderFailures(t *testing.T) {
	log := captureShardLog(t)
	broken := func(how string) string { return riderJSON("uiFlightTest.broken", "2", `["`+how+`"]`, "") }
	for _, how := range []string{"panic", "fail", "redirect", "flash", "nesting"} {
		rider := broken(how)
		if how == "nesting" {
			// The deepest instance places no shard (render.ErrShardNesting).
			rider = riderJSON("uiFlightTest.broken", "1.2.3.4.5.6.7.8", `["nesting"]`, "")
		}
		rw := flightCall("uiFlightTest.add", envelope(`["x"]`, rider, riderJSON("uiFlightTest.list", "1", "[]", "")))
		result, entries := callEnvelope(t, rw)
		if result != `["t",""]` || len(entries) != 1 || entries[0].Name != "uiFlightTest.list" {
			t.Errorf("%s: %s %+v", how, result, entries)
		}
	}
	if !strings.Contains(log.String(), "secret broken") || !strings.Contains(log.String(), "uiFlightTest.broken") {
		t.Errorf("the panic is not logged: %s", log)
	}
	// A sent value that passed the checks and fails where State asks for
	// it, which the wire cannot reach (TestShardSentValueFailsLateWithStatus):
	// the 400 of a shard request, left out here.
	r := httptest.NewRequest(http.MethodPost, callPath+"uiFlightTest.add", nil)
	cx := &Cx{ctx: r.Context(), request: r, refresh: []string{"uiShardTest.state", "uiFlightTest.list"}}
	bad := rider{name: "uiShardTest.state", sh: lookupShard("uiShardTest.state"), in: shardInput{instance: "1", scoped: map[string]render.Sent{"1:0": {Type: "i", Value: []byte(`"x"`)}}}}
	good := rider{name: "uiFlightTest.list", sh: lookupShard("uiFlightTest.list"), in: shardInput{instance: "2", scoped: map[string]render.Sent{}}}
	if entries := renderInline(r, cx, []rider{bad, good}, procEndpoint, "uiFlightTest.add"); len(entries) != 1 || entries[0].Instance != "2" {
		t.Errorf("bad sent value: %+v", entries)
	}
	// The function's flash goes out; the shard's panics into a left-out
	// entry (above).
	rw := flightCall("uiFlightTest.add", envelope(`["flash"]`, broken("flash"), riderJSON("uiFlightTest.list", "1", "[]", "")))
	if _, entries := callEnvelope(t, rw); len(entries) != 1 || rw.Header().Get(flashHeader) == "" {
		t.Errorf("flash: %+v %v", entries, rw.Header())
	}
}

// Scenario "Redirect, failure and page refresh": nothing renders, the
// answer is the one without riders, byte for byte.
func TestSingleFlightNothingRendered(t *testing.T) {
	captureCallLog(t)
	for _, what := range []string{"redirect", "fail", "panic", "page"} {
		plain := flightCall("uiFlightTest.add", `["`+what+`"]`)
		renders := flightRenders.Load()
		rw := flightCall("uiFlightTest.add", envelope(`["`+what+`"]`, riderJSON("uiFlightTest.list", "1", "[]", "")))
		if rw.Code != plain.Code || rw.Body.String() != plain.Body.String() || !reflect.DeepEqual(rw.Header(), plain.Header()) || flightRenders.Load() != renders {
			t.Errorf("%s: %d %q %v; without riders %d %q %v; renders %d", what, rw.Code, rw.Body, rw.Header(), plain.Code, plain.Body, plain.Header(), flightRenders.Load()-renders)
		}
	}
}

// A request whose context ended stops rendering: no panic, no entry.
func TestSingleFlightCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := httptest.NewRequest(http.MethodPost, callPath+"uiFlightTest.add", nil).WithContext(ctx)
	cx := &Cx{ctx: ctx, request: r, refresh: []string{"uiFlightTest.list"}}
	sh := lookupShard("uiFlightTest.list")
	renders := flightRenders.Load()
	if entries := renderInline(r, cx, []rider{{name: "uiFlightTest.list", sh: sh, in: shardInput{instance: "1", scoped: map[string]render.Sent{}}}}, procEndpoint, "uiFlightTest.add"); entries != nil || flightRenders.Load() != renders {
		t.Errorf("entries %+v, renders %d", entries, flightRenders.Load()-renders)
	}
}

// submitFlight submits body to the form name in place, or as a document.
func submitFlight(name, body string, runtime bool) *httptest.ResponseRecorder {
	return submit(editPage(false), "/items?_form="+name, body, runtime, nil)
}

// shardsValue returns the pair _shards with riders, URL-encoded.
func shardsValue(riders ...string) string {
	return url.Values{"_shards": {"[" + strings.Join(riders, ",") + "]"}}.Encode()
}

// Scenarios "Form stay", "Form field errors", "Form without a declaration"
// and "Document submission".
func TestSingleFlightForm(t *testing.T) {
	withTokens(t, false)
	captureCallLog(t)
	list := shardsValue(riderJSON("uiFlightTest.list", "1", "[]", ""))
	for _, c := range []struct {
		name, form, body string
		runtime          bool
		status           int
		stay             string
		entries          int
	}{
		{"stay", "uiFlightTest.addItem", "Case=stay&" + list, true, http.StatusOK, "1", 1},
		{"keep", "uiFlightTest.addItem", "Case=keep&" + list, true, http.StatusOK, "keep", 1},
		{"stay without riders", "uiFlightTest.addItem", "Case=stay", true, http.StatusNoContent, "1", 0},
		{"redirect", "uiFlightTest.addItem", "Case=redirect&" + list, true, http.StatusNoContent, "", 0},
		{"field error", "uiFlightTest.addItem", "Case=invalid&" + list, true, http.StatusUnprocessableEntity, "", 0},
		{"failure", "uiFlightTest.addItem", "Case=fail&" + list, true, http.StatusConflict, "", 0},
		{"document", "uiFlightTest.addItem", "Case=stay&" + list, false, http.StatusSeeOther, "", 0},
	} {
		renders := flightRenders.Load()
		rw := submitFlight(c.form, c.body, c.runtime)
		if rw.Code != c.status || rw.Header().Get(stayHeader) != c.stay {
			t.Errorf("%s: %d %v %q", c.name, rw.Code, rw.Header(), rw.Body)
			continue
		}
		if c.entries == 0 {
			if flightRenders.Load() != renders || (rw.Code == http.StatusNoContent && rw.Body.Len() != 0) {
				t.Errorf("%s: renders %d, body %q", c.name, flightRenders.Load()-renders, rw.Body)
			}
			continue
		}
		var answer shardsAnswer
		if rw.Header().Get("Content-Type") != "application/json" || json.Unmarshal(rw.Body.Bytes(), &answer, json.RejectUnknownMembers(true)) != nil || len(answer.Shards) != c.entries || answer.Shards[0].HTML == nil {
			t.Errorf("%s: %q", c.name, rw.Body)
		}
	}
	for _, c := range []struct{ name, form, body string }{
		{"undeclared form", "uiFlightTest.undeclared", "Case=x&" + list},
		{"twice", "uiFlightTest.addItem", "Case=x&" + list + "&" + list},
		{"undeclared shard", "uiFlightTest.addItem", "Case=x&" + shardsValue(riderJSON("uiFlightTest.row", "1", `["1"]`, ""))},
		{"not JSON", "uiFlightTest.addItem", "Case=x&_shards=x"},
		{"data after", "uiFlightTest.addItem", "Case=x&" + url.Values{"_shards": {"[" + riderJSON("uiFlightTest.list", "1", "[]", "") + "] 1"}}.Encode()},
	} {
		before := flightRuns.Load()
		if rw := submitFlight(c.form, c.body, true); rw.Code != http.StatusBadRequest || flightRuns.Load() != before {
			t.Errorf("%s: %d %q, runs %d", c.name, rw.Code, rw.Body, flightRuns.Load()-before)
		}
	}
	// A document submission's _shards is ignored, also a malformed one.
	if rw := submitFlight("uiFlightTest.undeclared", "Case=x&_shards=x", false); rw.Code != http.StatusSeeOther {
		t.Errorf("document with _shards: %d %q", rw.Code, rw.Body)
	}
}

// Scenario "Multipart submission": the riders travel as one more text
// part.
func TestSingleFlightMultipart(t *testing.T) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("Note", "n")
	_ = w.WriteField("_shards", "["+riderJSON("uiFlightTest.list", "1", "[]", "")+"]")
	part, _ := w.CreateFormFile("Doc", "a.txt")
	_, _ = part.Write([]byte("doc"))
	_ = w.Close()
	rw := submit(editPage(false), "/items?_form=uiFlightTest.upload", body.String(), true, func(r *http.Request) { r.Header.Set("Content-Type", w.FormDataContentType()) })
	var answer shardsAnswer
	if rw.Code != http.StatusOK || json.Unmarshal(rw.Body.Bytes(), &answer) != nil || len(answer.Shards) != 1 {
		t.Errorf("%d %q", rw.Code, rw.Body)
	}
}

// The answers that carry HTML in JSON are never sniffed as another type.
func TestSingleFlightNoSniff(t *testing.T) {
	list := riderJSON("uiFlightTest.list", "1", "[]", "")
	if rw := flightCall("uiFlightTest.add", envelope(`["list"]`, list)); rw.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("call: %v", rw.Header())
	}
	if rw := submitFlight("uiFlightTest.addItem", "Case=stay&"+shardsValue(list), true); rw.Code != http.StatusOK || rw.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("stay: %d %v", rw.Code, rw.Header())
	}
}
