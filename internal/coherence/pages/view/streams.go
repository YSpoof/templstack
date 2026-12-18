package view

import (
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// Ticks sends n numbers, one by one.
var Ticks = ui.NewStream1("pages.ticks", func(cx *ui.Cx, n int, send func(string) error) error {
	for i := range n {
		if err := send(strconv.Itoa(i)); err != nil {
			return err
		}
	}
	return nil
})
