package ui

import (
	"encoding/json/v2"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// The direct form formsDirectAbortWrites: its Abort calls cx.Fail for the
// Ref ref:fail.bin and cx.Redirect for ref:redirect.bin.
var _ = NewForm("formsDirectAbortWrites", saveDirect, Direct(DirectUpload{Begin: directHooks.Begin, Complete: directHooks.Complete, Abort: func(cx *Cx, ref string) {
	directLog.aborted = append(directLog.aborted, ref)
	switch ref {
	case "ref:fail.bin":
		cx.Fail(http.StatusForbidden)
	case "ref:redirect.bin":
		cx.Redirect("/signin")
	}
}}))

// The abort hook's answer is 204 whatever Abort does: a cx.Fail or a
// cx.Redirect in it changes nothing and is not logged, and the Abort of
// every later token still runs.
func TestDirectAbortAnswersNoContent(t *testing.T) {
	logged := captureCallLog(t)
	resetDirect()
	withBegin(t, func(cx *Cx, f FileInfo) (Parts, error) {
		return Parts{Ref: "ref:" + f.Name, URLs: []string{"https://s.example/a"}}, nil
	})
	const form = "formsDirectAbortWrites"
	var tokens []string
	for _, file := range []string{"fail.bin", "redirect.bin", "a.bin"} {
		tokens = append(tokens, begun(t, "Cover", file, 3, form).Token)
	}
	body, _ := json.Marshal(map[string]any{"tokens": tokens})
	if rw := hook("abort", string(body), nil, form); rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || rw.Header().Get("Location") != "" {
		t.Errorf("abort: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	if want := []string{"ref:fail.bin", "ref:redirect.bin", "ref:a.bin"}; !reflect.DeepEqual(directLog.aborted, want) {
		t.Errorf("Abort ran for %v, want %v", directLog.aborted, want)
	}
	if strings.Contains(logged.String(), "abort") {
		t.Errorf("logged:\n%s", logged)
	}
}
