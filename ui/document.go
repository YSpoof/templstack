package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/internal/render"
)

// documentWritten is the error of a page that writes the document itself;
// templstack generate reports a page template that does with the same text.
const documentWritten = "pages do not write the document: the root layout or the framework's default document writes it; remove <!DOCTYPE>, <html>, <head> and <body> and set the title with ui.Head"

// defaultLang is the language of the default document until Lang sets
// another.
const defaultLang = "en-US"

// documentLang is the language Lang set, nil for the default.
var documentLang atomic.Pointer[string]

// Lang sets the language of the default document: its html element carries
// lang="tag", the language of the page for assistive technology (WCAG
// 3.1.1). Without a call it carries lang="en-US", and Lang("") restores that
// default. There is no way to write the document without a lang: an
// application that needs another document writes a root layout.
// tag is a BCP 47 language tag such as "en" or "pt-BR": subtags of letters
// and digits, 1 to 8 characters each, joined by hyphens, at most 35
// characters in all. Nothing else is checked, no registry is read; a tag
// outside that form panics, naming it. Call it at start-up, before the
// handler serves.
//
// It is one language for the whole application and only for pages in the
// default document: a root layout writes its own html element and its own
// lang, which is also the way to a language per request, such as a
// visitor's choice.
func Lang(tag string) {
	if tag == "" {
		documentLang.Store(nil)
		return
	}
	if !validLang(tag) {
		panic(fmt.Sprintf("ui.Lang: %q is not a BCP 47 language tag: subtags of 1 to 8 letters or digits joined by hyphens, at most 35 characters", tag))
	}
	documentLang.Store(&tag)
}

// validLang reports whether tag has the form Lang accepts.
func validLang(tag string) bool {
	if len(tag) > 35 {
		return false
	}
	for sub := range strings.SplitSeq(tag, "-") {
		if sub == "" || len(sub) > 8 {
			return false
		}
		for i := 0; i < len(sub); i++ {
			if c := sub[i] | 0x20; (c < 'a' || c > 'z') && (sub[i] < '0' || sub[i] > '9') {
				return false
			}
		}
	}
	return true
}

// Document returns the framework's default document around children, the
// page region of a page without a layout of its own, which the generated
// route handler places as ui.Document(ui.PageRegion(page)):
//
//	<!DOCTYPE html><html lang="en-US"><head><meta charset="utf-8">
//	<meta name="viewport" content="width=device-width, initial-scale=1">
//	[ui.Styles(), in a program with a stylesheet][ui.Scripts()]
//	</head><body>[children]</body></html>
//
// without the line breaks. It has no title, which a page sets with
// ui.Head, and the lang of Lang, "en-US" by default: an application that
// needs a favicon, fonts or classes on the body writes a root layout of its
// own.
// The head region and the frame digest work as under any layout. Children
// whose output starts, after white space and comments, with a doctype or
// an html, head or body element fail the render: the document would be
// written twice.
func Document(children templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		// The document writes the stylesheet and the scripts: a call of
		// the page's writes nothing (firstCall).
		if hs, ok := ctx.Value(headKey{}).(*headState); ok {
			hs.styles, hs.scripts = true, true
		}
		var body bytes.Buffer
		if err := children.Render(ctx, &body); err != nil {
			return err
		}
		if writesDocument(body.Bytes()) {
			return errors.New(documentWritten)
		}
		tag := defaultLang
		if set := documentLang.Load(); set != nil {
			tag = *set
		}
		open := `<!DOCTYPE html><html lang="` + templ.EscapeString(tag) + `">`
		if _, err := io.WriteString(w, open+`<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">`); err != nil {
			return err
		}
		stylesheet.Lock()
		styled := stylesheet.name != ""
		stylesheet.Unlock()
		if styled {
			if err := writeStyles(w); err != nil {
				return err
			}
		}
		if err := writeScripts(ctx, w); err != nil {
			return err
		}
		if _, err := io.WriteString(w, "</head><body>"); err != nil {
			return err
		}
		if _, err := body.WriteTo(w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</body></html>")
		return err
	})
}

// writesDocument reports whether b starts, after white space and comments
// (the page region's start comment among them), with a doctype or an html,
// head or body element, in any case: a head or a body would end up inside
// the document's body.
func writesDocument(b []byte) bool {
	for {
		b = bytes.TrimLeft(b, " \t\n\r\f")
		if !bytes.HasPrefix(b, []byte("<!--")) {
			break
		}
		_, n, closed := render.CommentAt(string(b))
		if !closed {
			return false
		}
		b = b[n:]
	}
	lower := asciiLower(b[:min(len(b), len("<!doctype"))])
	if bytes.HasPrefix(lower, []byte("<!doctype")) {
		return true
	}
	for _, tag := range []string{"<html", "<head", "<body"} {
		if bytes.HasPrefix(lower, []byte(tag)) {
			return len(b) == len(tag) || isSpaceByte(b[len(tag)]) || b[len(tag)] == '>' || b[len(tag)] == '/'
		}
	}
	return false
}
