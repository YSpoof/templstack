package ui

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The registry of route trees, tested on values of its own: the program's
// registers no tree in this binary, which stays a program without trees.

const (
	appModule = "example.com/app"
	webRoot   = "example.com/app/web"
	lanRoot   = "example.com/app/lan"
)

func treeSpec(path string) link.TreeSpec {
	return link.TreeSpec{Name: path, Path: path, Package: path[strings.LastIndexByte(path, '/')+1:]}
}

// created records an item created by code of pkgs, from the package
// initialization of the first package when init is set.
func created(s *treeSet, kind, name string, init bool, pkgs ...string) *member {
	all := append([]string{uiPkg}, append(pkgs, "runtime")...)
	var inits []string
	if init {
		inits = pkgs[:1]
	}
	s.add(item{kind, name}, all, inits)
	return s.items[item{kind, name}]
}

// wantPanic runs f and checks that it panics with a message holding each of
// parts.
func wantPanic(t *testing.T, what string, f func(), parts ...string) {
	t.Helper()
	defer func() {
		t.Helper()
		v := recover()
		msg, _ := v.(string)
		if v == nil {
			t.Errorf("%s: no panic", what)
			return
		}
		for _, p := range parts {
			if !strings.Contains(msg, p) {
				t.Errorf("%s: panic %q, want it to name %q", what, msg, p)
			}
		}
	}()
	f()
}

func TestTreeMembership(t *testing.T) {
	var s treeSet
	web := s.addTree(treeSpec(webRoot))
	kiosk := s.addTree(treeSpec(webRoot + "/_kiosk"))
	s.attach(web, appModule+"/features/share")
	for _, c := range []struct {
		what string
		m    *member
		want *link.Tree
	}{
		{"declared below the root", created(&s, "procedure", "lan.open", true, webRoot+"/lan"), web},
		{"declared in the root", created(&s, "procedure", "web.home", true, webRoot), web},
		{"declared in an attached package", created(&s, "procedure", "share.open", true, appModule+"/features/share"), web},
		{"below an attached package", created(&s, "shard", "audit.log", true, appModule+"/features/share/audit"), web},
		{"nested roots", created(&s, "shard", "kiosk.a", true, webRoot+"/_kiosk/a"), kiosk},
		{"package of no tree", created(&s, "procedure", "misc.ping", true, appModule+"/features/misc"), nil},
		{"package named like an attachment", created(&s, "procedure", "sharex.open", true, appModule+"/features/sharex"), nil},
		// Created outside package initialization: in main.main, a request, a
		// test body, a goroutine started by init.
		{"created outside package initialization", created(&s, "procedure", "late.ping", false, webRoot), nil},
		// An external test package runs as web_test, which is not below web.
		{"external test package", created(&s, "procedure", "fixture.echo", true, webRoot+"_test"), nil},
		// A wrapper of no tree, called from the initialization of web/admin.
		{"created through a wrapper", created(&s, "procedure", "admin.purge", true, webRoot+"/admin", appModule+"/shared"), web},
	} {
		if c.m.tree != c.want {
			t.Errorf("%s: tree %v, want %v", c.what, c.m.tree, c.want)
		}
	}
}

func TestTreeRootMain(t *testing.T) {
	var s treeSet
	spec := treeSpec("example.com/app/cmd/app")
	spec.Name = "main"
	app := s.addTree(spec)
	for _, pkg := range []string{"main", "example.com/app/cmd/app", "example.com/app/cmd/app/audit"} {
		if m := created(&s, "procedure", pkg+".p", true, pkg); m.tree != app {
			t.Errorf("created by %s: tree %v, want the root main's", pkg, m.tree)
		}
	}
	if m := created(&s, "shard", "main.late", false, "main"); m.tree != nil {
		t.Errorf("created in main.main: tree %v, want none", m.tree)
	}
}

func TestTreeResolvedAgain(t *testing.T) {
	var s treeSet
	early := created(&s, "procedure", "share.early", true, appModule+"/features/share")
	web := s.addTree(treeSpec(webRoot))
	below := created(&s, "procedure", "web.early", true, webRoot+"/admin")
	if early.tree != nil || below.tree != web {
		t.Fatalf("before the attachment: %v %v", early.tree, below.tree)
	}
	s.attach(web, appModule+"/features/share")
	late := created(&s, "procedure", "share.late", true, appModule+"/features/share")
	if early.tree != web || late.tree != web {
		t.Errorf("created before and after the attachment: %v %v, want web's", early.tree, late.tree)
	}
}

func TestTreeTwoTrees(t *testing.T) {
	both := []string{lanRoot, webRoot + "/admin"}
	// The item created after both trees.
	var s treeSet
	web, lan := s.addTree(treeSpec(webRoot)), s.addTree(treeSpec(lanRoot))
	wantPanic(t, "created after", func() { created(&s, "procedure", "admin.purge", true, both...) }, "admin.purge", webRoot, lanRoot)
	if m := s.items[item{"procedure", "admin.purge"}]; m.tree != conflictedTree || s.served(web, item{"procedure", "admin.purge"}) || s.served(lan, item{"procedure", "admin.purge"}) {
		t.Errorf("recovered: tree %v; want conflicted, served by neither", m.tree)
	}
	// The item created before the second tree.
	var s2 treeSet
	web2 := s2.addTree(treeSpec(webRoot))
	created(&s2, "procedure", "admin.purge", true, both...)
	wantPanic(t, "second tree registered", func() { s2.addTree(treeSpec(lanRoot)) }, "admin.purge", webRoot, lanRoot)
	if s2.served(web2, item{"procedure", "admin.purge"}) {
		t.Error("recovered: served by web")
	}
}

func TestTreeExclusiveAttachments(t *testing.T) {
	share := appModule + "/features/share"
	for _, order := range []string{"web first", "lan first"} {
		var s treeSet
		web, lan := s.addTree(treeSpec(webRoot)), s.addTree(treeSpec(lanRoot))
		first, second := web, lan
		if order == "lan first" {
			first, second = lan, web
		}
		s.attach(first, share)
		wantPanic(t, order+": same package", func() { s.attach(second, share) }, share, webRoot, lanRoot)
		wantPanic(t, order+": below", func() { s.attach(second, share+"/audit") }, share, share+"/audit")
		wantPanic(t, order+": above", func() { s.attach(second, appModule+"/features") }, share, appModule+"/features")
	}
	var s treeSet
	web := s.addTree(treeSpec(webRoot))
	s.attach(web, share)
	wantPanic(t, "root inside an attachment", func() { s.addTree(treeSpec(share + "/kiosk")) }, share, share+"/kiosk")
	wantPanic(t, "root registered twice", func() { s.addTree(treeSpec(webRoot)) }, webRoot)
	s.addTree(treeSpec(lanRoot))
	wantPanic(t, "attach inside another root", func() { s.attach(web, lanRoot+"/x") }, lanRoot)
	wantPanic(t, "attach above a root", func() { s.attach(web, appModule) }, appModule)
	wantPanic(t, "unregistered tree", func() { s.attach(&link.Tree{Spec: treeSpec(webRoot)}, appModule+"/other") }, "not registered")
}

func TestTreeServed(t *testing.T) {
	var s treeSet
	it := item{"procedure", "misc.ping"}
	created(&s, it.kind, it.name, true, appModule+"/features/misc")
	if !s.served(nil, it) {
		t.Error("program without trees: not served without a tree")
	}
	web := s.addTree(treeSpec(webRoot))
	created(&s, "procedure", "web.p", true, webRoot)
	forged := &link.Tree{Spec: treeSpec(webRoot)}
	for _, c := range []struct {
		what string
		tree *link.Tree
		it   item
		want bool
	}{
		{"own item", web, item{"procedure", "web.p"}, true},
		{"item of no tree", web, it, false},
		{"no tree in a tree program", nil, item{"procedure", "web.p"}, false},
		{"forged tree", forged, item{"procedure", "web.p"}, false},
		{"unknown name", web, item{"procedure", "nothing"}, false},
		{"other kind", web, item{"shard", "web.p"}, false},
	} {
		if got := s.served(c.tree, c.it); got != c.want {
			t.Errorf("%s: served %v, want %v", c.what, got, c.want)
		}
	}
}

func TestTreeScripts(t *testing.T) {
	var s treeSet
	// desktopkit of another module is imported by web only; example.org/kit
	// by neither.
	web := s.addTree(link.TreeSpec{Name: webRoot, Path: webRoot, Imports: []string{appModule + "/components", "example.com/desktopkit", lanRoot}})
	lan := s.addTree(link.TreeSpec{Name: lanRoot, Path: lanRoot, Imports: []string{appModule + "/components", appModule + "/features/share"}})
	s.attach(web, appModule+"/features/share")
	script := func(key string, init bool, pkg string) {
		created(&s, scriptKind, key, init, pkg, "github.com/yspoof/templstack/ui/gen")
	}
	script("web", true, webRoot+"/admin")
	script("lan", true, lanRoot)
	script("components", true, appModule+"/components")
	script("desktopkit", true, "example.com/desktopkit")
	script("share", true, appModule+"/features/share")
	script("outside", true, "example.org/kit")
	script("main", true, "main")
	script("late", false, appModule+"/components")
	if got, want := strings.Join(s.scripts(web), " "), "components desktopkit share web"; got != want {
		t.Errorf("web serves %q, want %q", got, want)
	}
	// lan imports features/share, which web attaches: never lan's.
	if got, want := strings.Join(s.scripts(lan), " "), "components lan"; got != want {
		t.Errorf("lan serves %q, want %q", got, want)
	}
	if s.scriptServed(nil, "components") || s.scriptServed(&link.Tree{}, "components") {
		t.Error("a table served without a registered tree in a tree program")
	}
	// A table registered again keeps its first record.
	script("components", false, appModule+"/components")
	if !s.scriptServed(lan, "components") {
		t.Error("a second registration moved the table")
	}
}

func TestTreeUnattached(t *testing.T) {
	var s treeSet
	s.addTree(treeSpec(webRoot))
	created(&s, "procedure", "web.p", true, webRoot)
	created(&s, "procedure", "misc.ping", true, appModule+"/features/misc")
	created(&s, "form", "misc.contact", true, appModule+"/features/misc")
	created(&s, scriptKind, "components", true, appModule+"/components")
	if got, want := strings.Join(s.unattached(), " "), "misc.contact misc.ping"; got != want {
		t.Errorf("unattached %q, want %q, without tables", got, want)
	}
}

func TestTreeWarnUnhashed(t *testing.T) {
	log := captureCallLog(t)
	var s treeSet
	s.warnUnhashed("", 1, false)
	s.warnUnhashed("abc", 2, false)
	if log.Len() != 0 {
		t.Errorf("one tree or a digest: logged %q", log.String())
	}
	s.warnUnhashed("", 2, false)
	s.warnUnhashed("", 2, false)
	if n := strings.Count(log.String(), "several route trees"); n != 1 {
		t.Errorf("logged %d warnings, want 1: %q", n, log.String())
	}
}

// The build value hashes every tree's files by root path: a page that
// moves to another tree changes it, without the program's digest too, and
// a program without trees keeps the value it had.
func TestTreeBuildIdentity(t *testing.T) {
	modules := map[string]*asset{"runtime.js": newAsset([]byte("start();"))}
	exprs, pages := newAsset([]byte("export default {};")), newAsset([]byte("export default null;"))
	list := func(p ...string) *asset { return pageListAsset(p) }
	before := buildIdentity(modules, exprs, pages, "", treeFile{webRoot, exprs, list("/", "/about"), ""}, treeFile{lanRoot, exprs, list("/p/{}"), ""})
	moved := buildIdentity(modules, exprs, pages, "", treeFile{webRoot, exprs, list("/"), ""}, treeFile{lanRoot, exprs, list("/about", "/p/{}"), ""})
	if before == moved {
		t.Error("a page moved between trees: same build value")
	}
	if buildIdentity(modules, exprs, pages, "") != buildIdentity(modules, exprs, pages, "", []treeFile{}...) {
		t.Error("no trees: the value changed")
	}
}

func TestIsInitializer(t *testing.T) {
	for fn, want := range map[string]bool{
		"example.com/a.init":          true,
		"example.com/a.init.0":        true,
		"example.com/a.init.12":       true,
		"main.init":                   true,
		"example.com/a.init.func1":    false,
		"example.com/a.init.0.func1":  false,
		"example.com/a.initialize":    false,
		"example.com/a.(*T).init":     false,
		"example.com/a.F.init":        false,
		"example.com/a%2ev2.init":     true,
		"example.com/a.init.":         false,
		"example.com/init.F":          false,
		"example.com/a.F[...].init.0": false,
	} {
		if got := isInitializer(fn); got != want {
			t.Errorf("isInitializer(%q) = %v, want %v", fn, got, want)
		}
	}
}
