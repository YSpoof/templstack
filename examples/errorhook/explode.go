package main

import "github.com/yspoof/templstack/ui"

// explode is a procedure that panics: the call answers 500 without detail,
// explode.Failed() shows "status 500", and the hook gets the panic's value.
var explode = ui.NewProc0("errorhook.explode", func(cx *ui.Cx) bool {
	panic("the counter went below zero")
})
