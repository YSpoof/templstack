package main

import (
	"strings"
	"testing"
)

// -explain takes no value or all: any other value is wrong usage, refused
// with its message and the usage, before anything is generated.
func TestExplainValueRefused(t *testing.T) {
	for _, value := range []string{"bogus", "first", "ALL", ""} {
		status, stderr := runIn(t, ".", "generate", "-explain="+value, "testdata/none")
		if status != 2 || !strings.Contains(stderr, "-explain takes no value or all") || !strings.Contains(stderr, "usage: templstack generate") {
			t.Errorf("-explain=%s: status %d, standard error %q", value, status, stderr)
		}
	}
}

// -json belongs to -explain=all: alone, or with -explain or -mark, it is
// wrong usage, refused before anything is generated, so a script that
// reads the JSON never gets an empty answer with exit status 0.
func TestJSONUsage(t *testing.T) {
	for _, args := range [][]string{{"-json"}, {"-explain", "-json"}, {"-mark", "-json"}} {
		dir := copyOf(t, "testdata/routetree")
		status, stdout, stderr := runOut(t, dir, append([]string{"generate"}, args...)...)
		if status != 2 || stdout != "" || !strings.Contains(stderr, "-explain=all [-json]") {
			t.Errorf("%q: exit status %d, standard output %q, standard error %q", args, status, stdout, stderr)
		}
		if files := generated(t, dir); len(files) != 0 {
			t.Errorf("%q: %d files generated", args, len(files))
		}
	}
}
