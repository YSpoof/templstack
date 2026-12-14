// Package admin is a guarded directory: the tests register a chain for it.
// Its procedures and shards are created directly, through a wrapper of a
// package outside the tree, from a function literal, from a generic
// function, with a name that is not a literal, and through a function of
// admin/users, whose chain is the same.
package admin

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin/users"
	"github.com/yspoof/templstack/ui/internal/mwtest/public"
	"github.com/yspoof/templstack/ui/internal/mwtest/shared"
)

// user is the function of the procedures that return the user.
func user(cx *ui.Cx) string { return mwtest.User(cx.Context()) }

// generic creates a procedure that returns v.
func generic[T ui.Value](name string, v T) ui.Proc0[T] {
	return ui.NewProc0(name, func(*ui.Cx) T { return v })
}

const prefix = "mw.admin."

var suffix = "built"

var (
	Direct  = ui.NewProc0("mw.admin.direct", user)
	Wrapped = shared.Register("mw.admin.wrapped")
	Literal = func() ui.Proc0[string] { return ui.NewProc0("mw.admin.literal", user) }()
	Generic = generic("mw.admin.generic", 7)
	Built   = ui.NewProc0(prefix+suffix, user)
	Both    = users.Make("mw.admin.both")
	// Decoded takes an int, for a call whose body does not decode.
	Decoded = ui.NewProc1("mw.admin.decoded", func(cx *ui.Cx, n int) int { return n })

	// Stats renders the user of its request.
	Stats = ui.NewShard0("mw.admin.stats", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "stats of "+mwtest.User(ctx))
			return err
		})
	})
	// Feed streams the user of its request twice.
	Feed = ui.NewStream0("mw.admin.feed", func(cx *ui.Cx, send func(string) error) error {
		for range 2 {
			if err := send(mwtest.User(cx.Context())); err != nil {
				return err
			}
		}
		return nil
	})
	// Outer places Stats in its own content.
	Outer = ui.NewShard0("mw.admin.outer", func() templ.Component { return Stats.Component() })
)

// Late creates a procedure after the chain of admin was registered.
func Late() ui.Proc0[string] { return ui.NewProc0("mw.admin.late", user) }

// TwoChains creates a procedure through public, a package of another
// chain.
func TwoChains() { public.Create("mw.admin.twochains") }
