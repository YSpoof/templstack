package main

import (
	"context"
	"io"
	"net/http"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// tinyMain is the application of TestDevLoop: it renders its template once,
// reports its process id, the development variable and the page on standard
// output, and then waits. go:embed makes a build fail that no type check of
// generate sees, when its file is missing.
const tinyMain = `package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"
)

func main() {
	var page bytes.Buffer
	if err := Hello().Render(context.Background(), &page); err != nil {
		panic(err)
	}
	fmt.Printf("started pid=%d dev=%s page=%s\n", os.Getpid(), os.Getenv("TEMPLSTACK_DEV"), page.String())
	time.Sleep(time.Hour)
}
`

func tinyTemplate(body string) string {
	return "package main\n\ntempl Hello() {\n\t<p>" + body + "</p>\n}\n"
}

var startedLine = regexp.MustCompile(`started pid=(\d+) dev=(\S*) page=(.*)`)

// started returns the process id, the development variable and the page of
// the last "started" line of the application's output, and how many lines
// there are.
func started(out string) (pid int, dev, page string, n int) {
	all := startedLine.FindAllStringSubmatch(out, -1)
	if len(all) == 0 {
		return 0, "", "", 0
	}
	last := all[len(all)-1]
	pid, _ = strconv.Atoi(last[1])
	return pid, last[2], last[3], len(all)
}

// alive reports whether the process pid exists.
func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// within polls check until it holds or the deadline passes; it sleeps in
// steps of the loop's debounce.
func within(d time.Duration, check func() bool) bool {
	for deadline := time.Now().Add(d); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if check() {
			return true
		}
	}
	return check()
}

// listenMain is an application that listens on a port the operating system
// chooses, answers GET /ping with its page, and reports its process id, its
// arguments, the development variable and the address on standard output.
const listenMain = `package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func main() {
	var page bytes.Buffer
	if err := Hello().Render(context.Background(), &page); err != nil {
		panic(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) { w.Write(page.Bytes()) })
	var args []string
	for _, a := range os.Args[1:] {
		args = append(args, strconv.Quote(a))
	}
	fmt.Printf("started pid=%d dev=%s addr=%s args=%s page=%s\n", os.Getpid(), os.Getenv("TEMPLSTACK_DEV"), ln.Addr(), strings.Join(args, ","), page.String())
	http.Serve(ln, nil)
}
`

// listenLine is the application's report; page is last, as it holds spaces.
var listenLine = regexp.MustCompile(`started pid=(\d+) dev=(\S*) addr=(\S+) args=(.*?) page=(.*)`)

// start is one "started" report of the application.
type start struct {
	pid             int
	dev, addr, args string
	page            string
	count           int // reports so far, this one included
}

func lastStart(out string) (s start) {
	all := listenLine.FindAllStringSubmatch(out, -1)
	if len(all) == 0 {
		return s
	}
	m := all[len(all)-1]
	s.pid, _ = strconv.Atoi(m[1])
	s.dev, s.addr, s.args, s.page, s.count = m[2], m[3], m[4], m[5], len(all)
	return s
}

// devRun is a templstack dev run in the background.
type devRun struct {
	t              *testing.T
	dir            string
	cancel         context.CancelFunc
	done           chan int // the command's exit status, then closed
	stdout, stderr syncBuffer
	pids           []int // every process the application had, to check them gone
}

// startDev starts `templstack dev args...` in dir; the cleanup stops it and kills
// only the recorded process ids that are still there.
func startDev(t *testing.T, dir string, args ...string) *devRun {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	d := &devRun{t: t, dir: dir, cancel: cancel, done: make(chan int, 1)}
	go func() {
		d.done <- run(ctx, append([]string{"dev"}, args...), dir, &d.stdout, &d.stderr)
		close(d.done) // the cleanup does not wait when the test took the status
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-d.done:
		case <-time.After(30 * time.Second):
		}
		for _, pid := range d.pids {
			if alive(pid) {
				syscall.Kill(pid, syscall.SIGKILL) // a recorded pid, never a name
			}
		}
	})
	return d
}

// waitFor polls check, bounded, and fails the test with both outputs when it
// does not hold.
func (d *devRun) waitFor(what string, check func() bool) {
	d.t.Helper()
	const wait = 90 * time.Second // a build under the test cap is slow
	if !within(wait, check) {
		d.t.Fatalf("%s: not within %v\nstdout:\n%s\nstderr:\n%s", what, wait, d.stdout.String(), d.stderr.String())
	}
}

// record notes pid, a process the application reported, for the cleanup.
func (d *devRun) record(pid int) {
	if pid != 0 && !slices.Contains(d.pids, pid) {
		d.pids = append(d.pids, pid)
	}
}

// page waits for the application to report page, records its process id and
// returns the report.
func (d *devRun) page(want string) start {
	d.t.Helper()
	d.waitFor("the application reports "+want, func() bool {
		s := lastStart(d.stdout.String())
		d.record(s.pid)
		return s.page == want
	})
	return lastStart(d.stdout.String())
}

// get fetches /ping from the application at addr.
func get(addr string) (string, error) {
	client := http.Client{Timeout: 5 * time.Second}
	res, err := client.Get("http://" + addr + "/ping")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	return string(body), err
}

// waitGone waits, bounded, until the process pid does not exist.
func waitGone(t *testing.T, d *devRun, pid int) {
	t.Helper()
	d.waitFor("process "+strconv.Itoa(pid)+" is gone", func() bool { return !alive(pid) })
}

// runCapped runs cmd and waits at most d.
func runCapped(cmd *exec.Cmd, d time.Duration) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	result := make(chan error, 1)
	go func() { result <- cmd.Wait() }()
	select {
	case err := <-result:
		return err
	case <-time.After(d):
		cmd.Process.Kill() // the process this test started
		<-result
		return context.DeadlineExceeded
	}
}
