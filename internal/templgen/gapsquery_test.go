package templgen

import "testing"

// A Query or QueryFlag of a page whose key is not a constant (a parameter,
// a package variable, a call, a sum with a variable) is an error at the
// key, before any view is built (queries): the view's reads and its
// $.query take the key as a constant (pagestate.go stateValue). Constant
// keys, a named constant and a sum of constants, are taken.
func TestQueryKeyNotConstant(t *testing.T) {
	got := errorLines(t, "testdata/gapsquery")
	const query = `the key of Query has to be a constant of type string, such as "q"`
	const flag = `the key of QueryFlag has to be a constant of type string, such as "q"`
	want := "page.templ:18:21: " + query + "\n" +
		"page.templ:19:21: " + query + "\n" +
		"page.templ:20:21: " + query + "\n" +
		"page.templ:21:25: " + flag + "\n" +
		"page.templ:22:25: " + flag + "\n" +
		"page.templ:32:26: " + flag + "\n"
	if got != want {
		t.Errorf("errors:\n%s\nwant:\n%s", got, want)
	}
}
