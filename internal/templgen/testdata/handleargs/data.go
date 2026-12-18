// Package handleargs is a route tree whose pages pass the handles of a
// shard, a procedure, a form, a resource and an element reference to Go
// functions, and capture a function value in a handler.
package handleargs

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var panel = ui.NewShard0("handleargs.panel", Panel)

var save = ui.NewProc1("handleargs.save", func(cx *ui.Cx, n int) int { return n })

// JoinInput is what the form join sends.
type JoinInput struct{ Name string }

var join = ui.NewForm("handleargs.join", func(cx *ui.Cx, in JoinInput) error { return nil })

var count = ui.NewResource0("handleargs.count", func(cx *ui.Cx) (int, error) { return 1, nil })

func describeShard(s ui.Shard0) string            { return "shard" }
func describeProc(p ui.Proc1[int, int]) string    { return "procedure" }
func describeForm(f ui.Form[JoinInput]) string    { return "form" }
func describeResource(r ui.Resource0[int]) string { return "resource" }
func describeRef(r rx.ElementRef) string          { return "reference" }
