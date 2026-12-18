// Package other declares a server event of another package.
package other

import "github.com/yspoof/templstack/ui"

// Elsewhere is a server event of another package.
var Elsewhere = ui.NewEvent("other:elsewhere")
