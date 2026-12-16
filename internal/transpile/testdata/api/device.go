package api

import (
	"time"

	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// DeviceCases are the expressions of the browser calls of package ui:
// CopyText, After, Vibrate and PostToWorker.
var DeviceCases = map[string]any{
	"copyIf": func() {
		if ui.CopyText(label.Get()) {
			flag.Set(true)
		} else {
			flag.Set(false)
		}
	},
	"copyStatement":  func() { ui.CopyText("x"); count.Set(1) },
	"exitFullscreen": func() { ui.ExitFullscreen() },
	"copyEffect":     func(v string) { ui.CopyText(v) },
	"afterRevert":    func() { flag.Set(true); ui.After(2500*time.Millisecond, func() { flag.Set(false) }) },
	"afterTwo": func(e rx.Event) {
		ui.After(time.Second, func() { count.Set(1) })
		ui.After(time.Hour, func() { label.Set(e.Key()) })
	},
	"afterEffect": func(v int) { ui.After(100*time.Millisecond, func() { count.Set(v) }) },
	"afterNested": func() {
		ui.After(time.Second, func() { ui.After(time.Second, func() { count.Set(1) }) })
	},
	"afterKeyed":       func() { flag.Set(true); ui.AfterKeyed("hold", 3*time.Second, func() { flag.Set(false) }) },
	"afterKeyedEffect": func(v int) { ui.AfterKeyed("a-b", time.Second, func() { count.Set(v) }) },
	"vibratePattern":   func() { ui.Vibrate(100*time.Millisecond, 50*time.Millisecond, 100*time.Millisecond) },
	"vibrateFlash":     func(f on.FlashMessage) { ui.Vibrate(20 * time.Millisecond); label.Set(f.Text) },
	"postMount":        func() { ui.PostToWorker("warm:" + label.Get()) },
	"copyThenCall":     func(e rx.Event) { e.PreventDefault(); flag.Set(ui.CopyText(e.Value())); count.Set(double.Call(1)) },
}
