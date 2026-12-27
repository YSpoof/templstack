package ui

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The route trees of the program. Each generated handler registers its
// tree (gen.Tree) and the packages it attaches (gen.Attach), and serves only
// what belongs to its tree (treeserve.go). A procedure, stream, resource,
// shard, form, server event or expression table belongs to a tree only
// when it was created during
// package initialization: then the nearest root or attachment above a
// package of its creating code, by path segments, gives the tree. Anything
// else belongs to no tree, the same on every run.

// scriptKind is the kind of an expression table among the items, beside
// procEndpoint.key, streamEndpoint.key, resourceEndpoint.key,
// shardEndpoint.key, formEndpoint.key and eventKey.
const scriptKind = "script"

// treeSet is a registry of route trees. The program uses one, trees; the
// tests of this package use values of their own, since nothing registered
// can be taken back.
type treeSet struct {
	mu    sync.RWMutex
	list  []*link.Tree          // in registration order
	roots map[string]*link.Tree // by root path, and main for a root named main
	// attached holds the attached packages by import path.
	attached map[string]*link.Tree
	items    map[item]*member
	// version changes whenever an item is added or may have moved: what
	// is built from the items is built again.
	version uint64
	// pages holds each tree's pages.js; code caches its exprs.js and code
	// modules (code.go), withViews its pages.js with views (viewPages).
	pages     map[*link.Tree]*asset
	code      map[*link.Tree]treeCode
	withViews map[*link.Tree]viewsFile

	noTreeWarned, entryWarned, digestWarned, plainWarned sync.Once
}

// member is what created an item: the packages on the creating stack, those
// of package initializers among them, and the tree it belongs to, nil for
// none.
type member struct {
	pkgs, inits []string
	tree        *link.Tree
}

// trees is the program's registry.
var trees treeSet

// conflictedTree is the tree of an item created by code of two trees: no
// handler serves it. The program panicked when it was created or when the
// second tree registered; this matters only when the panic was recovered.
var conflictedTree = &link.Tree{Spec: link.TreeSpec{Name: "two route trees"}}

// has reports whether the program registered a route tree.
func (s *treeSet) has() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.list) > 0
}

// registered reports whether t is a tree of s. The caller holds s.mu.
func (s *treeSet) registered(t *link.Tree) bool {
	return t != nil && slices.Contains(s.list, t)
}

// addTree registers the tree of spec, with its page list, and resolves
// every item again. A root registered twice, or inside or above a package
// another tree attaches, panics; so does an item that now belongs to two
// trees.
func (s *treeSet) addTree(spec link.TreeSpec) *link.Tree {
	if spec.Path == "" || spec.Name != spec.Path && spec.Name != "main" {
		panic(fmt.Sprintf("ui: route tree %q at %q: the name is the root's import path, or main", spec.Name, spec.Path))
	}
	for _, p := range spec.Pages {
		if err := checkPagePattern(p); err != nil {
			panic(fmt.Sprintf("ui: route tree %s: page pattern %q: %v", spec.Path, p, err))
		}
	}
	for pattern, mode := range spec.Modes {
		if mode != link.CSROff && mode != link.SSROff || !slices.Contains(spec.Pages, pageForm(pattern)) {
			panic(fmt.Sprintf("ui: route tree %s: mode %q of route %q: a mode is csr=false or ssr=false, of a page of the tree", spec.Path, mode, pattern))
		}
	}
	t := &link.Tree{Spec: spec}
	t.Spec.Pages, t.Spec.Imports = append([]string{}, spec.Pages...), slices.Clone(spec.Imports)
	pages := pageListAsset(t.Spec.Pages)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range treeKeys(t) {
		if old := s.roots[key]; old != nil {
			panic(fmt.Sprintf("ui: route trees %s and %s have one root, %s: generate one handler per root", old.Spec.Path, spec.Path, key))
		}
	}
	for pkg, other := range s.attached {
		if within(pkg, spec.Path) || within(spec.Path, pkg) {
			panic(fmt.Sprintf("ui: package %s, which route tree %s attaches, is inside or above the root of route tree %s: a package belongs to one tree", pkg, other.Spec.Path, spec.Path))
		}
	}
	if s.roots == nil {
		s.roots, s.pages, s.code = map[string]*link.Tree{}, map[*link.Tree]*asset{}, map[*link.Tree]treeCode{}
	}
	for _, key := range treeKeys(t) {
		s.roots[key] = t
	}
	s.list = append(s.list, t)
	s.pages[t] = pages
	if conflict := s.resolveAll(); conflict != "" {
		panic(conflict)
	}
	return t
}

// treeKeys returns the names by which code of t's root package is found:
// its import path, and main for a root named main.
func treeKeys(t *link.Tree) []string {
	if t.Spec.Name == "main" {
		return []string{t.Spec.Path, "main"}
	}
	return []string{t.Spec.Path}
}

// attach puts pkg, and every package below it, in tree t. A package inside
// or above the root of any tree, or the same as, inside or above a package
// another tree attaches, panics, whichever registers first.
func (s *treeSet) attach(t *link.Tree, pkg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.registered(t) {
		panic(fmt.Sprintf("ui: gen.Attach of %s: the route tree is not registered", pkg))
	}
	for _, root := range s.list {
		if within(pkg, root.Spec.Path) || within(root.Spec.Path, pkg) {
			panic(fmt.Sprintf("ui: route tree %s attaches package %s, which is inside or above the root of route tree %s", t.Spec.Path, pkg, root.Spec.Path))
		}
	}
	for other, owner := range s.attached {
		if owner != t && (within(pkg, other) || within(other, pkg)) {
			panic(fmt.Sprintf("ui: route tree %s attaches package %s and route tree %s attaches package %s: a package belongs to one tree", t.Spec.Path, pkg, owner.Spec.Path, other))
		}
	}
	if s.attached == nil {
		s.attached = map[string]*link.Tree{}
	}
	s.attached[pkg] = t
	if conflict := s.resolveAll(); conflict != "" {
		panic(conflict)
	}
}

// add records the creating stack of an item and resolves its tree: pkgs
// are its packages, inits those of package initializers. An expression
// table registered again keeps its first record. An item of two trees
// panics.
func (s *treeSet) add(it item, pkgs, inits []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items[it] != nil && it.kind == scriptKind {
		return
	}
	if s.items == nil {
		s.items = map[item]*member{}
	}
	m := &member{pkgs: pkgs, inits: inits}
	s.items[it] = m
	s.version++
	if conflict := s.resolve(it, m); conflict != "" {
		panic(conflict)
	}
}

// resolveAll resolves every item again, and returns the first conflict
// after all are resolved, so none is left in a tree it no longer belongs
// to. The caller holds s.mu.
func (s *treeSet) resolveAll() (conflict string) {
	s.version++
	byName := func(a, b item) int { return cmp.Or(strings.Compare(a.kind, b.kind), strings.Compare(a.name, b.name)) }
	for _, it := range slices.SortedFunc(maps.Keys(s.items), byName) {
		conflict = cmp.Or(conflict, s.resolve(it, s.items[it]))
	}
	return conflict
}

// resolve sets the tree of m: none without a package initializer on its
// stack, else the one tree of its packages by treeFor, or conflictedTree
// for two, with the message to panic with. The caller holds s.mu.
func (s *treeSet) resolve(it item, m *member) string {
	m.tree = nil
	if len(m.inits) == 0 {
		return ""
	}
	for _, p := range m.pkgs {
		t := s.treeFor(p)
		switch {
		case t == nil || t == m.tree:
		case m.tree == nil:
			m.tree = t
		default:
			first := m.tree
			m.tree = conflictedTree
			return fmt.Sprintf("ui: %s %q is created by code of route tree %s and of route tree %s, so no handler serves it: "+
				"create it at package level in a package of one tree", it.kind, it.name, first.Spec.Path, t.Spec.Path)
		}
	}
	return ""
}

// treeFor returns the tree of the nearest root or attached package at or
// above pkg by path segments, or nil. The caller holds s.mu.
func (s *treeSet) treeFor(pkg string) *link.Tree {
	for {
		if t := cmp.Or(s.attached[pkg], s.roots[pkg]); t != nil {
			return t
		}
		i := strings.LastIndexByte(pkg, '/')
		if i < 0 {
			return nil
		}
		pkg = pkg[:i]
	}
}

// served reports whether the handler of tree t serves the item: t is a
// registered tree and the item belongs to it. Without a tree, only a
// program without trees serves it.
func (s *treeSet) served(t *link.Tree, it item) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if t == nil {
		return len(s.list) == 0
	}
	m := s.items[it]
	return s.registered(t) && m != nil && m.tree == t
}

// owner returns the tree the item belongs to, nil for none (or two).
func (s *treeSet) owner(it item) *link.Tree {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if m := s.items[it]; m != nil && m.tree != conflictedTree {
		return m.tree
	}
	return nil
}

// scriptServed reports whether the exprs.js of tree t holds the table key:
// a table of t, or of no tree whose package is in the import closure of
// t's root package, across modules (TreeSpec.Imports, which the generator
// computes). A table created outside package initialization, or of a
// package the root does not import, is in none. Without a tree, only a
// program without trees serves it.
//
// This is the one place that decides which tables of no tree a tree
// serves (design, question 1).
func (s *treeSet) scriptServed(t *link.Tree, key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.servesScript(t, key)
}

// servesScript is scriptServed for a caller that holds s.mu.
func (s *treeSet) servesScript(t *link.Tree, key string) bool {
	if t == nil {
		return len(s.list) == 0
	}
	m := s.items[item{scriptKind, key}]
	switch {
	case !s.registered(t) || m == nil:
		return false
	case m.tree != nil:
		return m.tree == t
	}
	return slices.ContainsFunc(m.inits, func(p string) bool { return slices.Contains(t.Spec.Imports, p) })
}

// scripts returns the keys of the tables t serves, sorted. The caller
// holds s.mu.
func (s *treeSet) scripts(t *link.Tree) []string {
	var keys []string
	for it := range s.items {
		if it.kind == scriptKind && s.servesScript(t, it.name) {
			keys = append(keys, it.name)
		}
	}
	slices.Sort(keys)
	return keys
}

// unattached returns the names of the procedures, streams, resources,
// shards, forms and server events of no tree, sorted: the expression
// tables are left out.
func (s *treeSet) unattached() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var names []string
	for it, m := range s.items {
		if it.kind != scriptKind && m.tree == nil {
			names = append(names, it.name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}
