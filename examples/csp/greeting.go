package main

import "github.com/yspoof/templstack/ui"

// greeting is a deferred shard: the page asks for it once the runtime runs,
// which it only does when the policy lets the runtime run and fetch.
var greeting = ui.NewShard0("csp.greeting", Greeting)
