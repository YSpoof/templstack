package view

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

var (
	later  = ui.NewShard0("pages.later", Later)
	echoes = ui.NewShard2("pages.echoes", Echoes, ui.Live(), ui.Debounce(250*time.Millisecond))
)
