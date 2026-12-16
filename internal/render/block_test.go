package render

import "testing"

// A block's comments are the framework's: stripped with and without its
// identities of state, and one of another token stays.
func TestStripBlockComments(t *testing.T) {
	ctx, token := tokenContext()
	page := "<ul>" + CommentStart(ctx, "ts%", "0000000b.0 []") + "<li>a</li>" + CommentEnd(ctx, "ts%") +
		CommentStart(ctx, "ts%", "0000000b.1 []") + "<li>b</li><!--/ts% " + token + " [4,\"1:2\"]-->" +
		"<!--ts% OTHER 0000000b.2 []--><!--/ts% OTHER [1]--></ul>"
	want := "<ul><li>a</li><li>b</li><!--ts% OTHER 0000000b.2 []--><!--/ts% OTHER [1]--></ul>"
	if got := StripFramework(page, token); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := StripFramework("<!--ts% r []-->x<!--/ts% [1]-->", ""); got != "x" {
		t.Errorf("without a token: got %s", got)
	}
}

func TestBlockRecord(t *testing.T) {
	rc := &Context{}
	rc.RecordState(ID{N: 1}) // no block open: nowhere
	rc.OpenBlock(false)
	rc.RecordState(ID{N: 2})
	rc.OpenBlock(false)
	rc.RecordState(ID{Instance: "1", N: 3})
	if got := rc.CloseBlock(); len(got) != 1 || got[0] != "1:3" {
		t.Errorf("inner: %v", got)
	}
	if got := rc.CloseBlock(); len(got) != 1 || got[0] != 2 {
		t.Errorf("outer: %v", got)
	}
	if got := rc.CloseBlock(); got != nil {
		t.Errorf("none open: %v", got)
	}
}
