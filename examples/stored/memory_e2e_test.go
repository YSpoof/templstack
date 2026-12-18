//go:build e2e

package main

import (
	"net/http/httptest"
	"testing"
)

// playingWatch records, at each frame, the text of the favourites page's
// .pagePlaying while it is on screen: any text but the product that plays
// is a flash of the server's initial.
const playingWatch = `(() => {
	window.e2eShown = [];
	const frame = () => {
		const shown = document.querySelector(".pagePlaying");
		if (shown) window.e2eShown.push(shown.textContent);
		requestAnimationFrame(frame);
	};
	requestAnimationFrame(frame);
})()`

// TestMemoryInTheBrowser: the layout's player sets a Memory signal; a
// navigation in place to /favorites shows it from the page's first paint,
// and no storage holds it; a reload starts from initial.
func TestMemoryInTheBrowser(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()
	b := startChrome(t)
	one := b.open(server.URL+"/", true)
	one.front()
	one.click(`.player .play`)
	one.waitFor(`document.querySelector(".player .now").textContent === "p3"`)
	one.evaluate(playingWatch)
	one.click(`nav a[href="/favorites"]`)
	one.waitFor(`location.pathname === "/favorites" && window.e2eShown.length > 2`)
	one.expect(`[...new Set(window.e2eShown)]`, `["p3"]`)
	one.expect(`document.querySelector(".player .now").textContent`, `"p3"`)
	one.expect(`[localStorage.getItem("stored:playing"), sessionStorage.getItem("stored:playing")]`, `[null,null]`)
	one.call("Page.reload", map[string]any{})
	one.waitFor(`document.documentElement.dataset.templstack === "ready" && document.querySelector(".pagePlaying")`)
	one.expect(`document.querySelector(".pagePlaying").textContent`, `""`)
}
