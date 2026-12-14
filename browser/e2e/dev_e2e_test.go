//go:build e2e

package e2e_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// devPage is a page in development mode: its framework script carries
// data-templstack-dev with the identity of the build that rendered it, and the
// token every page announces.
func devPage(identity string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Dev</title>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="DEVTOKENDEVTOKENDEVTOKEN26" data-templstack-build="dev1" data-templstack-dev="` + identity + `"></script>` +
		`</head><body><h1>Dev</h1></body></html>`
}

// devServer serves the page and the event stream and records the order of
// the requests: "page" for each page load, "events" for each connection.
type devServer struct {
	sync.Mutex
	order []string
}

func (d *devServer) record(what string) int {
	d.Lock()
	defer d.Unlock()
	d.order = append(d.order, what)
	n := 0
	for _, w := range d.order {
		if w == what {
			n++
		}
	}
	return n
}

func (d *devServer) seen() []string {
	d.Lock()
	defer d.Unlock()
	return slices.Clone(d.order)
}

func (d *devServer) handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	// The first connection gets the identity "one" and is then closed, as when
	// the application stops. Every later one gets "two", the restarted build,
	// and stays open with comment lines.
	mux.HandleFunc(ui.AssetsPath+"dev/events", func(w http.ResponseWriter, r *http.Request) {
		n := d.record("events")
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		flusher := w.(http.Flusher)
		identity := "two"
		if n == 1 {
			identity = "one"
		}
		fmt.Fprintf(w, "retry: 300\n\ndata: %s\n\n", identity)
		flusher.Flush()
		if n == 1 {
			return
		}
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-tick.C:
				fmt.Fprint(w, ": ping\n\n")
				flusher.Flush()
			}
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		// The first page is rendered by build "one", every later one by "two",
		// the build the stream reports after its first connection.
		identity := "two"
		if d.record("page") == 1 {
			identity = "one"
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(devPage(identity)))
	})
	return mux
}

// TestDevReloadInTheBrowser checks the reload from the server's side: a
// reload started by a script keeps Chrome from ever dumping the page with
// --dump-dom, so Chrome runs headless without it, the test watches the
// requests, and then stops Chrome.
func TestDevReloadInTheBrowser(t *testing.T) {
	d := &devServer{}
	srv := httptest.NewServer(d.handler())
	defer srv.Close()
	defer srv.CloseClientConnections()

	profile, err := os.MkdirTemp("../testdata", "tmp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)

	command := exec.Command(chrome(t),
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox",
		"--user-data-dir="+profile, srv.URL+"/")
	// Its own process group, so stopping it stops its helper processes too.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		command.Wait()
	}()

	loads := func() int {
		n := 0
		for _, w := range d.seen() {
			if w == "page" {
				n++
			}
		}
		return n
	}
	deadline := time.Now().Add(30 * time.Second)
	for loads() < 2 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	// Long enough for a third load to show: several retry delays.
	time.Sleep(2 * time.Second)

	// Load, connect ("one"), reconnect after the drop ("two" differs: reload),
	// load again, connect ("two" is the first identity of this page: stay).
	want := []string{"page", "events", "events", "page", "events"}
	if got := d.seen(); !slices.Equal(got, want) {
		t.Errorf("requests %v, want %v", got, want)
	}
}
