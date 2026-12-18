package ui

import (
	"net/http"
	"sync"
	"testing"
)

// A view navigation whose read fails (an error or a panic of the
// resource's function) tells the error hook once for the request, as its
// page's GET navigation does: the fallback render's (Failure{Kind:
// "page"}), not the batch's read's (holdReadFailures).
func TestViewNavigationTellsAFailedReadOnce(t *testing.T) {
	var mu sync.Mutex
	var told []string
	hookTo(t, func(r *http.Request, f Failure) {
		mu.Lock()
		defer mu.Unlock()
		told = append(told, f.Kind+" "+f.Name)
	})
	vh := viewNavHandler(t, nil)
	_, frame := navigation(vh, "/posts/3", nil)
	told = nil
	if rw := postView(vh, "/posts/error", `[["uiResourceTest.how",["error"]]]`, frame, "", nil); rw.Code != http.StatusInternalServerError {
		t.Fatalf("%d", rw.Code)
	}
	if len(told) != 1 {
		t.Errorf("the hook was told %d times for one failing request: %q", len(told), told)
	}
}
