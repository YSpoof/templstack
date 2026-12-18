// Package kit holds components that pages of another package of the
// module call: one for ui.NotFound, two marked //templstack:server, one
// placing a shard whose options cannot be read.
package kit

import "github.com/yspoof/templstack/ui"

// spread is a shard whose options are spread.
var spread = ui.NewShard0("kit.spread", Later, spreadOptions...)

var spreadOptions = []ui.ShardOption{ui.Live()}
