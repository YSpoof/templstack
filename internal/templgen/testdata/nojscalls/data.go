// Package nojscalls has csr=false pages whose components and attributes
// reach them through a call the check does not look into, one per file.
package nojscalls

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

var banner = Clicker()

// Wrap is a component written in Go that renders the component it holds.
type Wrap struct{ Body templ.Component }

// Render renders the body.
func (w Wrap) Render(ctx context.Context, out io.Writer) error { return w.Body.Render(ctx, out) }

func render(ctx context.Context, w io.Writer) error { return banner.Render(ctx, w) }

// held are attributes of a type of the package.
type held struct{ attrs templ.Attributer }

// Items gives the attributes it holds.
func (h held) Items() []templ.KeyValue[string, any] { return h.attrs.Items() }

func custom() held { return held{templ.Attributes{"data-x": "1"}} }

var extra templ.Attributer = templ.Attributes{"data-y": "2"}
