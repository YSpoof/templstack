package testscale

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Unset and empty both read as the empty text: the factor is 1.
func TestFactorOfNothingIsOne(t *testing.T) {
	if got := factorOf(""); got != 1 {
		t.Errorf("factorOf(\"\") = %d, want 1", got)
	}
}

func TestFactorOfAnInteger(t *testing.T) {
	if got := factorOf("3"); got != 3 {
		t.Errorf("factorOf(\"3\") = %d, want 3", got)
	}
	if got := 10 * time.Second * factorOf("3"); got != 30*time.Second {
		t.Errorf("10s three times is %v", got)
	}
}

func TestFactorOfTheLargest(t *testing.T) {
	if got := factorOf("1000"); got != 1000 {
		t.Errorf("factorOf(\"1000\") = %d, want 1000", got)
	}
}

// A typo must not silently mean 1, and a factor above 1000 could turn a limit
// of an hour negative.
func TestFactorOfRefusesWhatIsNoFactor(t *testing.T) {
	for _, text := range []string{"0", "-1", "x", "1.5", "1001", "2562048"} {
		t.Run(text, func(t *testing.T) {
			defer func() {
				message, _ := recover().(string)
				if !strings.Contains(message, Variable) || !strings.Contains(message, `"`+text+`"`) {
					t.Errorf("panic %q, want one that names %s and %q", message, Variable, text)
				}
			}()
			factorOf(text)
		})
	}
}

// childEnv marks the child process of TestVariableReachesLimit.
const childEnv = "TESTSCALE_CHILD"

// TestLimitOfTheChild prints what the variable of its process makes of a
// second; it runs only as a child of TestVariableReachesLimit.
func TestLimitOfTheChild(t *testing.T) {
	if os.Getenv(childEnv) == "" {
		t.Skip("a child of TestVariableReachesLimit")
	}
	fmt.Println("limit:", Limit(time.Second))
}

// The variable, set in the process, is what Limit multiplies by. It is read
// once a process, so each value gets a process of its own.
func TestVariableReachesLimit(t *testing.T) {
	child := func(factor string) (string, error) {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLimitOfTheChild$", "-test.v")
		cmd.Env = append(os.Environ(), childEnv+"=1", Variable+"="+factor)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := child("3"); err != nil || !strings.Contains(out, "limit: 3s\n") {
		t.Errorf("with 3: %v\n%s", err, out)
	}
	if out, err := child("x"); err == nil || !strings.Contains(out, Variable) {
		t.Errorf("with x: %v, want a failure that names %s\n%s", err, Variable, out)
	}
}
