//go:build e2e

package e2e_test

import "testing"

// driverResult returns what the driver wrote into <pre id="e2e"> in the dump
// that load returns. A dump without a result is a failure, never repeated:
// Chrome's virtual time stands still while a request or a module load is
// under way, so a loaded machine does not make a driver miss the budget, and
// a second load would meet the state the first one left on the server. A
// driver that wrote nothing threw, left the page, or waited past the budget.
func driverResult(t *testing.T, load func() []byte) []byte {
	t.Helper()
	dom := load()
	found := result.FindSubmatch(dom)
	if found == nil {
		t.Fatalf("the driver wrote no result; the page was:\n%s", dom)
	}
	return found[1]
}
