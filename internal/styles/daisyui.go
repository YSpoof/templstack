package styles

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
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
		old, err := os.ReadFile(path)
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

// writeFile writes content to path through a temporary file in the same
// directory and a rename. A replaced file keeps its mode; a new one gets
// 0644.
func writeFile(path string, content []byte) error {
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".templstack-*.tmp")
	if err != nil {
		return err
	}
	_, err = tmp.Write(content)
	if err == nil {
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
