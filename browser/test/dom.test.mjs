// The moveBefore and listener wrappers of dom.js on the fake DOM.
import { test } from "node:test";
import assert from "node:assert/strict";
import { listen, moveBefore, unlisten } from "../dom.js";
import { Element, h, makeDocument, useMoveBefore } from "./fakeDom.mjs";

// media builds a page with a list and returns its parts and the attribute
// writes recorded from then on, as [element id, method, name, value].
const media = (t) => {
  const audio = h("audio", { id: "audio", controls: "" });
  const video = h("video", { id: "video", controls: "controls" });
  const silent = h("video", { id: "silent" });
  const box = h("div", { id: "box", controls: "" }, video, silent);
  const end = h("p", { id: "end" });
  const list = h("main", {}, audio, box, end);
  makeDocument(list);
  const writes = [];
  for (const method of ["setAttribute", "removeAttribute"]) {
    const base = Element.prototype[method];
    t.mock.method(Element.prototype, method, function (...args) {
      writes.push([this.getAttribute("id"), method, ...args]);
      return base.apply(this, args);
    });
  }
  return { audio, video, box, end, list, writes };
};

// Chrome leaves a moved element's native controls blank (dom.js).
test("after moveBefore the controls of moved media elements are set again, with their value", (t) => {
  const { audio, video, box, end, list, writes } = media(t);
  assert.equal(moveBefore(list, audio, end), true);
  assert.equal(moveBefore(list, box, audio), true);
  assert.deepEqual(writes, [
    ["audio", "removeAttribute", "controls"],
    ["audio", "setAttribute", "controls", ""],
    ["video", "removeAttribute", "controls"],
    ["video", "setAttribute", "controls", "controls"],
  ]);
  assert.equal(audio.getAttribute("controls"), "");
  assert.equal(video.getAttribute("controls"), "controls");
});

test("a move by insertion writes no attribute", (t) => {
  t.after(() => useMoveBefore(true));
  useMoveBefore(false);
  const { audio, box, end, list, writes } = media(t);
  assert.equal(moveBefore(list, audio, end), false);
  assert.equal(moveBefore(list, box, audio), false);
  assert.deepEqual(writes, []);
});

test("unlisten takes off the listener added with the same capture", () => {
  const el = h("p");
  makeDocument(el);
  const heard = () => {};
  listen(el, "click", heard, { capture: true, passive: true });
  unlisten(el, "click", heard);
  assert.equal(el.listenerCount("click"), 1, "another listener to the browser");
  unlisten(el, "click", heard, { capture: true });
  assert.equal(el.listenerCount("click"), 0);
  listen(el, "click", heard);
  unlisten(el, "click", heard);
  assert.equal(el.listenerCount("click"), 0);
});
