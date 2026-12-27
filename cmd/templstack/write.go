package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/styles"
	"github.com/yspoof/templstack/internal/templgen"
)

// The files a run of templstack generate (run.go) writes and removes: each
// written whole through a temporary file, and none removed that a generator
// did not write.

// write writes content to path unless the file already holds it. It writes
// a temporary file in the same directory and renames it, so a process that
// is killed leaves the old file or the new one, never half of one. The
// temporary name starts with a dot: the walk and the watcher of templstack dev
// ignore it.
func (c *command) write(path string, content []byte) {
	if old, err := readRegular(path); err == nil && bytes.Equal(old, content) {
		return
	}
	if err := writeFile(path, content); err != nil {
		c.fail(err)
	}
}

// betweenFiles, when set, runs before each file of the write phase; tests
// use it to interrupt the run there.
var betweenFiles func()

// Temporary files are named tmpPrefix, decimal digits, tmpSuffix.
const (
	tmpPrefix = ".templstack-"
	tmpSuffix = ".tmp"
)

// writeFile writes content to path through a temporary file in the same
// directory and a rename. A rewritten regular file keeps its mode (not what
// a link at the name leads to: a link to /dev/null would give 0666); a new
// one gets what os.Create gives, 0666 without the process's umask, because
// the temporary file is created that way.
func writeFile(path string, content []byte) error {
	var mode fs.FileMode
	if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
		mode = info.Mode().Perm()
	}
	tmp, err := createTemp(filepath.Dir(path))
	if err != nil {
		return err
	}
	_, err = tmp.Write(content)
	if err == nil && mode != 0 {
		err = tmp.Chmod(mode)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// createTemp creates a new temporary file in dir with mode 0666 before the
// umask; os.CreateTemp would use 0600.
func createTemp(dir string) (*os.File, error) {
	for range 100 {
		name := filepath.Join(dir, tmpPrefix+strconv.FormatUint(rand.Uint64(), 10)+tmpSuffix)
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
	return nil, errors.New("templstack: no free temporary file name in " + dir)
}

// isTemp reports whether name has exactly the form of the temporary files
// the command creates.
func isTemp(name string) bool {
	digits, ok := strings.CutPrefix(name, tmpPrefix)
	digits, ok2 := strings.CutSuffix(digits, tmpSuffix)
	return ok && ok2 && digits != "" && strings.Trim(digits, "0123456789") == ""
}

// removeLeftovers removes temporary files that a killed run left in dir:
// only regular files whose name has exactly the form createTemp gives.
func (c *command) removeLeftovers(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		c.fail(err)
		return
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && isTemp(entry.Name()) {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
				c.fail(err)
			}
		}
	}
}

// removeGenerated removes the file at path when it starts with header, the
// one its generator writes, or is empty, as a crash leaves one, so a
// hand-written file is never lost.
func (c *command) removeGenerated(path, header string) {
	content, err := readRegular(path)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, errIrregular):
	case err != nil:
		c.fail(err)
	case len(content) == 0 || hasHeader(content, header):
		if err := os.Remove(path); err != nil {
			c.fail(err)
		}
	}
}

// handWritten returns an error at each file of dir whose name the generator
// is about to write there and that does not start with the generator's
// header: the route handler in the root of a tree, both stylesheet files in
// a root with styles/app.css, the links file in the links package (links).
// The generator owns such a name where it writes the file; a file without
// the header is the application's, and is refused, not overwritten, as
// templgen refuses a hand-written forms_templstack.go. A file
// that cannot be read may be hand-written, and is refused as well; an
// empty one is nobody's work (a crash's leftover, a touch) and is written.
// A directory there is refused: the write phase could only fail at it,
// after it wrote other files of the tree. What else is no regular file is
// left to the write phase: a named pipe or a device, never read, is
// replaced by the generated file as a link is (TestWritePhaseReadsNoPipe).
func (c *command) handWritten(dir string, links bool) error {
	owned := map[string]string{}
	if isRoot(dir) {
		owned[routes.FileName] = routes.Header
		if _, err := os.Stat(filepath.Join(dir, styles.Entry)); err == nil && !c.noStyles {
			owned[stylesCSS], owned[stylesGo] = stylesCSSHeader, stylesGoHeader
		}
	}
	if links {
		owned[routes.LinksFileName] = routes.Header
	}
	var list templgen.ErrorList
	for _, name := range slices.Sorted(maps.Keys(owned)) {
		path := filepath.Join(dir, name)
		content, err := readRegular(path)
		msg := ""
		switch {
		case errors.Is(err, errIrregular) && isDir(path):
			list = append(list, templgen.Error{File: path, Msg: "the generator writes " + name + " here, where a directory stands: rename or remove it"})
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, errIrregular):
		case err != nil:
			var pathErr *fs.PathError
			if errors.As(err, &pathErr) {
				err = pathErr.Err // without the path, which the error's position names
			}
			msg = ", and cannot read this file (" + err.Error() + "): make it readable, or rename it"
		case len(content) > 0 && !hasHeader(content, owned[name]):
			msg = ": rename this file"
		}
		if msg != "" {
			list = append(list, templgen.Error{File: path, Line: 1, Column: 1, Msg: "the generator writes " + name + " here" + msg})
		}
	}
	if len(list) == 0 {
		return nil
	}
	return list
}

// hasHeader reports whether content starts with header, the first line of a
// generated file, whose line break a checkout may have turned into CR LF.
func hasHeader(content []byte, header string) bool {
	return bytes.HasPrefix(content, []byte(strings.TrimSuffix(header, "\n")))
}

// isDir reports whether a directory stands at path, also through a link.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// errIrregular is readRegular's error for what is no regular file.
var errIrregular = errors.New("not a regular file")

// readRegular reads the file at path, also through a link, when it is a
// regular file. A named pipe or a device at a generated file's name is not
// read, which might never end: the command did not write it.
func readRegular(path string) ([]byte, error) {
	if info, err := os.Stat(path); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, errIrregular)
	}
	return os.ReadFile(path)
}

// removeStale removes the generated files of dir that were not generated
// now and whose template is gone. templgen.Stale checks the header templ
// writes, or that the file is empty, so a hand-written file is never lost.
func (c *command) removeStale(dir string, files map[string][]byte) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		c.fail(err)
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !templgen.IsOutput(name) || files[name] != nil {
			continue
		}
		path := filepath.Join(dir, name)
		stale, err := templgen.Stale(path)
		if err == nil && stale {
			err = os.Remove(path)
		}
		if err != nil {
			c.fail(err)
		}
	}
}
