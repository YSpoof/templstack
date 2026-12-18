package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"slices"
	"strings"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// Upload is what the form sends: a title, and the files of the input named
// Files, which has multiple.
type Upload struct {
	Title string
	Files []*multipart.FileHeader
}

// Received is what the example keeps of a file, as the page shows it: its
// title, name, size in KiB as ready text (an int64 does not travel to the
// browser) and SHA-256. Nothing is written to disk.
type Received struct {
	Title, Name, Size, Sum string
}

const (
	// maxFile is the rule of one file, checked by the form's function.
	maxFile = 10 << 20
	// maxStored bounds the list kept in memory.
	maxStored = 20
)

// stored is the list of files received, the newest first.
var stored struct {
	sync.Mutex
	files []Received
}

// listed returns the files received.
func listed() []Received {
	stored.Lock()
	defer stored.Unlock()
	return slices.Clone(stored.files)
}

// received is the list of files received, for the page.
var received = ui.NewResource0("uploads.received", func(cx *ui.Cx) ([]Received, error) {
	return listed(), nil
})

// upload takes up to 32 MiB of files and text together (ui.UploadLimit;
// 8 MiB without it). A larger body is answered 413, and the runtime sends
// none. Each file is checked here: at most 10 MiB, an error next to the
// input otherwise. The files are readable while the function runs and
// removed once it has answered.
var upload = ui.NewForm("uploads.upload", func(cx *ui.Cx, in Upload) error {
	var errs []error
	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 80 {
		errs = append(errs, ui.Invalid("Title", "is required, at most 80 characters"))
	}
	if len(in.Files) == 0 {
		errs = append(errs, ui.Invalid("Files", "choose at least one file"))
	}
	for _, f := range in.Files {
		if f.Size > maxFile {
			errs = append(errs, ui.Invalid("Files", fmt.Sprintf("%s is larger than 10 MiB", f.Filename)))
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	var added []Received
	for _, f := range in.Files {
		sum, err := sha256Of(f)
		if err != nil {
			return err
		}
		added = append(added, Received{Title: title, Name: f.Filename, Size: kib(f.Size), Sum: sum})
	}
	stored.Lock()
	stored.files = append(added, stored.files...)[:min(len(added)+len(stored.files), maxStored)]
	stored.Unlock()
	cx.Redirect("/")
	return nil
}, ui.UploadLimit(32<<20))

// sha256Of returns the SHA-256 of the file's content, in hexadecimal.
func sha256Of(f *multipart.FileHeader) (string, error) {
	r, err := f.Open()
	if err != nil {
		return "", err
	}
	defer r.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// kib writes a byte count in KiB.
func kib(n int64) string { return fmt.Sprintf("%d KiB", (n+1023)/1024) }
