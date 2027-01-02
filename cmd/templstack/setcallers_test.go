package main

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/testscale"
)

const setCallersTree = "testdata/setcallers"

// setCallers generates the packages dirs of the tree testdata/setcallers in
// memory, in one run given them in this order, and returns whether it
// succeeded and what it printed.
func setCallers(t *testing.T, dirs ...string) (ok bool, stderr string) {
	t.Helper()
	wd, err := filepath.Abs(setCallersTree)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	c := newCommand(wd, &b)
	_, _, _, failed := c.generateOnly(context.Background(), dirs)
	return !c.failed && len(failed) == 0, b.String()
}

// setWarning is the warning of the run at the place at.
func setWarning(at, name, of, tail string) string {
	return at + ": warning: " + name + " runs while the template renders, on a parameter of " + of +
		", which other packages may call: a caller that gives URL state, stored state, a leader signal or an argument of a shard fails the render (a panic); " +
		render.SetLocal(false) + ", " + render.SetRedirect + ", or unexport the component if only this package uses it" +
		"; not said when other packages generated in the same run call it and each of their calls is checked" + tail + "\n"
}

// A component that tells the ones rendered after it, through a State of the
// page, what it shows: each caller of the run is followed, also one that
// passes its own parameter on, and gives a State, so nothing is said,
// whatever the order the packages are given in.
func TestSetCallersGiveState(t *testing.T) {
	for _, dirs := range [][]string{
		{"app", "machines", "models", "passes"},
		{"passes", "models", "machines", "app"},
		{"models", "app", "passes", "machines"},
	} {
		if ok, stderr := setCallers(t, dirs...); !ok || stderr != "" {
			t.Errorf("%v: ok %v, standard error\n%s", dirs, ok, stderr)
		}
	}
}

// A caller that gives URL state, or a shard that gives its argument, is
// refused at its call, which names the Set, however many packages away it
// is, the first found where there are two (passes.Section); the same text in
// every order.
func TestSetCallersRefused(t *testing.T) {
	url := func(at, name, key, declared, param, set string, number bool) string {
		return fmt.Sprintf("refused/%s: %s writes URL state, the key %q%s, while the template renders: the address would not follow, and a navigation in place to it would show another page than a load of it; %s, %s (it sets %s at cmd/templstack/testdata/setcallers/%s)\n",
			at, name, key, declared, render.SetLocal(number), render.SetRedirect, param, set)
	}
	shard := func(at, name, of string) string {
		return fmt.Sprintf("refused/%s: %s sets an argument of the shard %s while the shard renders: a request for the shard alone cannot change the page's signal, and the two would show different values; %s, or set the signal in an event handler, or in the page before it places the shard (it sets open at cmd/templstack/testdata/setcallers/models/models.templ:12:5)\n",
			at, name, of, render.SetLocal(false))
	}
	const dialogs, reset = "models/models.templ:12:5", "models/reset.go:6:43"
	want := url("refused.templ:17:3", "models.Dialogs(open)", "open", "", "open", dialogs, false) +
		url("refused.templ:18:3", `passes.Section("far", open)`, "open", "", "open", reset, false) +
		url("refused.templ:20:5", "models.Reset(page, 1)", "page", "", "p", reset, true) +
		url("refused.templ:26:3", "models.Dialogs(on)", "open", " (declared at refused.templ:14:13)", "open", dialogs, false) +
		shard("refused.templ:31:3", "models.Dialogs(open)", "Results") +
		shard("shards.go:10:47", "models.Dialogs", "models.Dialogs")
	for _, dirs := range [][]string{
		{"machines", "models", "passes", "refused"},
		{"refused", "passes", "models", "machines"},
	} {
		if ok, stderr := setCallers(t, dirs...); ok || stderr != want {
			t.Errorf("%v: ok %v, standard error\n%s\nwant\n%s", dirs, ok, stderr, want)
		}
	}
}

// The warning stands where the run knows no caller in another package: a
// package generated alone, and a component nobody else calls, at the Set
// or at the call that leads to one, also where the callee is called.
func TestSetCallersUnknown(t *testing.T) {
	const param = " (it sets open at cmd/templstack/testdata/setcallers/models/models.templ:12:5)"
	alone := setWarning("models/models.templ:12:5", "open.Set", "Dialogs", "")
	unused := setWarning("unused/unused.templ:10:5", "open.Set", "Alone", "")
	wrap := setWarning("unused/unused.templ:16:3", "models.Dialogs(open)", "Wrap", param)
	for _, c := range []struct {
		dirs []string
		want string
	}{
		{[]string{"models"}, alone},
		{[]string{"models", "unused"}, unused + wrap},
		{[]string{"unused", "models"}, unused + wrap},
		{[]string{"unused", "app", "machines", "models", "passes"}, unused + wrap},
	} {
		if ok, stderr := setCallers(t, c.dirs...); !ok || stderr != c.want {
			t.Errorf("%v: ok %v, standard error\n%s\nwant\n%s", c.dirs, ok, stderr, c.want)
		}
	}
}

// A run with a failed package says nothing of a component that a package it
// did not generate may call: only the failure.
func TestSetCallersFailedRun(t *testing.T) {
	dir := copyTree(t)
	writeFiles(t, dir, map[string]string{
		"kit/kit.templ": "package kit\n\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl Tell(open Signal[bool]) {\n\t{{ open.Set(true) }}\n}\n",
		"use/use.templ": "package use\n\ntempl Use() {\n\t<p>{ missing }</p>\n}\n",
	})
	if status, stderr := runIn(t, dir, "generate", "kit", "use"); status != 1 || !strings.Contains(stderr, "undefined: missing") || strings.Contains(stderr, "warning: ") {
		t.Errorf("status %d, standard error\n%s", status, stderr)
	}
}

// What a function sets is known once per package: a chain of packages, each
// with 24 functions that call the next twice, the last those of the next
// package, ends, and the first call is refused.
func TestSetCallersReadOnce(t *testing.T) {
	const packages = 4
	limit := testscale.Limit(60 * time.Second)
	dir := copyTree(t)
	module := importPathOf(t, dir)
	files, roots := map[string]string{}, []string{"generate"}
	for p := range packages {
		name, next := fmt.Sprintf("p%d", p), fmt.Sprintf("p%d", p+1)
		var b strings.Builder
		fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"github.com/yspoof/templstack/rx\"\n", name)
		last := "p.Set(1)"
		if p < packages-1 {
			fmt.Fprintf(&b, "\t%q\n", module+"/"+next)
			last = next + ".S00(p); " + next + ".S00(p)"
		}
		b.WriteString(")\n\n")
		for i := range 24 {
			fmt.Fprintf(&b, "func S%02d(p rx.Signal[int]) { S%02d(p); S%02d(p) }\n", i, i+1, i+1)
		}
		fmt.Fprintf(&b, "func S24(p rx.Signal[int]) { %s }\n", last)
		files[name+"/funcs.go"] = b.String()
		files[name+"/t.templ"] = "package " + name + "\n\ntempl T() {\n\t<p></p>\n}\n"
		roots = append(roots, name)
	}
	files["top/top.templ"] = "package top\n\nimport (\n\t. \"github.com/yspoof/templstack/rx\"\n\t\"" + module + "/p0\"\n)\n\ntempl Top() {\n\t{{ q := Query(ctx, \"q\", 1) }}\n\t{{ p0.S00(q) }}\n}\n"
	writeFiles(t, dir, files)
	type result struct {
		status int
		stderr string
	}
	done, start := make(chan result, 1), time.Now()
	go func() {
		status, stderr := runIn(t, dir, append(roots, "top")...)
		done <- result{status, stderr}
	}()
	select {
	case got := <-done:
		t.Logf("generated in %v", time.Since(start))
		if got.status != 1 || !strings.HasPrefix(got.stderr, "top/top.templ:10:5: p0.S00(q) writes URL state") || !strings.Contains(got.stderr, "/p3/funcs.go:31:30)") {
			t.Errorf("status %d, standard error\n%s", got.status, got.stderr)
		}
	case <-time.After(limit):
		t.Fatalf("still generating after %v", limit)
	}
}
