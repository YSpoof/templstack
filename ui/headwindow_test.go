package ui

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// headDigestBefore is headDigest as it was before the scan read a window
// first: removed taken out of the whole document, then all of it scanned
// (scanHeadIn is the former scanHead). checkWindowKeepsScan compares the
// two.
func headDigestBefore(doc []byte, removed ...string) (string, bool) {
	for _, r := range removed {
		if r != "" {
			doc = bytes.ReplaceAll(doc, []byte(r), nil)
		}
	}
	s := scanHeadIn(doc)
	if !s.found {
		return "", false
	}
	canon := s.canon
	if !s.ok {
		canon = append([]byte("raw\x00"), doc...)
	}
	sum := sha256.Sum256(canon)
	return hex.EncodeToString(sum[:12]), true
}

// windowSizes returns the window sizes to try on a document of n bytes
// whose head ends at end: every size up to 64, then sizes about a quarter
// apart, every size from just before end to past its end tag, and the
// last few.
func windowSizes(n, end int) []int {
	var sizes []int
	for w := 1; w <= n+1; {
		sizes = append(sizes, w)
		if w < 64 {
			w++
		} else {
			w = w * 5 / 4
		}
	}
	for w := max(1, end-1); w <= min(n+1, end+8); w++ {
		sizes = append(sizes, w)
	}
	for w := max(1, n-3); w <= n+1; w++ {
		sizes = append(sizes, w)
	}
	return sizes
}

// checkWindowKeepsScan requires that the scan and the digest of d read
// through a window of any size are what reading all of d gave, also with
// strings taken out of d first that cross the window's end: removed, and
// in a document of at most 4 KiB pieces of d itself. checkRegionKeepsDigest
// calls it, so every document of the digest tests is checked.
func checkWindowKeepsScan(t *testing.T, d string, removed ...string) {
	t.Helper()
	doc := []byte(d)
	removals := [][]string{nil, removed}
	if len(d) <= 4<<10 {
		removals = append(removals, []string{"<"}, []string{"head", "</"})
		for _, k := range []int{1, 5, 26} {
			for _, at := range []int{0, len(d) / 3, len(d) - k} {
				if at >= 0 && at+k <= len(d) {
					removals = append(removals, []string{d[at : at+k], "", d[len(d)/4 : len(d)/4+min(k, len(d)-len(d)/4)]})
				}
			}
		}
	}
	old := headWindow
	defer func() { headWindow = old }()
	headWindow = math.MaxInt
	want := scanHead(doc)
	for _, w := range windowSizes(len(doc), want.end) {
		headWindow = w
		if got := scanHead(doc); !reflect.DeepEqual(got, want) {
			t.Fatalf("window %d of %.80q: scan %+v, reading all %+v", w, d, got, want)
		}
		for _, r := range removals {
			wantDigest, wantFound := headDigestBefore(doc, r...)
			if got, found := headDigest(doc, r...); got != wantDigest || found != wantFound {
				t.Fatalf("window %d of %.80q without %q: %q %v, before %q %v", w, d, r, got, found, wantDigest, wantFound)
			}
		}
	}
}

// The scan and the digest read through a window are those of the whole
// document for heads that end past the window, that never end, that hold
// "</head>" in a comment, a quoted attribute or raw text, that cannot be
// scanned (the digest of the whole document), and for a page with its
// placeholder, token and visitor attribute anywhere across the window's end.
func TestHeadWindow(t *testing.T) {
	long := strings.Repeat(`<link rel="stylesheet" href="/a.css">`, 40)
	for _, d := range []string{
		doc(long),
		"<html><head>" + long,
		"<html><head>" + long + "<body><p>x</p>",
		doc(`<!-- </head> --><meta name="x" content="</head>"><script>"</head>"</script><style>/*</head>*/</style>`),
		doc(`<template></head><title>t</title></template>` + long),
		"<html><head>" + long + "<!-- never closed </head><body><p>x</p></body></html>",
		"<html><head>" + long + `<link href="never closed></head><body><p>x</p></body></html>`,
		"<html><head>" + long + "<script>never closed</head><body><p>x</p></body></html>",
		"<!-- </head> --><html><head></head><body></body>",
		"<html><body><head></head></body></html>",
		strings.Repeat("<p>no head</p>", 30),
		"<html><head><title>" + strings.Repeat("İK\xff", 50) + "</title></head><body></body></html>",
	} {
		checkWindowKeepsScan(t, d)
	}
	page, hs, rc := benchPage(40)
	hs.visitor = ` data-templstack-visitor="v"`
	page = bytes.Replace(page, []byte("<title>"), []byte(`<meta name="theme-color" content="red"`+hs.visitor+` data-ts-x="`+rc.Token()+` b content [[0]]"><title>`), 1)
	checkWindowKeepsScan(t, string(page), hs.attr, rc.Token(), hs.visitor)
	old := headWindow
	defer func() { headWindow = old }()
	headWindow = 300
	html, err := finishHead(slices.Clone(page), hs, rc, "")
	headWindow = math.MaxInt
	want, _ := finishHead(slices.Clone(page), hs, rc, "")
	if err != nil || !bytes.Equal(html, want) {
		t.Errorf("finishHead through a window: %v\n%.300s\nwant\n%.300s", err, html, want)
	}
}

// finishHead copies a page for the head region and for the digest's
// attribute, about two and a half times its size, not to digest its head:
// that copied the whole page twice in lower case and three times without
// the token, about six times its size. The process's allocation counter
// also counts what other goroutines allocate meanwhile, which only adds:
// the least of five calls is taken, against five times the page, a margin
// of more than two pages above what finishHead needs.
func TestFinishHeadCopies(t *testing.T) {
	page, hs, rc := benchPage(2000)
	least := uint64(math.MaxUint64)
	for range 5 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		if _, err := finishHead(page, hs, rc, ""); err != nil {
			t.Fatal(err)
		}
		runtime.ReadMemStats(&after)
		least = min(least, after.TotalAlloc-before.TotalAlloc)
	}
	if least > 5*uint64(len(page)) {
		t.Errorf("%d bytes allocated for a page of %d", least, len(page))
	}
}
