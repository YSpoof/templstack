package main

import (
	"encoding/json/v2"
	"strings"
	"testing"
	"unicode"
)

// controls returns the control characters of s besides the line feed.
func controls(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || !unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// The reason after a //templstack:server is the author's text, and the
// tree may be someone else's: -explain and -explain=all write its control
// characters as text, so it cannot erase a verdict or retitle the
// terminal; -json carries the reason as it is, escaped by JSON.
func TestReasonControlCharactersAsText(t *testing.T) {
	dir := scratch(t)
	const reason = "ok \x1b[2J\x1b]0;owned\x07 gone \u009b1m\x7f"
	writeFiles(t, dir, map[string]string{
		"app.templ": "package esc\n\n//templstack:page\n//templstack:server " + reason + "\ntempl Home() {\n\t<p>home</p>\n}\n",
	})
	const shown = `SSR: //templstack:server ok \u001b[2J\u001b]0;owned\u0007 gone \u009b1m\u007f` + "\n"
	for _, flag := range []string{"-explain", "-explain=all"} {
		status, stdout, stderr := runOut(t, dir, "generate", flag)
		if status != 0 || controls(stdout+stderr) != "" || !strings.Contains(stdout, shown) {
			t.Errorf("%s: exit status %d, control characters %q, want %q in:\n%q\n%q", flag, status, controls(stdout+stderr), shown, stdout, stderr)
		}
	}
	status, stdout, stderr := runOut(t, dir, "generate", "-explain=all", "-json")
	var page explainedPage
	if err := json.Unmarshal([]byte(stdout), &page); status != 0 || err != nil || page.Reason != reason || controls(stdout+stderr) != "" {
		t.Errorf("-json: exit status %d, %v, reason %q, want %q, control characters %q in:\n%q\n%q", status, err, page.Reason, reason, controls(stdout+stderr), stdout, stderr)
	}
}

// A file's or a directory's name with control characters is printed with
// them as text, the line feed too: a name cannot colour or erase what the
// developer reads, nor start a line that looks like another message.
func TestNameControlCharactersAsText(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"out\x1b[31m\nfake.templ:1:1: fine/x.templ": "package out\n\ntempl X() {\n\t<p>{ missing }</p>\n}\n",
		"bad\x1b[2J\xff.templ":                      "package bad\n\ntempl Bad() {\n\t<p>bad</p>\n}\n",
	})
	status, stdout, stderr := runOut(t, dir, "generate")
	want := []string{
		`bad\u001b[2J\xff.templ:1:1: the name of a template may use letters, digits, '-', '_', '.' and '~': rename it`,
		`out\u001b[31m\u000afake.templ:1:1: fine/x.templ:4:7: undefined: missing`,
		"",
	}
	if status != 1 || stdout != "" || stderr != strings.Join(want, "\n") {
		t.Errorf("exit status %d, standard output %q, standard error:\n%q\nwant:\n%q", status, stdout, stderr, strings.Join(want, "\n"))
	}
}

// visible keeps what is no control character, among it U+FFFD and the
// characters of keep, and plain keeps the line feed and the tab.
func TestVisible(t *testing.T) {
	for _, c := range []struct{ in, keep, want string }{
		{"plain café ✓ �", "", "plain café ✓ �"},
		{"a\tb\nc\rd", "\n\t", "a\tb\nc" + `\u000dd`},
		{"a\tb\nc", "", `a\u0009b\u000ac`},
		{"\x00\x1b\x7f\u0085\u009b", "", `\u0000\u001b\u007f\u0085\u009b`},
		{"\xff\x9b\xc2", "", `\xff\x9b\xc2`},
	} {
		if got := visible(c.in, c.keep); got != c.want {
			t.Errorf("visible(%q, %q) = %q, want %q", c.in, c.keep, got, c.want)
		}
	}
	var out strings.Builder
	if n, err := (plain{&out}).Write([]byte("a\x1b[1m\tb\n")); n != 8 || err != nil || out.String() != `a\u001b[1m`+"\tb\n" {
		t.Errorf("plain wrote %d, %v: %q", n, err, out.String())
	}
}
