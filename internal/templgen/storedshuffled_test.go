package templgen

import "testing"

// Two declarations of one key agree when their initial values are equal,
// not when their source is: a struct literal with its fields in another
// order is no disagreement (testdata/storedshuffled).
func TestStoredAgreementFieldOrder(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/storedshuffled"); err != nil {
		t.Fatalf("a literal in another field order disagrees with the handle's:\n%v", err)
	}
}
