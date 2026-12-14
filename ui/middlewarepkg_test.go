package ui

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

func TestFuncPackage(t *testing.T) {
	for fn, want := range map[string]string{
		"main.init":                             "main",
		"main.main.func1":                       "main",
		"example.com/app/admin.init":            "example.com/app/admin",
		"example.com/app/admin.(*Store).Add":    "example.com/app/admin",
		"example.com/app/admin.Store.Get":       "example.com/app/admin",
		"example.com/app/admin.make[...]":       "example.com/app/admin",
		"example.com/app/admin.make[...].func1": "example.com/app/admin",
		"example.com/app/admin.(*T[...]).M":     "example.com/app/admin",
		"example.com/app/v1%2e2.F":              "example.com/app/v1.2",
		"gopkg.in/yaml%2ev3.Marshal":            "gopkg.in/yaml.v3",
		"runtime.doInit1":                       "runtime",
		"":                                      "",
	} {
		if got := funcPackage(fn); got != want {
			t.Errorf("funcPackage(%q) = %q, want %q", fn, got, want)
		}
	}
}

// genericCreator records the packages on its stack, from a generic
// instance, as a wrapper of a creation would.
func genericCreator[T any]() []string { return callerPackages() }

// uiPkg names this package as reflection does: a moved module fails here.
func TestUIPackagePath(t *testing.T) {
	if got := reflect.TypeFor[Cx]().PkgPath(); got != uiPkg {
		t.Errorf("uiPkg %q, package %q", uiPkg, got)
	}
}

func TestCallerPackages(t *testing.T) {
	pkgs := genericCreator[int]()
	if len(pkgs) == 0 || pkgs[0] != "github.com/yspoof/templstack/ui" {
		t.Errorf("packages %v, want ui first", pkgs)
	}
	var lit []string
	func() { lit = callerPackages() }()
	if len(lit) == 0 || lit[0] != "github.com/yspoof/templstack/ui" {
		t.Errorf("from a function literal: %v", lit)
	}
	// A deep stack is read whole.
	var deep func(n int) []string
	deep = func(n int) []string {
		if n == 0 {
			return callerPackages()
		}
		return deep(n - 1)
	}
	// testing.tRunner is at the bottom of the stack, below 200 frames.
	if got := deep(200); !slices.Contains(got, "testing") {
		t.Errorf("deep stack: %v", got)
	}
}

// A package without a chain takes that of the nearest registered package
// above it, by path segments: not that of a package whose path merely
// starts the same.
func TestChainOfTheNearestPackage(t *testing.T) {
	root := registerChain(nil, "example.com/nearest")
	admin := registerChain(root, "example.com/nearest/admin", func(h http.Handler) http.Handler { return h })
	guards.RLock()
	defer guards.RUnlock()
	for pkg, want := range map[string]*link.Middleware{
		"example.com/nearest":                root,
		"example.com/nearest/admin":          admin,
		"example.com/nearest/admin/audit":    admin,
		"example.com/nearest/admin/a/b":      admin,
		"example.com/nearest/administrators": root,
		"example.com/nearest/public":         root,
		"example.com/nearestother":           nil,
		"example.com":                        nil,
		"github.com/yspoof/templstack/ui":    nil,
	} {
		if got := chainFor(pkg); got != want {
			t.Errorf("chainFor(%q) = %v, want %v", pkg, got, want)
		}
	}
}
