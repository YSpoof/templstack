package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
)

// outcomeTables are tables as the generator writes them: one that reads
// f.Values, one that writes f.Field, one whose select reads it, two that
// call a component of another, in a circle, and one that reads only errors.
var outcomeTables = map[string]string{
	"0c000001": `[[(f) => $.formValues(f, ({Email: ""}), "{Email:t}").Email, ["F"]]]`,
	"0c000002": `[[(c0) => (b) => b.formField(c0, ("Email"), "value", ""), ["F"]]]`,
	"0c000003": `[[(c0) => (b) => b.formBound(c0, "Email"), ["F"]]]`,
	"0c000004": `[[(c0) => (b) => b.component("0c000005.0", c0), ["F"]]]`,
	"0c000005": `[[(c0) => (b) => b.component("0c000004.0", c0) + b.component("0c000001.0", c0), ["F"]]]`,
	"0c000006": `[[(f) => f.error("Email"), ["F"]]]`,
}

// withTables registers tables, by key, for the rest of the test: the
// program's exprs.js is the other tests' again after it.
func withTables(t *testing.T, tables map[string]string) {
	t.Helper()
	for key, source := range tables {
		registerScript(key, source)
	}
	t.Cleanup(func() {
		registry.Lock()
		defer registry.Unlock()
		for key := range tables {
			delete(registry.sources, key)
			delete(registry.files, key)
		}
		registry.exprs, registry.outcomes = nil, nil
	})
}

func TestReadsOutcome(t *testing.T) {
	withTables(t, outcomeTables)
	for ref, want := range map[string]bool{"0c000001.0": true, "0c000002.0": true, "0c000003.0": true, "0c000004.0": true, "0c000005.0": true, "0c000006.0": false, "0c0000ff.0": false, "": false} {
		for range 2 { // found, then kept
			if got := readsOutcome(ref); got != want {
				t.Errorf("%q: %v, want %v", ref, got, want)
			}
		}
	}
	// A table registered later may be one a known table calls.
	withTables(t, map[string]string{"0c000007": `[[(c0) => (b) => b.component("0c000008.0", c0), ["F"]]]`})
	if readsOutcome("0c000007.0") {
		t.Error("a table whose component is not registered reads the outcome")
	}
	withTables(t, map[string]string{"0c000008": outcomeTables["0c000002"]})
	if !readsOutcome("0c000007.0") {
		t.Error("the answer outlived a registration")
	}
}

// boundPage shows text the browser computes with table over formSignIn.
func boundPage(table string) http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return ref.TextRef(table+".0", ref.FormError(ctx, formSignIn, "Password"), formSignIn).Render(ctx, w)
		})
	})
}

// With the default setup a 422 page carries member o where one of its
// bindings reads it, without the password, and not where none does; the
// page before a submission never does.
func TestOutcomeInTheDefaultSetup(t *testing.T) {
	withTables(t, outcomeTables)
	const target, body = "/signin?_form=uiFormField.signIn", "Email=a%40b&Password=hunter2"
	const member = `"o":[["uiFormField.signIn","",{"Email":["a@b"]},{"Email":"a@b","Password":"","Again":false}]]`
	for table, want := range map[string]bool{"0c000001": true, "0c000004": true, "0c000006": false} {
		rw := submit(boundPage(table), target, body, false, nil)
		if got := rw.Body.String(); rw.Code != http.StatusUnprocessableEntity || strings.Contains(got, member) != want || !want && strings.Contains(got, `"o":`) || strings.Contains(got, "hunter2") {
			t.Errorf("%s: %d %s", table, rw.Code, got)
		}
		if got := get(boundPage(table), http.MethodGet).Body.String(); strings.Contains(got, `"o":`) {
			t.Errorf("%s: a page without a failure carries member o: %s", table, got)
		}
	}
}
