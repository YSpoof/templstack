package view

import "github.com/yspoof/templstack/ui"

// panelShard is the shard whose handle the ShardHandles case holds.
var panelShard = ui.NewShard0("blocks.panel", ShardPanel)

// laterShard is set in init, as a shard whose component refers to it is.
var laterShard ui.Shard0

func init() { laterShard = ui.NewShard0("blocks.later", ShardPanel) }
