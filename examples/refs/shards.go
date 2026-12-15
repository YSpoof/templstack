package main

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// loader is the shard of the button that opens the dialog, notice the shard
// of the dialog, which the URL state of the page opens.
var (
	loader = ui.NewShard0("refs.loader", Loader)
	notice = ui.NewShard1("refs.notice", Notice)
)

// renders counts the renders of the loader. The count is the key of its
// button, so a render again puts a new button in the page.
var renders atomic.Int64
