// Package kit holds components that a csr=false page of another package
// calls: some need the runtime, one is written in Go.
package kit

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// Badge is a component written in Go.
func Badge() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<b>badge</b>")
		return err
	})
}
