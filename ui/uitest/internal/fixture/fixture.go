// Package fixture is the route tree the tests of package uitest serve: one
// page, procedure, stream, shard, resource or form for each scenario of the
// test helpers. Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/fixture
package fixture

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yspoof/templstack/ui"
)

// App is the tree's handler with two handlers beside it that panic: /panic
// with "broken", /abort with http.ErrAbortHandler, the posts page and
// the live page, written in Go (resources.go), and /posts/both, PostsBoth.
func App() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/panic", func(http.ResponseWriter, *http.Request) { panic("broken") })
	mux.HandleFunc("/abort", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	mux.Handle("/posts", postsPage())
	mux.Handle("/live", livePage())
	mux.Handle("/posts/both", treePage(PostsBoth()))
	mux.Handle("/", Handler())
	return mux
}

// The shards of the home page.
var (
	Results = ui.NewShard2("fixture.results", results)
	Outer   = ui.NewShard0("fixture.outer", outer)
	Inner   = ui.NewShard0("fixture.inner", inner)
	Card    = ui.NewShard0("fixture.card", card)
	List    = ui.NewShard0("fixture.list", list, ui.Live())
)

// The shards of the steps page.
var (
	Stepper = ui.NewShard0("fixture.stepper", stepper)
	Pair    = ui.NewShard0("fixture.pair", pair)
)

// Clock is a restarting stream that counts the seconds, from 1, until its
// reader goes away: a stream that rides the live connection.
var Clock = ui.NewStream0("fixture.clock", func(cx *ui.Cx, send func(int) error) error {
	for i := 1; ; i++ {
		if err := send(i); err != nil {
			return nil
		}
		select {
		case <-cx.Done():
			return nil
		case <-time.After(time.Second):
		}
	}
}, ui.StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}, ui.Restart)

// Saved is the server event the home page listens to; Save emits it.
var Saved = ui.NewEvent("fixture:saved")

// Save emits Saved with text to every page that listens.
var Save = ui.NewProc1("fixture.save", func(cx *ui.Cx, text string) bool {
	ui.Emit(Saved, text)
	return true
})

// Secret is the shard of the members' page: it fails with 401 for a
// visitor who is not signed in.
var Secret = ui.NewShard0("fixture.secret", secret)

// words is what results searches.
var words = []string{"go", "gopher", "golang", "goroutine", "templ", "shard"}

// matches returns the first limit words that contain query.
func matches(query string, limit int) []string {
	var found []string
	for _, w := range words {
		if len(found) < limit && strings.Contains(w, query) {
			found = append(found, w)
		}
	}
	return found
}

// ID and Count are two named types of int.
type (
	ID    int
	Count int
)

// The procedures of the calls' tests: each returns what it receives, but
// Greet, which greets.
var (
	Greet  = ui.NewProc1("fixture.greet", func(cx *ui.Cx, name string) string { return "Hello, " + name + ", from the server." })
	Scale  = ui.NewProc1("fixture.scale", func(cx *ui.Cx, f float64) float64 { return f })
	Toggle = ui.NewProc1("fixture.toggle", func(cx *ui.Cx, id ID) ID { return id })
	Counts = ui.NewProc1("fixture.count", func(cx *ui.Cx, c Count) Count { return c })
	Origin = ui.NewProc0("fixture.origin", func(cx *ui.Cx) Point { return Point{X: 1, Y: 2} })
)

// Point is the result of Origin.
type Point struct{ X, Y int }

// listed holds the items Add added.
var listed struct {
	sync.Mutex
	items []string
}

func items() []string {
	listed.Lock()
	defer listed.Unlock()
	return slices.Clone(listed.items)
}

// Add adds item to the list, refreshes the shard List, which it declares,
// and emits app:toast with the detail "saved: ITEM". The item "" adds
// nothing and refreshes nothing.
var Add = ui.NewProc1("fixture.add", func(cx *ui.Cx, item string) bool {
	if item == "" {
		return false
	}
	listed.Lock()
	listed.items = append(listed.items, item)
	listed.Unlock()
	cx.Refresh(List)
	cx.Emit("app:toast", "saved: "+item)
	return true
}, ui.Refreshes(List))

// Note adds its Note to the list, refreshes List, which it declares, and
// stays.
var Note = ui.NewForm("fixture.note", func(cx *ui.Cx, in DialogInput) error {
	listed.Lock()
	listed.items = append(listed.items, in.Note)
	listed.Unlock()
	cx.Refresh(List)
	cx.Stay()
	return nil
}, ui.Refreshes(List))

// sessions maps a session's token to the name signed in.
var sessions sync.Map

// SignIn starts a session for name when password is "secret", and reports
// whether it did.
var SignIn = ui.NewProc2("fixture.signIn", func(cx *ui.Cx, name, password string) bool {
	if password != "secret" {
		return false
	}
	sessions.Store(ui.StartSession(cx, 0), name)
	return true
})

// SignOut ends the session and redirects to /.
var SignOut = ui.NewProc0("fixture.signOut", func(cx *ui.Cx) bool {
	sessions.Delete(ui.Session(cx))
	ui.EndSession(cx)
	cx.Redirect("/")
	return true
})

// whoIs returns the name signed in for the request of ctx, or "".
func whoIs(ctx context.Context) string {
	name, _ := sessions.Load(ui.Session(ctx))
	s, _ := name.(string)
	return s
}

// Ticks sends 1 to n, one a second.
var Ticks = ui.NewStream1("fixture.ticks", func(cx *ui.Cx, n int, send func(int) error) error {
	for i := 1; i <= n; i++ {
		select {
		case <-cx.Done():
			return cx.Err()
		case <-time.After(time.Second):
		}
		if err := send(i); err != nil {
			return err
		}
	}
	return nil
})

// Broken sends 1 and fails.
var Broken = ui.NewStream0("fixture.broken", func(cx *ui.Cx, send func(int) error) error {
	_ = send(1)
	return errors.New("broken")
})

// SignUpInput is what the form SignUp sends.
type SignUpInput struct {
	Name string
	Age  int
}

// SignUp refuses an age under 13 and the name ada; else it sets the flash
// success "Saved" and redirects to /welcome.
var SignUp = ui.NewForm("fixture.signUp", func(cx *ui.Cx, in SignUpInput) error {
	if in.Age < 13 {
		return ui.Invalid("Age", "must be 13 or older")
	}
	if in.Name == "ada" {
		return ui.Invalid("", "This name is taken: try another.")
	}
	ui.Flash(cx, "success", "Saved")
	cx.Redirect("/welcome")
	return nil
})

// DialogInput is what the form Dialog sends.
type DialogInput struct {
	Note string
	Keep bool
}

// lastNote is the Note of the last submission of Dialog.
var lastNote struct {
	sync.Mutex
	note string
}

// LastNote returns the Note of the last submission of Dialog.
func LastNote() string {
	lastNote.Lock()
	defer lastNote.Unlock()
	return lastNote.note
}

// Dialog records the note, sets the flash info "Noted" and stays, keeping
// the values when Keep is set.
var Dialog = ui.NewForm("fixture.dialog", func(cx *ui.Cx, in DialogInput) error {
	lastNote.Lock()
	lastNote.note = in.Note
	lastNote.Unlock()
	ui.Flash(cx, "info", "Noted")
	if in.Keep {
		cx.Stay(ui.KeepValues)
	} else {
		cx.Stay()
	}
	return nil
})

// OrderItem is a row of the form Order.
type OrderItem struct {
	Key         int
	Description string
}

// OrderInput is what the form Order sends: its rows, Items.0.Description
// and so on.
type OrderInput struct{ Items []OrderItem }

// lastItems are the rows of the last submission of Order.
var lastItems struct {
	sync.Mutex
	items []OrderItem
}

// LastItems returns the rows of the last submission of Order.
func LastItems() []OrderItem {
	lastItems.Lock()
	defer lastItems.Unlock()
	return lastItems.items
}

// Order records its rows; a row without a description is an error of that
// row's field, Items.N.Description; else it stays.
var Order = ui.NewForm("fixture.order", func(cx *ui.Cx, in OrderInput) error {
	lastItems.Lock()
	lastItems.items = in.Items
	lastItems.Unlock()
	var errs []error
	for i, it := range in.Items {
		if it.Description == "" {
			errs = append(errs, ui.Invalid("Items."+strconv.Itoa(i)+".Description", "is required"))
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	cx.Stay()
	return nil
})

// AvatarInput is what the form Avatar sends: a title, one file and several.
type AvatarInput struct {
	Title  string
	Avatar *multipart.FileHeader
	Photos []*multipart.FileHeader
}

// AvatarReceived is what the last submission of Avatar held: the title,
// the file's name, type and content, and the count of photos; Chosen is
// false when no file came for Avatar.
type AvatarReceived struct {
	Title               string
	Chosen              bool
	Name, Type, Content string
	Photos              int
}

var avatarReceived struct {
	sync.Mutex
	last AvatarReceived
}

// LastAvatar returns what the last submission of Avatar held.
func LastAvatar() AvatarReceived {
	avatarReceived.Lock()
	defer avatarReceived.Unlock()
	return avatarReceived.last
}

// Avatar records what it receives and redirects to /welcome.
var Avatar = ui.NewForm("fixture.avatar", func(cx *ui.Cx, in AvatarInput) error {
	got := AvatarReceived{Title: in.Title, Photos: len(in.Photos)}
	if in.Avatar != nil {
		f, err := in.Avatar.Open()
		if err != nil {
			return err
		}
		defer f.Close()
		content, err := io.ReadAll(f)
		if err != nil {
			return err
		}
		got = AvatarReceived{Title: in.Title, Chosen: true, Name: in.Avatar.Filename, Type: in.Avatar.Header.Get("Content-Type"), Content: string(content), Photos: len(in.Photos)}
	}
	avatarReceived.Lock()
	avatarReceived.last = got
	avatarReceived.Unlock()
	cx.Redirect("/welcome")
	return nil
})
