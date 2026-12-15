package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

// stateBody is a request for the shard uiShardTest.state with one sent
// signal, "1:0", of the given type text and encoded value.
func stateBody(typeText, value string) string {
	return `{"instance":"1","args":[],"signals":{"1:0":["` + typeText + `",` + value + `]}}`
}

// requireRefused posts body to the shard and requires status 400, that the
// component did not run, and that nothing of its output is in the answer.
func requireRefused(t *testing.T, what, name, body string) {
	t.Helper()
	before := shardRuns.Load()
	rw := postShard(name, body, nil)
	if rw.Code != http.StatusBadRequest {
		t.Errorf("%s: status %d, want 400 (%.200s)", what, rw.Code, rw.Body)
	}
	if shardRuns.Load() != before {
		t.Errorf("%s: the component ran", what)
	}
	if strings.Contains(rw.Body.String(), "local") {
		t.Errorf("%s: output of the component in the answer: %.200s", what, rw.Body)
	}
}

// The caps of a sent value, through the endpoint: a struct of 65 fields and
// a value of more than 100000 elements.
func TestShardSentValueCaps(t *testing.T) {
	fields, object := make([]string, 65), make([]string, 65)
	for i := range fields {
		fields[i] = fmt.Sprintf("F%02d:i", i)
		object[i] = fmt.Sprintf(`"F%02d":"1"`, i)
	}
	requireRefused(t, "65 fields", "uiShardTest.state", stateBody("{"+strings.Join(fields, ",")+"}", "{"+strings.Join(object, ",")+"}"))
	// 64 fields are carried: the 400 above is the cap, not the shape.
	if rw := postShard("uiShardTest.state", stateBody("{"+strings.Join(fields[:64], ",")+"}", "{"+strings.Join(object[:64], ",")+"}"), nil); rw.Code != http.StatusOK {
		t.Errorf("64 fields: status %d (%s)", rw.Code, rw.Body)
	}

	// Within the body limit: 100001 elements of 4 bytes.
	elements := func(n int) string { return "[" + strings.Repeat(`"1",`, n-1) + `"1"]` }
	requireRefused(t, "100001 elements", "uiShardTest.state", stateBody("[i]", elements(maxElementsSent+1)))
	if rw := postShard("uiShardTest.state", stateBody("[i]", elements(maxElementsSent)), nil); rw.Code != http.StatusOK {
		t.Errorf("100000 elements: status %d (%.200s)", rw.Code, rw.Body)
	}
}

// maxElementsSent is the most slice elements and struct fields one sent
// value may hold (internal/render maxValueElements).
const maxElementsSent = 100_000

// The late path: a value that passed the checks and then fails to decode
// where State asks for it. The wire cannot reach it, because the checks
// and the decoder agree, so the test calls answerShard: the status is 400,
// and nothing of the output is sent.
func TestShardSentValueFailsLateWithStatus(t *testing.T) {
	sh := lookupShard("uiShardTest.state")
	in := shardInput{instance: "1", scoped: map[string]render.Sent{"1:0": {Type: "i", Value: []byte(`"x"`)}}}
	before := shardRuns.Load()
	rw := httptest.NewRecorder()
	answerShard(rw, httptest.NewRequest(http.MethodPost, shardPath+"uiShardTest.state", nil), "uiShardTest.state", sh, in)
	if rw.Code != http.StatusBadRequest || strings.Contains(rw.Body.String(), "local") || rw.Header().Get("Content-Type") == "text/html; charset=utf-8" {
		t.Errorf("status %d, body %q, Content-Type %q; want 400 without the output", rw.Code, rw.Body, rw.Header().Get("Content-Type"))
	}
	if shardRuns.Load() == before {
		t.Error("the component did not run, so the test did not reach the late path")
	}
}

// The rule, as decided: a type text the browser sends that is malformed is
// answered with 400 before the component runs; a well-formed one that
// differs from the type State asks for is ignored. The malformed forms are
// also listed in TestShardSentValueChecked.
func TestShardSentTypeTextRule(t *testing.T) {
	for _, malformed := range []string{"{A:t,A:t}", "q", "si", "", "[i", "{A}", "ii"} {
		requireRefused(t, "malformed type text "+malformed, "uiShardTest.state", stateBody(malformed, `"1"`))
	}
	// Well formed, a type of its own: ignored, the signal starts from its
	// initial value, as in TestShardStateOfAnotherType, which checks the
	// table too.
	local := func(rw *httptest.ResponseRecorder) string {
		markup, _, _ := strings.Cut(rw.Body.String(), "<!--ts=")
		return markup
	}
	for _, other := range []struct{ typeText, value string }{{"t", `"7"`}, {"[i]", `["7"]`}, {"{A:i}", `{"A":"7"}`}, {"f", `"7"`}, {"b", `true`}} {
		rw := postShard("uiShardTest.state", stateBody(other.typeText, other.value), nil)
		if rw.Code != http.StatusOK || local(rw) != "local 0" {
			t.Errorf("type %s: %d %q, want 200 \"local 0\"", other.typeText, rw.Code, rw.Body)
		}
	}
	if rw := postShard("uiShardTest.state", stateBody("i", `"7"`), nil); local(rw) != "local 7" {
		t.Errorf("the matching type: %q, want \"local 7\"", rw.Body)
	}
}

// The documented refresh pattern, server side: a procedure adds an item to
// a store, the shard takes a version signal, and a request that carries the
// raised version renders the new item.
var (
	itemStore struct {
		sync.Mutex
		items []string
	}
	addItem = NewProc1("uiShardTest.addItem", func(cx *Cx, text string) int {
		itemStore.Lock()
		defer itemStore.Unlock()
		itemStore.items = append(itemStore.items, text)
		return len(itemStore.items)
	})
	itemList = NewShard1("uiShardTest.itemList", func(version rx.Signal[int]) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			itemStore.Lock()
			defer itemStore.Unlock()
			_, err := fmt.Fprintf(w, "v%d:%s", version.Get(), strings.Join(itemStore.items, ","))
			return err
		})
	})
)

func TestShardRefreshThroughVersion(t *testing.T) {
	itemStore.Lock()
	itemStore.items = nil
	itemStore.Unlock()
	request := func(version int) string {
		rw := postShard("uiShardTest.itemList", fmt.Sprintf(`{"instance":"1","args":[[0,"i","%d"]],"signals":{}}`, version), nil)
		if rw.Code != http.StatusOK {
			t.Fatalf("version %d: status %d (%s)", version, rw.Code, rw.Body)
		}
		return rw.Body.String()
	}
	if got := request(0); got != "v0:" {
		t.Fatalf("empty list: %q", got)
	}
	// The handler's two steps: the procedure call, then the version.
	rw := postCall("uiShardTest.addItem", `["milk"]`, nil)
	if rw.Code != http.StatusOK || rw.Body.String() != `["i","1"]` {
		t.Fatalf("procedure: %d %s", rw.Code, rw.Body)
	}
	if got := request(1); got != "v1:milk" {
		t.Errorf("after the procedure with the raised version: %q, want v1:milk", got)
	}
	postCall("uiShardTest.addItem", `["eggs"]`, nil)
	if got := request(2); got != "v2:milk,eggs" {
		t.Errorf("second item: %q", got)
	}
}
