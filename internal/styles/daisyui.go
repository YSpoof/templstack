package styles

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
)

// DaisyuiFiles are the files of daisyUI vendored into styles/.
var DaisyuiFiles = []string{"daisyui.mjs", "daisyui-theme.mjs"}

// DaisyuiPlugin is what the entry file needs to load daisyUI: its themes
// follow the visitor's system setting.
const DaisyuiPlugin = `@plugin "./daisyui.mjs" {
  themes: light --default, dark --prefersdark;
}
`

// Daisyui downloads the daisyUI files of the pinned release, verifies both
// and only then writes them into dir, each through a temporary file and a
// rename. A file that already holds the content is left alone. It returns
// the names of the files it created and of those it replaced.
func Daisyui(ctx context.Context, dir string) (created, replaced []string, err error) {
	r := DaisyuiRelease
	contents := make([][]byte, len(DaisyuiFiles))
	for i, name := range DaisyuiFiles {
		if contents[i], err = fetchBytes(ctx, name, r.url(name), r.Sums[name], maxDaisyui); err != nil {
			return nil, nil, err
		}
	}
	for i, name := range DaisyuiFiles {
		path := filepath.Join(dir, name)
		old, err := readRegular(path)
		switch {
		case err == nil && bytes.Equal(old, contents[i]):
			continue
		case err == nil:
			replaced = append(replaced, name)
		default:
			created = append(created, name)
		}
		if err := writeFile(path, contents[i]); err != nil {
			return created, replaced, err
		}
	}
	return created, replaced, nil
}

// readRegular reads the file at path, also through a link, when it is a
// regular file. A named pipe or a device at the name is not read, which
// might never end: it is no file of daisyUI, and is replaced as a link is.
func readRegular(path string) ([]byte, error) {
	if info, err := os.Stat(path); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() {
		return nil, errors.New(path + ": not a regular file")
	}
	return os.ReadFile(path)
}

// writeFile writes content to path through a temporary file in the same
// directory and a rename. A replaced regular file keeps its mode (not what
// a link at the name leads to: a link to /dev/null would give 0666); a new
// one gets what os.Create gives, 0666 without the process's umask, as a file
// templstack generate writes does (cmd/templstack, writeFile): the
// developer's umask decides who reads a new file of the tree, not a fixed
// 0644.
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

// createTemp creates a new file .templstack-N.tmp in dir with mode 0666
// before the umask; os.CreateTemp would use 0600.
func createTemp(dir string) (*os.File, error) {
	for range 100 {
		name := filepath.Join(dir, ".templstack-"+strconv.FormatUint(rand.Uint64(), 10)+".tmp")
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
	return nil, errors.New("no free temporary file name in " + dir)
}
