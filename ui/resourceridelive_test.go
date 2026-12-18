package ui

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The live resources of the tests of a rider's generation (member "live"
// of a mutation's answer), with names unique in the package's tests.
var (
	// rowsKey is the hub's key of uiRideLiveTest.rows.
	rowsKey = liveResourceKey("uiRideLiveTest.rows")

	rideLiveRows = NewResource1("uiRideLiveTest.rows", func(cx *Cx, s string) (string, error) { return "rows " + s, nil }, Live())

	// uiRideLiveTest.save moves the generation of uiRideLiveTest.rows past
	// the rate rule, as an Invalidate that frames at once does, then
	// refreshes every resource it declares: the usual order, the
	// invalidation before the riding reads.
	_ = NewProc0("uiRideLiveTest.save", func(cx *Cx) string {
		hub.mu.Lock()
		hub.frame(hub.name(rowsKey), rowsKey)
		hub.mu.Unlock()
		cx.Refresh(rideLiveRows, liveResBump, liveResAudience, ridePosts)
		return ""
	}, Refreshes(rideLiveRows, liveResBump, liveResAudience, ridePosts))

	_ = NewForm("uiRideLiveTest.form", func(cx *Cx, in struct{ Case string }) error {
		cx.Stay()
		cx.Refresh(rideLiveRows)
		return nil
	}, Refreshes(rideLiveRows))
)

// rowsRead returns the read of uiRideLiveTest.rows for s.
func rowsRead(s string) string { return fmt.Sprintf(`["uiRideLiveTest.rows",[%q]]`, s) }

// saveAs calls uiRideLiveTest.save with reads for the audience account.
func saveAs(account string, reads ...string) *httptest.ResponseRecorder {
	return postCallTo(Assets(), "uiRideLiveTest.save", rideBody(`[]`, reads...), func(r *http.Request) {
		*r = *r.WithContext(context.WithValue(r.Context(), testAccountKey{}, account))
	})
}

// A live resource's reads ride with the generation of the resource as read
// before them, in member "live"; a resource that is not live, beside, adds
// nothing. The function moved the generation before the reads ran: the
// answer holds the moved one, so the frame of that change is no news to
// the caller.
func TestResourceRideLiveGeneration(t *testing.T) {
	before := hub.generation(rowsKey)
	rw := saveAs("", rowsRead("1"), rowsRead("2"), postsRead(1))
	gen := hub.generation(rowsKey)
	want := fmt.Sprintf(`{"result":["t",""],"resources":[["t","rows 1"],["t","rows 2"],["t","page 1 of %d"]],"live":[["uiRideLiveTest.rows",%d]]}`, rideCount.Load(), gen)
	if rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("%d %q\nwant %q", rw.Code, rw.Body, want)
	}
	if gen == before {
		t.Error("the function did not move the generation")
	}
	// Riders of resources that are not live: the answer without "live".
	rw = saveAs("", postsRead(2))
	if rw.Body.String() != fmt.Sprintf(`{"result":["t",""],"resources":[["t","page 2 of %d"]]}`, rideCount.Load()) {
		t.Errorf("a rider that is not live: %q", rw.Body)
	}
}

// An invalidation while the riding reads run leaves the answer with the
// generation from before them, older than the frame's: the caller asks
// again, never keeps a stale value.
func TestResourceRideLiveGenerationBeforeReads(t *testing.T) {
	before := hub.generation(bumpKey)
	rw := saveAs("", `["uiLiveResTest.bump",["a"]]`, `["uiLiveResTest.bump",["b"]]`)
	want := fmt.Sprintf(`{"result":["t",""],"resources":[["t","a"],["t","b"]],"live":[["uiLiveResTest.bump",%d]]}`, before)
	if rw.Body.String() != want {
		t.Errorf("%q\nwant %q", rw.Body, want)
	}
	if hub.generation(bumpKey) == before {
		t.Error("the reads did not move the generation")
	}
}

// The generation is the one of the caller's audience, by the request the
// resource's own middleware hands on (here none: the request as it entered
// the mutation's); an audience that fails leaves the
// resource out of the answer, logged, as a failing chain does.
func TestResourceRideLiveAudience(t *testing.T) {
	key := liveResourceKey("uiLiveResTest.mine")
	hub.mu.Lock()
	hub.frameFor(hub.name(key), key, "ride1")
	hub.mu.Unlock()
	gen := hub.generationFor(key, "ride1")
	if gen == hub.generation(key) {
		t.Fatal("the audience has no generation of its own")
	}
	rw := saveAs("ride1", `["uiLiveResTest.mine",["1"]]`)
	if want := fmt.Sprintf(`{"result":["t",""],"resources":[["i","1"]],"live":[["uiLiveResTest.mine",%d]]}`, gen); rw.Body.String() != want {
		t.Errorf("%q\nwant %q", rw.Body, want)
	}
	log := captureCallLog(t)
	rw = saveAs("long", `["uiLiveResTest.mine",["1"]]`, postsRead(1))
	if want := fmt.Sprintf(`{"result":["t",""],"resources":[null,["t","page 1 of %d"]]}`, rideCount.Load()); rw.Body.String() != want {
		t.Errorf("a failing audience: %q\nwant %q", rw.Body, want)
	}
	if !strings.Contains(log.String(), "uiLiveResTest.mine") {
		t.Errorf("the failing audience is not logged: %s", log)
	}
}

// A form's stay answer carries the member as a call's does.
func TestResourceRideLiveForm(t *testing.T) {
	rw := submit(treeForm(), "/items?_form=uiRideLiveTest.form", "Case=x&"+resourcesValue(rowsRead("1")), true, nil)
	want := fmt.Sprintf(`{"resources":[["t","rows 1"]],"live":[["uiRideLiveTest.rows",%d]]}`, hub.generation(rowsKey))
	if rw.Code != http.StatusOK || rw.Header().Get(stayHeader) != "1" || rw.Body.String() != want {
		t.Errorf("%d %v %q\nwant %q", rw.Code, rw.Header(), rw.Body, want)
	}
}

// The valid answers of the shared table (procedures.json singleFlight
// liveRiders), which the browser reads, are written by the server as they
// are: each decodes strictly as the server's answer and encodes back the
// same.
func TestResourceRideLiveSharedAnswers(t *testing.T) {
	table := readProcedures(t)
	if len(table.SingleFlight.LiveRiders) < 8 {
		t.Fatalf("%d rows", len(table.SingleFlight.LiveRiders))
	}
	for _, row := range table.SingleFlight.LiveRiders {
		if !row.Valid {
			continue
		}
		var answer shardsAnswer
		if err := json.Unmarshal(row.Value, &answer, json.RejectUnknownMembers(true)); err != nil {
			t.Errorf("%s: %v", row.Value, err)
			continue
		}
		got, _ := json.Marshal(answer)
		want := row.Value.Clone()
		_ = want.Compact()
		if string(got) != string(want) {
			t.Errorf("the server writes %s for %s", got, want)
		}
	}
}
