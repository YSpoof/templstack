package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The form and the calls of these tests: Case picks what the function does.
var (
	_ = NewForm("uiStayTest.add", func(cx *Cx, in struct{ Case, Name string }) error {
		switch in.Case {
		case "stay":
			cx.Stay()
		case "keepThenStay":
			cx.Stay(KeepValues)
			cx.Stay()
		case "keep":
			cx.Stay(KeepValues, KeepValues)
		case "unknownOption":
			cx.Stay(StayOption(7))
		case "stayThenRedirect":
			cx.Stay()
			cx.Redirect("/done")
		case "redirectThenStay":
			cx.Redirect("/done")
			cx.Stay()
			return Invalid("Name", "is taken")
		case "stayRefresh":
			cx.Refresh(shardNone)
			cx.Stay()
		case "redirectRefresh":
			cx.Refresh(shardNone)
			cx.Redirect("/items")
		}
		return nil
	})
	_ = NewProc0("uiStayTest.proc", func(cx *Cx) int { cx.Stay(); return 0 })
	_ = NewStream0("uiStayTest.stream", func(cx *Cx, send func(int) error) error { cx.Stay(); return nil })
)

// postStay submits Case=c to the form, for the runtime or as a document.
func postStay(c string, runtime bool) *httptest.ResponseRecorder {
	return submit(editPage(false), "/items?_form=uiStayTest.add", "Case="+c, runtime, nil)
}

// Scenarios "Stay without JavaScript" and "Stay with the runtime" of
// "Success answers".
func TestStayAnswers(t *testing.T) {
	rw := postStay("stay", false)
	if rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/items" || rw.Header().Values(stayHeader) != nil {
		t.Errorf("document: %d %v", rw.Code, rw.Header())
	}
	rw = postStay("stay", true)
	if rw.Code != http.StatusNoContent || rw.Header().Get(stayHeader) != "1" || rw.Header().Get("Cache-Control") != "no-store" ||
		rw.Header().Values(redirectHeader) != nil || rw.Body.Len() != 0 {
		t.Errorf("runtime: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
}

// Scenarios "Redirect after a stay" and "Stay after a redirect": the last
// call decides, and a stay does not change a failure.
func TestStayLastCallDecides(t *testing.T) {
	rw := postStay("stayThenRedirect", true)
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/done" || rw.Header().Values(stayHeader) != nil {
		t.Errorf("stay, redirect: %d %v", rw.Code, rw.Header())
	}
	rw = postStay("redirectThenStay", true)
	if rw.Code != http.StatusUnprocessableEntity || rw.Body.String() != `{"errors":{"Name":"is taken"}}` || rw.Header().Values(stayHeader) != nil {
		t.Errorf("redirect, stay, error: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
}

// Scenarios "Stay keeping the values", "Last option wins" and "Unknown
// option".
func TestStayKeepValues(t *testing.T) {
	if rw := postStay("keep", true); rw.Code != http.StatusNoContent || rw.Header().Get(stayHeader) != "keep" {
		t.Errorf("keep: %d %v", rw.Code, rw.Header())
	}
	if rw := postStay("keep", false); rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/items" {
		t.Errorf("keep, document: %d %v", rw.Code, rw.Header())
	}
	if rw := postStay("keepThenStay", true); rw.Header().Get(stayHeader) != "1" {
		t.Errorf("keep, then stay: %v", rw.Header())
	}
	log := captureCallLog(t)
	if rw := postStay("unknownOption", true); rw.Code != http.StatusInternalServerError || !strings.Contains(log.String(), "cx.Stay got the option 7") {
		t.Errorf("unknown option: %d, log %s", rw.Code, log)
	}
}

// Scenario "Stay in a procedure", and the same in a stream: a 500 whose log
// names cx.Stay.
func TestStayOutsideAForm(t *testing.T) {
	log := captureCallLog(t)
	if rw := postCall("uiStayTest.proc", `[]`, nil); rw.Code != http.StatusInternalServerError || !strings.Contains(log.String(), "cx.Stay") {
		t.Errorf("procedure: %d, log %s", rw.Code, log)
	}
	log.Reset()
	if rw := postStream("uiStayTest.stream", `[]`, nil); rw.Code != http.StatusInternalServerError || !strings.Contains(log.String(), "cx.Stay") {
		t.Errorf("stream: %d, log %s", rw.Code, log)
	}
}

// Scenarios "List under the form", "Refresh with a redirect" and "Refresh
// without JavaScript" (server side): only the runtime's stay answer names
// the shards.
func TestStayRefresh(t *testing.T) {
	if rw := postStay("stayRefresh", true); rw.Code != http.StatusNoContent || rw.Header().Get(refreshHeader) != "uiShardTest.none" {
		t.Errorf("runtime stay: %d %v", rw.Code, rw.Header())
	}
	if rw := postStay("redirectRefresh", true); rw.Code != http.StatusNoContent || rw.Header().Values(refreshHeader) != nil {
		t.Errorf("runtime redirect: %d %v", rw.Code, rw.Header())
	}
	if rw := postStay("stayRefresh", false); rw.Code != http.StatusSeeOther || rw.Header().Values(refreshHeader) != nil {
		t.Errorf("document stay: %d %v", rw.Code, rw.Header())
	}
}
