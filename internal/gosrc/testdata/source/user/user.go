// Package user imports the packages that TestSource checks again.
package user

import (
	"github.com/yspoof/templstack/internal/gosrc/testdata/source/bad"
	"github.com/yspoof/templstack/internal/gosrc/testdata/source/lib"
)

// Two is lib.Double(1).
var Two = lib.Double(1)

// F is bad.F.
var F = bad.F
