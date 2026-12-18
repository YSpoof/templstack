//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/examples/live_layout/player"
)

// historyDriver hides the Navigation API, so the runtime runs its History
// driver.
const historyDriver = `Object.defineProperty(window, "navigation", { value: undefined, configurable: true });`

// helpers are the functions every step's script uses.
const helpers = `
const pause = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await pause(20); return done(); };
const $ = (selector) => document.querySelector(selector);
const pos = () => Number($(".pos").textContent);
const navigated = (action) => {
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  action();
  return promise;
};
`

// TestLiveLayoutInTheBrowser plays the visitor in headless Chrome, under each
// driver. While the position advances, a navigation to the other page of
// the root layout replaces the page alone: the stream keeps its run, the
// position never goes back to a render's, the slider is the same element,
// and so is the full player's copy of it, the page's scroll container goes
// to the top, and comes back on back. A skip invalidates the live shard:
// the next navigation keeps its newest content and its node, with no
// request. Under the layout that declares the position with State, every
// navigation replaces the body.
func TestLiveLayoutInTheBrowser(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			var shards atomic.Int64
			page := Handler()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/_templstack/shard/liveLayout.now" {
					shards.Add(1)
				}
				page.ServeHTTP(w, r)
			}))
			defer srv.Close()
			defer srv.CloseClientConnections()
			before := ""
			if driver == "history" {
				before = historyDriver
			}
			c := openPage(t, srv.URL+"/", before)
			step := func(script string) string { return c.evaluate("(async () => {" + helpers + script + "})()") }

			got := step(`await until(() => document.documentElement.getAttribute("data-templstack-live") === "open");
const first = pos();
return await until(() => pos() >= first + 0.5);`)
			if got != "true" {
				t.Fatalf("the position does not advance: %s", got)
			}
			starts := player.Starts.Load()
			got = step(`globalThis.e2e = { main: $("main.page"), seek: $(".seek"), full: $(".full .seek") };
e2e.main.scrollTop = 400;
const at = pos();
const swap = await navigated(() => $('nav a[href="/queue"]').click());
const seen = [swap, location.pathname, pos() >= at, $("main.page") === e2e.main, e2e.main.scrollTop, $(".seek") === e2e.seek, Number(e2e.seek.value) >= at, $(".full .seek") === e2e.full];
await pause(500);
return [...seen, pos() >= at + 0.3].join(",");`)
			if want := `"page,/queue,true,true,0,true,true,true,true"`; got != want {
				t.Errorf("forward: got %s, want %s", got, want)
			}
			if now := player.Starts.Load(); now != starts {
				t.Errorf("the stream started again: %d runs, then %d", starts, now)
			}
			got = step(`const at = pos();
const swap = await navigated(() => history.back());
await pause(100);
return [swap, location.pathname, e2e.main.scrollTop, pos() >= at].join(",");`)
			if want := `"page,/,400,true"`; got != want {
				t.Errorf("back: got %s, want %s", got, want)
			}
			asked := shards.Load()
			got = step(`const title = $(".playing").textContent;
$(".next").click();
await until(() => $(".playing").textContent !== title);
const node = $(".playing"), shown = node.textContent;
const swap = await navigated(() => $('nav a[href="/queue"]').click());
await pause(300);
return [swap, shown !== title, $(".playing") === node, $(".playing").textContent === shown].join(",");`)
			if want := `"page,true,true,true"`; got != want {
				t.Errorf("after a skip: got %s, want %s", got, want)
			}
			if n := shards.Load() - asked; n != 1 {
				t.Errorf("%d shard requests for the skip and the swap, want the frame's one", n)
			}
			if now := player.Starts.Load(); now != starts {
				t.Errorf("the stream started again: %d runs, then %d", starts, now)
			}
			got = step(`const other = await navigated(() => $('nav a[href="/plain"]').click());
await pause(1100); // the next render's position differs
const swap = await navigated(() => $('nav a[href="/plain/more"]').click());
return [other, swap, location.pathname].join(",");`)
			if want := `"body,body,/plain/more"`; got != want {
				t.Errorf("with State: got %s, want %s", got, want)
			}
			if errs := c.evaluate(`globalThis.e2eErrors.join(" | ")`); errs != `""` {
				t.Errorf("the page reported: %s", errs)
			}
		})
	}
}

// cdp is a small client of the Chrome DevTools Protocol over
// --remote-debugging-pipe, as examples/structure's test: JSON messages,
// each ended by a NUL byte, written to Chrome's descriptor 3 and read from
// its descriptor 4.
type cdp struct {
	t       *testing.T
	in      *os.File
	out     *bufio.Reader
	next    int
	session string
}

// call sends method with params in the attached session and returns its
// result; events and other answers are skipped.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	c.next++
	message := map[string]any{"id": c.next, "method": method, "params": params}
	if c.session != "" {
		message["sessionId"] = c.session
	}
	data, err := json.Marshal(message)
	if err == nil {
		_, err = c.in.Write(append(data, 0))
	}
	for err == nil {
		var line []byte
		if line, err = c.out.ReadBytes(0); err != nil {
			break
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err = json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil || answer.ID != c.next {
			continue
		}
		if answer.Error != nil {
			err = errors.New(answer.Error.Message)
			break
		}
		return answer.Result
	}
	c.t.Fatalf("%s: %v", method, err)
	return nil
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as JSON text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	var result struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	raw := c.call("Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil || result.ExceptionDetails != nil {
		c.t.Fatalf("evaluate %s: %v %v", expression, err, result.ExceptionDetails)
	}
	text, _ := json.Marshal(result.Result.Value)
	return string(text)
}

// openPage loads url in headless Chrome, muted, attached over the DevTools
// Protocol, with before run first in every document, and waits for the
// runtime's start. Chrome stops at the test's end.
func openPage(t *testing.T, url, before string) *cdp {
	t.Helper()
	browser := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			browser = path
			break
		}
	}
	if browser == "" {
		t.Fatal("this test needs Google Chrome or Chromium; set CHROME to its path")
	}
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(profile) })
	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, browser,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=1000,1000", "--user-data-dir="+profile,
		"--remote-debugging-pipe", "about:blank")
	command.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	t.Cleanup(sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		command.Wait()
	}))
	c := &cdp{t: t, in: in, out: bufio.NewReader(out)}
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(c.call("Target.getTargets", map[string]any{}), &targets); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets.TargetInfos {
		if target.Type == "page" {
			var attached struct {
				SessionID string `json:"sessionId"`
			}
			json.Unmarshal(c.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}), &attached)
			c.session = attached.SessionID
			break
		}
	}
	if c.session == "" {
		t.Fatal("no page to attach to")
	}
	c.call("Page.enable", map[string]any{})
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `globalThis.e2eErrors = []; addEventListener("error", (e) => e2eErrors.push(String(e.message)));` + before})
	c.call("Page.navigate", map[string]any{"url": url})
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready"`) != "true"; {
		if time.Since(start) > 20*time.Second {
			t.Fatal("the runtime was not ready after 20 seconds")
		}
		time.Sleep(25 * time.Millisecond)
	}
	return c
}
