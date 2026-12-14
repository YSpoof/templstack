package rendertest

import "testing"

// MaskTokens finds the token in a signal table too, and Inline gives back
// the inline form of a page with a table.
func TestTableHelpers(t *testing.T) {
	const token = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	page := `<p>x</p><!--ts= ` + token + ` {"s":[[0,"i","1"]]}-->`
	if got, want := MaskTokens(page), `<p>x</p><!--ts= TOKEN {"s":[[0,"i","1"]]}-->`; got != want {
		t.Errorf("MaskTokens: %s, want %s", got, want)
	}
	page = `<!--ts$ ` + token + ` a.1 [[0],[1],"x"]-->1<!--/ts$ ` + token + `-->` +
		`<!--ts= ` + token + ` {"s":[[0,"i","1"],[1,"=","a.2",[[0]]]]}-->`
	want := `<!--ts$ ` + token + ` a.1 [[0,"i","1"],[1,"=","a.2",[[0,"i","1"]]],"x"]-->1<!--/ts$ ` + token + `-->`
	if got := Inline(page, token); got != want {
		t.Errorf("Inline: %s, want %s", got, want)
	}
	if got := Captures(page, token, `[[0],[1],"x"]`); len(got) != 3 || got[0] != `[0,"i","1"]` || got[2] != `"x"` {
		t.Errorf("Captures: %q", got)
	}
}
