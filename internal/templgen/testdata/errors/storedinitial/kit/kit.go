// Package kit declares handles whose initial value a page's view cannot
// write: a function's result and a variable.
package kit

import (
	"strings"

	"github.com/yspoof/templstack/rx"
)

var base = "x"

// Started's initial is a call.
var Started = rx.NewMemoryState("storedinitial:started", strings.ToUpper("x"))

// Base's initial is a variable.
var Base = rx.NewLocalState("storedinitial:base", base)

// Fine's initial is a constant.
var Fine = rx.NewSessionState("storedinitial:fine", "x")
