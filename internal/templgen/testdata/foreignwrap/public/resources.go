package public

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/templgen/testdata/foreignwrap/admin/kit"
	"github.com/yspoof/templstack/ui"
)

// secrets returns admin's kit.Secret as a value.
var secrets = ui.NewResource0("public.secrets", func(*ui.Cx) (templ.Component, error) { return kit.Secret(), nil })
