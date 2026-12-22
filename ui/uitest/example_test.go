package uitest_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden"
	"github.com/yspoof/templstack/ui/uitest/internal/owned"
)

// The tests below are the snippets of docs/testing.md, docs/testingfeatures.md and docs/testingguards.md, which
func TestListPushed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := uitest.New(t, Handler())
		live := c.Live(c.Get("/"))
		ui.Invalidate(list) // what the code under test does
		if f := live.Next(); f.Kind != "refresh" || f.Name != "fixture.list" {
			t.Errorf("frame %+v", f)
		}
	})
}

func TestVisitsPushed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := uitest.New(t, Handler())
		live := c.Live(c.Get("/live"), uitest.Listening(visits))
		ui.Invalidate(visits) // what the code under test does
		if f := live.Next(); f.Kind != "resource" || f.Name != "fixture.visits" {
			t.Errorf("frame %+v", f)
		}
	})
}

func TestRefreshedPostsRide(t *testing.T) {
	c := uitest.New(t, Handler())
	a := c.ShowingResources(uitest.Shown(posts, 2)).Call(ride, "posts")
	if rows := uitest.Value[[]PostRow](a.Carried(posts, 2)); len(rows) != 2 {
		t.Errorf("rows %v", rows)
	}
}

// TestDocsSnippets keeps equal. They read as an application's tests: the
// handler and the declarations they use are those of the fixture.
var (
	Handler = fixture.App
	greet   = fixture.Greet
	signIn  = fixture.SignIn
	add     = fixture.Add
	list    = fixture.List
	ticks   = fixture.Ticks
	results = fixture.Results
	signUp  = fixture.SignUp
	dialog  = fixture.Dialog
	save    = fixture.Save
	posts   = fixture.Posts
	visits  = fixture.Visits
	ride    = fixture.Ride
)

// PostRow is the row type of the posts resource.
type PostRow = fixture.PostRow

func TestHome(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/")
	if page.Status != http.StatusOK || !strings.Contains(page.Clean(), `<p class="name">Ada</p>`) {
		t.Errorf("GET /: %d\n%s", page.Status, page.Clean())
	}
}

func TestSignIn(t *testing.T) {
	c := uitest.New(t, Handler())
	if !uitest.Value[bool](c.Call(signIn, "ana", "secret")) {
		t.Fatal("sign-in refused")
	}
	if page := c.Get("/members"); page.Status != http.StatusOK {
		t.Errorf("signed in: %d", page.Status)
	}
	stranger := uitest.New(t, Handler())
	if page := stranger.Get("/members"); page.Status != http.StatusSeeOther || page.Redirect() != "/signin" {
		t.Errorf("a stranger: %d %q", page.Status, page.Redirect())
	}
	if answer := stranger.Navigate("/members"); answer.Status != http.StatusNoContent || answer.Redirect() != "/signin" {
		t.Errorf("a stranger in place: %d %q", answer.Status, answer.Redirect())
	}
}

func TestSignUpLands(t *testing.T) {
	c := uitest.New(t, Handler())
	posted := c.Submit("/signup", signUp, url.Values{"Name": {"linus"}, "Age": {"42"}}, uitest.InPlace())
	page := c.Follow(posted)
	if page.Status != http.StatusOK || !strings.Contains(page.Clean(), "Saved") {
		t.Errorf("landing: %d\n%s", page.Status, page.Clean())
	}
}

func TestTheme(t *testing.T) {
	c := uitest.New(t, Handler())
	c.SetCookie("theme", "dark")
	c.Header.Set("Accept-Language", "pt-BR")
	if page := c.Get("/theme"); !strings.Contains(page.Clean(), `<p class="theme">dark</p>`) {
		t.Errorf("theme:\n%s", page.Clean())
	}
}

func TestMembers(t *testing.T) {
	c := uitest.New(t, Handler())
	uitest.Value[bool](c.Call(signIn, "ana", "secret"))
	for _, path := range []string{"/members", "/theme"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			if page := c.With(t).Get(path); page.Status != http.StatusOK {
				t.Errorf("%s: %d", path, page.Status)
			}
		})
	}
}

func TestStaleBuild(t *testing.T) {
	c := uitest.New(t, Handler())
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`["Ada"]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("X-Templstack-Page", "another build")
	if answer := c.Do(r); answer.Status != http.StatusPreconditionFailed {
		t.Errorf("a page of another build: %d", answer.Status)
	}
}

func TestGreet(t *testing.T) {
	c := uitest.New(t, Handler())
	if got := uitest.Value[string](c.Call(greet, "Ada")); got != "Hello, Ada, from the server." {
		t.Errorf("greet: %q", got)
	}
	answer := c.Call(add, "milk")
	if !answer.Refreshes(list) {
		t.Error("the list is not rendered again")
	}
	if events := answer.Emitted(); len(events) != 1 || events[0] != (uitest.Event{Name: "app:toast", Detail: "saved: milk"}) {
		t.Errorf("events: %v", events)
	}
}

func TestTicks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := uitest.New(t, Handler())
		values, failed := uitest.Frames[int](c.Stream(ticks, 3))
		if !slices.Equal(values, []int{1, 2, 3}) || failed {
			t.Errorf("ticks: %v, failed %v", values, failed)
		}
	})
}

func TestResults(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/")
	first := page.Shard(results, 1)
	if answer := c.Refresh(first, "gol", 5); answer.Clean() != `<ul class="results"><li>golang</li></ul>` {
		t.Errorf("results: %d %s", answer.Status, answer.Clean())
	}
}

func TestSignUp(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Submit("/signup", signUp, url.Values{"Name": {"linus"}, "Age": {"42"}})
	if answer.Status != http.StatusSeeOther || answer.Redirect() != "/welcome" {
		t.Errorf("success: %d %q", answer.Status, answer.Redirect())
	}
	if kind, text := answer.Flash(); kind != "success" || text != "Saved" {
		t.Errorf("flash: %q %q", kind, text)
	}
	if page := c.Get("/welcome"); !strings.Contains(page.Clean(), "Saved") {
		t.Errorf("welcome:\n%s", page.Clean())
	}
	if page := c.Submit("/signup", signUp, url.Values{"Name": {"linus"}, "Age": {"12"}}); page.Status != http.StatusUnprocessableEntity {
		t.Errorf("too young: %d", page.Status)
	}
	taken := c.Submit("/signup", signUp, url.Values{"Name": {"ada"}, "Age": {"42"}}, uitest.InPlace())
	if errs := taken.FormErrors(); errs[""] != "This name is taken: try another." {
		t.Errorf("name taken: %d %v", taken.Status, errs)
	}
	noted := c.Submit("/signup", dialog, url.Values{"Note": {"call ana"}, "Keep": {"on"}}, uitest.InPlace())
	if stayed, keep := noted.Stayed(); !stayed || !keep {
		t.Errorf("stay: %d %v %v", noted.Status, stayed, keep)
	}
}

func TestPlainSignIn(t *testing.T) {
	c := uitest.NewPlain(t, ui.PlainHTTP(Handler(), "192.168.1.5:8080"), "192.168.1.5:8080")
	uitest.Value[bool](c.Call(signIn, "ana", "secret"))
	if c.Cookie("session") == "" {
		t.Error("the sign-in left no session")
	}
}

func TestAddInOneTrip(t *testing.T) {
	c := uitest.New(t, Handler())
	shown := c.Get("/").Shard(list, 1)
	answer := c.Showing(shown).Call(add, "milk")
	if r := answer.Rendered(shown); r == nil || !strings.Contains(r.Clean(), "<li>milk</li>") {
		t.Errorf("added: %d %q", answer.Status, answer.Body)
	}
}

func TestDataOfThePage(t *testing.T) {
	ui.ServerNavigation(false) // the page data request is off by default
	t.Cleanup(func() { ui.ServerNavigation(true) })
	c := uitest.New(t, Handler())
	if !c.HasView("/data") {
		t.Fatal("/data has no view: templstack generate -explain says why")
	}
	rows := uitest.Value[[]data.Row](c.PageData("/data", uitest.Read(data.Posts, 1)).Item(0))
	embedded, _ := uitest.Embedded[[]data.Row](c.Get("/data"), data.Posts, 1)
	if !reflect.DeepEqual(rows, embedded) {
		t.Errorf("data %v, embedded %v", rows, embedded)
	}
}

func TestForgedSave(t *testing.T) {
	c := uitest.New(t, Handler())
	emits := uitest.RecordEmits(t)
	evil := c.From("https://evil.example")
	if answer := evil.Call(save, "forged"); answer.Status != http.StatusForbidden || len(emits.Taken()) != 0 {
		t.Errorf("a call from another site: %d", answer.Status)
	}
	if page := evil.Get("/"); page.Status != http.StatusOK {
		t.Errorf("a link from another site: %d", page.Status)
	}
}

func TestViewOfThePage(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	c := uitest.New(t, Handler())
	a := c.ViewNavigate(c.Get("/data"), "/data", uitest.Read(data.Posts, 1))
	if !a.Viewed() || len(uitest.Value[[]data.Row](a.Item(0))) != 2 {
		t.Errorf("%d %v", a.Status, a.Header)
	}
	if a := c.ViewNavigate(c.Get("/signin"), "/data", uitest.Read(data.Posts, 1)); a.Viewed() {
		t.Error("another frame on screen gets the frame document")
	}
}

func TestNavigateFromThePage(t *testing.T) {
	c := uitest.New(t, Handler())
	a := c.NavigateFrom(c.Get("/signin"), "/data")
	if a.LoadsDocument() { // another head on screen: the runtime loads a document
		a = c.Get("/data")
	}
	if a.Status != http.StatusOK {
		t.Errorf("%d %v", a.Status, a.Header)
	}
}

func TestResourcesRefuseAnonymous(t *testing.T) {
	c := uitest.New(t, Handler()) // no cookie: an anonymous visitor
	// the resources meant for everyone:
	open := map[string]bool{"data.where": true, "fixture.mine": true, "fixture.visits": true}
	for _, r := range c.Resources() {
		a := c.ResourceByName(r.Name, r.ZeroArgs()...)
		if !open[r.Name] && a.Status == http.StatusOK {
			t.Errorf("%s (%v) answers an anonymous visitor", r.Name, r.Args)
		}
	}
}

func TestOwnerOnly(t *testing.T) {
	as := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(owned.WithViewer(r.Context(), name)))
			})
		}
	}
	c := uitest.New(t, owned.Handler())
	if a := c.PastGuards(as("bob")).Call(owned.Rename, "new"); a.Status != http.StatusNotFound {
		t.Errorf("bob renames: %d", a.Status) // the function's cx.Fail(404)
	}
	if a := c.PastGuards(as("ann")).Resource(owned.Note); a.Status != http.StatusOK {
		t.Errorf("ann, the owner: %d", a.Status)
	}
}

func TestSaveTellsPages(t *testing.T) {
	c := uitest.New(t, Handler())
	emits := uitest.RecordEmits(t)
	uitest.Value[bool](c.Call(save, "draft"))
	if got := emits.Taken(); len(got) != 1 || got[0].Name != "fixture:saved" || got[0].Detail != "draft" {
		t.Errorf("emitted %+v", got)
	}
}

func TestRefusedAnswersAsUnknown(t *testing.T) {
	c := uitest.New(t, hidden.Handler())
	refused, unknown := c.Get("/admin/posts/123"), c.Get("/admin/posts/123/x")
	if refused.Stable() != unknown.Stable() {
		t.Errorf("the refused page tells itself apart:\n%s\n----\n%s", refused.Stable(), unknown.Stable())
	}
}

// TestDocsSnippets: every Go snippet of docs/testing.md, docs/testingfeatures.md
// and docs/testingguards.md is a test of this file, so the guides' code runs.
func TestDocsSnippets(t *testing.T) {
	source, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"docs/testing.md", "docs/testingfeatures.md", "docs/testingguards.md"} {
		guide, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		snippets := regexp.MustCompile("(?s)```go\n(.*?)```").FindAllStringSubmatch(string(guide), -1)
		if len(snippets) < 3 {
			t.Fatalf("%d snippets in %s", len(snippets), path)
		}
		for _, s := range snippets {
			if !strings.Contains(string(source), s[1]) {
				t.Errorf("a snippet of %s is no test of example_test.go:\n%s", path, s[1])
			}
		}
	}
}

func TestExportTimesOutInABrowser(t *testing.T) {
	uitest.CapTimeLimits(t, 300*time.Millisecond)
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	// open srv.URL in a browser and click "Export": Failed() reads
	// "timeout" after 300 ms, not after the declared 3 minutes
}

func TestNoLongLimits(t *testing.T) {
	for _, l := range uitest.DeclaredTimeLimits() {
		if l.Limit > 5*time.Minute { // ui.NoLimit is negative: not here
			t.Errorf("%s %s waits %v", l.Kind, l.Name, l.Limit)
		}
	}
}

func TestMembership(t *testing.T) {
	ui.ServerNavigation(false) // view navigations are off by default
	t.Cleanup(func() { ui.ServerNavigation(true) })
	var handed *http.Request // the request membership handed on
	c := uitest.New(t, owned.Handler()).PastGuards(func(next http.Handler) http.Handler {
		return membership(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handed = r; next.ServeHTTP(w, r) }))
	})
	if a := c.Get("/note"); a.Status != http.StatusNotFound || handed != nil {
		t.Errorf("anonymous: %d", a.Status)
	}
	c.SetCookie("user", "ann")
	if a := c.Get("/"); a.Status != http.StatusOK || handed == nil || owned.Viewer(handed.Context()) != "ann" {
		t.Errorf("a document load: %d", a.Status)
	}
	if a := c.ViewNavigate(c.Get("/"), "/note", uitest.Read(owned.Note)); a.Viewed() {
		t.Error("a view navigation got the frame document, not the whole page")
	}
}

// membership is the middleware TestMembership tests: an anonymous visitor
// gets the error page 404, a view navigation the whole page, and the rest
// is handed on with the visitor as the viewer.
func membership(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := ui.Cookie(r.Context(), "user")
		if name == "" {
			ui.ErrorPage(w, r, http.StatusNotFound)
			return
		}
		if ui.IsViewNavigation(r) {
			ui.AnswerWithPage(r.Context())
		}
		next.ServeHTTP(w, r.WithContext(owned.WithViewer(r.Context(), name)))
	})
}
