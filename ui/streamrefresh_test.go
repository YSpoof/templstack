package ui

import (
	"strings"
	"testing"
)

var (
	streamResource = NewResource0("uiStreamRefreshTest.data", func(*Cx) (int, error) { return 1, nil })
	_              = NewStream0("uiStreamRefreshTest.resource", func(cx *Cx, send func(int) error) error {
		cx.Refresh(streamResource)
		return nil
	})
	_ = NewStream0("uiStreamRefreshTest.page", func(cx *Cx, send func(int) error) error {
		cx.RefreshPage()
		return nil
	})
)

// Rule "a stream cannot refresh anything": its answer carries values, not
// refreshes, so cx.Refresh of a shard or of a resource and cx.RefreshPage
// fail the stream alike: ["fail"], no refresh header, a log line that names
// what was asked, and the error hook told with 200.
func TestStreamRefreshFails(t *testing.T) {
	for name, said := range map[string]string{
		"uiStreamTest.refresh":         "cx.Emit and cx.Refresh are not supported in a stream",
		"uiStreamRefreshTest.resource": "cx.Emit and cx.Refresh are not supported in a stream",
		"uiStreamRefreshTest.page":     "cx.RefreshPage is not supported in a stream",
	} {
		log := captureCallLog(t)
		got := recordFailuresAgain(t)
		rw := postStream(name, `[]`, nil)
		if rw.Body.String() != "[\"fail\"]\n" || rw.Header().Get(refreshHeader) != "" || rw.Header().Get(resourcesHeader) != "" || rw.Header().Get(refreshPageHeader) != "" {
			t.Errorf("%s: %q %v", name, rw.Body, rw.Header())
		}
		if !strings.Contains(log.String(), "stream="+name) || !strings.Contains(log.String(), said) {
			t.Errorf("%s: log %s", name, log)
		}
		wantFailures(t, name, got(), Failure{Kind: "stream", Name: name, Status: 200})
	}
}
