package view

import "github.com/yspoof/templstack/ui"

// The handles of the ZeroHandles case left at their zero values, as an
// options field a caller leaves out holds them.
var (
	noSignups ui.Form[Signup]
	noShard   ui.Shard0
	noRename  ui.Proc1[string, string]
	noQuote   ui.Resource0[int]
)
