package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/ui"
)

// pageSize is how many posts a page of the list shows.
const pageSize = 5

// maxPosts bounds the store: anyone who can load the page can call addPost,
// so a full store drops its oldest post.
const maxPosts = 100

// post is a post as the store keeps it. Note is for the staff only: it never
// leaves the server, because no resource returns a post.
type post struct {
	ID, Title, Body, Note string
}

// PostRow is a view type: what a row of the list shows. A resource read the
// browser follows carries its whole result in the page, every exported
// field, so a resource returns only what the page shows.
type PostRow struct {
	ID, Title string
}

// PostDetail is what the detail line shows.
type PostDetail struct {
	Title, Body string
}

// store holds the posts, newest first, and the id of the next post added:
// an id is never given twice, also after the oldest posts were dropped.
var store = struct {
	sync.Mutex
	posts []post
	next  int
}{posts: seed(), next: len(seed()) + 1}

func seed() []post {
	var out []post
	for i, word := range []string{"apple", "river", "garden", "violin", "harbor", "maple", "comet", "lantern", "meadow", "pepper", "orchard", "thunder"} {
		id := strconv.Itoa(12 - i)
		out = append(out, post{ID: id, Title: "Notes on " + word, Body: "A post about " + word + ".", Note: "staff only: " + word})
	}
	return out
}

// flaky counts the reads of the search "flaky", which fail every other
// time, so the page shows a failure and its retry.
var flaky atomic.Int64

// listPosts is the list: the posts whose title holds query, page by page.
// The page reads it in a block, so the browser follows it: a new search or
// page asks the server for that set only, 300 ms after the last keystroke.
// Its arguments are input, also on the first render: clamped here.
var listPosts = ui.NewResource2("posts.list", func(cx *ui.Cx, query string, page int) ([]PostRow, error) {
	if query == "flaky" && flaky.Add(1)%2 == 1 {
		return nil, errors.New("the flaky search failed, as it does every other time")
	}
	query = strings.ToLower(strings.TrimSpace(query))
	store.Lock()
	defer store.Unlock()
	var rows []PostRow
	for _, p := range store.posts {
		if strings.Contains(strings.ToLower(p.Title), query) {
			rows = append(rows, PostRow{ID: p.ID, Title: p.Title})
		}
	}
	from := (min(max(page, 1), 1000) - 1) * pageSize
	if from >= len(rows) {
		return []PostRow{}, nil
	}
	return rows[from:min(from+pageSize, len(rows))], nil
}, ui.Debounce(300*time.Millisecond))

// postDetail is one post's detail, read by a handler when a row's button is
// pressed: the handler waits for it.
var postDetail = ui.NewResource1("posts.detail", func(cx *ui.Cx, id string) (PostDetail, error) {
	store.Lock()
	defer store.Unlock()
	i := slices.IndexFunc(store.posts, func(p post) bool { return p.ID == id })
	if i < 0 {
		cx.Fail(404)
		return PostDetail{}, nil
	}
	return PostDetail{Title: store.posts[i].Title, Body: store.posts[i].Body}, nil
})

// countPosts is the number of posts. The page reads it once, in a {{ }}
// statement: the server alone reads it, so nothing of it travels.
var countPosts = ui.NewResource0("posts.count", func(cx *ui.Cx) (int, error) {
	store.Lock()
	defer store.Unlock()
	return len(store.posts), nil
})

// addPost adds a post at the top, dropping the oldest of a full store, and
// refreshes the list, which it declares with ui.Refreshes: the call carries
// the set of the list the page shows, and its answer the new rows, so the
// browser asks nothing more.
var addPost = ui.NewProc1("posts.add", func(cx *ui.Cx, title string) string {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 80 {
		return "a title has 1 to 80 characters"
	}
	store.Lock()
	id := strconv.Itoa(store.next)
	store.next++
	store.posts = slices.Insert(store.posts, 0, post{ID: id, Title: title, Body: fmt.Sprintf("Added as post %s.", id)})[:min(len(store.posts)+1, maxPosts)]
	store.Unlock()
	cx.Refresh(listPosts)
	return ""
}, ui.Refreshes(listPosts))
