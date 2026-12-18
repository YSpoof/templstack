// Package feed has a bare layout, with no layout above it, that writes its
// children alone, and a page that writes an RSS document.
package feed

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// RSS is the document the pages of feed write.
const RSS = `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel><title>t</title></channel></rss>`

//templstack:layout bare
func Layout() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return templ.GetChildren(ctx).Render(ctx, w)
	})
}

//templstack:page
func Index() templ.Component { return templ.Raw(RSS) }
