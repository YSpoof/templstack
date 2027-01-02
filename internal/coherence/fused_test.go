package coherence

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// fusedChild marks the run of TestFused that a GOAMD64=v3 build makes.
const fusedChild = "TEMPLSTACK_FUSED_CHILD"

// fusedCases are the float cases whose products stand in a called
// function: the generator cannot wrap them, so the source must. Built with
// GOAMD64=v3, where Go fuses a product with an addition it is not kept
// from, each must still agree with JavaScript.
var fusedCases = []string{"pkgFloatConversion", "pkgNamedFloat", "pkgFloatAssign"}

// TestFused builds the float cases' Go side again with GOAMD64=v3 and
// compares it with JavaScript. The harness runs with GOAMD64=v1, where
// nothing fuses, so it cannot see a missing conversion. A negative
// control, an unwrapped a*b + c, must differ from JavaScript in that build,
// or the run proves nothing. It skips where v3 code cannot run.
func TestFused(t *testing.T) {
	if os.Getenv(fusedChild) == "1" {
		fusedRun(t)
		return
	}
	if testing.Short() {
		t.Skip("builds the package again with GOAMD64=v3; skipped with -short")
	}
	if missing := missingV3(); missing != "" {
		t.Skip("cannot run GOAMD64=v3 code here: " + missing)
	}
	// The child compiles the standard library again, which takes as long as
	// a loaded machine gives it: five minutes were not enough on one. Its
	// limit is this test's own, less the time to report what the child wrote:
	// thirty seconds, or a quarter of what is left when that is less.
	ctx := t.Context()
	if deadline, ok := t.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, deadline.Add(-min(30*time.Second, time.Until(deadline)/4)))
		defer cancel()
	}
	// Few parallel compilations: the first run builds the standard
	// library again for v3, under the memory cap of scripts/test.sh.
	command := exec.CommandContext(ctx, "go", "test", "-p", "2", "-count=1", "-run", "^TestFused$", "-v", ".")
	command.Env = append(os.Environ(), "GOAMD64=v3", fusedChild+"=1")
	// The compilers a stopped `go test` leaves behind hold its output open.
	command.WaitDelay = 5 * time.Second
	out, err := command.CombinedOutput()
	if bytes.Contains(out, []byte("microarchitecture support")) {
		// Go's start-up check refused the v3 build: a feature is hidden,
		// as a virtual machine may do, though the flags list it.
		t.Skip("cannot run GOAMD64=v3 code here: " + strings.TrimSpace(string(out)))
	}
	if ctx.Err() != nil {
		t.Fatalf("this test's time limit ended the GOAMD64=v3 run before it was done: %v\n%s", err, out)
	}
	if err != nil {
		t.Fatalf("the GOAMD64=v3 run failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--- PASS: TestFused") {
		t.Fatalf("the GOAMD64=v3 run did not pass TestFused:\n%s", out)
	}
	t.Logf("GOAMD64=v3 run:\n%s", out)
}

// fusedRun is the GOAMD64=v3 side.
func fusedRun(t *testing.T) {
	if got := mulAdd(0.1, 10, -1); got == 0 {
		t.Fatal("a*b + c with 0.1, 10, -1 gives 0, as JavaScript does: this build does not fuse, so it proves nothing")
	} else {
		t.Logf("negative control: unwrapped a*b + c gives %g, JavaScript 0", got)
	}
	jobs, failures, err := loadJobs(translate, func(key string) bool { return slices.Contains(fusedCases, key) })
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != len(fusedCases) {
		t.Fatalf("found %d of the %d cases", len(jobs), len(fusedCases))
	}
	reports, err := check(t.Context(), jobs)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range append(failures, reports...) {
		t.Error(f)
	}
}

// mulAdd is the negative control. It is not inlined, so its operands are
// not constants the compiler could fold.
//
//go:noinline
func mulAdd(a, b, c float64) float64 { return a*b + c }

// missingV3 names what keeps GOAMD64=v3 code from running on this machine,
// or returns "".
func missingV3() string {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return "not amd64 Linux"
	}
	info, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return err.Error()
	}
	var flags []string
	for line := range strings.Lines(string(info)) {
		if name, value, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(name) == "flags" {
			flags = strings.Fields(value)
			break
		}
	}
	// What Go's start-up check of a v3 build needs (runtime/asm_amd64.s),
	// as Linux names it: lzcnt is listed as abm, and Linux lists no
	// osxsave, but lists avx only when the system saves its state (xsave).
	// The v2 features come with v3 processors; the child's own check
	// covers what a flag does not show.
	var missing []string
	for _, feature := range []string{"fma", "avx2", "bmi1", "bmi2", "avx", "f16c", "movbe", "xsave"} {
		if !slices.Contains(flags, feature) {
			missing = append(missing, feature)
		}
	}
	if !slices.Contains(flags, "abm") && !slices.Contains(flags, "lzcnt") {
		missing = append(missing, "lzcnt")
	}
	if len(missing) > 0 {
		return "the processor lacks " + strings.Join(missing, ", ")
	}
	return ""
}
