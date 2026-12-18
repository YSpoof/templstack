// Package secret is behind guarded's middleware: ui places its shard only
// in a render that ran that middleware.
package secret

import "github.com/yspoof/templstack/ui"

// Secret is a shard of a guarded package.
var Secret = ui.NewShard1("pages.secret", Note)
