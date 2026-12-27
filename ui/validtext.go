package ui

import "github.com/yspoof/templstack/internal/render"

// ValidText returns s with each sequence of bytes that is not valid UTF-8
// replaced by the replacement character U+FFFD, as a browser decodes the
// bytes; valid text is returned as it is. Call it where text of unknown
// origin enters the application: a row another program wrote, a request
// header, a file name. A page, a shard, a procedure, a resource and a stream
// refuse a value that holds text that is not valid UTF-8, since the browser
// would compute with another text than the server.
//
//	agent := ui.ValidText(r.UserAgent())
func ValidText(s string) string { return render.ValidUTF8(s) }
