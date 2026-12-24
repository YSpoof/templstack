package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// digestOf returns the digest of a document with head as its head, after
// checking that the head region would not change it.
func digestOf(t *testing.T, d string) string {
	t.Helper()
	got, found := headDigest([]byte(d))
	if !found {
		t.Fatalf("no head in %q", d)
	}
	checkRegionKeepsDigest(t, d)
	return got
}

// TestHeadMetaRule: descriptive meta elements are left out of the digest;
// every other meta counts. A meta is left out only when it has no
// http-equiv and all of its name, property and itemprop attributes are
// descriptive.
func TestHeadMetaRule(t *testing.T) {
	plain := digestOf(t, doc(base))
	for _, meta := range []string{
		`<meta name="description" content="x">`,
		`<meta name="keywords" content="x">`,
		`<meta name="author" content="x">`,
		`<meta name="generator" content="x">`,
		`<meta name="robots" content="noindex">`,
		`<meta property="og:title" content="x">`,
		`<meta name="twitter:card" content="x">`,
		`<meta property="article:author" content="x">`,
		`<meta NAME="Description" content="x">`,
		`<meta name="title" content="x">`,
		`<meta name="application-name" content="x">`,
		`<meta name="google-site-verification" content="x">`,
		`<meta itemprop="name" content="x">`,
		`<meta property="profile:username" content="x">`,
		`<meta property="book:isbn" content="x">`,
		`<meta property="music:duration" content="x">`,
		`<meta property="video:tag" content="x">`,
		`<meta property="product:price" content="x">`,
		`<meta name="citation_title" content="x">`,
		`<meta name="dc.creator" content="x">`,
		`<meta name="dcterms.created" content="x">`,
		`<meta name="msapplication-TileColor" content="x">`,
		`<meta name="apple-mobile-web-app-title" content="x">`,
		`<meta name="description" property="og:title" content="x">`,
	} {
		if got := digestOf(t, doc(base+meta)); got != plain {
			t.Errorf("%s changes the digest", meta)
		}
	}
	for _, meta := range []string{
		`<meta http-equiv="Content-Security-Policy" content="default-src 'self'">`,
		`<meta http-equiv="refresh" content="5">`,
		`<meta name="referrer" content="no-referrer">`,
		`<meta name="viewport" content="width=device-width">`,
		`<meta name="color-scheme" content="dark">`,
		`<meta name="theme-color" content="#000">`,
		`<meta charset="iso-8859-1">`,
		`<meta name="description" http-equiv="refresh" content="5">`,
		`<meta name="viewport" content="width=device-width" property="og:title">`,
		`<meta property="og:title" name="viewport" content="width=device-width">`,
		`<meta itemprop="name" name="referrer" content="no-referrer">`,
		`<meta name="format-detection" content="telephone=no">`,
		`<meta name="apple-mobile-web-app-capable" content="yes">`,
		`<meta name="apple-mobile-web-app-status-bar-style" content="black">`,
		`<meta name="mobile-web-app-capable" content="yes">`,
		`<meta content="x">`,
	} {
		if got := digestOf(t, doc(base+meta)); got == plain {
			t.Errorf("%s leaves the digest unchanged", meta)
		}
	}
}

// TestHeadNonce: the value of a nonce on script, style and link is left out;
// its presence counts.
func TestHeadNonce(t *testing.T) {
	with := func(nonce string) string {
		return doc(`<link rel="stylesheet" href="/a.css" nonce="` + nonce + `"><style nonce="` + nonce + `">p{}</style><script nonce=` + nonce + ` src="/a.js"></script>`)
	}
	if digestOf(t, with("abc")) != digestOf(t, with("xyz123")) {
		t.Error("different nonces give different digests")
	}
	without := doc(`<link rel="stylesheet" href="/a.css"><style>p{}</style><script src="/a.js"></script>`)
	if digestOf(t, with("abc")) == digestOf(t, without) {
		t.Error("a nonce attribute leaves the digest unchanged")
	}
	// Elsewhere a nonce is an attribute like any other.
	if digestOf(t, doc(`<base href="/" nonce="a">`)) == digestOf(t, doc(`<base href="/" nonce="b">`)) {
		t.Error("a nonce on base is left out")
	}
}

// TestHeadNonceRenders: two renders with different nonces give equal
// digests.
func TestHeadNonceRenders(t *testing.T) {
	serve := func(nonce string) string {
		rec := httptest.NewRecorder()
		Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				if _, err := io.WriteString(w, `<!DOCTYPE html><html><head><style nonce="`+nonce+`">p{}</style>`); err != nil {
					return err
				}
				if err := Scripts().Render(ctx, w); err != nil {
					return err
				}
				_, err := io.WriteString(w, "</head><body></body></html>")
				return err
			})
		}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		return headAttr.FindStringSubmatch(rec.Body.String())[1]
	}
	if serve("n1") != serve("n2") {
		t.Error("two renders with different nonces give different digests")
	}
}

// TestHeadBoundaries: raw text and comments before the head are skipped, so
// a head inside them is not the head; the head ends at </head>, or without
// it at <body> or at the end.
func TestHeadBoundaries(t *testing.T) {
	real := `<link rel="stylesheet" href="/a.css">`
	want := digestOf(t, "<html><head>"+real+"</head><body></body></html>")
	for name, d := range map[string]string{
		"head inside a script before":         `<html><script>var s="<head></head>"</script><head>` + real + `</head><body></body></html>`,
		"head inside a comment":               `<html><!-- <head></head> --><head>` + real + `</head><body></body></html>`,
		"head inside a style":                 `<html><style>/* <head><link rel="stylesheet" href="/b.css"></head> */</style><head>` + real + `</head><body></body></html>`,
		"no end tag, body ends it":            `<html><head>` + real + `<body><link rel="stylesheet" href="/b.css"></body></html>`,
		"no end tag, the end ends it":         `<html><head>` + real,
		"head and end tag in raw text before": `<html><textarea><head></head></textarea><head>` + real + `</head><body></body></html>`,
		"end tag in a noscript before":        `<html><noscript></head><link rel="stylesheet" href="/b.css"></noscript><head>` + real + `</head><body></body></html>`,
		"a second head after the first":       `<html><head>` + real + `</head><head><link rel="stylesheet" href="/b.css"></head><body></body></html>`,
	} {
		if got := digestOf(t, d); got != want {
			t.Errorf("%s: digest %s, want %s", name, got, want)
		}
	}
	if _, found := headDigest([]byte(`<html><script>"<head>"</script><body></body></html>`)); found {
		t.Error("a head inside a script before the body is taken for the head")
	}
	if !strings.Contains(doc(base), "<head>") {
		t.Fatal("doc writes no head")
	}
}

// scanTag ends a tag and reads its attributes as the HTML parser does, also
// where an "=" stands before a name: it is the name's first character, and a
// quote after it opens no value.
func TestScanTag(t *testing.T) {
	for markup, want := range map[string]string{
		`<meta name="a>b" x>`: `name="a>b" x`, `<p a = 'B' c=d/>`: `a="b" c="d/"`, `<p a==b>`: `a="=b"`, `</p a>`: `a`,
		`<p ="a>`: `="a`, `<p =a=1>`: `=a="1"`, `<p = a="1">`: `= a="1"`, `<p ==a b>`: `=="a" b`, `<p a="1"=b='>'>`: `a="1" =b=">"`, `<p/=>`: `=`,
	} {
		b := []byte(markup + `b">'>`)
		tg, ok := scanTag(b, string(asciiLower(b)), 0)
		var got []string
		for _, a := range tg.attrs {
			if a.valueStart >= 0 {
				a.name += `="` + a.value + `"`
			}
			got = append(got, a.name)
		}
		if !ok || tg.end != len(markup) || strings.Join(got, " ") != want {
			t.Errorf("%s: %v, end %d, %s, want %s", markup, ok, tg.end, got, want)
		}
	}
}
