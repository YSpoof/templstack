// Package refused has one csr=false page per construct that needs the
// browser runtime, each in its own file.
package refused

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// Row is a row of a list.
type Row struct{ Key, Name string }

// Person is a form's value.
type Person struct{ Name string }

var plain = ui.NewShard0("refused.plain", Later)

var liveShard = ui.NewShard0("refused.live", Later, ui.Live())

var everyShard = ui.NewShard0("refused.every", Later, ui.Every(2*time.Second))

var debounceShard = ui.NewShard0("refused.debounce", Later, ui.Debounce(300*time.Millisecond))

var save = ui.NewProc0("refused.save", func(cx *ui.Cx) string { return "saved" })
