package pages_test

import "testing"

// sameIDs lets the view take identities the server does not list only
// where nothing shows them, and catches a counter one apart either way.
func TestSameIDs(t *testing.T) {
	for _, c := range []struct {
		view, server, shown []string
		html                string
		ok                  bool
	}{
		{[]string{"0:0", "0:1"}, []string{"0:1"}, []string{"0:1"}, "", true},           // 0:0 declared, never shown
		{[]string{"0:0", "0:1"}, []string{"0:0"}, []string{"0:1"}, "", false},          // the view one ahead
		{[]string{"0:0", "0:1"}, []string{"0:0"}, nil, `<!--/ts% T ["0:1"]-->`, false}, // the same, in a block's end comment
		{[]string{"0:0"}, []string{"0:1"}, []string{"0:0"}, "", false},                 // the view one behind
		{[]string{"0:0"}, []string{"0:0"}, []string{"0:0"}, "", true},
	} {
		if why := sameIDs(c.view, c.server, c.shown, c.html); (why == "") != c.ok {
			t.Errorf("view %v, server %v: %q", c.view, c.server, why)
		}
	}
}
