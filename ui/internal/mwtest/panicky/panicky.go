// Package panicky is behind a middleware that panics: a read of its
// resource that rides in a mutation's answer is left out, and the
// mutation's answer stands.
package panicky

import "github.com/yspoof/templstack/ui"

// Boom is the resource behind the panicking middleware.
var Boom = ui.NewResource0("mw.panicky.boom", func(*ui.Cx) (int, error) { return 1, nil })
