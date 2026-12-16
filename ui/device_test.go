package ui

import (
	"strings"
	"testing"
	"time"
)

// The browser calls run in the browser only: on the server each panics, as
// ui.Go does.
func TestBrowserCallsPanicOnTheServer(t *testing.T) {
	for name, call := range map[string]func(){
		"ui.CopyText":       func() { CopyText("x") },
		"ui.After":          func() { After(time.Second, func() {}) },
		"ui.Vibrate":        func() { Vibrate(time.Second) },
		"ui.PostToWorker":   func() { PostToWorker("x") },
		"ui.ExitFullscreen": func() { ExitFullscreen() },
	} {
		func() {
			defer func() {
				if p, _ := recover().(string); !strings.Contains(p, name+":") || !strings.Contains(p, "browser only") {
					t.Errorf("%s: panic %q", name, p)
				}
			}()
			call()
		}()
	}
}
