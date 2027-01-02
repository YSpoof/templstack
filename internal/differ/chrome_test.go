package differ

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/chrometest"
)

// deadChromeEnv marks the child process whose test is to fail.
const deadChromeEnv = "DIFFER_DEAD_CHROME"

// A Chrome that dies while a page loads fails the test at once, with how it
// ended, not with a wait for the runtime that ran out. The stand-in answers
// the navigation and exits.
func TestOpenFailsWithADeadChrome(t *testing.T) {
	if os.Getenv(deadChromeEnv) != "" {
		standIn := filepath.Join(t.TempDir(), "chrome")
		script := "#!/bin/sh\nhead -c1 <&3 >/dev/null\nprintf '{\"id\":1,\"result\":{}}\\000' >&4\nexit 3\n"
		if err := os.WriteFile(standIn, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("CHROME", standIn)
		pipe, _ := chrometest.Start(t, time.Hour, nil)
		(&cdp{t: t, pipe: pipe}).open("http://stand-in.invalid/")
		return
	}
	child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestOpenFailsWithADeadChrome$")
	child.Env = append(os.Environ(), deadChromeEnv+"=1")
	out, err := child.CombinedOutput()
	if err == nil || !regexp.MustCompile(`open http://stand-in\.invalid/: .*Chrome: `).Match(out) {
		t.Errorf("%v: want a failure that says how Chrome ended:\n%s", err, out)
	}
}
