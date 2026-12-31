package ui

import (
	"context"
	"github.com/yspoof/templstack/internal/render"
	"io"

	"github.com/a-h/templ"
)

// SessionNewsScript returns a component that writes the script element with
// which a page without the runtime (a static login page, a "signed out"
// page) tells the browser's other tabs of a session change that a plain
// net/http handler announced with SessionChanged, as a page with the runtime
// does by itself when it starts:
//
//	<script type="module" src="/_templstack/runtime-HASH/sessionNewsScript.js" nonce="N"></script>
//
// Without a change to tell it does nothing. With a nonce in the context
// (templ.WithNonce) the element carries it. After ui.Scripts in a page of
// the generated handler it writes nothing, and nothing in a shard's own
// answer; before ui.Scripts, or beside it in a plain handler's page, it
// writes the element, whose script then leaves the change to the runtime.
//
// Any handler may render it, also a plain one outside the generated route
// handler; its file comes from Assets, which the generated handler mounts at
// AssetsPath.
func SessionNewsScript() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		// On a csr=false page Scripts writes nothing, though it was called.
		if hs, ok := ctx.Value(headKey{}).(*headState); ok && hs.scripts && !noRuntime(ctx) {
			return nil
		}
		// A shard's answer holds no document: its scripts never run.
		if rc := render.From(ctx); rc != nil && rc.ShardRender {
			return nil
		}
		_, err := io.WriteString(w, `<script type="module" src="`+AssetsPath+runtimeDir()+`/sessionNewsScript.js"`+nonceAttribute(ctx)+`></script>`)
		return err
	})
}
