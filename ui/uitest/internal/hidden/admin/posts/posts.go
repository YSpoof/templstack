// Package posts holds the pages of admin's posts and their forms.
package posts

import (
	"mime/multipart"
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// Create is the form of the page new.
var Create = ui.NewForm("adminPosts.create", func(cx *ui.Cx, in struct{ Title string }) error { return nil })

// CoverSize is the size of the last file Cover received.
var CoverSize atomic.Int64

// Cover is a form with a file field whose limit is above 1 MiB.
var Cover = ui.NewForm("adminPosts.cover", func(cx *ui.Cx, in struct{ File *multipart.FileHeader }) error {
	if in.File != nil {
		CoverSize.Store(in.File.Size)
	}
	return nil
}, ui.UploadLimit(8<<20))
