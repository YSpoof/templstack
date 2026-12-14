package main

import "github.com/yspoof/templstack/ui"

// card is a shard: the server renders it again whenever the name it takes
// changes. The counter inside it is state of the shard's instance, and the
// browser sends it back with each request, so it survives these renders.
var card = ui.NewShard1("shardstate.card", Card)
