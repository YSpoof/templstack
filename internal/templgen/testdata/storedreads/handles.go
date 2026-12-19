// Package storedreads has a handle for every way its declaration may be
// written, readable or not, and a page that uses each.
package storedreads

import "github.com/yspoof/templstack/rx"

func mk() rx.StoredHandle[string] { return rx.NewMemoryState("storedreads:call", "") }

func take(*rx.StoredHandle[string]) {}

type holder struct{ H rx.StoredHandle[string] }

var (
	// Plain is the one readable declaration.
	Plain = rx.NewMemoryState("storedreads:plain", "")
	// Built is the result of a function call, not of a constructor.
	Built = mk()
	// Copied is another handle's value.
	Copied = Plain
	// InInit is set by one assignment among the statements of func init.
	InInit rx.StoredHandle[string]
	// Nested is set by an assignment inside an if of func init.
	Nested rx.StoredHandle[string]
	// Twice is declared with a value and assigned again in func init.
	Twice = rx.NewMemoryState("storedreads:twice", "")
	// Addressed has its address handed to a function.
	Addressed = rx.NewMemoryState("storedreads:addressed", "")
	// Zero has no declaration but its type.
	Zero rx.StoredHandle[string]
	// Wrapped is the field of a package variable.
	Wrapped = holder{H: rx.NewMemoryState("storedreads:wrapped", "")}
	// Pair is the first of two handles one call makes.
	Pair, _ = pair()
)

func pair() (rx.StoredHandle[string], rx.StoredHandle[string]) {
	return rx.NewMemoryState("storedreads:pair", ""), rx.NewMemoryState("storedreads:pair2", "")
}

func get() rx.StoredHandle[string] { return Plain }

func init() {
	InInit = rx.NewMemoryState("storedreads:ininit", "")
	if later := false; later {
		Nested = rx.NewMemoryState("storedreads:nested", "")
	}
	Twice = rx.NewMemoryState("storedreads:twice2", "")
	take(&Addressed)
}
