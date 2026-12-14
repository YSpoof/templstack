// Package treetest holds the tests of route trees with registered trees:
// "the program has a tree" holds for the whole process, so they run in a
// test binary of their own, where package ui's tests stay a program
// without trees.
//
// web and lan are the roots of two trees, written as their generated
// handlers would be: web has the directory admin with middleware, attaches
// features/share at its root and features/ban at admin; lan has no
// middleware. components is a library of no tree that both roots import,
// desktopkit one that only web imports, and features/misc a package of no
// tree that nothing attaches.
package treetest

// Module and the import paths of the fixture packages.
const (
	Module     = "github.com/yspoof/templstack"
	Path       = Module + "/ui/internal/treetest"
	Components = Path + "/components"
	Desktopkit = Path + "/desktopkit"
	Share      = Path + "/features/share"
	Ban        = Path + "/features/ban"
)
