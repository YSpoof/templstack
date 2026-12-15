package render

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Write returns the flash state with the cookies of the first answer, and
// none for a failed one or after the header.
func TestRequestFlashWrite(t *testing.T) {
	set := &Flash{Kind: "info", Text: "b"}
	for _, send := range []bool{true, false} {
		rec := NewRequest(httptest.NewRequest("GET", "/", nil), "session", false)
		rec.Flash(func(f *FlashState, written bool) {
			if written {
				t.Error("written before Write")
			}
			f.Set, f.Carried = set, true
		})
		_, got := rec.Write(send)
		if want := send; (got.Set == set && got.Carried) != want {
			t.Errorf("send %v: %+v", send, got)
		}
		rec.Flash(func(_ *FlashState, written bool) {
			if !written {
				t.Error("not written after Write")
			}
		})
		if _, again := rec.Write(true); again.Set != nil {
			t.Errorf("second Write: %+v", again)
		}
	}
}

// Reset restores the flash with the cookies: a failed render neither sends
// the flash it set nor deletes the one it read.
func TestRequestResetRestoresTheFlash(t *testing.T) {
	rec := NewRequest(httptest.NewRequest("GET", "/", nil), "session", false)
	rec.Flash(func(f *FlashState, _ bool) { f.Event = true })
	saved := rec.Cookies()
	rec.Flash(func(f *FlashState, _ bool) {
		f.Set, f.Carried, f.ReadDone = &Flash{Kind: "info", Text: "x"}, true, true
	})
	rec.Set(&http.Cookie{Name: "theme", Value: "dark"})
	rec.Reset(saved)
	cookies, flash := rec.Write(true)
	if len(cookies) != 0 || flash != (FlashState{Event: true}) {
		t.Errorf("after Reset: %v %+v", cookies, flash)
	}
}
