package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// benchPage returns a page of n rows as a layout writes it, with the head
// placeholder of hs and rc's token in a marker per row, and hs set up.
func benchPage(n int) (page []byte, hs *headState, rc *render.Context) {
	rc = &render.Context{}
	token := []byte(rc.Token())
	slices.Reverse(token)
	hs = &headState{attr: ` data-templstack-head="` + string(token) + `"`}
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Rows</title><link rel="icon" href="data:,">`)
	for i := range 20 {
		fmt.Fprintf(&b, `<link rel="modulepreload" href="/_templstack/runtime-0123456789ab/m%d.js">`, i)
	}
	b.WriteString(`<script type="module" src="/_templstack/runtime-0123456789ab/runtime.js"` + hs.attr + ` data-templstack-token="` + rc.Token() + `"></script></head><body><main><table><tbody>`)
	for i := range n {
		fmt.Fprintf(&b, `<tr id="row-%d" data-templstack-class="%s row0 [[0],&#34;%d&#34;]"><td class="name">Quarterly report %d</td><td><button type="button" data-templstack-on="%s click ab.1 [[0],&#34;%d&#34;]">Edit</button></td></tr>`, i, rc.Token(), i, i, rc.Token(), i)
	}
	b.WriteString(`</tbody></table></main></body></html>`)
	return []byte(b.String()), hs, rc
}

// BenchmarkFinishHead digests the head of a page of n rows.
func BenchmarkFinishHead(b *testing.B) {
	for _, n := range []int{500, 5000} {
		page, hs, rc := benchPage(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(page)))
			for b.Loop() {
				if _, err := finishHead(page, hs, rc, ""); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
