// Package fake is a stand-in for the Tailwind CSS compiler in tests: a test
// binary that calls Main first from TestMain becomes the compiler when it is
// started with Env set, so tests name os.Args[0] in TEMPLSTACK_TAILWIND.
package fake

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Env enables the fake; its value is the path of a log file to which each
// run appends a line: its working directory, a tab, its arguments joined by
// spaces.
const Env = "TEMPLSTACK_FAKE_TAILWIND"

// FailEnv makes the fake fail with its value on standard error and exit
// status 1. SleepEnv makes it sleep for a minute first.
// BigEnv makes it write that many bytes of output before anything else.
const (
	FailEnv  = "TEMPLSTACK_FAKE_TAILWIND_FAIL"
	SleepEnv = "TEMPLSTACK_FAKE_TAILWIND_SLEEP"
	BigEnv   = "TEMPLSTACK_FAKE_TAILWIND_BIG"
)

// Header starts every output of the fake.
const Header = "/*fake tailwindcss*/"

// Main runs the fake and exits when Env is set; otherwise it returns.
//
// The fake reads the entry file given with -i (an @import "missing.css" in
// it fails as Tailwind does) and writes Header; for every class named in a
// class="..." attribute of a .templ file below its working directory, a
// rule ".NAME{}", sorted; then the entry's lines that are comments.
func Main() {
	log := os.Getenv(Env)
	if log == "" {
		return
	}
	os.Exit(run(log))
}

func run(log string) int {
	wd, _ := os.Getwd()
	f, err := os.OpenFile(log, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o666)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Fprintf(f, "%s\t%s\n", wd, strings.Join(os.Args[1:], " "))
	f.Close()
	if os.Getenv(SleepEnv) != "" {
		time.Sleep(time.Minute)
	}
	if n, err := strconv.Atoi(os.Getenv(BigEnv)); err == nil {
		os.Stdout.Write(make([]byte, n))
	}
	if msg := os.Getenv(FailEnv); msg != "" {
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}
	i := slices.Index(os.Args, "-i")
	if i < 0 || i+1 >= len(os.Args) {
		fmt.Fprintln(os.Stderr, "Error: no input file")
		return 1
	}
	entry, err := os.ReadFile(os.Args[i+1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	if strings.Contains(string(entry), `@import "missing.css"`) {
		fmt.Fprintln(os.Stderr, "\nError: Can't resolve 'missing.css' in '"+wd+"'\n")
		return 1
	}
	fmt.Print(Header + rules(wd) + comments(string(entry)))
	return 0
}

// comments returns the lines of the entry that are CSS comments, so a test
// can change the output by editing the entry.
func comments(entry string) string {
	var b strings.Builder
	for line := range strings.Lines(entry) {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "/*") {
			b.WriteString(line)
		}
	}
	return b.String()
}

var classAttr = regexp.MustCompile(`class="([^"]*)"`)

// rules returns ".NAME{}" for every class of the templates below dir.
func rules(dir string) string {
	var names []string
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".templ") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, m := range classAttr.FindAllStringSubmatch(string(src), -1) {
			names = append(names, strings.Fields(m[1])...)
		}
		return nil
	})
	slices.Sort(names)
	var b strings.Builder
	for _, name := range slices.Compact(names) {
		b.WriteString("." + name + "{}")
	}
	return b.String()
}
