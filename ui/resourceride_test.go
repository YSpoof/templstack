package ui

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The resources, procedures and forms of the tests of resources riding in
// a mutation's answer, with names unique in the package's tests.
var (
	// rideRuns counts the runs of uiRideTest.posts, rideCount what it
	// shows, rideCalls the runs of the mutations.
	rideRuns, rideCount, rideCalls atomic.Int64

	// ridePosts shows page n of rideCount; page 13 fails, page 4 is 404,
	// page 7 redirects, page 9 shows the cookie theme, page 14 is no valid text.
	ridePosts = NewResource1("uiRideTest.posts", func(cx *Cx, n int) (string, error) {
		rideRuns.Add(1)
		switch n {
		case 13:
			return "", errors.New("secret failure")
		case 4:
			cx.Fail(http.StatusNotFound)
		case 7:
			cx.Redirect("/signin")
		case 9:
			return "theme " + Cookie(cx, "theme"), nil
		case 14:
			return "secret\xff", nil
		}
		return fmt.Sprintf("page %d of %d", n, rideCount.Load()), nil
	})
	// rideOther is refreshed by the mutations below, never declared.
	rideOther = NewResource0("uiRideTest.other", func(cx *Cx) (int, error) { rideRuns.Add(1); return 1, nil })

	// rideAdd does what its argument says, then, unless it returned, adds
	// one and refreshes both resources and the shard uiFlightTest.list.
	rideAdd = NewProc1("uiRideTest.add", func(cx *Cx, what string) string {
		rideCalls.Add(1)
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
		case "cookie":
			SetCookie(cx, "theme", "dark", time.Hour)
		}
		rideCount.Add(1)
		cx.Refresh(ridePosts, rideOther, flightList)
		return ""
	}, Refreshes(ridePosts, flightList))
	// rideShardOnly declares a shard alone: a body with resources is refused.
	rideShardOnly = NewProc0("uiRideTest.shardOnly", func(cx *Cx) int { cx.Refresh(ridePosts); return 1 }, Refreshes(flightList))

	_ = NewForm("uiRideTest.addItem", func(cx *Cx, in struct{ Case string }) error {
		rideCalls.Add(1)
		switch in.Case {
		case "redirect":
			cx.Redirect("/done")
		case "invalid":
			return Invalid("Case", "is wrong")
		case "fail":
			cx.Fail(http.StatusConflict)
		default:
			cx.Stay()
		}
		rideCount.Add(1)
		cx.Refresh(ridePosts)
		return nil
	}, Refreshes(ridePosts))
	// uiRideTest.addBoth refreshes a shard and a resource, both declared.
	_ = NewForm("uiRideTest.addBoth", func(cx *Cx, in struct{ Case string }) error {
		rideCount.Add(1)
		cx.Stay()
		cx.Refresh(ridePosts, flightList)
		return nil
	}, Refreshes(ridePosts, flightList))
	_ = NewForm("uiRideTest.undeclared", func(cx *Cx, in struct{ Case string }) error {
		cx.Refresh(ridePosts)
		cx.Stay()
		return nil
	})
)

// rideBody returns the body of a call with args and the reads, [NAME,
// ARGS] each.
func rideBody(args string, reads ...string) string {
	return `{"args":` + args + `,"resources":[` + strings.Join(reads, ",") + `]}`
}

// postsRead returns the read of uiRideTest.posts at page n.
func postsRead(n int) string { return fmt.Sprintf(`["uiRideTest.posts",["%d"]]`, n) }

// rideAnswer decodes the envelope of a call or a stay that carries the
// items of resources, and the shards beside.
func rideAnswer(t *testing.T, rw *httptest.ResponseRecorder) (result string, items []string, shards []inlineEntry) {
	t.Helper()
	var answer struct {
		Result    jsontext.Value   `json:"result"`
		Shards    []inlineEntry    `json:"shards"`
		Resources []jsontext.Value `json:"resources"`
	}
	if rw.Code != http.StatusOK || rw.Header().Get("Content-Type") != "application/json" || rw.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("status %d, header %v, body %q", rw.Code, rw.Header(), rw.Body)
	}
	if err := json.Unmarshal(rw.Body.Bytes(), &answer, json.RejectUnknownMembers(true)); err != nil || answer.Resources == nil {
		t.Fatalf("the envelope %q does not decode: %v", rw.Body, err)
	}
	for _, item := range answer.Resources {
		items = append(items, string(item))
	}
	return string(answer.Result), items, answer.Shards
}

// Scenarios "A declared resource rides" and "A failing set beside a good
// one": one POST runs the mutation and each sent set, in order, and the
// answer carries one item per read, the endpoint's; a failure is the
// item's, logged once, and the others stand.
func TestResourceRide(t *testing.T) {
	log := captureCallLog(t)
	runs := rideRuns.Load()
	rw := flightCall("uiRideTest.add", rideBody(`["x"]`, postsRead(2), postsRead(13), postsRead(4), postsRead(1)))
	result, items, shards := rideAnswer(t, rw)
	n := rideCount.Load()
	want := []string{fmt.Sprintf(`["t","page 2 of %d"]`, n), "[500]", "[404]", fmt.Sprintf(`["t","page 1 of %d"]`, n)}
	if result != `["t",""]` || !reflect.DeepEqual(items, want) || shards != nil {
		t.Errorf("result %s, items %v, shards %v; want %v", result, items, shards, want)
	}
	if got := rideRuns.Load() - runs; got != 4 {
		t.Errorf("%d runs of the resource, want 4", got)
	}
	if h := rw.Header().Get(resourcesHeader); h != "uiRideTest.posts,uiRideTest.other" {
		t.Errorf("the answer names %q", h)
	}
	if strings.Count(log.String(), "secret failure") != 1 {
		t.Errorf("the failing set is not logged once: %s", log)
	}
}

// Scenario "Declared but not refreshed": nothing runs, the plain answer.
func TestResourceRideNotRefreshed(t *testing.T) {
	runs := rideRuns.Load()
	rw := flightCall("uiRideTest.add", rideBody(`["none"]`, postsRead(1)))
	if rw.Code != http.StatusOK || rw.Body.String() != `["t","nothing changed"]` || rideRuns.Load() != runs {
		t.Errorf("%d %q, runs %d", rw.Code, rw.Body, rideRuns.Load()-runs)
	}
}

// Scenario "Shards and resources together": both ride in one answer.
func TestResourceRideWithShards(t *testing.T) {
	withTokens(t, false)
	body := `{"args":["x"],"shards":[` + riderJSON("uiFlightTest.list", "1", "[]", "") + `],"resources":[` + postsRead(1) + `]}`
	_, items, shards := rideAnswer(t, flightCall("uiRideTest.add", body))
	if len(items) != 1 || !strings.HasPrefix(items[0], `["t","page 1 of`) || len(shards) != 1 || shards[0].Name != "uiFlightTest.list" {
		t.Errorf("items %v, shards %+v", items, shards)
	}
}

// Scenario "Bounds and refusals": each is a 400 before the function runs.
func TestResourceRideBound(t *testing.T) {
	many := make([]string, maxResourceSets+1)
	for i := range many {
		many[i] = postsRead(i + 100)
	}
	for _, c := range []struct{ name, proc, body string }{
		{"undeclared resource", "uiRideTest.add", rideBody(`["x"]`, `["uiRideTest.other",[]]`)},
		{"unknown name", "uiRideTest.add", rideBody(`["x"]`, `["nowhere",[]]`)},
		{"a procedure of that name", "uiRideTest.add", rideBody(`["x"]`, `["uiRideTest.add",["x"]]`)},
		{"33 sets", "uiRideTest.add", rideBody(`["x"]`, many...)},
		{"a set twice", "uiRideTest.add", rideBody(`["x"]`, postsRead(1), postsRead(1))},
		{"wrong arguments", "uiRideTest.add", rideBody(`["x"]`, `["uiRideTest.posts",["x"]]`)},
		{"argument count", "uiRideTest.add", rideBody(`["x"]`, `["uiRideTest.posts",[]]`)},
		{"no sets", "uiRideTest.add", rideBody(`["x"]`)},
		{"a read not an array", "uiRideTest.add", rideBody(`["x"]`, `{"name":"uiRideTest.posts"}`)},
		{"a read with more", "uiRideTest.add", rideBody(`["x"]`, `["uiRideTest.posts",["1"],1]`)},
		{"no resource declared", "uiRideTest.shardOnly", rideBody(`[]`, postsRead(1))},
		{"no declaration", "uiFlightTest.plain", rideBody(`[]`, postsRead(1))},
		{"resources twice", "uiRideTest.add", `{"args":["x"],"resources":[` + postsRead(1) + `],"resources":[` + postsRead(2) + `]}`},
		{"args alone", "uiRideTest.add", `{"args":["x"]}`},
	} {
		before, runs := rideCalls.Load(), rideRuns.Load()
		rw := flightCall(c.proc, c.body)
		if rw.Code != http.StatusBadRequest || rideCalls.Load() != before || rideRuns.Load() != runs {
			t.Errorf("%s: %d %q, calls %d, runs %d; want 400 and no run", c.name, rw.Code, rw.Body, rideCalls.Load()-before, rideRuns.Load()-runs)
		}
	}
	if _, items, _ := rideAnswer(t, flightCall("uiRideTest.add", rideBody(`["x"]`, many[:maxResourceSets]...))); len(items) != maxResourceSets {
		t.Errorf("32 sets: %d items", len(items))
	}
}

// Scenario "Redirect, failure and page refresh": nothing rides, the answer
// is the one without reads, byte for byte, and no set runs.
func TestResourceRideNothingCarried(t *testing.T) {
	captureCallLog(t)
	for _, what := range []string{"redirect", "fail", "panic", "page"} {
		plain := flightCall("uiRideTest.add", `["`+what+`"]`)
		runs := rideRuns.Load()
		rw := flightCall("uiRideTest.add", rideBody(`["`+what+`"]`, postsRead(1)))
		if rw.Code != plain.Code || rw.Body.String() != plain.Body.String() || !reflect.DeepEqual(rw.Header(), plain.Header()) || rideRuns.Load() != runs {
			t.Errorf("%s: %d %q %v; without reads %d %q %v; runs %d", what, rw.Code, rw.Body, rw.Header(), plain.Code, plain.Body, plain.Header(), rideRuns.Load()-runs)
		}
	}
}

// Scenario "A set that ends the run": a redirect of one set leaves its
// resource's sets out (null), so the browser asks for them and gets the
// redirect; the mutation's result stands.
func TestResourceRideRedirectedSet(t *testing.T) {
	rw := flightCall("uiRideTest.add", rideBody(`["x"]`, postsRead(7), postsRead(1)))
	if rw.Code != http.StatusOK || rw.Body.String() != `["t",""]` || rw.Header().Get(redirectHeader) != "" {
		t.Errorf("%d %q %v", rw.Code, rw.Body, rw.Header())
	}
}

// Scenario "Cookies the mutation set": the read sees them, as a following
// request would.
func TestResourceRideSeesTheMutationsCookies(t *testing.T) {
	rw := flightCall("uiRideTest.add", rideBody(`["cookie"]`, postsRead(9)))
	if _, items, _ := rideAnswer(t, rw); len(items) != 1 || items[0] != `["t","theme dark"]` {
		t.Errorf("items %v", items)
	}
}

// Scenario "The mutation's deadline": once the call's context ended,
// nothing more runs and nothing rides.
func TestResourceRideCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := httptest.NewRequest(http.MethodPost, callPath+"uiRideTest.add", nil).WithContext(ctx)
	cx := &Cx{ctx: ctx, request: r, refreshResources: []string{"uiRideTest.posts"}}
	reads := []resourceRead{{lookupResource("uiRideTest.posts"), "uiRideTest.posts", []reflect.Value{reflect.ValueOf(1)}}}
	runs := rideRuns.Load()
	if items, _ := rideResources(r, entered(r), cx, reads); items != nil || rideRuns.Load() != runs {
		t.Errorf("items %v, runs %d", items, rideRuns.Load()-runs)
	}
}

// treeForm is the page of the form tests behind formPost, as a route
// tree's page is: resources ride only there.
func treeForm() http.Handler {
	page := formPost(editPage(false))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		page.ServeHTTP(rw, r)
	})
}

// resourcesValue returns the pair _resources with reads, URL-encoded.
func resourcesValue(reads ...string) string {
	return url.Values{"_resources": {"[" + strings.Join(reads, ",") + "]"}}.Encode()
}

// Scenarios "Form stay", "Form field errors", "Document submission" and
// "Page mounted by hand": the stay answer of a route tree's page carries
// the items; nothing else does.
func TestResourceRideForm(t *testing.T) {
	captureCallLog(t)
	reads := resourcesValue(postsRead(1))
	for _, c := range []struct {
		name, body string
		page       http.Handler
		runtime    bool
		status     int
		carried    bool
	}{
		{"stay", "Case=stay&" + reads, treeForm(), true, http.StatusOK, true},
		{"stay without reads", "Case=stay", treeForm(), true, http.StatusNoContent, false},
		{"redirect", "Case=redirect&" + reads, treeForm(), true, http.StatusNoContent, false},
		{"field error", "Case=invalid&" + reads, treeForm(), true, http.StatusUnprocessableEntity, false},
		{"failure", "Case=fail&" + reads, treeForm(), true, http.StatusConflict, false},
		{"document", "Case=stay&" + reads, treeForm(), false, http.StatusSeeOther, false},
		{"page mounted by hand", "Case=stay&" + reads, editPage(false), true, http.StatusNoContent, false},
	} {
		runs := rideRuns.Load()
		rw := submit(c.page, "/items?_form=uiRideTest.addItem", c.body, c.runtime, nil)
		if rw.Code != c.status {
			t.Errorf("%s: %d %v %q", c.name, rw.Code, rw.Header(), rw.Body)
			continue
		}
		if !c.carried {
			if rideRuns.Load() != runs || (rw.Code == http.StatusNoContent && rw.Body.Len() != 0) {
				t.Errorf("%s: runs %d, body %q", c.name, rideRuns.Load()-runs, rw.Body)
			}
			continue
		}
		if rw.Header().Get(stayHeader) != "1" {
			t.Errorf("%s: %v", c.name, rw.Header())
		}
		if result, items, _ := rideAnswer(t, rw); result != "" || len(items) != 1 || !strings.HasPrefix(items[0], `["t","page 1 of`) {
			t.Errorf("%s: %q", c.name, rw.Body)
		}
	}
	for _, c := range []struct{ name, form, body string }{
		{"undeclared form", "uiRideTest.undeclared", "Case=x&" + reads},
		{"twice", "uiRideTest.addItem", "Case=x&" + reads + "&" + reads},
		{"undeclared resource", "uiRideTest.addItem", "Case=x&" + resourcesValue(`["uiRideTest.other",[]]`)},
		{"not JSON", "uiRideTest.addItem", "Case=x&_resources=x"},
		{"data after", "uiRideTest.addItem", "Case=x&" + url.Values{"_resources": {"[" + postsRead(1) + "] 1"}}.Encode()},
	} {
		before := rideCalls.Load()
		if rw := submit(treeForm(), "/items?_form="+c.form, c.body, true, nil); rw.Code != http.StatusBadRequest || rideCalls.Load() != before {
			t.Errorf("%s: %d %q, calls %d", c.name, rw.Code, rw.Body, rideCalls.Load()-before)
		}
	}
	// A document submission's _resources is ignored, also a malformed one.
	if rw := submit(treeForm(), "/items?_form=uiRideTest.undeclared", "Case=x&_resources=x", false, nil); rw.Code != http.StatusSeeOther {
		t.Errorf("document with _resources: %d %q", rw.Code, rw.Body)
	}
}

// Scenario "Shards and resources together", of a form: a stay answer of a
// route tree's page carries both members, each as when it rides alone.
func TestResourceRideFormWithShards(t *testing.T) {
	withTokens(t, false)
	captureCallLog(t)
	body := "Case=stay&" + shardsValue(riderJSON("uiFlightTest.list", "1", "[]", "")) + "&" + resourcesValue(postsRead(1))
	renders, runs := flightRenders.Load(), rideRuns.Load()
	rw := submit(treeForm(), "/items?_form=uiRideTest.addBoth", body, true, nil)
	if rw.Header().Get(stayHeader) != "1" {
		t.Errorf("%d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	result, items, shards := rideAnswer(t, rw)
	if result != "" || len(items) != 1 || items[0] != fmt.Sprintf(`["t","page 1 of %d"]`, rideCount.Load()) {
		t.Errorf("result %q, items %v", result, items)
	}
	if len(shards) != 1 || shards[0].Name != "uiFlightTest.list" || shards[0].Instance != "1" || shards[0].HTML == nil {
		t.Errorf("shards %+v", shards)
	}
	if got := flightRenders.Load() - renders; got != 1 {
		t.Errorf("%d renders of the shard, want 1", got)
	}
	if got := rideRuns.Load() - runs; got != 1 {
		t.Errorf("%d runs of the resource, want 1", got)
	}
}
