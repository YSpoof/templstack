package templgen

import (
	"sync"

	"github.com/yspoof/templstack/internal/gosrc"
)

// A loader type-checks the imported packages of the checkout once, which takes
// most of the time of a small package's generation. The helpers that make a
// generator for each row of a table give it one of these loaders, so that the
// rows check rx, ui and the others once between them: one loader as New sets
// it up and one as NewRun does.
//
// A loader keeps what it imported by directory for the rest of the test binary.
// So these are only for packages in directories of their own, which
// os.MkdirTemp names and no later row writes again, and for committed packages,
// which no test changes: never for a fixed directory written with other
// content, and never to Provide a committed one. The shared loaders are also
// never for a module that selects other versions of the checkout's
// dependencies: the go command resolves them from the working directory, which
// tempModule changes, and a loader keeps the answer for later rows.
var (
	newLoader = sync.OnceValue(func() *gosrc.Loader { return New().loader })
	runLoader = sync.OnceValue(func() *gosrc.Loader { return NewRun().loader })
)

// sharedNew is New with the loader the generators of New share.
func sharedNew() *Generator {
	g := New()
	g.loader = newLoader()
	return g
}

// sharedRun is NewRun with the loader the generators of NewRun share.
func sharedRun() *Generator {
	g := NewRun()
	g.loader = runLoader()
	return g
}
