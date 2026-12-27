package templgen

import (
	"strings"
	"testing"
)

// Rule: //templstack:static, alone or with a reason after it, keeps the
// structure after it on the server; the mark misspelled there (white space
// after the colon or the slashes, a block comment) is an error, since the
// block's code would be public without a word; another word is a comment.
func TestStaticMarkSpellings(t *testing.T) {
	const page = `package p

import "github.com/yspoof/templstack/rx"

templ Page() {
	{{ n := rx.State(ctx, 1) }}
	MARK
	if n.Get() == 1 {
		<p>secret</p>
	}
}
`
	const spaced = "static.templ:7:2: //templstack: static has white space after the colon, so gofmt takes it for a comment and rewrites it as one, which marks nothing: write //templstack:static"
	const near = "static.templ:7:2: this comment reads as a static mark, but a mark is a line comment that starts //templstack:static, with no white space after the slashes or the colon: as written it marks nothing, and the browser would render the block below it"
	const glued = "static.templ:7:2: this static mark has no white space after its word, so it marks nothing, and the browser would render the block below it: write //templstack:static, then a space and the reason"
	for mark, want := range map[string]string{
		"//templstack:static":                          "static",
		"//templstack:static \t":                       "static",
		"//templstack:static because it is a secret":   "static",
		"//templstack:static\tbecause it is a secret":  "static",
		"//templstack: static":                         spaced,
		"//templstack:\tstatic because it is a secret": spaced,
		"// templstack:static":                         near,
		"// templstack: static because it is a secret": near,
		"//templstack :static":                         near,
		"/* templstack:static */":                      near,
		"/*templstack:static*/":                        near,
		"// templstack:static\n\t// the reason":        near,
		"//templstack:static\n\t// holds emails":       "static",
		"//templstack:static\n\n\t/* a */\n\t// b":     "static",
		"//templstack:static\n\t<!-- c -->":            "static",
		"// a\n\t//templstack:static because\n\t// b":  "static",
		"//templstack:static: it is a secret":          glued,
		"//templstack:static:":                         glued,
		"//templstack:static, it is a secret":          glued,
		"// templstack:static: it is a secret":         near,
		"//templstack:staticx":                         "built",
		"//templstack:static-list":                     "built",
		"// templstack:staticx":                        "built",
		"// a templstack:static block":                 "built",
	} {
		t.Run(mark, func(t *testing.T) {
			src := strings.Replace(page, "MARK", mark, 1)
			if want == spaced || want == near || want == glued {
				if err := generateError(t, "static.templ", src); err == nil || !strings.HasSuffix(err.Error(), want) {
					t.Errorf("the error is %v, want %s", err, want)
				}
				return
			}
			_, files, warnings := generateSource(t, "static.templ", src)
			if built := strings.Contains(string(files["static_templ.go"]), "BlockOpen("); built != (want == "built") || len(warnings) > 0 {
				t.Errorf("built %v, warnings %v, want it %s", built, warnings, want)
			}
		})
	}
	// Inside another block, where the comment stands in its body.
	src := strings.Replace(page, "MARK", "if n.Get() > 0 {\n\t\t<ul>\n\t// templstack:static\n\tif n.Get() > 2 {\n\t\t<p>x</p>\n\t}\n\t</ul>\n\t}", 1)
	if err := generateError(t, "static.templ", src); err == nil || !strings.Contains(err.Error(), "static.templ:9:2: this comment reads as a static mark") {
		t.Errorf("nested: the error is %v, want the near mark's", err)
	}
}

// Rule: a mark followed by comments, and then by no structure, is warned
// about at its own place; one before a comment keeps the structure out of
// the blocks around it too.
func TestStaticMarkAcrossComments(t *testing.T) {
	const page = "package p\n\nimport \"github.com/yspoof/templstack/rx\"\n\ntempl Page() {\n\t{{ n := rx.State(ctx, 1) }}\n"
	_, _, warnings := generateSource(t, "static.templ", page+"\t//templstack:static\n\t// a\n\t<p>{ n.Get() }</p>\n}\n")
	if len(warnings) != 1 || warnings[0].Msg != staticAlone || warnings[0].Line != 7 {
		t.Errorf("warnings %v, want %q at line 7", warnings, staticAlone)
	}
	_, files, warnings := generateSource(t, "static.templ", page+"\tif n.Get() > 0 {\n\t\t//templstack:static\n\t\t// holds emails\n\t\tif n.Get() > 1 {\n\t\t\t<p>zebra</p>\n\t\t}\n\t}\n}\n")
	if strings.Contains(string(files["static_templ.go"]), "BlockOpen(") || len(warnings) != 1 || !strings.Contains(warnings[0].Msg, stopStatic) {
		t.Errorf("warnings %v, want the outer block's stop", warnings)
	}
}
