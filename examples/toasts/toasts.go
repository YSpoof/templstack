package main

import (
	"strings"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Toast is one message of the stack.
type Toast struct {
	Kind, Text string
	Left       int // seconds it still shows
}

// maxToasts is the number of toasts shown at once: the stack renders that
// many slots, a list that grows in the browser has no form yet.
const maxToasts = 3

// firstToasts is the stack a render starts with: the flash of a redirect,
// which the runtime does not announce. It runs on the server only.
func firstToasts(kind, text string) []Toast {
	if text == "" {
		return nil
	}
	return []Toast{{Kind: kind, Text: text, Left: 5}}
}

// pushed adds t to the stack, dropping the oldest beyond maxToasts.
func pushed(ts []Toast, t Toast) []Toast {
	out := rx.Append(ts, t)
	if len(out) > maxToasts {
		return rx.Without(out, 0)
	}
	return out
}

// ticked counts each toast down by a second and drops those whose time is
// up.
func ticked(ts []Toast) []Toast {
	var kept []Toast
	for _, t := range ts {
		if t.Left > 1 {
			kept = rx.Append(kept, Toast{Kind: t.Kind, Text: t.Text, Left: t.Left - 1})
		}
	}
	return kept
}

// at returns the toast of slot i, or none.
func at(ts []Toast, i int) Toast {
	if i < len(ts) {
		return ts[i]
	}
	return Toast{}
}

// maxNote is the length of a note, in characters.
const maxNote = 40

// Note is what the note form sends.
type Note struct {
	Text string
}

// note stays on the page: its flash comes in place, for on.Flash.
var note = ui.NewForm("toasts.note", func(cx *ui.Cx, in Note) error {
	text := strings.TrimSpace(in.Text)
	if text == "" || len([]rune(text)) > maxNote {
		return ui.Invalid("Text", "is required, at most 40 characters")
	}
	ui.Flash(cx, "success", "Saved “"+text+"”.")
	cx.Stay()
	return nil
})

// Publish is what the publish form sends.
type Publish struct {
	Title string
}

// publish redirects to the page with a flash, which the destination's
// render shows from ui.Flashed.
var publish = ui.NewForm("toasts.publish", func(cx *ui.Cx, in Publish) error {
	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > maxNote {
		return ui.Invalid("Title", "is required, at most 40 characters")
	}
	ui.Flash(cx, "info", "Published “"+title+"”.")
	cx.Redirect("/")
	return nil
})

// broken always fails, for on.Failure.
var broken = ui.NewProc0("toasts.broken", func(cx *ui.Cx) bool {
	cx.Fail(503)
	return false
})
