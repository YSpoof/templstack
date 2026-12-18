package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/templgen"
)

// markPages runs templstack generate -mark over roots: it generates in
// memory with the universal rule lenient, and when nothing but violations
// of the rule stands, writes //templstack:server todo: CLASSES on the line
// above the declaration of each violating page, then generates again as
// templstack generate does. It returns the exit status.
func markPages(ctx context.Context, roots []string, wd string, stderr io.Writer) int {
	// The problems of the first pass are printed only when it fails: the
	// second prints its own.
	var first bytes.Buffer
	c := newCommand(wd, &first)
	c.strict = false
	if c.generateOnly(ctx, roots); c.failed || ctx.Err() != nil {
		stderr.Write(first.Bytes())
		fmt.Fprintln(stderr, "templstack: nothing marked")
		return 1
	}
	c.stderr = stderr
	for _, v := range c.violations {
		reason := "todo: " + strings.Join(pageClasses(v), ", ") // the classes in source order
		if err := insertLine(v.File, v.Line, "//templstack:server "+reason); err != nil {
			c.fail(err)
			return 1
		}
		fmt.Fprintf(stderr, "marked %s:%d %s: %s\n", c.rel(v.File), v.Line, templgen.PageName(v.Page), reason)
	}
	fmt.Fprintf(stderr, "templstack: marked %d pages; generating again\n", len(c.violations))
	if _, ok := newCommand(wd, stderr).generateAll(ctx, roots); !ok {
		return 1
	}
	return 0
}

// insertLine writes line into the file at path above its line number n,
// 1-based, with the file's line ending, through a temporary file and a
// rename.
func insertLine(path string, n int, line string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	at := 0
	for range n - 1 {
		i := bytes.IndexByte(content[at:], '\n')
		if i < 0 {
			return fmt.Errorf("%s: no line %d", path, n)
		}
		at += i + 1
	}
	eol := "\n"
	if end := bytes.IndexByte(content[at:], '\n'); end > 0 && content[at+end-1] == '\r' {
		eol = "\r\n"
	}
	return writeFile(path, slices.Concat(content[:at], []byte(line+eol), content[at:]))
}
