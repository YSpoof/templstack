package uitest

import (
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// refusedValues is a submission of fixture.Values by name, hunter2 in every
// secret.
func refusedValues(name string) url.Values {
	return url.Values{
		"Name": {name}, "Secret": {"hunter2"}, "Raw": {"hunter2 raw"},
		"Items.0.Title": {"one"}, "Items.0.Pin": {"hunter2"}, "Items.1.Title": {"two"}, "Items.1.Pin": {"hunter2"},
	}
}

// The texts an answer sends back to a page that renders forms: neither the
// sensitive field, nor the password input's in any row, nor the file; a
// password input the browser alone knows only when the test names it, as the
// runtime does.
func TestInPlaceValuesSendsNoSecretBack(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	file := File("Avatar", "a.txt", []byte("hunter2 file"))
	a := c.Submit("/signup", fixture.Values, refusedValues("ann"), InPlaceValues("Raw"), file)
	if got := s.last().Header; got.Get("X-Templstack-Values") != "1 Raw" || got.Get("X-Templstack-Request") != "1" {
		t.Errorf("headers %v", got)
	}
	want := url.Values{"Name": {"ann"}, "Items.0.Title": {"one"}, "Items.1.Title": {"two"}}
	if got := a.SentBack(); !reflect.DeepEqual(got, want) {
		t.Errorf("sent back %v, want %v", got, want)
	}
	if strings.Contains(a.Body, "hunter2") {
		t.Errorf("the answer holds a secret: %s", a.Body)
	}
	if errs := a.FormErrors(); !reflect.DeepEqual(errs, map[string]string{"Name": "is taken"}) {
		t.Errorf("errors %v", errs)
	}

	a = c.Submit("/signup", fixture.Values.At("7"), refusedValues("ann"), InPlaceValues(), file)
	want["Raw"] = []string{"hunter2 raw"}
	if got := a.SentBack(); s.last().Header.Get("X-Templstack-Values") != "1" || !reflect.DeepEqual(got, want) {
		t.Errorf("Raw not named: sent back %v, want %v", got, want)
	}

	// After ui.Again, the texts of the input the function gave.
	a = c.Submit("/signup", fixture.Values, refusedValues("again"), InPlaceValues("Raw"))
	want = url.Values{"Name": {"shown"}, "Items.0.Title": {"one"}, "Items.1.Title": {"two"}}
	if got := a.SentBack(); !reflect.DeepEqual(got, want) || strings.Contains(a.Body, "hunter2") {
		t.Errorf("after Again: sent back %v, want %v: %s", got, want, a.Body)
	}
}

// SentBack reads only an answer that carries the values: on any other it
// fails, or a test that a secret is not among them would pass for nothing.
func TestSentBackNeedsTheValues(t *testing.T) {
	c := New(t, fixture.App())
	for name, c := range map[string]struct {
		answer *Answer
		status int
	}{
		"not asked":  {c.Submit("/signup", fixture.Values, refusedValues("ann"), InPlace()), http.StatusUnprocessableEntity},
		"a document": {c.Submit("/signup", fixture.Values, refusedValues("ann")), http.StatusUnprocessableEntity},
		"a success":  {c.Submit("/signup", fixture.Values, refusedValues("ok"), InPlaceValues()), http.StatusNoContent},
	} {
		t.Run(name, func(t *testing.T) {
			if c.answer.Status != c.status {
				t.Fatalf("status %d, want %d: %s", c.answer.Status, c.status, c.answer.Body)
			}
			mustFail(t, func(ft testing.TB) { c.answer.with(ft).SentBack() }, "uitest.SentBack", "InPlaceValues")
		})
	}
	for _, path := range []string{"", "Raw Secret", "Raw\n"} {
		mustFail(t, func(ft testing.TB) {
			New(ft, fixture.App()).Submit("/signup", fixture.Values, nil, InPlaceValues(path))
		}, "uitest.InPlaceValues", "is no field path")
	}
}

// The header set by hand gets the answer the runtime gets, which FormErrors
// reads too.
func TestFormErrorsReadsAnAnswerWithValues(t *testing.T) {
	c := New(t, fixture.App())
	c.Header.Set("X-Templstack-Values", "1")
	a := c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"ada"}, "Age": {"42"}}, InPlace())
	if a.Status != http.StatusUnprocessableEntity || !strings.Contains(a.Body, `"o":`) {
		t.Fatalf("%d %s", a.Status, a.Body)
	}
	if got := failing(t, func(ft testing.TB) {
		if errs := a.with(ft).FormErrors(); errs[""] == "" {
			ft.Fatalf("no error of the form: %v", errs)
		}
	}); got != "" {
		t.Errorf("FormErrors cannot read the answer the runtime gets: %s", got)
	}
}
