import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { safeUrl } from "../runtime.js";
import { captureErrors, start } from "./testStart.mjs";
import { bound, h, makeDocument, svg, testToken } from "./fakeDom.mjs";

const table = { c: [[(a) => a.get(), "s"]] };

test("event handler attributes, srcdoc and SVG animation values cannot be bound", async (t) => {
  const errors = captureErrors(t);
  const names = ["onclick", "OnLoad", "srcdoc", "values", "to", "from", "by"];
  const elements = names.map((name) => h("p", bound(name, "c.0", [[0, "t", "alert(1)"]])));
  // A permitted binding of the same signal, so there is something to change.
  const allowed = h("p", bound("data-on", "c.0", [[0, "t", "alert(1)"]]));
  const { signals } = start(makeDocument(...elements, allowed), table);
  signals.get("0").set("alert(2)");
  await settle();
  assert.deepEqual(
    errors.map(([message, error]) => [message, error.message]),
    names.map((name) => ["templstack: binding c.0 skipped", `attribute ${name} may not be bound`]),
  );
  for (const [i, name] of names.entries()) assert.equal(elements[i].getAttribute(name), null, name);
  assert.equal(allowed.getAttribute("data-on"), "alert(2)", "names that merely contain these words are fine");
});

// bindAttribute starts a page with one element whose attribute name is bound
// to a text signal, and returns the element and the signal.
const bindAttribute = (tag, name, initial, attributes = {}) => {
  const table = { c: [[(v) => v.get(), "s"]] };
  const el = h(tag, { ...attributes, ...bound(name, "c.0", [[0, "t", ""]]) });
  const { signals } = start(makeDocument(el), table);
  signals.get("0").set(initial);
  return [el, signals.get("0")];
};

test("attribute values follow the shared rules", async () => {
  const [el, s] = bindAttribute("div", "title", 0.5);
  await settle();
  assert.equal(el.getAttribute("title"), "0.5");
  s.set(true);
  await settle();
  assert.equal(el.getAttribute("title"), "");
  s.set(false);
  await settle();
  assert.equal(el.getAttribute("title"), null);
  s.set(-3n);
  await settle();
  assert.equal(el.getAttribute("title"), "-3");
});

test("unsafe URLs are neutralized", async () => {
  const cases = [
    ["javascript:alert(1)", "#"],
    ["JaVaScRiPt:alert(1)", "#"],
    ["  javascript:alert(1)", "#"],
    ["\u0001\njavascript:alert(1)", "#"],
    ["java\tscript:alert(1)", "#"],
    ["java\r\nscript:alert(1)", "#"],
    ["data:text/html,x", "#"],
    ["vbscript:x", "#"],
    ["/path", "/path"],
    ["?q", "?q"],
    ["#f", "#f"],
    ["", ""],
    ["a/b:c", "a/b:c"],
    ["//host/x", "//host/x"],
    ["https://x", "https://x"],
    ["HTTP://x", "HTTP://x"],
    ["mailto:a@b", "mailto:a@b"],
    ["tel:+1", "tel:+1"],
  ];
  for (const name of ["href", "src", "action", "formaction", "poster", "ping", "cite", "data", "xlink:href", "XLink:Href"]) {
    const [el, s] = bindAttribute("a", name, "");
    for (const [url, want] of cases) {
      s.set(url);
      await settle();
      assert.equal(el.getAttribute(name), want, `${name}=${JSON.stringify(url)}`);
    }
  }
  const [title] = bindAttribute("a", "title", "javascript:x");
  await settle();
  assert.equal(title.getAttribute("title"), "javascript:x", "other attributes are not URLs");
});

test("safeUrl", () => {
  assert.equal(safeUrl("1http:x"), true, "a scheme starts with a letter");
  assert.equal(safeUrl("java script:x"), true, "a space ends the scheme");
  assert.equal(safeUrl("ws+x.y-z:x"), false);
});

test("the value property is written only when it differs", async () => {
  const [input, s] = bindAttribute("input", "value", "a", { value: "" });
  await settle();
  assert.equal(input.value, "a");
  assert.equal(input.valueWrites, 0, "an untouched field follows its value attribute");
  input.typeInto("bc", 1);
  s.set("bc");
  await settle();
  assert.equal(input.valueWrites, 0);
  assert.equal(input.selectionStart, 1);
  // A changed field no longer follows the attribute: the property is written.
  s.set("x");
  await settle();
  assert.equal(input.value, "x");
  assert.equal(input.valueWrites, 1);
  s.set(false);
  await settle();
  assert.equal(input.getAttribute("value"), null);
  assert.equal(input.value, "");
});

test("form properties are synced on the first run", () => {
  const table = { c: [[(a) => a.get(), "s"], [(a) => a.get(), "s"]] };
  // The browser restored other state than the server wrote.
  const input = h("input", { value: "server", ...bound("value", "c.0", [[0, "t", "signal"]]) });
  input.typeInto("restored", 2);
  const box = h("input", { type: "checkbox", ...bound("checked", "c.1", [[1, "b", true]]) });
  const area = h("textarea", { ...bound("value", "c.0", [[2, "t", "text"]]) });
  start(makeDocument(input, box, area), table);
  assert.equal(input.value, "signal");
  assert.equal(input.getAttribute("value"), "server", "the attribute is not written");
  assert.equal(box.checked, true);
  assert.equal(box.getAttribute("checked"), null);
  assert.equal(area.value, "text");
});

test("properties are synced only on form fields", async () => {
  for (const [tag, name] of [
    ["progress", "value"],
    ["li", "value"],
    ["button", "value"],
    ["div", "checked"],
    ["input", "selected"],
    ["option", "checked"],
  ]) {
    const [el, s] = bindAttribute(tag, name, "7");
    await settle();
    assert.equal(el.getAttribute(name), "7", `${tag} ${name}`);
    s.set(true);
    await settle();
    assert.equal(el.getAttribute(name), "", `${tag} ${name}`);
    assert.equal(el.valueWrites, 0, `${tag} ${name}`);
    assert.equal(el.checked || el.selected, false, `${tag} ${name}`);
  }
});

test("attribute names keep the case written in the marker", async () => {
  const table = { c: [[(a) => a.get(), "s"]] };
  const shape = svg("svg", { viewBox: "0 0 1 1", ...bound("viewBox", "c.0", [[0, "t", "0 0 1 1"]]) });
  const page = h("div", { ...bound("title", "c.0", [[0, "t", "0 0 1 1"]]) });
  const { signals } = start(makeDocument(shape, page), table);
  signals.get("0").set("0 0 2 2");
  await settle();
  assert.deepEqual(
    shape.attributes.map((a) => [a.name, a.value]),
    [
      ["viewBox", "0 0 2 2"],
      ["data-ts-c.0", `${testToken} b viewBox [[0,"t","0 0 1 1"]]`],
    ],
  );
  assert.equal(page.getAttribute("title"), "0 0 2 2");
});

test("malformed marker attributes are reported and skipped", async (t) => {
  const errors = captureErrors(t);
  const table = { ab12: [[(a) => a.get(), "s"]] };
  const payload = '[[0,"t","x"]]';
  const el = h("p", {
    "data-ts-ab12": `b title ${payload}`, // no index
    "data-ts-ab12.": `b title ${payload}`,
    "data-ts-xy.0": `b title ${payload}`, // not hexadecimal
    "data-ts-AB12.0": `b title ${payload}`, // upper case never comes from the parser
    "data-ts-ab12.0x": `b title ${payload}`,
    "data-ts-ab12.1": `x title ${payload}`, // unknown kind
    "data-ts-ab12.2": "b title", // no payload
    "data-ts-ab12.3": `btitle ${payload}`,
    "data-ts-ab12.4": `b  ${payload}`, // no name
    "data-ts-ab12.0": `b title ${payload}`, // the one valid marker
  });
  const { signals } = start(makeDocument(el), table);
  assert.deepEqual(
    errors.map(([message]) => message),
    [
      "templstack: binding data-ts-ab12 skipped",
      "templstack: binding data-ts-ab12. skipped",
      "templstack: binding data-ts-xy.0 skipped",
      "templstack: binding data-ts-AB12.0 skipped",
      "templstack: binding data-ts-ab12.0x skipped",
      "templstack: binding ab12.1 skipped",
      "templstack: binding ab12.2 skipped",
      "templstack: binding ab12.3 skipped",
      "templstack: binding ab12.4 skipped",
    ],
  );
  signals.get("0").set("y");
  await settle();
  assert.equal(el.getAttribute("title"), "y");
});

test("other data attributes are not markers", (t) => {
  const errors = captureErrors(t);
  start(makeDocument(h("html", { "data-templstack": "ready" }, h("a", { "data-templstack-reload": "", "data-ts": "x" }))), {});
  assert.equal(errors.length, 0);
});

test("checked and selected set the property too", async () => {
  for (const [tag, name] of [
    ["input", "checked"],
    ["option", "selected"],
  ]) {
    const [el, s] = bindAttribute(tag, name, true);
    await settle();
    assert.equal(el.getAttribute(name), "");
    assert.equal(el[name], true);
    s.set(false);
    await settle();
    assert.equal(el.getAttribute(name), null);
    assert.equal(el[name], false);
  }
});
