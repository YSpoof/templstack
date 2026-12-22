package ui

import (
	"maps"
	"net/http"
	"strings"
	"testing"
)

// Begin's refusals of a file's name: a name a real file can have and the
// server does not take is the field error UploadFailed of begin's 422,
// worded for the request, before Begin; a request no browser sends for a
// real file stays a 400.

// wordByLanguage sets, until the test ends, a ProblemText function that
// words in Portuguese for an Accept-Language starting with pt.
func wordByLanguage(t *testing.T) {
	ProblemText(func(cx *Cx, _ string, p Problem) string {
		if strings.HasPrefix(cx.Request().Header.Get("Accept-Language"), "pt") {
			return portuguese[p]
		}
		return ""
	})
	t.Cleanup(func() { ProblemText(nil) })
}

// inPortugueseLanguage asks for Portuguese in Accept-Language.
func inPortugueseLanguage(r *http.Request) { r.Header.Set("Accept-Language", "pt-BR,pt;q=0.9") }

// beginBody is a begin request for the file of JSON name in field.
func beginBody(field, name string) string {
	return `{"field":"` + field + `","name":` + name + `,"type":"image/png","size":3}`
}

func TestBeginWordsFileNames(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	names := map[string]string{
		"a tab":            `"a\tb.png"`,
		"a line break":     `"a\nb.png"`,
		"a C1 control":     `"a\u0085.png"`,
		"a DEL":            `"a\u007fb.png"`,
		"256 bytes":        `"` + strings.Repeat("n", 256) + `"`,
		"a lone surrogate": `"a\ud800.png"`,
	}
	for _, worded := range []bool{false, true} {
		if worded {
			wordByLanguage(t)
		}
		for what, name := range names {
			for _, field := range []string{"Cover", "Files"} {
				for _, edit := range []func(*http.Request){inPortugueseLanguage, nil} {
					want := "could not be uploaded"
					if worded && edit != nil {
						want = portuguese[UploadFailed]
					}
					rw := hook("begin", beginBody(field, name), edit)
					if rw.Code != http.StatusUnprocessableEntity {
						t.Errorf("%s in %s (worded %v): %d %s", what, field, worded, rw.Code, rw.Body)
						continue
					}
					if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); !maps.Equal(errs, map[string]string{field: want}) {
						t.Errorf("%s in %s (worded %v): %v, want %q", what, field, worded, errs, want)
					}
				}
			}
		}
	}
	// No real file has these: a forged request.
	for what, body := range map[string]string{
		"no name":                    beginBody("Cover", `""`),
		"a slash":                    beginBody("Cover", `"a/b.png"`),
		"a NUL":                      beginBody("Cover", `"a\u0000.png"`),
		"raw invalid UTF-8":          beginBody("Cover", "\"a\xff.png\""),
		"a tab in a text field":      beginBody("Title", `"a\tb.png"`),
		"a surrogate in the field":   beginBody(`Cover\ud800`, `"a.png"`),
		"a surrogate in the type":    `{"field":"Cover","name":"a\tb.png","type":"image/\ud800","size":3}`,
		"a tab and a long type":      `{"field":"Cover","name":"a\tb.png","type":"` + strings.Repeat("t", 256) + `","size":3}`,
		"a tab and a negative size":  `{"field":"Cover","name":"a\tb.png","type":"image/png","size":-1}`,
		"a surrogate and no object":  `["a\ud800"]`,
		"a surrogate and a member":   `{"field":"Cover","name":"a\ud800.png","size":3,"owner":"x"}`,
		"a surrogate and bad syntax": `{"field":"Cover","name":"a\ud800.png",`,
	} {
		if rw := hook("begin", body, inPortugueseLanguage); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", what, rw.Code, rw.Body)
		}
	}
	if len(directLog.begun) != 0 {
		t.Errorf("Begin ran for %v", directLog.begun)
	}
}
