package uitest

import (
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/slasherr"
)

const capAttribute = "data-templstack-timecap"

// tokenless returns the body of the page at path with the token of its
// render, which differs per render, replaced.
func tokenless(c *Client, path string) string {
	a := c.Get(path)
	return strings.ReplaceAll(a.Body, link.ReadToken(a.Header, a.Body), "TOKEN")
}

// CapTimeLimits makes every page the process serves carry the cap, in whole
// milliseconds, on the runtime's script element, and only while the test
// runs: the page is byte for byte what it is without a cap after.
func TestCapTimeLimitsAnnouncesTheCapOnPages(t *testing.T) {
	c := New(t, fixture.App())
	before := tokenless(c, "/")
	if strings.Contains(before, capAttribute) {
		t.Fatalf("a page without a cap carries the option:\n%s", before)
	}
	t.Run("capped", func(t *testing.T) {
		CapTimeLimits(t, 300*time.Millisecond)
		if body := tokenless(c, "/"); !strings.Contains(body, " "+capAttribute+`="300"`) {
			t.Errorf("no option of 300 ms in\n%s", body)
		}
		CapTimeLimits(t, 1500*time.Microsecond)
		if body := tokenless(c, "/"); !strings.Contains(body, " "+capAttribute+`="1"`) || strings.Contains(body, `="300"`) {
			t.Errorf("the last call wins, in whole milliseconds rounded down:\n%s", body)
		}
	})
	if after := tokenless(c, "/"); after != before {
		t.Errorf("after the test's cleanup the page differs:\n%s\n--- before:\n%s", after, before)
	}
}

// An error page of the application carries the option too: its runtime is
// the page's.
func TestCapTimeLimitsOnAnErrorPage(t *testing.T) {
	c := New(t, slasherr.Handler())
	c.Header.Set("X-Refuse", "root")
	t.Run("capped", func(t *testing.T) {
		CapTimeLimits(t, 2*time.Second)
		a := c.Get("/")
		if a.Status != 404 || !strings.Contains(a.Body, " "+capAttribute+`="2000"`) {
			t.Errorf("%d, no option of 2000 ms in\n%s", a.Status, a.Body)
		}
	})
	if a := c.Get("/"); strings.Contains(a.Body, capAttribute) {
		t.Errorf("the cap outlived its test:\n%s", a.Body)
	}
}

// A page rendered for a navigation in place carries the option as well as a
// document load: the runtime reads it once per document, from the first.
func TestCapTimeLimitsOnANavigation(t *testing.T) {
	c := New(t, fixture.App())
	CapTimeLimits(t, time.Second)
	if a := c.Navigate("/"); !strings.Contains(a.Body, " "+capAttribute+`="1000"`) {
		t.Errorf("no option in\n%s", a.Body)
	}
}

// The range is 1 ms to 2^31-1 ms, the longest a browser timer holds.
func TestCapTimeLimitsRange(t *testing.T) {
	const naming = "uitest.CapTimeLimits"
	for _, d := range []time.Duration{0, -time.Second, 999 * time.Microsecond, (1<<31)*time.Millisecond + time.Millisecond} {
		mustFail(t, func(ft testing.TB) { CapTimeLimits(ft, d) }, naming, "1ms", "2147483647ms")
	}
	for _, d := range []time.Duration{time.Millisecond, (1<<31 - 1) * time.Millisecond} {
		if got := failing(t, func(ft testing.TB) { CapTimeLimits(ft, d) }); got != "" {
			t.Errorf("%v failed: %s", d, got)
		}
	}
	// A failed call changed nothing.
	c := New(t, fixture.App())
	failing(t, func(ft testing.TB) { CapTimeLimits(ft, 0) })
	if strings.Contains(c.Get("/").Body, capAttribute) {
		t.Error("a failed call turned the cap on")
	}
}

// A call inside a subtest restores the cap it found, not "off": after the
// subtest the parent's cap is announced again, after the parent none.
func TestCapTimeLimitsNested(t *testing.T) {
	c := New(t, fixture.App())
	t.Run("parent", func(t *testing.T) {
		CapTimeLimits(t, 300*time.Millisecond)
		t.Run("child", func(t *testing.T) {
			CapTimeLimits(t, time.Second)
			if body := tokenless(c, "/"); !strings.Contains(body, " "+capAttribute+`="1000"`) {
				t.Errorf("the child's cap is not announced:\n%s", body)
			}
		})
		if body := tokenless(c, "/"); !strings.Contains(body, " "+capAttribute+`="300"`) {
			t.Errorf("after the child the parent's 300 ms is not announced:\n%s", body)
		}
	})
	if body := tokenless(c, "/"); strings.Contains(body, capAttribute) {
		t.Errorf("after the parent a cap is still announced:\n%s", body)
	}
}

// The cap is part of the script element, which the head digest covers: with
// a steady cap a navigation between two pages of one head stays in place,
// and from a page taken before the cap was set, or under another one, the
// runtime loads the address as a document.
func TestCapTimeLimitsAndNavigationInPlace(t *testing.T) {
	c := New(t, fixture.App())
	before := c.Get("/signin")
	CapTimeLimits(t, 300*time.Millisecond)
	from := c.Get("/signin")
	if a := c.NavigateFrom(from, "/welcome"); a.Status != 200 || a.LoadsDocument() {
		t.Errorf("under a steady cap: %d, loads the document %v", a.Status, a.LoadsDocument())
	}
	if a := c.NavigateFrom(before, "/welcome"); !a.LoadsDocument() {
		t.Errorf("from a page served before the cap: %d, stays in place", a.Status)
	}
	CapTimeLimits(t, time.Second)
	if a := c.NavigateFrom(from, "/welcome"); !a.LoadsDocument() {
		t.Errorf("from a page served under another cap: %d, stays in place", a.Status)
	}
}

// CapTimeLimitsForProcess sets the cap without a test: every page carries
// it until 0 lifts it, and a d outside the range panics, the cap unchanged.
func TestCapTimeLimitsForProcess(t *testing.T) {
	c := New(t, fixture.App())
	before := tokenless(c, "/")
	t.Cleanup(func() { link.SetTimeCap(0) })
	CapTimeLimitsForProcess(250 * time.Millisecond)
	if body := tokenless(c, "/"); !strings.Contains(body, " "+capAttribute+`="250"`) {
		t.Errorf("no option of 250 ms in\n%s", body)
	}
	for _, d := range []time.Duration{-time.Millisecond, time.Microsecond, maxTimeCap + time.Millisecond} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%v does not panic", d)
				}
			}()
			CapTimeLimitsForProcess(d)
		}()
		if body := tokenless(c, "/"); !strings.Contains(body, " "+capAttribute+`="250"`) {
			t.Errorf("after the refused %v the cap is gone:\n%s", d, body)
		}
	}
	CapTimeLimitsForProcess(0)
	if after := tokenless(c, "/"); after != before {
		t.Errorf("after 0 the page differs:\n%s\nbefore:\n%s", after, before)
	}
}
