// Package secret is behind admin's middleware: ui places its shard only in
// a render that ran that middleware, and a request for it runs it.
package secret

import "github.com/yspoof/templstack/ui"

// Secret is a shard of a guarded package.
var Secret = ui.NewShard1("shardforeign.secret", Note)
