// Package plain is a csr=false page under feed's bare layout that writes
// the same RSS document.
package plain

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/handlertest/testdata/barefeed/feed"
)

//templstack:page csr=false
func Index() templ.Component { return templ.Raw(feed.RSS) }
