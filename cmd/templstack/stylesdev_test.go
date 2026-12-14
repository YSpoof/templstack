package main

import (
	"slices"
	"strings"
	"testing"
)

// stylesMain is the application of TestDevStylesheetEdited, the root of a
// route tree: it renders the stylesheet link, fetches the stylesheet from
// ui.Assets, reports both on one line and waits.
const stylesMain = `package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"github.com/yspoof/templstack/ui"
)

func main() {
	var link bytes.Buffer
	if err := ui.Styles().Render(context.Background(), &link); err != nil {
		panic(err)
	}
	css := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/_templstack/styles.css", nil)
	r.Host = "localhost" // development mode serves local names only
	ui.Assets().ServeHTTP(css, r)
	fmt.Printf("started pid=%d dev=%s page=%s %s\n", os.Getpid(), os.Getenv("TEMPLSTACK_DEV"), link.String(), strings.ReplaceAll(css.Body.String(), "\n", " "))
	time.Sleep(time.Hour)
}
`

const stylesApp = "package main\n\n//templstack:layout\ntempl Layout() {\n\t{ children... }\n}\n\n//templstack:page\ntempl Home() {\n\t<p class=\"text-red-500\">home</p>\n}\n"

// TestDevStylesheetEdited: under templstack dev, an edit of styles/app.css
// builds the stylesheet again and restarts the application, which serves
// the new stylesheet under the same development link.
func TestDevStylesheetEdited(t *testing.T) {
	useFake(t)
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{"main.go": stylesMain, "app.templ": stylesApp, "styles/app.css": entryCSS + "/* v1 */\n"})
	d := startDev(t, dir)
	const link = `<link rel="stylesheet" href="/_templstack/styles.css">`
	report := func(version string) func() bool {
		return func() bool {
			pid, dev, page, _ := started(d.stdout.String())
			if pid != 0 && !slices.Contains(d.pids, pid) {
				d.pids = append(d.pids, pid)
			}
			return dev == "1" && strings.HasPrefix(page, link+" ") && strings.Contains(page, ".text-red-500{}/* "+version+" */")
		}
	}
	d.waitFor("the first build serves v1", report("v1"))
	first, _, _, _ := started(d.stdout.String())
	writeFiles(t, dir, map[string]string{"styles/app.css": entryCSS + "/* v2 */\n"})
	d.waitFor("the edit serves v2", report("v2"))
	if second, _, _, _ := started(d.stdout.String()); second == first {
		t.Errorf("the application was not restarted (pid %d)", first)
	}
	if strings.Contains(d.stderr.String(), "failed") {
		t.Errorf("standard error:\n%s", d.stderr.String())
	}
}
