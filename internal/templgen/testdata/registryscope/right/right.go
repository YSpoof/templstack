// Package right declares the procedure name scope.joined, which the package
// of the other side declares too; only the package main imports both.
package right

import "github.com/yspoof/templstack/ui"

var Joined = ui.NewProc0("scope.joined", func(cx *ui.Cx) int { return 1 })
