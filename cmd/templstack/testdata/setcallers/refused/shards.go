package refused

import (
	"github.com/yspoof/templstack/cmd/templstack/testdata/setcallers/models"
	"github.com/yspoof/templstack/ui"
)

var (
	results = ui.NewShard1("setCallers.results", Results)
	dialogs = ui.NewShard1("setCallers.dialogs", models.Dialogs)
)
