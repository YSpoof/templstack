// A shard's content that reads the shard's own state (x.Pending(),
// x.Failed()): the answer settles the state before the new content is
// bound, so the bindings of the new content find what the server rendered
// and write nothing during the swap, and a focused button disabled while
// the shard is pending keeps its focus.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, useMoveBefore } from "./fakeDom.mjs";
import { serverUrl } from "../procedure.js";

const table = {
  a: [
    [(x) => (x.pending() ? "busy" : "idle"), "h"], // a.0: text
    [(x) => x.failed(), "h"], // a.1: text
    [(x) => x.pending(), "h"], // a.2: disabled
    [(x) => (x.pending() ? "0.5" : ""), "h"], // a.3: style opacity
    [(x) => x.pending(), "h"], // a.4: class busy
  ],
};

const marker = (kind, name, ref) => ({ [`data-ts-${ref}`]: `${kind} ${name} ["box"]` });

// content is the shard's markup at rest, as the server renders it: the
// button first, or last for "last" (the page's first render), so the morph
// moves it.
const content = (order) => {
  const button = h("button", { "data-templstack-key": "b", ...marker("b", "disabled", "a.2"), ...marker("c", "busy", "a.4"), ...marker("y", "opacity", "a.3") }, "send");
  const others = [h("i", { "data-templstack-key": "a" }, reactive("a.0", ["box"], "idle")), h("u", { "data-templstack-key": "c" }, reactive("a.1", ["box"], ""))];
  return order === "last" ? [...others, button] : [button, ...others];
};

// page shows shard "box" over signal 0; its requests wait for the test.
const page = () => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(h("html", {}, h("body", {}, comment('ts# box 1 [[0,"i","0"]]'), ...content("last"), comment("/ts#"))));
  doc.fragments.set("new", () => content());
  const { signals } = start(doc, table, { fetch });
  const shard = () => requests.filter((r) => String(r.url).startsWith(serverUrl("/_templstack/shard/"))).at(-1);
  const render = async (n) => {
    signals.get("0").set(n);
    await settle();
  };
  const button = () => doc.querySelectorAll("button")[0];
  return { doc, shard, render, button };
};

// The bindings' writes (dom.js's setAttribute, removeAttribute,
// createTextNode and style's setProperty, removeProperty; the morph writes
// through the NS forms), logged while log is set: [what, value] for each
// change. Wrapped before the runtime first reaches them: dom.js caches
// what it found.
let log = null;
const owner = (o, name) => {
  while (!Object.hasOwn(o, name)) o = Object.getPrototypeOf(o);
  return o;
};
const spy = (proto, name, change) => {
  const original = proto[name];
  proto[name] = function (...args) {
    const entry = change(this, ...args);
    if (log !== null && entry !== null) log.push(entry);
    return original.apply(this, args);
  };
};
{
  const el = h("b", {});
  spy(owner(el, "setAttribute"), "setAttribute", (node, name, value) => (node.getAttribute(name) === String(value) ? null : [name, String(value)]));
  spy(owner(el, "removeAttribute"), "removeAttribute", (node, name) => (node.getAttribute(name) === null ? null : [name, null]));
  spy(owner(el.style, "setProperty"), "setProperty", (style, name, value) => (style.getPropertyValue(name) === String(value) ? null : [name, String(value)]));
  spy(owner(el.style, "removeProperty"), "removeProperty", (style, name) => (style.getPropertyValue(name) === "" ? null : [name, null]));
  const doc = makeDocument();
  spy(owner(doc, "createTextNode"), "createTextNode", (_, text) => ["text", text]);
}

const shown = (p) => {
  const b = p.button();
  return { text: p.doc.body.textContent, disabled: b.getAttribute("disabled"), class: b.getAttribute("class") ?? "", opacity: b.style.getPropertyValue("opacity") };
};
const rest = { text: "idlesend", disabled: null, class: "", opacity: "" };

test("the new content of a shard binds with its own state settled: nothing pending or failed is written", async (t) => {
  captureErrors(t); // the 500 is reported
  const p = page();
  await p.render(1n);
  p.shard().respond(500, "text/plain", "500 internal server error");
  await settle();
  assert.deepEqual(shown(p), { ...rest, text: "idlestatus 500send" });
  await p.render(2n);
  assert.deepEqual(shown(p), { text: "busystatus 500send", disabled: "", class: "busy", opacity: "0.5" }, "pending while its request is under way");
  log = [];
  t.after(() => {
    log = null;
  });
  p.shard().respond(200, "text/html", "new");
  await settle();
  await settle();
  const written = log;
  log = null;
  assert.deepEqual(shown(p), { ...rest, text: "sendidle" }, "the failure is gone in the new content");
  const wrote = {
    disabled: (value) => value !== null,
    class: (value) => value?.includes("busy"),
    opacity: (value) => value !== null,
    text: (value) => value === "busy" || value === "status 500",
  };
  const busy = written.filter(([what, value]) => wrote[what]?.(value));
  assert.deepEqual(busy, [], `the bindings wrote no pending or failed state during the swap: ${JSON.stringify(written)}`);
});

// A disabled element refuses focus, as in browsers.
const focusRefusedWhenDisabled = (t) => {
  const el = Object.getPrototypeOf(h("b", {}));
  const focus = el.focus;
  el.focus = function (options) {
    if (this.hasAttribute("disabled")) return;
    focus.call(this, options);
  };
  t.after(() => {
    el.focus = focus;
  });
};

for (const moveBefore of [true, false]) {
  test(`a focused button disabled while its shard is pending keeps focus across the render (moveBefore ${moveBefore})`, async (t) => {
    focusRefusedWhenDisabled(t);
    useMoveBefore(moveBefore);
    t.after(() => useMoveBefore(true));
    const p = page();
    const button = p.button();
    button.focus();
    await p.render(1n);
    assert.equal(button.getAttribute("disabled"), "");
    p.shard().respond(200, "text/html", "new");
    await settle();
    await settle();
    assert.equal(p.doc.body.childNodes[1], button, "the morph moved the button first");
    assert.equal(button.getAttribute("disabled"), null);
    assert.equal(p.doc.activeElement, button);
  });
}
