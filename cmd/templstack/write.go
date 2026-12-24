package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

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
// directory and a rename. A rewritten file keeps its mode; a new one gets
// what os.Create gives, 0666 without the process's umask, because the
// temporary file is created that way.
func writeFile(path string, content []byte) error {
	var mode fs.FileMode
	if info, err := os.Stat(path); err == nil {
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
// one its generator writes, so a hand-written file is never lost.
func (c *command) removeGenerated(path, header string) {
	content, err := readRegular(path)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, errIrregular):
	case err != nil:
		c.fail(err)
	case bytes.HasPrefix(content, []byte(header)):
		if err := os.Remove(path); err != nil {
			c.fail(err)
		}
	}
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
// writes, so a hand-written file is never lost.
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
