//go:build e2e

package e2e_test

import (
	"bufio"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/chrometest"
)

// headedInput sends the X server of DISPLAY the input its lines name, as a
// mouse and a keyboard would, and answers each with a line.
const headedInput = `
import ctypes, sys
X, T = ctypes.CDLL("libX11.so.6"), ctypes.CDLL("libXtst.so.6")
X.XOpenDisplay.restype = ctypes.c_void_p
X.XStringToKeysym.restype = ctypes.c_ulong
display = ctypes.c_void_p(X.XOpenDisplay(None))
for line in sys.stdin:
    what, *args = line.split()
    if what == "move":
        T.XTestFakeMotionEvent(display, -1, int(args[0]), int(args[1]), 0)
    elif what == "button":
        T.XTestFakeButtonEvent(display, 1, int(args[0]), 0)
    else:
        code = X.XKeysymToKeycode(display, ctypes.c_ulong(X.XStringToKeysym(args[0].encode())))
        for down in (1, 0): T.XTestFakeKeyEvent(display, code, down, 0)
    X.XSync(display, 0)
    print("sent", flush=True)
`

// headed has the test's Chrome show its window on an X server of its own,
// not on the user's screen, and returns what sends that server input.
func headed(t *testing.T) (send func(line string)) {
	t.Helper()
	number, tell, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	server := exec.Command("Xvfb", "-displayfd", "3", "-screen", "0", "1000x800x24", "-nolisten", "tcp")
	server.ExtraFiles = []*os.File{tell}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Process.Kill(); server.Wait() })
	tell.Close()
	name, err := bufio.NewReader(number).ReadString('\n')
	if err != nil {
		t.Fatalf("Xvfb: %v", err)
	}
	display := ":" + strings.TrimSpace(name)

	wrapper := filepath.Join(t.TempDir(), "chrome")
	script := fmt.Sprintf(`#!/bin/sh
for arg; do
	shift
	[ "$arg" = --headless=new ] || set -- "$@" "$arg"
done
DISPLAY=%s exec '%s' --ozone-platform=x11 --window-position=0,0 --window-size=900,760 --password-store=basic "$@"
`, display, chrometest.Path(t))
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHROME", wrapper)

	input := exec.Command("python3", "-I", "-c", headedInput)
	input.Env = append(os.Environ(), "DISPLAY="+display)
	input.Stderr = os.Stderr
	in, _ := input.StdinPipe()
	out, _ := input.StdoutPipe()
	if err := input.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); input.Wait() })
	sent := bufio.NewReader(out)
	return func(line string) {
		t.Helper()
		io.WriteString(in, line+"\n")
		if _, err := sent.ReadString('\n'); err != nil {
			t.Fatalf("input %s: %v", line, err)
		}
	}
}

// TestSelectClosedByAKeyInAHeadedBrowser: a click opens a select's list and a
// key closes it with nothing chosen. A headed Chrome tells the page no
// pointerup when the button goes up with the list open; the move it reports as the list closes ends the press, so
// the next answer is applied at once. It needs Xvfb, Python 3 and libXtst,
// and runs only when asked to:
//
//	TEMPLSTACK_HEADED=1 scripts/e2e.sh -run TestSelectClosedByAKeyInAHeadedBrowser -v
func TestSelectClosedByAKeyInAHeadedBrowser(t *testing.T) {
	if os.Getenv("TEMPLSTACK_HEADED") == "" {
		t.Skip("set TEMPLSTACK_HEADED=1 to run a headed Chrome under Xvfb")
	}
	for _, key := range []string{"Escape", "Return"} {
		t.Run(key, func(t *testing.T) {
			send := headed(t)
			c, stop := openPress(t, "select", "", nil)
			defer stop()
			c.evaluate(`(() => {
				globalThis.e2eEvents = [];
				for (const type of ["pointerdown", "pointerup", "pointermove", "keydown", "click"]) document.addEventListener(type, (e) => e2eEvents.push(type + (e.buttons ?? "")), true);
			})()`)
			at := c.pressPoint()
			var origin pressPoint
			if err := json.Unmarshal([]byte(c.evaluate(`({ X: screenX + (outerWidth - innerWidth) / 2, Y: screenY + outerHeight - innerHeight })`)), &origin); err != nil {
				t.Fatal(err)
			}
			send(fmt.Sprintf("move %d %d", int(origin.X+at.X), int(origin.Y+at.Y)))
			send("button 1")
			c.until("the list open", `document.querySelector("#press").matches(":open")`)
			send("button 0")
			send("key " + key)
			c.until("the list closed", `!document.querySelector("#press").matches(":open")`)
			c.until("the move of the closing list", `e2eEvents.lastIndexOf("pointermove0") > e2eEvents.indexOf("pointerdown1")`)
			events := c.evaluate(`e2eEvents`)
			if strings.Contains(events, "pointerup") {
				t.Errorf("events %s: Chrome tells the release now", events)
			}
			t.Logf("events %s; the next answer applied %.0f ms after it came", events, c.answerAtOnce())
			c.noPressErrors()
		})
	}
}
