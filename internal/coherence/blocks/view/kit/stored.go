package kit

import "github.com/yspoof/templstack/rx"

// Playing is the track that plays, declared once: StoredRows uses it.
var Playing = rx.NewMemoryState("playing", "t7")
