package realdoc

import "github.com/a-h/templ"

// Shell writes the document itself, which the default document refuses.
//
//templstack:page
func Shell() templ.Component {
	return text("<!DOCTYPE html><html><head><title>shell</title></head><body>shell</body></html>")
}
