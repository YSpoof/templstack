package fixture

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// PostRow is what the posts page shows of a post: the view type of Posts.
type PostRow struct {
	ID    int
	Title string
}

// Posts is the resource of the posts page: the rows of page, two per page,
// from 1 to 3; page 0 fails with 404, and a negative page redirects to
// /signin.
var Posts = ui.NewResource1("fixture.posts", func(cx *ui.Cx, page int) ([]PostRow, error) {
	switch {
	case page < 0:
		cx.Redirect("/signin")
		return nil, nil
	case page == 0 || page > 3:
		cx.Fail(http.StatusNotFound)
		return nil, nil
	}
	return []PostRow{{ID: 2*page - 1, Title: "post " + strconv.Itoa(2*page-1)}, {ID: 2 * page, Title: "post " + strconv.Itoa(2*page)}}, nil
})

// RefreshPosts names Posts stale.
var RefreshPosts = ui.NewProc0("fixture.refreshPosts", func(cx *ui.Cx) bool {
	cx.Refresh(Posts)
	return true
})

// postsKey is the key of the posts page's expression table, which the
// generator writes for a templ file; this page is Go, so it registers its
// own: a text that reads Posts.
const postsKey = "5e5e0001"

func init() {
	gen.RegisterScript(postsKey, `[[(posts) => posts.get(1).length, ["q"]]]`)
}

// postsPage serves /posts?page=N in the tree: a text of the number of rows
// of page N, a consumer read whose marker captures Posts, as a reactive
// read is generated, or with server=1 the number alone, a read the server
// alone makes.
func postsPage() http.Handler {
	page := ui.Page(func(r *http.Request) templ.Component {
		n, _ := strconv.Atoi(r.URL.Query().Get("page"))
		follow := !r.URL.Query().Has("server")
		return templ.Join(ui.Scripts(), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if !follow {
				_, err := io.WriteString(w, strconv.Itoa(len(Posts.Get(ctx, n))))
				return err
			}
			// A reactive read, as generated code writes it.
			return ref.TextRef(postsKey+".0", len(Posts.Get(ref.Consumed(ctx), n)), Posts).Render(ctx, w)
		}))
	})
	return inTree(page)
}

// treePage serves c, after the framework's scripts, as a page of the tree.
func treePage(c templ.Component) http.Handler {
	return inTree(ui.Page(func(*http.Request) templ.Component { return templ.Join(ui.Scripts(), c) }))
}

// inTree serves page as a page of the tree.
func inTree(page http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w, r = gen.Install(w, r)
		page.ServeHTTP(w, gen.InTree(r, templstackTree))
	})
}
