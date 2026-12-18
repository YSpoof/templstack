package posts

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// PostView is a post of the example as the pages show it.
type PostView struct {
	ID    int
	Title string
}

// all are the posts of the example.
func all() []PostView { return []PostView{{1, "Signals"}, {2, "Shards"}, {3, "Routes"}} }

// list is the posts, for /posts.
var list = ui.NewResource0("posts.list", func(cx *ui.Cx) ([]PostView, error) {
	return all(), nil
})

// count is how many posts there are, for /posts/summary.
var count = ui.NewResource0("posts.count", func(cx *ui.Cx) (int, error) {
	return len(all()), nil
})

// title is the title of the post id. A post that does not exist fails with
// 404, which renders the error page of the posts.
var title = ui.NewResource1("posts.title", func(cx *ui.Cx, id int) (string, error) {
	for _, p := range all() {
		if p.ID == id {
			return p.Title, nil
		}
	}
	cx.Fail(http.StatusNotFound)
	return "", nil
})
