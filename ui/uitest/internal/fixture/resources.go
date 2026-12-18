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

// Ride refreshes the resources mode names (Posts for "posts", Visits for
// "visits", both for "both"), on top of that fails with 409 for "fail",
// redirects to /signin for "redirect" and refreshes the page for "page":
// a procedure whose answer carries the shown sets of the resources it
// declares, List besides. It returns mode.
var Ride = ui.NewProc1("fixture.ride", func(cx *ui.Cx, mode string) string {
	switch mode {
	case "posts":
		cx.Refresh(Posts)
	case "visits":
		cx.Refresh(Visits)
	case "both":
		cx.Refresh(Posts, Visits)
	case "fail":
		cx.Refresh(Posts)
		cx.Fail(http.StatusConflict)
	case "redirect":
		cx.Refresh(Posts)
		cx.Redirect("/signin")
	case "page":
		cx.Refresh(Posts)
		cx.RefreshPage()
	}
	return mode
}, ui.Refreshes(List, Posts, Visits))

// RideNote refreshes Posts and stays: a form whose submission in place
// carries the shown sets of Posts.
var RideNote = ui.NewForm("fixture.rideNote", func(cx *ui.Cx, in DialogInput) error {
	cx.Refresh(Posts)
	cx.Stay()
	return nil
}, ui.Refreshes(Posts))

// Visits is a live resource; its result is 0.
var Visits = ui.NewResource0("fixture.visits", func(cx *ui.Cx) (int, error) { return 0, nil }, ui.Live())

// Mine is a live resource scoped by the visitor's cookie acct: only
// ui.InvalidateFor with that account reaches its pages. Its result is the
// account.
var Mine = ui.NewResource0("fixture.mine", func(cx *ui.Cx) (string, error) {
	return ui.Cookie(cx.Context(), "acct"), nil
}, ui.Live(ui.Audience(func(ctx context.Context) string { return ui.Cookie(ctx, "acct") })))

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

// liveKey is the key of the expression table of the live page, as postsKey
// is of the posts page.
const liveKey = "5e5e0002"

func init() {
	gen.RegisterScript(liveKey, `[[(visits) => visits.get(), ["q"]], [(mine) => mine.get(), ["q"]]]`)
}

// livePage serves /live: Visits and Mine, each a consumer read as a
// reactive read is generated, so the page's table carries the generation of
// each live resource.
func livePage() http.Handler {
	page := ui.Page(func(r *http.Request) templ.Component {
		return templ.Join(ui.Scripts(), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := ref.TextRef(liveKey+".0", Visits.Get(ref.Consumed(ctx)), Visits).Render(ctx, w); err != nil {
				return err
			}
			return ref.TextRef(liveKey+".1", Mine.Get(ref.Consumed(ctx)), Mine).Render(ctx, w)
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
