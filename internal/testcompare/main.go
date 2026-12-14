package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	base := flag.String("base", "HEAD", "the commit to compare the working tree with")
	runBefore := flag.String("run-before", "", "the output of go test -v at the commit")
	runAfter := flag.String("run-after", "", "the output of go test -v in the working tree")
	flag.Parse()
	if flag.NArg() == 0 || (*runBefore == "") != (*runAfter == "") {
		fmt.Fprintln(os.Stderr, "usage: testcompare [-base REV] [-run-before FILE -run-after FILE] DIR...")
		os.Exit(2)
	}
	before, after := records{}, records{}
	for _, dir := range flag.Args() {
		if err := readDir(*base, dir, before, after); err != nil {
			fail(err)
		}
	}
	diffs := compare(before, after)
	if *runBefore != "" {
		b, err := os.ReadFile(*runBefore)
		if err != nil {
			fail(err)
		}
		a, err := os.ReadFile(*runAfter)
		if err != nil {
			fail(err)
		}
		diffs = append(diffs, compareRuns(string(b), string(a))...)
	}
	for _, d := range diffs {
		fmt.Println(d)
	}
	if len(diffs) > 0 {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "testcompare:", err)
	os.Exit(2)
}

// readDir adds the records of the test files of dir at the commit base to
// before, and those of the working tree to after.
func readDir(base, dir string, before, after records) error {
	listed, err := exec.Command("git", "ls-tree", "--name-only", base, "--", dir+"/").Output()
	if err != nil {
		return fmt.Errorf("git ls-tree %s %s: %w", base, dir, err)
	}
	for name := range strings.FieldsSeq(string(listed)) {
		if !strings.HasSuffix(name, "_test.go") {
			continue
		}
		// ls-tree prints paths relative to the current directory, which
		// show reads with ./ before them.
		src, err := exec.Command("git", "show", base+":./"+name).Output()
		if err != nil {
			return fmt.Errorf("git show %s:%s: %w", base, name, err)
		}
		if err := before.add(dir, name, src); err != nil {
			return err
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		return err
	}
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if err := after.add(dir, name, src); err != nil {
			return err
		}
	}
	return nil
}

// runLine is a line of go test -v that names a test or subtest that ran.
var runLine = regexp.MustCompile(`(?m)^\s*=== RUN\s+(\S+)\s*$`)

// compareRuns returns the differences between the names of the tests and
// subtests two outputs of go test -v ran.
func compareRuns(before, after string) []string {
	names := func(out string) map[string]int {
		m := map[string]int{}
		for _, match := range runLine.FindAllStringSubmatch(out, -1) {
			m[match[1]]++
		}
		return m
	}
	return counted("go test -v", "run", names(before), names(after))
}
