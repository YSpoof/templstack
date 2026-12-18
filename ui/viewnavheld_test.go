package ui

import (
	"fmt"
	"net/http"
	"testing"
)

// Every failure of a view navigation's reads is told exactly once: the
// fallback render tells the one it fails on itself, as its GET navigation
// does (kind page); a read that failed in the batch only (arguments the
// page does not read, a failure that does not come again, a read after the
// one the render stops at) is told after it, as the batch's (kind resource).
func TestViewNavigationTellsEveryHeldFailure(t *testing.T) {
	var told toldBy
	hookTo(t, told.add)
	vh := viewNavHandler(t, nil)
	resource := fmt.Sprintf("%s %q %d", "resource", "uiResourceTest.how", http.StatusInternalServerError)
	for _, c := range []struct{ name, id, reads string }{
		{"the render does not fail", "3", `[["uiResourceTest.how",["error"]]]`},
		{"the render stops at the first", "error", `[["uiResourceTest.how",["error"]],["uiResourceTest.how",["panic"]]]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, frame := navigation(vh, "/posts/3", nil)
			get, _ := navigation(vh, "/posts/"+c.id, nil)
			want := append(told.take(), resource)
			got := postView(vh, "/posts/"+c.id, c.reads, frame, "", nil)
			if !samePage(got, get) {
				t.Errorf("the answer differs from the GET's: %d %q, want %d %q", got.Code, got.Body, get.Code, get.Body)
			}
			if told := told.take(); fmt.Sprint(told) != fmt.Sprint(want) {
				t.Errorf("told %q, want %q", told, want)
			}
		})
	}
}
