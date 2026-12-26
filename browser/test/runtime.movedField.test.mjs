// The waiting write of a field bound with Lazy or Debounce whose row a block
// moves in a browser without moveBefore: taking the focused field out tells
// change and blur, which is not the visitor leaving it (dom.js isMoving). That
// a browser tells them is browser/e2e/pressWriteMoved_e2e_test.go's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { flushNow } from "../reactive.js";
import { start } from "./testStart.mjs";
import { clock } from "./taskEnd.mjs";
import { comment, h, makeDocument, useMoveBefore, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected

// b0.0 is a block with a row per letter of the second signal; the row c holds
// the field, which is bound to the first with options. b0.1 notes in heard
// what it reads in the first.
const heard = [];
const table = {
  b0: [
    [(s, order, options) => (b) => {
      let o = `<ul>${b.list()}`;
      for (const key of order.get().replace("!", "")) {
        b.row(o.length, key);
        o += `<li data-templstack-key="${key}"><input${key === "c" ? b.bind("value", s, "", options) : ""}></li>`;
        b.rowEnd(o.length);
      }
      return `${o}${b.listEnd()}</ul>`;
    }, ["st", "st", "t"]],
    [(s) => () => heard.push(s.get()), ["st"]],
  ],
};

// opened is a page whose field is typed in and has the focus; order renders
// the rows in another order. As in Chrome, the field tells change, blur and
// focusout as it loses the focus. An ancestor of the rows handles the event
// hears, if given.
const opened = async (t, options, hears = null) => {
  heard.length = 0;
  clock(t, { apis: ["setTimeout", "Date"] });
  useMoveBefore(false);
  t.after(() => useMoveBefore(true));
  const text = [0, "t", ""];
  const field = h("input", { "data-ts-model": `${JSON.stringify([text])} ${options}` });
  const row = (key, input) => h("li", { "data-templstack-key": key }, input);
  const list = h("ul", {}, comment("ts%r "), row("a", h("input", {})), row("b", h("input", {})), row("c", field), comment("/ts%r"));
  const doc = makeDocument(h("html", {}, h("body", {}, h("div", hears === null ? {} : { "data-ts-b0.1": `e ${hears} ${JSON.stringify([text])}` }, comment(`ts% b0.0 ${JSON.stringify([text, [1, "t", "abc"], options])}`), list, comment("/ts%")))));
  withWindow(doc);
  const page = start(doc, table);
  const order = async (keys) => {
    page.signals.get("1").set(keys);
    flushNow();
    await setImmediate();
  };
  await order("abc!");
  const bubble = (type) => {
    for (let node = field; node; node = node.parentNode) node.dispatch(type, { target: field });
  };
  // On a prototype of its own: the runtime reads no member off the node.
  const seen = { active: field, refused: false };
  Object.setPrototypeOf(doc, Object.create(Object.getPrototypeOf(doc), {
    activeElement: {
      get: () => seen.active,
      set: (el) => {
        if (el === field && seen.refused) return;
        const left = seen.active;
        seen.active = el;
        if (left !== field || el === field) return;
        bubble("change");
        field.dispatch("blur");
        bubble("focusout");
      },
    },
  }));
  field.typeInto("typed", 2);
  const rows = () => list.childNodes.filter((node) => node.nodeType === 1).map((node) => node.getAttribute("data-templstack-key")).join("");
  return { doc, seen, field, order, rows, value: () => page.signals.get("0").get() };
};

for (const options of ["lazy", "debounce:20000"]) {
  test(`${options}: a row moved with its field makes no write; the field left does`, async (t) => {
    const p = await opened(t, options);
    await p.order("cba");
    assert.equal(p.rows(), "cba");
    assert.equal(p.doc.activeElement, p.field);
    assert.equal(p.field.value, "typed");
    assert.equal(p.value(), "");
    p.doc.activeElement = null;
    assert.equal(p.value(), "typed");
  });

  test(`${options}: a moved field that does not get the focus back is written`, async (t) => {
    const p = await opened(t, options);
    p.seen.refused = true;
    await p.order("cba");
    assert.equal(p.doc.activeElement, null);
    assert.equal(p.value(), "typed");
  });

  for (const hears of ["change", "focusout"]) {
    test(`${options}: a handler around the rows that hears the move's ${hears} reads the text typed`, async (t) => {
      const p = await opened(t, options, hears);
      await p.order("cba");
      assert.deepEqual(heard, ["typed"]);
      assert.equal(p.value(), "typed");
      assert.equal(p.doc.activeElement, p.field);
    });
  }
}
