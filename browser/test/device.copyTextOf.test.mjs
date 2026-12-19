// ui.CopyTextOf (browser/device.js copyText given a ref): the text of the
// ref's element, read when the handler runs, written to a fake clipboard;
// what ui.CopyText does with a string is device.test.mjs's.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { bindRef, decodeRef } from "../refs.js";
import { h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";

// withGlobal makes globalThis[name] value for the rest of the test.
const withGlobal = (t, name, value) => {
  const original = Object.getOwnPropertyDescriptor(globalThis, name);
  Object.defineProperty(globalThis, name, { value, configurable: true, writable: true });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, name, original);
    else delete globalThis[name];
  });
};

// clipboard makes a fake clipboard that records what is written.
const clipboard = (t) => {
  const written = [];
  withGlobal(t, "navigator", { clipboard: { writeText: async (text) => written.push(text) } });
  return written;
};

// live is the run of a handler whose page is shown.
const live = () => ({ timers: { owner: { disposed: false } } });

// page makes the global document of the elements.
const page = (t, ...elements) => withGlobal(t, "document", makeDocument(h("html", {}, h("body", {}, ...elements))));

test("copyTextOf copies the element's text without the white space around it", async (t) => {
  const written = clipboard(t);
  page(t, h("code", { id: "link" }, "\n    https://example.test/i/42  \n  "), h("p", { id: "two" }, " a ", h("b", {}, " b "), "\tc\n"));
  assert.equal(await $.copyText(live(), $.byID("link")), true);
  assert.equal(await $.copyText(live(), $.byID("two")), true);
  assert.deepEqual(written, ["https://example.test/i/42", "a  b \tc"]);
});

test("copyTextOf copies the value of an input or a textarea", async (t) => {
  const written = clipboard(t);
  page(t, h("input", { id: "secret" }), h("textarea", { id: "notes" }, " typed "));
  globalThis.document.getElementById("secret").value = "  s3cret ";
  assert.equal(await $.copyText(live(), $.byID("secret")), true);
  assert.equal(await $.copyText(live(), $.byID("notes")), true);
  assert.deepEqual(written, ["  s3cret ", " typed "]);
});

// A captured ref reads the element its render bound.
test("copyTextOf reads the element of a captured ref", async (t) => {
  const written = clipboard(t);
  const el = h("code", {}, " abc ");
  page(t, el);
  const ctx = { signals: new Map(), page: { disposed: false }, owner: { onDispose: () => () => {} }, dev: false };
  bindRef(el, "7", ctx);
  assert.equal(await $.copyText(live(), decodeRef("7", ctx)), true);
  assert.deepEqual(written, ["abc"]);
});

// An element not in the page copies nothing: false, as a refused write.
test("copyTextOf resolves to false when the element is not in the page", async (t) => {
  const written = clipboard(t);
  page(t);
  assert.equal(await $.copyText(live(), $.byID("gone")), false);
  const ctx = { signals: new Map(), page: { disposed: true }, owner: { onDispose: () => () => {} }, dev: false };
  bindRef(h("code", {}, "x"), "8", ctx);
  assert.equal(await $.copyText(live(), decodeRef("8", ctx)), false);
  assert.deepEqual(written, []);
});

test("copyTextOf resolves to false when the browser refuses the write or has no clipboard", async (t) => {
  page(t, h("code", { id: "link" }, "x"));
  withGlobal(t, "navigator", { clipboard: { writeText: () => Promise.reject(new DOMException("no activation", "NotAllowedError")) } });
  assert.equal(await $.copyText(live(), $.byID("link")), false);
  withGlobal(t, "navigator", {});
  assert.equal(await $.copyText(live(), $.byID("link")), false);
});
