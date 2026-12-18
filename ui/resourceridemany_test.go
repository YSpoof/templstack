package ui

import (
	"fmt"
	"net/http"
	"testing"
)

// Several live resources riding in one answer: member "live" names each
// once, in the order of its first read, whatever the reads of the others
// between; a resource that is not live, among them, adds nothing. Each
// generation is the one read before the resource's own batch: rows' moved
// by the function, bump's from before the call (its own reads move it
// after).
func TestResourceRideLiveSeveral(t *testing.T) {
	for _, test := range []struct {
		name  string
		reads []string
		bump  bool // bump is read first
	}{
		{"rows first", []string{rowsRead("1"), `["uiLiveResTest.bump",["a"]]`, postsRead(1), rowsRead("2"), `["uiLiveResTest.bump",["b"]]`}, false},
		{"bump first", []string{`["uiLiveResTest.bump",["a"]]`, rowsRead("1"), postsRead(1), `["uiLiveResTest.bump",["b"]]`, rowsRead("2")}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			bump := hub.generation(bumpKey)
			rw := saveAs("", test.reads...)
			rows := hub.generation(rowsKey)
			posts := fmt.Sprintf(`["t","page 1 of %d"]`, rideCount.Load())
			resources := `[["t","rows 1"],["t","a"],` + posts + `,["t","rows 2"],["t","b"]]`
			live := fmt.Sprintf(`[["uiRideLiveTest.rows",%d],["uiLiveResTest.bump",%d]]`, rows, bump)
			if test.bump {
				resources = `[["t","a"],["t","rows 1"],` + posts + `,["t","b"],["t","rows 2"]]`
				live = fmt.Sprintf(`[["uiLiveResTest.bump",%d],["uiRideLiveTest.rows",%d]]`, bump, rows)
			}
			want := `{"result":["t",""],"resources":` + resources + `,"live":` + live + `}`
			if rw.Code != http.StatusOK || rw.Body.String() != want {
				t.Errorf("%d %q\nwant %q", rw.Code, rw.Body, want)
			}
		})
	}
}
