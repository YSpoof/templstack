package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// warnIgnored prints one warning when git ignores generated files: a
// project that came from plain templ often ignores *_templ.go, but here
// the files are committed (go build without the tool and the check that
// committed code is current need them). paths are the generated files. It
// asks git once for each repository they lie in, from the directory of the
// files; a machine without git, a directory outside a work tree and any
// error from git give no warning.
func warnIgnored(ctx context.Context, paths []string, stderr io.Writer) {
	git, err := exec.LookPath("git")
	if err != nil {
		return
	}
	byRepo := map[string][]string{}
	for _, path := range paths {
		if repo := repositoryOf(filepath.Dir(path)); repo != "" {
			byRepo[repo] = append(byRepo[repo], path)
		}
	}
	for _, repo := range slices.Sorted(maps.Keys(byRepo)) {
		if rule := ignoringRule(ctx, git, byRepo[repo]); rule != "" {
			fmt.Fprintf(stderr, "templstack: warning: git ignores generated files (%s): commit them, which go build without templstack and the check that committed code is current need; remove that pattern\n", rule)
			return
		}
	}
}

// repositoryOf returns the nearest directory at or above dir that holds a
// .git, a directory or a file (a submodule's), or "".
func repositoryOf(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// ignoringRule asks git, from the directory of paths[0], which of paths it
// ignores, and returns SOURCE:LINE:PATTERN of the first rule that ignores
// one, or "". With -z -v git answers each path it has a rule for with four
// NUL-ended fields: the source file, the line, the pattern and the path; a
// pattern that starts with ! un-ignores its path and is no rule to name.
func ignoringRule(ctx context.Context, git string, paths []string) string {
	cmd := exec.CommandContext(ctx, git, "check-ignore", "-z", "-v", "--stdin")
	cmd.Dir = filepath.Dir(paths[0])
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	var out bytes.Buffer
	cmd.Stdout = &out
	if cmd.Run() != nil { // 1: nothing matches; any other status is an error
		return ""
	}
	fields := strings.Split(out.String(), "\x00")
	for ; len(fields) >= 4; fields = fields[4:] {
		if !strings.HasPrefix(fields[2], "!") {
			return fields[0] + ":" + fields[1] + ":" + fields[2]
		}
	}
	return ""
}
