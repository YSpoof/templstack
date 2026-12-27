package fixture

import (
	"errors"
	"mime/multipart"

	"github.com/yspoof/templstack/ui"
	templstackui "github.com/yspoof/templstack/ui/gen"
)

// ValuesInput is what the form Values sends: Secret, which its option
// Sensitive names, and a row's Pin, registered as a password input as
// generated code does, which no answer gives back, and Raw, which stands
// for a password input of raw HTML: only the browser that shows it knows it
// is one.
type ValuesInput struct {
	Name, Secret, Raw string
	Items             []struct{ Title, Pin string }
	Avatar            *multipart.FileHeader
}

func init() {
	templstackui.RegisterPasswords(map[any][]string{(*ValuesInput)(nil): {"Items.0.Pin"}})
}

// Values refuses every submission but that of the name ok; the name again
// gets its input back as "shown", with a secret of the function's own.
var Values = ui.NewForm("fixture.values", func(_ *ui.Cx, in ValuesInput) error {
	switch in.Name {
	case "ok":
		return nil
	case "again":
		in.Name, in.Secret = "shown", "hunter2"
		return errors.Join(ui.Again(in), ui.Invalid("Name", "is taken"))
	}
	return ui.Invalid("Name", "is taken")
}, ui.Sensitive("Secret"))
