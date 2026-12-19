// An island shown by client state (show-an-island-by-state): a shard placed at
// page level inside an element whose hidden attribute follows state,
// <div hidden?={ tab.Get() != "files" }>@files.Lazy(args, Spinner())</div>.
//
// What these tests can prove and what they cannot. The runtime's part is
// proven: Lazy with a fallback element asks IntersectionObserver for the
// fallback and loads on the first report of an intersection; Defer and
// Component load at bind; Lazy without a fallback element loads at once; a
// toggle of the wrapper's hidden attribute neither renders again nor
// disposes the island. Whether a browser reports NO intersection for an
// element under a hidden ancestor, and reports one when the ancestor is shown,
// is the layout engine's part: node has none. The fake observer below stands
// for it by reading the fake DOM's checkVisibility (an ancestor with the hidden
// attribute: not visible) when the test calls layout(), as a browser reports
// after a layout. The Chrome case TestLazyShardBehindHiddenInRealTime
// (browser/e2e/lazyhidden_e2e_test.go) checks the engine's half.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { bound, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // checkVisibility, isConnected
import { shard } from "./liveFake.mjs";

// observers are the live fake observers; layout reports to each target the
// visibility the fake DOM gives it, when that differs from the last report (the
// first report of a target always happens), as a browser does after layout.
let observers = [];
class LayoutObserver {
  targets = new Map(); // target -> last reported
  connected = true;
  constructor(callback, options) {
    this.callback = callback;
    this.options = options;
    observers.push(this);
  }
  observe(target) {
    this.targets.set(target, undefined);
  }
  disconnect() {
    this.connected = false;
    this.targets.clear();
  }
  deliver() {
    const entries = [];
    for (const [target, last] of this.targets) {
      const isIntersecting = target.checkVisibility();
      if (isIntersecting !== last) entries.push({ target, isIntersecting });
      this.targets.set(target, isIntersecting);
    }
    if (entries.length > 0) this.callback(entries);
  }
}
const layout = async () => {
  for (const o of observers.filter((o) => o.connected)) o.deliver();
  await settle();
  await settle();
};

// change sets a signal, lets the update write the attribute, then lays out.
const change = async (signal, value) => {
  signal.set(value);
  await settle();
  await layout();
};

const table = {
  c: [[(tab) => tab.get() !== "files", "s"]], // hidden?={ tab.Get() != "files" }
};

// panel starts a page with a tab signal 0 ("docs": the panel is hidden at
// first, "files": shown) and a shard "files" with the signal 1 as its
// argument inside a wrapper div whose hidden attribute follows the tab. words
// and fallback are the placement's.
const panel = (t, words, fallback, tab = "docs") => {
  globalThis.IntersectionObserver = LayoutObserver;
  t.after(() => delete globalThis.IntersectionObserver);
  observers = [];
  const { fetch, requests } = fakeFetch(() => [200, "text/html", "<p>new</p>"]);
  const wrapper = h("div", { id: "panel", ...(tab === "files" ? {} : { hidden: "" }), ...bound("hidden", "c.0", [[0, "t", tab]]) }, shard("files", "1", words, [[1, "t", "x"]], ...fallback));
  const doc = makeDocument(wrapper);
  doc.fragments.set("<p>new</p>", () => [h("p", { id: "content" }, "new")]);
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  return { doc, wrapper, owner, requests, tab: owner.signals.get("0"), arg: owner.signals.get("1") };
};

const spinner = () => [h("i", { id: "spinner" }, "...")];

// (a)
test("Lazy with a fallback element under a hidden wrapper sends nothing at bind", async (t) => {
  const { requests, wrapper, doc } = panel(t, ["lazy"], spinner());
  await layout();
  assert.equal(wrapper.hasAttribute("hidden"), true);
  assert.equal(observers.length, 1);
  assert.deepEqual([...observers[0].targets.keys()], [doc.getElementById("spinner")]);
  assert.equal(requests.length, 0);
  await layout();
  assert.equal(requests.length, 0, "a later layout of the same page changes nothing");
});

// (b)
test("showing the wrapper loads the island once and shows its content", async (t) => {
  const { requests, wrapper, doc, tab } = panel(t, ["lazy"], spinner());
  await layout();
  tab.set("files");
  await settle();
  assert.equal(wrapper.hasAttribute("hidden"), false, "the switch is the reactive attribute's: no request for it");
  assert.equal(requests.length, 0, "the observer has not reported yet");
  await layout();
  assert.equal(requests.length, 1);
  assert.equal(doc.getElementById("content").textContent, "new");
  assert.equal(doc.getElementById("spinner"), null, "the fallback is gone");
  assert.deepEqual(requests[0].body.args, [[1, "t", "x"]]);
  assert.equal(observers[0].connected, false, "the observer is released after the load");
});

// (c)
test("hiding and showing again sends no second request and keeps the content; a loaded island stays subscribed while hidden", async (t) => {
  const { requests, wrapper, doc, tab, arg } = panel(t, ["lazy"], spinner());
  await change(tab, "files");
  assert.equal(requests.length, 1);
  const content = doc.getElementById("content");
  await change(tab, "docs");
  assert.equal(wrapper.hasAttribute("hidden"), true);
  await change(tab, "files");
  assert.equal(wrapper.hasAttribute("hidden"), false);
  assert.equal(requests.length, 1, "no second request");
  assert.equal(doc.getElementById("content"), content, "the content stayed");
  // Hidden again: the island still follows its arguments.
  await change(tab, "docs");
  await change(arg, "y");
  assert.equal(requests.length, 2, "a change of its argument asks while the panel is hidden");
  assert.deepEqual(requests[1].body.args, [[1, "t", "y"]]);
});

// (d)
test("Defer under a hidden wrapper loads at bind", async (t) => {
  const { requests } = panel(t, ["defer"], spinner());
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(observers.length, 0, "no observer: Defer does not wait for the viewport");
});

test("a shard placed with Component is no different: it loads at bind, hidden or not", async (t) => {
  // Component's marker is Defer's: the view writes no fallback.
  const { requests } = panel(t, ["defer"], []);
  await settle();
  assert.equal(requests.length, 1);
});

// (e)
test("Lazy without a fallback element loads at once although the wrapper is hidden", async (t) => {
  const withText = panel(t, ["lazy"], ["loading"]);
  await settle();
  assert.equal(withText.requests.length, 1, "a text fallback has no element to observe");
  assert.equal(withText.wrapper.hasAttribute("hidden"), true);
  const none = panel(t, ["lazy"], []);
  await settle();
  assert.equal(none.requests.length, 1, "nil fallback: the same");
  assert.equal(observers.length, 0);
});

// (f)
test("toggling the wrapper's hidden renders the island neither again nor disposes it", async (t) => {
  const { requests, wrapper, doc, tab } = panel(t, ["lazy"], spinner());
  await layout();
  const fallback = doc.getElementById("spinner");
  const [observer] = observers;
  for (let i = 0; i < 3; i++) {
    await change(tab, i % 2 === 0 ? "docs" : "other");
    await change(tab, "docs");
  }
  assert.equal(doc.getElementById("spinner"), fallback, "before the load: the same fallback element");
  assert.equal(observer.connected, true, "before the load: the same observer, still waiting");
  assert.equal(observers.length, 1);
  assert.equal(requests.length, 0);
  await change(tab, "files");
  assert.equal(requests.length, 1);
  const content = doc.getElementById("content");
  const [open, close] = [wrapper.firstChild, wrapper.lastChild];
  for (let i = 0; i < 3; i++) {
    await change(tab, "docs");
    await change(tab, "files");
  }
  assert.equal(doc.getElementById("content"), content, "after the load: the same element");
  assert.deepEqual([wrapper.firstChild, wrapper.lastChild], [open, close], "the shard's markers stay");
  assert.equal(content.isConnected, true);
  assert.equal(requests.length, 1);
  assert.equal(observers.length, 1, "no observer made after the first");
});

test("a wrapper shown at first loads when the observer reports it", async (t) => {
  const { requests, wrapper } = panel(t, ["lazy"], spinner(), "files");
  assert.equal(wrapper.hasAttribute("hidden"), false);
  await settle();
  assert.equal(requests.length, 0, "not before the observer reports");
  await layout();
  assert.equal(requests.length, 1);
});
