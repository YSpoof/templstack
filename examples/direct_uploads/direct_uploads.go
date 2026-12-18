package main

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// Post is what the form sends: a title, a cover image and any files. The
// files never pass through this server: the browser uploads them straight
// to the store, and the form's function gets a reference of each.
type Post struct {
	Title string
	Cover ui.StoredFile
	Files []ui.StoredFile
}

// Saved is a post the function saved, as the page shows it, and the files
// it attached.
type Saved struct {
	Title string
	Files []Attached
}

// Attached is a file of a saved post: its name and its real size, the
// store's, in KiB as ready text (an int64 does not travel to the browser).
type Attached struct {
	Name, Size string
}

const (
	// maxFile is the rule of one file: Begin checks the size the browser
	// declares, Complete the real one.
	maxFile = 50 << 20
	// maxSaved bounds the list kept in memory.
	maxSaved = 20
)

// partSize is the bytes of each part a file is uploaded in. S3 takes
// parts of 5 MiB or more but the last; the fake store takes any.
var partSize int64 = 1 << 20

// store is where the files go: a fake in memory, which main serves on a
// listener of its own, so the uploads are cross-origin as with a real
// bucket.
var store *Store

// asset is a file the application keeps track of, from Begin on: pending
// until Complete, stored until a post attaches it, then attached. A real
// application keeps this in its database, with the visitor who began it.
type asset struct {
	field, name, key, upload string
	size                     int64
	state                    string // pending, stored, attached
}

// assets are the files by reference (the Ref of ui.Parts).
var assets struct {
	sync.Mutex
	byRef map[string]*asset
	next  int
	saved []Saved
}

// unsafeName is what an object key does not take of a file's name.
var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// lookup returns the asset ref in state, or nil.
func lookup(ref, state string) *asset {
	a := assets.byRef[ref]
	if a == nil || a.state != state {
		return nil
	}
	return a
}

// post is the form. Its hooks run on this server, behind the page's
// middleware; the bytes go from the browser to the store.
var post = ui.NewForm("directuploads.post", save, ui.Direct(ui.DirectUpload{
	// Begin checks what the browser declares, records the asset as
	// pending and starts the upload at the store; it presigns the first
	// two parts, Sign the rest as the browser needs them.
	Begin: func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) {
		if f.Field == "Cover" && !strings.HasPrefix(f.Type, "image/") {
			return ui.Parts{}, ui.Invalid(f.Field, "must be an image")
		}
		if f.Size > maxFile {
			return ui.Parts{}, ui.Invalid(f.Field, fmt.Sprintf("%s is larger than 50 MiB", f.Name))
		}
		assets.Lock()
		defer assets.Unlock()
		if assets.byRef == nil {
			assets.byRef = map[string]*asset{}
		}
		assets.next++
		ref := "a" + strconv.Itoa(assets.next)
		key := "uploads/" + ref + "-" + unsafeName.ReplaceAllString(f.Name, "_")
		a := &asset{field: f.Field, name: f.Name, key: key, upload: store.Initiate(key), state: "pending"}
		assets.byRef[ref] = a
		parts := max(1, int((f.Size+partSize-1)/partSize))
		var urls []string
		for n := 1; n <= min(2, parts); n++ {
			urls = append(urls, store.Presign(a.upload, n))
		}
		return ui.Parts{Ref: ref, Size: partSize, URLs: urls, Collect: "ETag"}, nil
	},
	Sign: func(cx *ui.Cx, ref string, parts []int) ([]string, error) {
		assets.Lock()
		defer assets.Unlock()
		a := lookup(ref, "pending")
		if a == nil {
			// A visitor replaying sign after complete: theirs to answer.
			cx.Fail(http.StatusConflict)
			return nil, nil
		}
		urls := make([]string, len(parts))
		for i, n := range parts {
			urls[i] = store.Presign(a.upload, n)
		}
		return urls, nil
	},
	// Complete joins the parts at the store and checks the real size: the
	// browser's is only a claim.
	Complete: func(cx *ui.Cx, ref string, tags []string) error {
		assets.Lock()
		defer assets.Unlock()
		a := lookup(ref, "pending")
		if a == nil {
			cx.Fail(http.StatusConflict) // complete replayed
			return nil
		}
		size, err := store.Complete(a.upload, tags)
		if err != nil {
			return ui.Invalid(a.field, "could not be stored")
		}
		if size > maxFile {
			store.Delete(a.key)
			delete(assets.byRef, ref)
			return ui.Invalid(a.field, fmt.Sprintf("%s is larger than 50 MiB", a.name))
		}
		a.size, a.state = size, "stored"
		return nil
	},
	// Abort drops an upload the browser gave up: cancelled, failed, or the
	// page left. It can arrive for an upload already completed (a cancel
	// that crosses complete, a visitor replaying the request): it does
	// nothing unless the upload is still pending.
	Abort: func(cx *ui.Cx, ref string) {
		assets.Lock()
		defer assets.Unlock()
		if a := lookup(ref, "pending"); a != nil {
			store.Abort(a.upload)
			delete(assets.byRef, ref)
		}
	},
}))

// save checks the title and attaches each file, once: a reference already
// attached, or never stored, is refused. A real application also accepts
// only references the visitor began (the owner it recorded at Begin): a
// stored token is a bearer value for 24 hours.
func save(cx *ui.Cx, in Post) error {
	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 80 {
		return ui.Invalid("Title", "is required, at most 80 characters")
	}
	files := in.Files
	if in.Cover != (ui.StoredFile{}) {
		files = append([]ui.StoredFile{in.Cover}, files...)
	}
	assets.Lock()
	defer assets.Unlock()
	// Each reference is accepted and attached in one step, so it is
	// attached once; a refusal gives back those taken before it.
	var attached []Attached
	var taken []*asset
	for _, f := range files {
		a := lookup(f.Ref, "stored")
		if a == nil {
			for _, t := range taken {
				t.state = "stored"
			}
			return ui.Invalid("", "a file was already saved or is gone: choose it again")
		}
		a.state = "attached"
		taken = append(taken, a)
		attached = append(attached, Attached{Name: a.name, Size: kib(a.size)})
	}
	assets.saved = slices.Insert(assets.saved, 0, Saved{Title: title, Files: attached})[:min(len(assets.saved)+1, maxSaved)]
	cx.Redirect("/")
	return nil
}

// savedPosts is the list of posts saved, the newest first, for the page.
var savedPosts = ui.NewResource0("directuploads.saved", func(cx *ui.Cx) ([]Saved, error) {
	assets.Lock()
	defer assets.Unlock()
	return slices.Clone(assets.saved), nil
})

// kib writes a byte count in KiB.
func kib(n int64) string { return fmt.Sprintf("%d KiB", (n+1023)/1024) }
