// Package hook imports the root: the root importing it would be a cycle.
package hook

import "github.com/yspoof/templstack/internal/routes/testdata/golden/guardimports"

// Name is the root's.
const Name = guardimports.Name
