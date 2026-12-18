// Package k1 declares the procedure name scope.kit, as its sibling does.
package k1

import "github.com/yspoof/templstack/ui"

var Kit = ui.NewProc0("scope.kit", func(cx *ui.Cx) int { return 1 })
