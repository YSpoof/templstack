// Package caller creates a procedure through late: its creating code
// belongs to both packages.
package caller

import "github.com/yspoof/templstack/ui/internal/mwtest/late"

func init() { late.Create("mw.late.both") }
