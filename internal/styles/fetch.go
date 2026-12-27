package styles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Timeouts of a download: for the answer's headers, and for each read of
// its body, so a stalled transfer ends (and with it the lock's touching).
var (
	headerTimeout = 30 * time.Second
	idleTimeout   = time.Minute
)

// errStalled ends a download that received nothing for idleTimeout.
var errStalled = errors.New("stalled")

// open sends a GET for url with ctx and returns the body of a 200 answer.
func open(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "templstack")
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = headerTimeout
	resp, err := (&http.Client{Transport: transport}).Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp.Body, nil
}

// copyLimited copies the body of url to w, at most limit bytes, and returns
// the SHA-256 of what it copied in hex. A body that sends nothing for
// idleTimeout ends the download.
func copyLimited(ctx context.Context, w io.Writer, url string, limit int64) (string, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	body, err := open(ctx, url)
	if err != nil {
		return "", err
	}
	defer body.Close()
	idle := time.AfterFunc(idleTimeout, func() { cancel(errStalled) })
	defer idle.Stop()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(readFunc(func(p []byte) (int, error) {
		n, err := body.Read(p)
		idle.Reset(idleTimeout)
		return n, err
	}), limit+1))
	switch {
	case errors.Is(context.Cause(ctx), errStalled):
		return "", fmt.Errorf("GET %s: nothing received for %v", url, idleTimeout)
	case err != nil:
		return "", fmt.Errorf("GET %s: %w", url, err)
	case n > limit:
		return "", fmt.Errorf("GET %s: larger than %d bytes", url, limit)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// readFunc is a function that reads.
type readFunc func(p []byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

// checkSum fails unless got equals the pinned sum want; an empty want
// refuses everything, so a release without pins is never used.
func checkSum(name, got, want string) error {
	switch {
	case want == "":
		return fmt.Errorf("%s: no sha256 pinned; refusing it", name)
	case got != want:
		return fmt.Errorf("%s: sha256 %s, want %s; refusing it", name, got, want)
	}
	return nil
}

// fetchBytes downloads url into memory, at most limit bytes, and verifies
// it against sum.
func fetchBytes(ctx context.Context, name, url, sum string, limit int64) ([]byte, error) {
	if sum == "" {
		return nil, checkSum(name, "", sum) // refused before any request
	}
	var buf bytes.Buffer
	got, err := copyLimited(ctx, &buf, url, limit)
	if err == nil {
		err = checkSum(name, got, sum)
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// fetchFile downloads url to path, at most limit bytes, and verifies it
// against sum. The download streams into a temporary file beside path,
// which gets mode and is renamed to path only after the sum matched; on any
// failure it is removed, so path is never a file that was not verified.
func fetchFile(ctx context.Context, path, url, sum string, limit int64, mode fs.FileMode) (err error) {
	name := filepath.Base(path)
	if sum == "" {
		return checkSum(name, "", sum) // refused before any request
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".download-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	got, err := copyLimited(ctx, tmp, url, limit)
	if err != nil {
		return err
	}
	if err := checkSum(name, got, sum); err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := rename(tmp.Name(), path); err != nil {
		// On Windows a running .exe cannot be replaced: a verified file
		// already in place does as well.
		if info, lerr := os.Lstat(path); lerr == nil && info.Mode().IsRegular() {
			if in, herr := hashFile(path); herr == nil && in == sum {
				os.Remove(tmp.Name())
				return nil
			}
		}
		return err
	}
	return nil
}

// rename is os.Rename; tests make it fail.
var rename = os.Rename

// ensureFile makes sure path holds the verified file, downloading it with
// fetchFile when it does not, and returns where the file lies: path with
// the links of its directory resolved. A file already there is hashed and
// checked against sum on every call: a symbolic link there, or a file with
// another sum, is removed and downloaded again, so a poisoned cache is
// never run. The directory of path is created 0700 and resolved once: the
// check, the hash, the download and the caller's run all use the directory
// it led to then, so a link pointed elsewhere later changes nothing. That
// directory and its parent are refused when other users can write them,
// since they could swap the file between its check and its use, and so is
// the directory a link to it stands in, whose writers chose where the link
// leads. Parallel callers wait for each other through a lock file .lock
// beside the file, so that one of them downloads; announce runs before the
// download.
func ensureFile(ctx context.Context, path, url, sum string, limit int64, announce func()) (string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	if err := private(dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(path))); err != nil {
		return "", err
	}
	path = filepath.Join(dir, filepath.Base(path))
	if ok, err := cached(path, sum); ok || err != nil {
		return path, err
	}
	release, held, err := acquireLock(ctx, filepath.Join(dir, ".lock"), func() bool { return regularFile(path) })
	if err != nil {
		return "", err
	}
	defer release()
	if held {
		removeAbandoned(dir)
	}
	if ok, err := cached(path, sum); ok || err != nil {
		return path, err
	}
	announce()
	return path, fetchFile(ctx, path, url, sum, limit, 0o755)
}

// euid is the user the command runs as; tests replace it.
var euid = os.Geteuid

// private fails when one of dirs is writable by other users than the
// owner, or belongs to another user than the one the command runs as or
// root: an owner writes a directory whatever its mode (on systems with
// permission bits and user ids).
func private(dirs ...string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	for _, d := range dirs {
		info, err := os.Stat(d)
		if err != nil {
			return err
		}
		if uid, ok := owner(info); ok && uid != 0 && uid != euid() {
			return fmt.Errorf("%s belongs to another user (uid %d), who can replace what is in it: remove it, or set TEMPLSTACK_TAILWIND to an installed tailwindcss", d, uid)
		}
		if info.Mode().Perm()&0o022 != 0 {
			return fmt.Errorf("%s is writable by other users (mode %v): make it 0700, or set TEMPLSTACK_TAILWIND to an installed tailwindcss", d, info.Mode().Perm())
		}
	}
	return nil
}

// cached reports whether path is a regular file, not a link, whose SHA-256
// is sum. Anything else at path is removed.
func cached(path, sum string) (bool, error) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, err
	case info.Mode().IsRegular():
		got, err := hashFile(path)
		if err != nil || got == sum {
			return err == nil, err
		}
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	return false, nil
}

// removeAbandoned removes the temporary files of downloads in dir that a
// killed run left: older than lockStale, so none of a download still under
// way, whose holder touches the lock and would hold it now.
func removeAbandoned(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !strings.HasPrefix(name, ".download-") || !strings.HasSuffix(name, ".tmp") {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > lockStale {
			os.Remove(filepath.Join(dir, name))
		}
	}
}

// regularFile reports whether path is a regular file.
func regularFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}
