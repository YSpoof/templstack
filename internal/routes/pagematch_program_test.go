package routes_test

import (
	"bufio"
	"context"
	"fmt"
	"go/token"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/testscale"
)

// The trees of TestPageMatchAgreesWithTheHandler and the program that
// serves their handlers.

// literalOK reports whether a literal segment can name a directory or file
// of a route tree in this test: a Go identifier, since it is also a package
// name.
func literalOK(seg string) bool {
	return token.IsIdentifier(seg) && !token.IsKeyword(seg) && seg != "_"
}

// dotted matches a file name's segment with dots, such as about.v2: a file
// may carry it, a directory may not, as its name is a package name too.
var dotted = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*(\.[A-Za-z0-9]+)+$`)

// expressible reports whether a pattern can be a route of a generated tree.
// The literal segment a file gives, the last one before an optional {...},
// may have dots.
func expressible(pattern string) bool {
	if pattern == "/" || pattern == "/{...}" {
		return true
	}
	segs := strings.Split(pattern[1:], "/")
	file := len(segs) - 1
	if segs[file] == "{...}" {
		file--
	}
	for i, seg := range segs {
		switch {
		case seg == "{}", literalOK(seg), seg == "{...}" && i == len(segs)-1:
		case i == file && dotted.MatchString(seg):
		default:
			return false
		}
	}
	return true
}

// generateTree writes a route tree whose pages are the expressible patterns,
// with parameters of type typ, and the handler routes_templstack.go generated
// for it. Every page renders "page " and its pattern; the error page
// renders "not found". Literal segments are directories, except the last,
// which is a file; a parameter is a directory named zparam that declares
// the parameter p<position>, except the last, which is the parameter "last"
// of a page in zlast.go. A rest pattern, {...}, is the parameter "rest" of
// the page whose URL its other segments give.
func generateTree(t *testing.T, root, pkg string, patterns []string, typ string, slash bool) {
	t.Helper()
	src, err := writeTree(t, root, pkg, patterns, typ, slash)
	if err != nil {
		t.Fatalf("patterns %q (%s): %v", patterns, typ, err)
	}
	// The generator lists each endpoint of a ! entry that a page pattern
	// covers as never a page.
	for _, pattern := range patterns {
		if !strings.HasPrefix(pattern, "!") || !expressible(pattern[1:]) {
			continue
		}
		sample := strings.NewReplacer("{...}", "x", "{}", "x").Replace(pattern[1:])
		covered := slices.ContainsFunc(patterns, func(p string) bool { return !strings.HasPrefix(p, "!") && matchesPattern(p, sample) })
		if covered && !strings.Contains(string(src), strconv.Quote(pattern)) {
			t.Errorf("patterns %q (%s): the handler does not register %s", patterns, typ, pattern)
		}
	}
}

// writeTree writes the tree of generateTree and its handler, and returns
// the handler's source or the generator's error. slash puts
// //templstack:slash above the root's package clause.
func writeTree(t *testing.T, root, pkg string, patterns []string, typ string, slash bool) ([]byte, error) {
	t.Helper()
	write := func(rel, src string) {
		t.Helper()
		file := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(src), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	const imports = "import \"github.com/yspoof/templstack/internal/routes/testdata/templ\"\n\n"
	pages := 0
	// decl is the page function of a pattern.
	decl := func(params, pattern string) string {
		pages++
		return fmt.Sprintf("//templstack:page\nfunc P%d(%s) templ.Component { return templ.Text(%q) }\n", pages, params, "page "+pattern)
	}
	root1 := "package " + pkg + "\n\n" + imports +
		"//templstack:error\nfunc Missing(int) templ.Component { return templ.Text(\"not found\") }\n"
	for _, pattern := range patterns {
		handler := strings.HasPrefix(pattern, "!")
		pattern = strings.TrimPrefix(pattern, "!")
		if !expressible(pattern) {
			continue
		}
		decl := decl
		if handler {
			if pattern == "/" || pattern == "/{...}" {
				t.Fatalf("a ! entry for the root (%s) is not supported here", pattern)
			}
			decl = func(params, pattern string) string {
				pages++
				if params != "" {
					params = ", " + params
				}
				return fmt.Sprintf("//templstack:handler GET\nfunc H%d(w http.ResponseWriter, r *http.Request%s) { _, _ = io.WriteString(w, %q) }\n",
					pages, params, "handler "+pattern)
			}
		}
		if pattern == "/" {
			root1 += "\n" + decl("", pattern)
			continue
		}
		segs := strings.Split(pattern[1:], "/")
		rest := segs[len(segs)-1] == "{...}"
		if rest {
			segs = segs[:len(segs)-1]
		}
		if len(segs) == 0 {
			root1 += "\n" + decl("rest []string", pattern)
			continue
		}
		dir := ""
		for i, seg := range segs[:len(segs)-1] {
			if seg == "{}" {
				seg = "zparam"
				write(joinPath(dir, seg, "param.go"), fmt.Sprintf("package zparam\n\n//templstack:param p%d %s\n", i+1, typ))
			}
			dir = joinPath(dir, seg)
		}
		last := segs[len(segs)-1]
		pkgName, params, file := pkg, "", last+".go"
		if dir != "" {
			pkgName = filepath.Base(dir)
		}
		switch {
		case rest && last == "{}":
			write(joinPath(dir, "zparam", "param.go"), fmt.Sprintf("package zparam\n\n//templstack:param p%d %s\n", len(segs), typ))
			dir, pkgName, params, file = joinPath(dir, "zparam"), "zparam", "rest []string", "index.go"
		case rest:
			params = "rest []string"
		case last == "{}":
			params, file = "last "+typ, "zlast.go"
		}
		if handler {
			file = strings.Replace(file, "zlast.go", "zlasth.go", 1)
			write(joinPath(dir, file), "package "+pkgName+"\n\nimport (\n\t\"io\"\n\t\"net/http\"\n)\n\n"+decl(params, pattern))
			continue
		}
		write(joinPath(dir, file), "package "+pkgName+"\n\n"+imports+decl(params, pattern))
	}
	if slash {
		root1 = "//templstack:slash\n" + root1
	}
	write("app.go", root1)

	fset, dirs := loadTree(t, relative(t, root))
	config := standIn
	config.Fset = fset
	src, err := routes.Generate(config, dirs)
	if err != nil {
		return nil, err
	}
	write(routes.FileName, string(src))
	return src, nil
}

// joinPath joins slash-separated elements, skipping empty ones.
func joinPath(elems ...string) string {
	var kept []string
	for _, e := range elems {
		if e != "" {
			kept = append(kept, e)
		}
	}
	return strings.Join(kept, "/")
}

// relative returns dir relative to the working directory, as loadTree wants
// it to compute import paths.
func relative(t *testing.T, dir string) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(wd, dir)
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

// startProgram builds a program that serves the handlers of the trees under
// scratch, each for requests with its name as Host, and starts it. It
// returns the address. The program is stopped when the test ends.
func startProgram(t *testing.T, scratch string, hosts []string) string {
	t.Helper()
	var src strings.Builder
	src.WriteString("package main\n\nimport (\n\t\"fmt\"\n\t\"net\"\n\t\"net/http\"\n\n")
	base := module + filepath.ToSlash(relative(t, scratch))
	for _, h := range hosts {
		fmt.Fprintf(&src, "\t%s %q\n", h, base+"/"+h)
	}
	src.WriteString(")\n\nfunc main() {\n\thandlers := map[string]http.Handler{\n")
	for _, h := range hosts {
		fmt.Fprintf(&src, "\t\t%q: %s.Handler(),\n", h, h)
	}
	src.WriteString(`	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	fmt.Println(ln.Addr())
	http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h := handlers[r.Host]; h != nil {
			h.ServeHTTP(w, r)
			return
		}
		http.Error(w, "no handler for "+r.Host, http.StatusTeapot)
	}))
}
`)
	mainDir := filepath.Join(scratch, "main")
	if err := os.MkdirAll(mainDir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainDir, "main.go"), []byte(src.String()), 0o666); err != nil {
		t.Fatal(err)
	}

	// The build cache may be cold; the bound leaves the test script's cap
	// room for the run.
	ctx, cancel := context.WithTimeout(context.Background(), testscale.Limit(90*time.Second))
	defer cancel()
	bin := filepath.Join(scratch, "prog")
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, ".")
	build.Dir = mainDir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	prog := exec.Command(bin)
	stdout, err := prog.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	prog.Stderr = os.Stderr
	if err := prog.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = prog.Process.Kill()
		_ = prog.Wait()
	})
	addr := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(stdout).ReadString('\n')
		addr <- strings.TrimSpace(line)
	}()
	select {
	case a := <-addr:
		if a == "" {
			t.Fatal("the program printed no address")
		}
		return a
	case <-time.After(testscale.Limit(30 * time.Second)):
		t.Fatal("the program did not start")
		return ""
	}
}

// reply is what the handler answered.
type reply struct {
	status   int
	body     string
	location string
	answer   string
}

// ask sends GET path to the handler of host as a raw request line, and
// classifies the answer. A 308 to the other form of the path's address,
// with or without its final slash, is followed once: the answer is the one
// of the address in the tree's form.
func ask(t *testing.T, addr, host, target string) reply {
	t.Helper()
	r := askOnce(t, addr, host, target)
	if r.status != http.StatusPermanentRedirect {
		return r
	}
	if r.location == target || strings.TrimSuffix(r.location, "/") != strings.TrimSuffix(target, "/") {
		r.answer = fmt.Sprintf("308 to %q", r.location)
		return r
	}
	return askOnce(t, addr, host, r.location)
}

// askOnce sends GET path to the handler of host as a raw request line, and
// classifies the answer.
func askOnce(t *testing.T, addr, host, target string) reply {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, testscale.Limit(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(testscale.Limit(10 * time.Second)))
	if _, err := fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", target, host); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("GET %s on %s: %v", target, host, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	r := reply{status: resp.StatusCode, body: string(body), location: resp.Header.Get("Location")}
	switch {
	case r.status == 200 && strings.HasPrefix(r.body, "page "):
		r.answer = answerPage
	case r.status == 404 && (r.body == "not found" || r.body == "404 page not found\n"):
		r.answer = answerNotFound
	case r.status == 307:
		r.answer = answerRedirect
	case r.status == 400:
		r.answer = answerBadRequest
	case r.status == 200 && strings.HasPrefix(r.body, "handler "):
		r.answer = answerHandler
	default:
		r.answer = fmt.Sprintf("status %d %q", r.status, r.body)
	}
	return r
}
