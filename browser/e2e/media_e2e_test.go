//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json/v2"
	"image/png"
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// mediaToken is the token of both pages of this test.
const mediaToken = "MEDIATOKENMEDIATOKENMEDIA2"

// mediaPage writes page one or two: a kept, muted audio element with native
// controls, before the content on page one and after it on page two, so
// that the navigation moves it; page two also has an audio element of its
// own, which the test moves with the browser's moveBefore alone.
func mediaPage(name string) string {
	radio := `<audio id="radio" data-templstack-keep="` + mediaToken + `" src="/e2e/long.wav" controls muted preload="auto"></audio>`
	content := `<main id="` + name + `"><a id="toTwo" href="/media/two">two</a></main>`
	body := radio + content
	if name == "two" {
		body = content + radio + `<p id="end"></p><audio id="bare" src="/e2e/long.wav" controls muted preload="auto"></audio>`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + name + `</title>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + mediaToken + `" data-templstack-build="media1" data-templstack-head="mediahead"></script>` +
		`</head><body style="margin:0;background:white">` + body + `</body></html>`
}

func mediaServer() http.Handler {
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc(ui.AssetsPath+"pages.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(`export default ["/media/one","/media/two"];`))
	})
	wav := silentWav(30) // long enough to play through the whole test
	mux.HandleFunc("/e2e/long.wav", func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "long.wav", time.Time{}, bytes.NewReader(wav))
	})
	mux.HandleFunc("/media/{page}", func(w http.ResponseWriter, r *http.Request) {
		page := r.PathValue("page")
		if page != "one" && page != "two" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "media1")
		w.Write([]byte(mediaPage(page)))
	})
	return mux
}

// paintedShare captures the element at selector, once painted, and returns
// the share of its pixels that differ from its most common colour: near 0
// for a flat bar, more where a play button and a time text are drawn.
func paintedShare(c *cdp, selector string) float64 {
	c.t.Helper()
	var box struct {
		X      float64 `json:"x"`
		Y      float64 `json:"y"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	}
	rect := c.evaluate(`(async () => {
  const painted = Promise.withResolvers();
  requestAnimationFrame(() => requestAnimationFrame(painted.resolve));
  await painted.promise;
  const r = document.querySelector(` + "`" + selector + "`" + `).getBoundingClientRect();
  return { x: r.x + scrollX, y: r.y + scrollY, width: r.width, height: r.height };
})()`)
	if err := json.Unmarshal([]byte(rect), &box); err != nil || box.Width == 0 {
		c.t.Fatalf("the box of %s: %s %v", selector, rect, err)
	}
	var shot struct {
		Data string `json:"data"`
	}
	clip := map[string]any{"x": box.X, "y": box.Y, "width": box.Width, "height": box.Height, "scale": 1}
	json.Unmarshal(c.call("Page.captureScreenshot", map[string]any{"format": "png", "clip": clip}), &shot)
	data, err := base64.StdEncoding.DecodeString(shot.Data)
	if err != nil {
		c.t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		c.t.Fatal(err)
	}
	counts := map[[4]uint32]int{}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			counts[[4]uint32{r, g, b, a}]++
		}
	}
	modal := 0
	for _, n := range counts {
		modal = max(modal, n)
	}
	total := bounds.Dx() * bounds.Dy()
	return float64(total-modal) / float64(total)
}

// paintedThreshold lies between the shares of pixels off the bar's colour
// measured in a 300 by 54 audio element in headless Chrome 159: 0.133 with
// painted controls (also 0.132 freshly loaded or moved with insertBefore),
// 0.045 for the blank bar the runtime's move left without the repaint of
// dom.js (and moveBefore alone leaves still, logged by the test: once it
// reads like painted controls, the repaint can go).
const paintedThreshold = 0.09

// TestMediaControlsAfterKeptMoveInTheBrowser: a kept audio element playing
// across a navigation in place, moved with moveBefore, keeps playing and
// shows its native controls painted (Chrome leaves them blank after
// moveBefore unless the runtime sets controls again, dom.js).
func TestMediaControlsAfterKeptMoveInTheBrowser(t *testing.T) {
	srv := loggedServer(t, mediaServer())
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/media/one")
	defer stop()
	// A click on an empty spot of the page: Chrome lets a page play media
	// only after the user interacted with it.
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": 700, "y": 500, "button": "left", "clickCount": 1})
	}
	before := c.evaluate(`(async () => {
  const radio = document.querySelector("#radio");
  while (radio.readyState < 4) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 25); return promise; })();
  radio.muted = true;
  await radio.play();
  while (radio.currentTime < 0.2) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 25); return promise; })();
  globalThis.e2eRadio = radio;
  globalThis.e2ePauses = 0;
  radio.addEventListener("pause", () => globalThis.e2ePauses++);
  globalThis.e2eRecords = [];
  new MutationObserver((records) => e2eRecords.push(...records.map((r) => r.attributeName))).observe(radio, { attributes: true });
  const shown = Promise.withResolvers();
  document.addEventListener("templstack:navigate", shown.resolve, { once: true });
  const time = radio.currentTime;
  document.querySelector("#toTwo").click();
  await shown.promise;
  await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 300); return promise; })();
  return time;
})()`)
	var seen struct {
		Same     bool     `json:"same"`
		Previous string   `json:"previous"`
		Paused   bool     `json:"paused"`
		Time     float64  `json:"time"`
		Pauses   int      `json:"pauses"`
		Records  []string `json:"records"`
	}
	after := c.evaluate(`(() => {
  const radio = document.querySelector("#radio");
  return { same: radio === e2eRadio, previous: radio.previousElementSibling.id, paused: radio.paused, time: radio.currentTime, pauses: e2ePauses, records: e2eRecords };
})()`)
	if err := json.Unmarshal([]byte(after), &seen); err != nil {
		t.Fatal(err)
	}
	t.Logf("time before the navigation %s; after it %s", before, after)
	start, _ := strconv.ParseFloat(before, 64)
	if !seen.Same || seen.Previous != "two" || seen.Paused || seen.Time <= start || seen.Pauses != 0 || !slices.Equal(seen.Records, []string{"controls", "controls"}) {
		t.Errorf("after the navigation the audio is not the same node, moved after the content, playing, further on, without a pause event, with two attribute records")
	}
	kept := paintedShare(c, "#radio")
	c.evaluate(`(async () => {
  const bare = document.querySelector("#bare");
  while (bare.readyState < 4) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 25); return promise; })();
  return true;
})()`)
	fresh := paintedShare(c, "#bare")
	c.evaluate(`(() => { const bare = document.querySelector("#bare"); document.body.moveBefore(bare, document.querySelector("#end")); return true; })()`)
	native := paintedShare(c, "#bare")
	t.Logf("pixels off the bar colour: kept and moved by the runtime %.3f, freshly loaded %.3f, moved by moveBefore alone %.3f", kept, fresh, native)
	if kept < paintedThreshold {
		t.Errorf("the kept audio's controls look blank: %.3f of the pixels off the bar colour, want at least %.3f", kept, paintedThreshold)
	}
}
