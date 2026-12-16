//go:build e2e

package e2e_test

import "testing"

// driverResult returns what the driver wrote into <pre id="e2e"> in the dump
// that load returns. A dump without a result is loaded once more: when the
// machine is under heavy load Chrome's virtual time budget can end before the
// driver runs. A dump with a result is never repeated; a wrong one is a
// failure.
func driverResult(t *testing.T, load func() []byte) []byte {
	t.Helper()
	dom := load()
	found := result.FindSubmatch(dom)
	if found == nil {
		t.Logf("the first run wrote no result and was repeated")
		dom = load()
		found = result.FindSubmatch(dom)
	}
	if found == nil {
		t.Fatalf("the driver wrote no result after two runs; when the machine is under heavy load Chrome's virtual time budget can end before the drivers run; the page was:\n%s", dom)
	}
	return found[1]
}
