package universal

import "github.com/yspoof/templstack/ui"

// inbox places Messages as a server island.
var inbox = ui.NewShard0("universal.inbox", Messages)
