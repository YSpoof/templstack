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

// goroutineID is the same in one goroutine, not 0, and another in another.
func TestGoroutineID(t *testing.T) {
	id := goroutineID()
	other := make(chan uint64)
	go func() { other <- goroutineID() }()
	if again, o := goroutineID(), <-other; id == 0 || again != id || o == id {
		t.Errorf("id %d, again %d, other goroutine %d", id, again, o)
	}
}

// A call of Once for its own key from inside fn returns false instead of
// waiting for itself.
func TestOnceOwnKeyInsideFn(t *testing.T) {
	rec := NewRequest(httptest.NewRequest("GET", "/", nil), "session", false)
	inner := true
	v, ok := rec.Once("k", func() any {
		_, inner = rec.Once("k", func() any { return 2 })
		return 1
	})
	if v != 1 || !ok || inner {
		t.Errorf("outer %v %v, inner ok %v", v, ok, inner)
	}
}

// A failed answer sends the cookies a function of Once set, the last value
// of each, and the kept cookie's deletion: none set outside it.
func TestWriteFailedSendsTheKeptCookies(t *testing.T) {
	rec := NewRequest(httptest.NewRequest("GET", "/", nil), "session", false)
	kept := &http.Cookie{Name: "access", Value: "new"}
	rec.Once("k", func() any { rec.Set(&http.Cookie{Name: "access", Value: "first"}); rec.Set(kept); return 1 })
	rec.Set(&http.Cookie{Name: "direct", Value: "1"})
	rec.Set(&http.Cookie{Name: "access", Value: "outside"})
	deletion := &http.Cookie{Name: "session", MaxAge: -1}
	rec.Set(deletion)
	got, _ := rec.Write(false)
	if len(got) != 2 || got[0] != kept || got[1] != deletion {
		t.Errorf("cookies %v", got)
	}
}
