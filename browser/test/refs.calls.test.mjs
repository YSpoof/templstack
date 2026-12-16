// Ref methods of add-browser-calls-two: ScrollIntoView with its options and
// RequestFullscreen, whose promise may reject. The fake's methods record
// their calls; they are set before anything binds, as dom.js caches the
// members it finds.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { Element, h, makeDocument } from "./fakeDom.mjs";
import { dictionary } from "./fakeDomExtra.mjs";

const calls = [];
let refuse = false;
// A browser whose showPopover takes no source (sources "ignored", as Web
// IDL drops an argument a method does not declare), or throws a TypeError
// for an element that is no HTMLElement ("typeError").
let sources = "taken";
Element.prototype.showPopover = function (options) {
  if (sources === "typeError" && options !== undefined) throw new TypeError("not an HTMLElement");
  calls.push(sources === "ignored" || options === undefined ? ["showPopover", this] : ["showPopover", this, options.source]);
};
Element.prototype.scrollIntoView = function (options) {
  calls.push(["scrollIntoView", this, dictionary(options)]);
};
Element.prototype.requestFullscreen = function () {
  calls.push(["requestFullscreen", this]);
  return refuse ? Promise.reject(Object.assign(new Error("refused"), { name: "NotAllowedError" })) : Promise.resolve();
};

// d0.0 to d0.2 scroll the ref with the translator's arguments; d0.3 asks
// for fullscreen, then counts.
const table = {
  d0: [
    [(r) => () => { r.scrollIntoView(); }, ["r"]],
    [(r) => () => { r.scrollIntoView("center", "smooth"); }, ["r"]],
    [(r) => () => { r.scrollIntoView("end"); }, ["r"]],
    [(r, n) => () => { r.requestFullscreen(); n.set(n.get() + 1n); }, ["r", "si"]],
    [(menu, opener) => () => { menu.showPopoverAt(opener); }, ["r", "r"]],
  ],
};
const click = (index, payload) => ({ [`data-ts-d0.${index}`]: `e click ${JSON.stringify(payload)}` });

// Scenarios "Centred and smooth" and "No options".
test("scrollIntoView passes the block and the behavior of its options", (t) => {
  calls.length = 0;
  const item = h("li", { "data-ts-ref": "0" });
  const buttons = [0, 1, 2].map((i) => h("button", click(i, [0])));
  start(makeDocument(item, ...buttons), table);
  for (const button of buttons) button.dispatch("click");
  assert.deepEqual(calls, [
    ["scrollIntoView", item, { block: "nearest", inline: "nearest" }],
    ["scrollIntoView", item, { block: "center", inline: "nearest", behavior: "smooth" }],
    ["scrollIntoView", item, { block: "end", inline: "nearest" }],
  ]);
});

// Scenario "Refused request": the rejection is handled, the handler goes
// on, and development mode says so once.
test("a refused requestFullscreen leaves no unhandled rejection, logged once in development mode", async (t) => {
  const errors = captureErrors(t);
  const unhandled = [];
  const onUnhandled = (reason) => unhandled.push(reason);
  process.on("unhandledRejection", onUnhandled);
  t.after(() => process.off("unhandledRejection", onUnhandled));
  calls.length = 0;
  refuse = true;
  const stage = h("section", { "data-ts-ref": "0" });
  const button = h("button", click(3, [0, [1, "i", "0"]]));
  const doc = makeDocument(stage, button);
  const { signals } = start(doc, table, { dev: true });
  button.dispatch("click");
  button.dispatch("click");
  await settle();
  await settle();
  assert.deepEqual(calls, [["requestFullscreen", stage], ["requestFullscreen", stage]]);
  assert.equal(signals.get("1").get(), 2n);
  assert.deepEqual(unhandled, []);
  assert.deepEqual(errors.map((e) => e[0]), ["templstack: ref 0: requestFullscreen failed: NotAllowedError"]);
});

// Requirement "Popover anchored to an element": the anchor's element is the
// source; without one in the page, or where the browser refuses it with a
// TypeError, the popover opens unanchored.
test("showPopoverAt shows the popover with the anchor's element as its source", () => {
  const menu = h("div", { popover: "", "data-ts-ref": "0" });
  const opener = h("button", { "data-ts-ref": "1" });
  const gone = h("button", { "data-ts-ref": "2" });
  const buttons = [1, 2].map((anchor) => h("button", click(4, [0, anchor])));
  start(makeDocument(menu, opener, gone, ...buttons), table);
  gone.parentNode.removeChild(gone);
  for (const mode of ["taken", "typeError"]) {
    calls.length = 0;
    sources = mode;
    for (const button of buttons) button.dispatch("click");
    assert.deepEqual(calls, [mode === "taken" ? ["showPopover", menu, opener] : ["showPopover", menu], ["showPopover", menu]], mode);
  }
  sources = "taken";
});
