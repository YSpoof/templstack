package uitest

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Requirement "Calling a procedure".
func TestCall(t *testing.T) {
	a := New(t, fixture.App()).Call(fixture.Greet, "Ada")
	if got := Value[string](a); a.Status != http.StatusOK || got != "Hello, Ada, from the server." {
		t.Errorf("greet: %d %q", a.Status, got)
	}
}

// Requirement "Arguments are checked as a call site checks them": the
// conversions the rule allows reach the procedure; a refusal fails the test
// before any request.
func TestCallArguments(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	if got := Value[float64](c.Call(fixture.Scale, 2)); got != 2.0 {
		t.Errorf("scale: %v", got)
	}
	if got := Value[fixture.ID](c.Call(fixture.Toggle, 1)); got != fixture.ID(1) {
		t.Errorf("toggle: %v", got)
	}
	if got := Value[fixture.Count](c.Call(fixture.Counts, fixture.Count(3))); got != 3 {
		t.Errorf("count: %v", got)
	}
	sent := s.count()
	mustFail(t, func(ft testing.TB) { c.With(ft).Call(fixture.Toggle, 1.5) }, "uitest.Call", "argument 1 is a float64 that is not a whole number")
	mustFail(t, func(ft testing.TB) { c.With(ft).Call(fixture.Toggle, fixture.Count(1)) }, "fixture.Count", "fixture.ID")
	mustFail(t, func(ft testing.TB) { c.With(ft).Call(fixture.Greet) }, "procedure fixture.greet takes 1 argument")
	mustFail(t, func(ft testing.TB) { c.With(ft).Call(fixture.Greet, 1) }, "of type int, the parameter of type string")
	if s.count() != sent {
		t.Errorf("%d requests sent for refused calls", s.count()-sent)
	}
}

// Requirement "What a call asks of the page".
func TestCallAsks(t *testing.T) {
	a := New(t, fixture.App()).Call(fixture.Add, "milk")
	if !a.Refreshes(fixture.List) || a.Refreshes(fixture.Results) {
		t.Errorf("Refreshes: list %v, results %v", a.Refreshes(fixture.List), a.Refreshes(fixture.Results))
	}
	if got := a.Emitted(); !reflect.DeepEqual(got, []Event{{Name: "app:toast", Detail: "saved: milk"}}) {
		t.Errorf("Emitted = %v", got)
	}
	if got := New(t, fixture.App()).Call(fixture.Greet, "Ada").Emitted(); got != nil {
		t.Errorf("no events: %v", got)
	}
}

// Requirements "Streams" and "Fake time": in a synctest bubble a stream of
// ten values a second apart takes no real ten seconds.
func TestStream(t *testing.T) {
	start := time.Now()
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		fake := time.Now()
		values, failed := Frames[int](c.Stream(fixture.Ticks, 10))
		if !slices.Equal(values, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}) || failed || time.Since(fake) != 10*time.Second {
			t.Errorf("ticks: %v %v after %v", values, failed, time.Since(fake))
		}
		if values, failed := Frames[int](c.Stream(fixture.Ticks, 3)); !slices.Equal(values, []int{1, 2, 3}) || failed {
			t.Errorf("count to three: %v %v", values, failed)
		}
		if values, failed := Frames[int](c.Stream(fixture.Broken)); !slices.Equal(values, []int{1}) || !failed {
			t.Errorf("broken: %v %v", values, failed)
		}
		mustFail(t, func(ft testing.TB) { Frames[string](c.With(ft).Stream(fixture.Ticks, 1)) }, "uitest.Frames", "value 1")
		mustFail(t, func(ft testing.TB) { Frames[int](c.With(ft).Call(fixture.Greet, "Ada")) }, "uitest.Frames", "not a stream")
		mustFail(t, func(ft testing.TB) { c.With(ft).Stream(fixture.Ticks, "x") }, "uitest.Stream", "argument 1")
	})
	if real := time.Since(start); real > 5*time.Second {
		t.Errorf("the bubble took %v of real time", real)
	}
}

// A value of the type it names, and nothing else: a named type and its
// underlying type differ both ways, and so do two structs of one shape.
// An answer of Do is read by the wire's types alone.
type (
	label string
	spot  struct{ X, Y int }
)

func TestValueExactType(t *testing.T) {
	c := New(t, fixture.App())
	if got := Value[fixture.Point](c.Call(fixture.Origin)); got != (fixture.Point{X: 1, Y: 2}) {
		t.Errorf("origin: %v", got)
	}
	mustFail(t, func(ft testing.TB) { Value[int](c.With(ft).Call(fixture.Toggle, 1)) }, "uitest.Value", "fixture.ID, not int")
	mustFail(t, func(ft testing.TB) { Value[label](c.With(ft).Call(fixture.Greet, "Ada")) }, "string, not uitest.label")
	mustFail(t, func(ft testing.TB) { Value[fixture.ID](c.With(ft).Call(fixture.Counts, 1)) }, "fixture.Count, not fixture.ID")
	mustFail(t, func(ft testing.TB) { Value[spot](c.With(ft).Call(fixture.Origin)) }, "fixture.Point, not uitest.spot")
	mustFail(t, func(ft testing.TB) { Value[struct{ X, Y int }](c.With(ft).Call(fixture.Origin)) }, "fixture.Point, not struct")
	synctest.Test(t, func(t *testing.T) {
		mustFail(t, func(ft testing.TB) { Frames[fixture.ID](New(ft, fixture.App()).Stream(fixture.Ticks, 1)) }, "uitest.Frames", "int, not fixture.ID")
	})
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.toggle", strings.NewReader(`["1"]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Templstack-Request", "1")
	if got := Value[int](c.Do(r)); got != 1 {
		t.Errorf("Do: %v", got)
	}
}

// A failed answer's message holds the start of its body: the server's
// reason.
func TestValueFailureBody(t *testing.T) {
	c := New(t, fixture.App())
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`["Ada"]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	mustFail(t, func(ft testing.TB) { Value[string](c.With(ft).Do(r)) }, "403", "X-Templstack-Request: 1 is required")
	long := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`[`+strings.Repeat(`"x",`, 400)+`"x"]`))
	long.Header.Set("Content-Type", "application/json")
	long.Header.Set("Sec-Fetch-Site", "same-origin")
	long.Header.Set("X-Templstack-Request", "1")
	got := failing(t, func(ft testing.TB) { Frames[string](c.With(ft).Do(long)) })
	if !strings.Contains(got, "400") || len(got) > 600 {
		t.Errorf("a long body: %d bytes: %q", len(got), got)
	}
}
