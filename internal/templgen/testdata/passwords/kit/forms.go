package kit

import "github.com/yspoof/templstack/ui"

// Card is an input type of this package whose password inputs another
// package's templates write: their generated code names it through an
// import of its own.
type Card struct{ Number, Pin string }

// cardCode is unexported: no other package's generated code can name it.
type cardCode struct{ Code string }

var (
	CardForm = ui.NewForm("kit.card", func(*ui.Cx, Card) error { return nil })
	CodeForm = ui.NewForm("kit.code", func(*ui.Cx, cardCode) error { return nil })
)
