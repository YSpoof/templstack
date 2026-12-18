package ui_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
)

// Riding reads are run for the visitor of the mutation, each time: many
// visitors calling the same procedure at once, with the same read, each
// get the result of their own request (the user its resource's middleware
// handed on), and a visitor that middleware refuses gets none, whoever
// calls beside. Nothing of one visitor's run is kept for another's.
func TestResourceRideEachVisitorTheirOwn(t *testing.T) {
	const stats = `{"args":[],"resources":[["mw.admin.rideStats",[]]]}`
	var wg sync.WaitGroup
	for i := range 64 {
		user := fmt.Sprintf("user%d", i)
		want := fmt.Sprintf(`{"result":["i","1"],"resources":[["t","stats of %s"]]}`, user)
		if i%4 == 3 {
			user, want = "forbidden", `["i","1"]`
		}
		wg.Go(func() {
			for range 8 {
				rw := post(assets, "/_templstack/call/mw.outside.ride", stats, user, nil)
				if rw.Code != http.StatusOK || rw.Body.String() != want {
					t.Errorf("%s: %d %q, want %q", user, rw.Code, rw.Body, want)
				}
			}
		})
	}
	wg.Wait()
}
