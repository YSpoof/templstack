package ui

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
)

// Script returns a component that writes the module script element of one
// of the application's own files, src a path of the site, such as what
// FileSet.URL gives:
//
//	@ui.Script(assets.Static.URL("app.js"))
//
//	<script type="module" src="/static/HASH/app.js" nonce="N"></script>
//
// With a nonce in the context (templ.WithNonce) the element carries it, so
// an application under a content security policy with nonces and
// 'strict-dynamic', which ignores 'self', cannot leave it out. The element
// counts toward the head digest by its address, not its nonce. Put it in
// the head of the document, as ui.Scripts. A src that is not a path of this
// site (another scheme such as javascript:, another host, a control
// character) fails the render and writes nothing.
func Script(src string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if !sitePath(src) {
			return fmt.Errorf("ui.Script(%q): the address must be a path of the site, such as what ui.Files(...).URL gives", src)
		}
		_, err := io.WriteString(w, `<script type="module" src="`+templ.EscapeString(src)+`"`+nonceAttribute(ctx)+`></script>`)
		return err
	})
}

// nonceAttribute returns ` nonce="N"` for the nonce of ctx (templ.WithNonce),
// which an element needs under a content security policy with nonces, or
// "" without one.
func nonceAttribute(ctx context.Context) string {
	if n := templ.GetNonce(ctx); n != "" {
		return ` nonce="` + templ.EscapeString(n) + `"`
	}
	return ""
}

// sitePath reports whether src is a path of the site: one slash first, not
// followed by a slash or backslash (another host), and no control character
// or space, which browsers drop or read differently ("/\t/host").
func sitePath(src string) bool {
	return strings.HasPrefix(src, "/") && !strings.HasPrefix(src, "//") && !strings.HasPrefix(src, `/\`) &&
		!strings.ContainsFunc(src, func(r rune) bool { return r <= ' ' || r == 0x7f })
}
