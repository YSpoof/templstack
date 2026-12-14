package ui

import (
	"strings"
	"testing"
)

// TestHeadLinkRule: a link counts when it loads a stylesheet: by rel, by
// as="style", or by an event attribute; other links are left out.
func TestHeadLinkRule(t *testing.T) {
	plain := digestOf(t, doc(base))
	for _, link := range []string{
		`<link rel="preload" href="/admin.css" as="style" onload="this.onload=null;this.rel='stylesheet'">`,
		`<link rel="preload" href="/admin.css" as="style">`,
		`<link rel="alternate stylesheet" href="/dark.css" title="Dark">`,
		`<link rel="STYLESHEET" href="/b.css">`,
		`<link href="/x.css" onload="go()">`,
	} {
		if got := digestOf(t, doc(base+link)); got == plain {
			t.Errorf("%s leaves the digest unchanged", link)
		}
	}
	for _, link := range []string{
		`<link rel="modulepreload" href="/a.js">`,
		`<link rel="preload" href="/a.js" as="script">`,
		`<link rel="preload" href="/f.woff2" as="font" crossorigin>`,
		`<link rel="manifest" href="/app.webmanifest">`,
		`<link rel="icon" href="/i.png">`,
		`<link href="/nothing">`,
	} {
		if got := digestOf(t, doc(base+link)); got != plain {
			t.Errorf("%s changes the digest", link)
		}
	}
}

// TestHeadEncodedValues: attribute values are classified after decoding
// character references, as the browser reads them.
func TestHeadEncodedValues(t *testing.T) {
	plain := digestOf(t, doc(base))
	for _, el := range []string{
		`<link rel="&#115;tylesheet" href="/b.css">`,
		`<link rel="&#x53;TYLESHEET" href="/b.css">`,
		`<link rel="preload" as="&#115;tyle" href="/b.css">`,
		`<meta name="&#118;iewport" content="width=device-width">`,
	} {
		if got := digestOf(t, doc(base+el)); got == plain {
			t.Errorf("%s leaves the digest unchanged", el)
		}
	}
	if got := digestOf(t, doc(base+`<meta name="d&#101;scription" content="x">`)); got != plain {
		t.Error("an encoded descriptive meta changes the digest")
	}
	for _, block := range []string{
		`<link rel="&#115;tylesheet" href="/b.css">`,
		`<meta name="&#118;iewport" content="x">`,
		`<link rel="canonical" href="/x" onload="go()">`,
	} {
		if _, err := readBlock([]byte(block), "TOKENTOKENTOKENTOKENTOKEN2"); err == nil || !strings.Contains(err.Error(), "counts toward the head digest") {
			t.Errorf("%s: error %v", block, err)
		}
	}
}
