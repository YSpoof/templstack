package ui

import (
	"strings"
	"testing"
)

// BenchmarkFrameDigest is the frame digest of a page of ordinary size: a
// head, a layout with a nav and a sidebar, and a page region of 40 rows,
// about 30 kB, with the token in its markers.
func BenchmarkFrameDigest(b *testing.B) {
	const token = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	marker := `<span data-ts-0000000a.0="` + token + ` b title [[0]]">x</span>`
	page := `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>T</title>` +
		`<link rel="stylesheet" href="/a.css"><script type="module" src="/r.js" data-templstack-token="` + token + `"></script></head>` +
		`<body><nav>` + strings.Repeat(`<a href="/x">Item</a> `, 30) + `</nav><aside>` + strings.Repeat(marker, 60) + `</aside>` +
		`<!--ts& ` + token + ` page--><main>` + strings.Repeat(`<p class="row">A row of the page, with some text in it. `+marker+`</p>`, 400) +
		`</main><!--/ts& ` + token + `--><footer>` + strings.Repeat(marker, 20) + `</footer></body></html>`
	hs := &headState{regionStart: "<!--ts& " + token + " page-->", regionEnd: "<!--/ts& " + token + "-->", regions: 1}
	doc := []byte(page)
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	for b.Loop() {
		if frameDigest(doc, hs, `[0,"i","1"]`+"\n", nil, token, "NONCE") == "" {
			b.Fatal("no digest")
		}
	}
}
