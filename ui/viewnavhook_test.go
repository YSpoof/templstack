package ui

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
)

// toldBy collects what the error hook is told, as "kind name status error",
// one line per failure.
type toldBy struct {
	mu   sync.Mutex
	list []string
}

func (t *toldBy) add(_ *http.Request, f Failure) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.list = append(t.list, fmt.Sprintf("%s %q %d", f.Kind, f.Name, f.Status))
}

func (t *toldBy) take() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	list := t.list
	t.list = nil
	return list
}

// Scenario "One failure, one tell": a read of a navigation the browser
// renders that fails (an error, a panic, a chosen status) is told to the
// error hook as the page's GET navigation tells it, once, with the same
// answer: the fallback render is the one that tells. Two failing reads,
// of which the page makes one, are TestViewNavigationTellsEveryHeldFailure's.
func TestViewNavigationTellsAsTheGETDoes(t *testing.T) {
	var told toldBy
	hookTo(t, told.add)
	vh := viewNavHandler(t, nil)
	for _, c := range []struct{ name, id, reads string }{
		{"error", "error", `[["uiResourceTest.how",["error"]]]`},
		{"panic", "panic", `[["uiResourceTest.how",["panic"]]]`},
		{"chosen status", "fail", `[["uiResourceTest.how",["fail"]]]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, frame := navigation(vh, "/posts/3", nil)
			get, _ := navigation(vh, "/posts/"+c.id, nil)
			want := told.take()
			if c.id == "error" || c.id == "panic" {
				if len(want) != 1 {
					t.Fatalf("the GET told %q", want)
				}
			}
			got := postView(vh, "/posts/"+c.id, c.reads, frame, "", nil)
			if !samePage(got, get) {
				t.Errorf("the answer differs from the GET's: %d %q, want %d %q", got.Code, got.Body, get.Code, get.Body)
			}
			if told := told.take(); fmt.Sprint(told) != fmt.Sprint(want) {
				t.Errorf("told %q, the GET told %q", told, want)
			}
		})
	}
}

// Scenario "A page data request alone": no fallback render follows a failed
// read, so the resource's failure is told, once.
func TestPageDataWithoutNavigationTellsAFailedRead(t *testing.T) {
	var told toldBy
	hookTo(t, told.add)
	vh := viewNavHandler(t, nil)
	for _, id := range []string{"error", "panic"} {
		if rw := postData(vh, "/posts/"+id, `[["uiResourceTest.how",["`+id+`"]]]`, nil); rw.Code != http.StatusOK {
			t.Fatalf("%s: %d", id, rw.Code)
		}
		if got := told.take(); len(got) != 1 || got[0][:8] != "resource" {
			t.Errorf("%s: told %q", id, got)
		}
	}
}
