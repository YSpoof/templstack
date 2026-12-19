package sharedstate

import "github.com/yspoof/templstack/rx"

// Silence is another constant than kit's of the same name: the view writes
// kit.Playing's initial from kit's.
const Silence = "silence"

// seen is a handle of the page's own package.
var seen = rx.NewSessionState("seen", false)
