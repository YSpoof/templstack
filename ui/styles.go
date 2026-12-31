package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The stylesheet's names below AssetsPath: stylesFile always, and
// stylesPrefix + the fingerprint + stylesSuffix.
const (
	stylesFile   = "styles.css"
	stylesPrefix = "styles-"
	stylesSuffix = ".css"
)

// stylesheet is the program's one stylesheet, which the generated file
// styles_templstack.go registers from init.
var stylesheet struct {
	sync.Mutex
	file *asset
	// name is stylesPrefix + the first 12 bytes of the SHA-256 in hex +
	// stylesSuffix.
	name string
}

// registerStyles sets the program's stylesheet; generated code calls it as
// gen.RegisterStyles. Registering other content a second time panics: a
// program has one stylesheet.
func registerStyles(css string) {
	stylesheet.Lock()
	defer stylesheet.Unlock()
	file := newAsset([]byte(css))
	if stylesheet.file != nil {
		if stylesheet.file.etag != file.etag {
			panic("ui/gen: RegisterStyles: a second, different stylesheet; a program has one (styles/app.css of its route tree)")
		}
		return
	}
	sum := sha256.Sum256(file.body)
	stylesheet.file, stylesheet.name = file, stylesPrefix+hex.EncodeToString(sum[:12])+stylesSuffix
}

func init() { link.RegisterStyles = registerStyles }

// errNoStylesheet is what Styles fails with in a program without a
// stylesheet.
var errNoStylesheet = errors.New("ui.Styles: no stylesheet in this program; add styles/app.css beside app.templ and run templstack generate")

// Styles returns the link element that loads the program's stylesheet,
// built by templstack generate from styles/app.css of the route tree. Put
// it in the head of the layout:
//
//	<link rel="stylesheet" href="/_templstack/styles-HASH.css">
//
// HASH changes with the content, so the file is cached for a year. In
// development mode (TEMPLSTACK_DEV=1) the href is /_templstack/styles.css,
// the same across rebuilds. In a program without a stylesheet the render
// fails.
//
// A render writes it once, as Scripts (firstCall).
func Styles() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if !firstCall(ctx, func(hs *headState) *bool { return &hs.styles }) {
			return nil
		}
		return writeStyles(w)
	})
}

// writeStyles writes what Styles writes.
func writeStyles(w io.Writer) error {
	stylesheet.Lock()
	name := stylesheet.name
	stylesheet.Unlock()
	switch {
	case name == "":
		return errNoStylesheet
	case render.Dev:
		name = stylesFile
	}
	_, err := io.WriteString(w, render.StylesheetStart+name+`">`)
	return err
}

// serveStyles answers a request for name, the path below AssetsPath, when
// it names the stylesheet, and reports whether it did: stylesFile is
// revalidated on every use, the fingerprinted name is cached for a year,
// any other fingerprint and a program without a stylesheet get 404.
func serveStyles(rw http.ResponseWriter, r *http.Request, name string) bool {
	fingerprinted := strings.HasPrefix(name, stylesPrefix) && strings.HasSuffix(name, stylesSuffix)
	if name != stylesFile && !fingerprinted {
		return false
	}
	stylesheet.Lock()
	file, current := stylesheet.file, stylesheet.name
	stylesheet.Unlock()
	if file == nil || fingerprinted && name != current {
		answerNotFound(rw, r)
		return true
	}
	if !getOrHead(rw, r) {
		return true
	}
	rw.Header().Set("X-Content-Type-Options", "nosniff")
	cache := "no-cache"
	if fingerprinted {
		cache = immutableCache
	}
	serveFile(rw, r, name, file, "text/css; charset=utf-8", cache)
	return true
}
