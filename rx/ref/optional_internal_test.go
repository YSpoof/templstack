package ref

import "testing"

// A *string capture, nil or not, is the optional string ?t, as the
// translator writes its descriptor.
func TestCaptureTypeOptionalString(t *testing.T) {
	s := "x"
	for _, c := range []any{(*string)(nil), &s} {
		if got := captureType(c); got != "?t" {
			t.Errorf("captureType(%#v) = %q, want ?t", c, got)
		}
	}
}
