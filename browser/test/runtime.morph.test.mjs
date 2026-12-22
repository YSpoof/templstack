// A shard rendered again is updated in place (add-shard-morph): the
// scenarios of the shards and browser-runtime specs, through the runtime.
// Element identity (===) proves that an element was kept.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { Element, comment, fakeFetch, h, makeDocument, on, bound, serialize, useMoveBefore, withWindow } from "./fakeDom.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

// same asserts that actual holds the very nodes of expected, in order:
// deepEqual compares two elements by their public fields, not identity.
const same = (actual, expected, message = "not the same nodes") => {
  assert.equal(actual.length, expected.length, message);
  actual.forEach((node, i) => assert.equal(node, expected[i], `${message}: node ${i}`));
};

const runs = { c0: 0 };
const table = {
  c: [
    [(s) => (runs.c0++, s.get()), "s"], // c.0: a value
    [(n) => () => { n.set($.add(n.get(), 1n)); }, "s"], // c.1: counts up
    [(n) => n.get(), "s"], // c.2: an int as text
  ],
};

const reactive = (ref, payload, text) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];
const model = (payload) => ({ "data-ts-model": JSON.stringify(payload) });

// page holds the shard "list" (instance 1, argument: the text signal 0)
// around content, inside <main>. render(build, headers) changes the
// argument and answers the request with the nodes build returns (called
// again for a fallback).
const page = (content, options = {}) => {
  const { fetch, requests } = fakeFetch();
  const main = h("main", {}, comment('ts# list 1 [[0,"t",""]]'), ...content, comment("/ts#"));
  const doc = makeDocument(main);
  const owner = start(doc, table, { fetch, ...options });
  const signals = owner.signals;
  let round = 0;
  const send = async () => {
    signals.get("0").set(`round ${++round}`);
    await settle();
    return requests.at(-1);
  };
  const answer = async (request, build, headers = {}) => {
    doc.fragments.set("again", build);
    request.respond(200, "text/html", "again", "", headers);
    await settle();
  };
  const render = async (build, headers) => answer(await send(), build, headers);
  const content_ = () => main.childNodes.slice(1, -1);
  return { doc, main, signals, requests, send, answer, render, content: content_ };
};

// Scenario "Changed text only".
test("a render that changes one text keeps every element", async () => {
  const p = h("p", {}, "old");
  const ul = h("ul", {}, h("li", { id: "a" }, "x"));
  const { render, content, main } = page([p, ul]);
  const li = ul.childNodes[0];
  await render(() => [h("p", {}, "new"), h("ul", {}, h("li", { id: "a" }, "x"))]);
  same(content(), [p, ul]);
  assert.equal(ul.childNodes[0], li);
  assert.equal(p.textContent, "new");
  assert.equal(main.childNodes.length, 4);
});

// Scenarios "Changed tag" and "Input type changed".
test("a changed tag or input type stands as a new element", async () => {
  const { render, content } = page([h("span", {}, "a"), h("input", { type: "text" })]);
  await render(() => [h("strong", {}, "a"), h("input", { type: "number" })]);
  assert.deepEqual(
    content().map((n) => serialize(n)),
    ["<strong>a</strong>", '<input type="number"></input>'],
  );
});

// Scenario "Search field inside its results".
test("a search field inside its own results keeps focus, text and caret", async () => {
  const field = h("input", { type: "search", value: "", ...model([[0, "t", ""]]) });
  const { doc, signals, requests, answer, content } = page([field, h("ul", {})]);
  field.focus();
  field.typeInto("gol", 3); // the argument changes: a request
  await settle();
  field.setSelectionRange(2, 2); // go|l, while the request is under way
  const writes = field.valueWrites;
  await answer(requests.at(-1), () => [h("input", { type: "search", value: "gol", ...model([[0, "t", "gol"]]) }), h("ul", {}, h("li", {}, "golang"))]);
  assert.equal(content()[0], field);
  assert.equal(doc.activeElement, field);
  assert.equal(field.value, "gol");
  assert.deepEqual([field.selectionStart, field.selectionEnd], [2, 2]);
  assert.equal(field.valueWrites, writes, "the field was not written");
  assert.equal(content()[1].textContent, "golang");
  // The new two-way binding works.
  field.typeInto("go", 2);
  assert.equal(signals.get("0").get(), "go");
});

// Scenarios "Changed unbound field" and "Untouched unbound field".
test("an unbound field keeps typed text; an untouched one shows the new default", async () => {
  const typed = h("input", { value: "" });
  const untouched = h("input", { value: "" });
  const { render } = page([typed, untouched]);
  typed.typeInto("milk", 4);
  await render(() => [h("input", { value: "" }), h("input", { value: "7" })]);
  assert.equal(typed.value, "milk");
  assert.equal(untouched.value, "7");
});

// Scenario "Server resets a bound field".
test("the server resets a bound field of a scope signal the visitor left alone", async () => {
  const draft = h("input", { value: "", ...model([["1:0", "t", ""]]) });
  const { render, signals } = page([draft]);
  draft.typeInto("note", 4);
  await render(() => [h("input", { value: "", ...model([["1:0", "t", ""]]) })]);
  assert.equal(signals.get('"1:0"').get(), "");
  assert.equal(draft.value, "");
});

const row = (key) => h("li", { "data-templstack-key": key }, h("input", { class: key }));

// Scenario "Row added above the focused row".
test("a keyed row added above the focused row keeps its field's focus, caret and text", async () => {
  const rows = [row("a"), row("b")];
  const list = h("ul", {}, rows);
  const { doc, render } = page([list]);
  const field = rows[0].childNodes[0];
  field.focus();
  field.typeInto("milk", 2);
  await render(() => [h("ul", {}, row("new"), row("a"), row("b"))]);
  same(list.childNodes.slice(1), rows);
  assert.equal(list.childNodes[0].getAttribute("data-templstack-key"), "new");
  assert.equal(doc.activeElement, field);
  assert.deepEqual([field.value, field.selectionStart], ["milk", 2]);
});

// Scenario "Focus put back after a move".
test("without moveBefore a moved focused field gets focus and selection back, without scrolling", async (t) => {
  t.after(() => useMoveBefore(true));
  useMoveBefore(false);
  const rows = [row("a"), row("b")];
  const list = h("ul", {}, rows);
  const { doc, render } = page([list]);
  const field = rows[1].childNodes[0];
  field.focus();
  field.typeInto("hello", 1, 3);
  field.setSelectionRange(1, 3, "backward");
  await render(() => [h("ul", {}, row("b"), row("a"))]);
  same(list.childNodes, [rows[1], rows[0]]);
  assert.equal(doc.activeElement, field);
  assert.deepEqual([field.selectionStart, field.selectionEnd, field.selectionDirection], [1, 3, "backward"]);
  assert.deepEqual(field.focusOptions.at(-1), { preventScroll: true });
});

test("a focus restore that throws leaves the update standing and reports no failure", async (t) => {
  t.after(() => useMoveBefore(true));
  useMoveBefore(false);
  const errors = captureErrors(t);
  class Refusing extends Element {
    setSelectionRange() {
      throw new DOMException("refused", "InvalidStateError");
    }
  }
  const field = new Refusing("input");
  const rows = [h("li", { "data-templstack-key": "a" }), h("li", { "data-templstack-key": "b" }, field)];
  const list = h("ul", {}, rows);
  const { doc, render } = page([list]);
  field.focus();
  await render(() => [h("ul", {}, h("li", { "data-templstack-key": "b" }, h("input", {})), h("li", { "data-templstack-key": "a" }))]);
  assert.equal(list.childNodes[0], rows[1], "the update stands");
  assert.equal(doc.activeElement, field, "focused again");
  assert.deepEqual(errors, []);
});

test("a removed focused field is not replaced by another", async () => {
  const field = h("input", { id: "gone" });
  const { doc, render } = page([field]);
  field.focus();
  await render(() => [h("input", { id: "other" })]);
  assert.equal(doc.activeElement, null);
});

// Scenario "Opened details".
test("a details element the visitor opened stays open", async () => {
  const details = h("details", {}, h("summary", {}, "more"));
  const { render, content } = page([details]);
  details.setAttribute("open", "");
  await render(() => [h("details", {}, h("summary", {}, "more"))]);
  assert.equal(content()[0], details);
  assert.equal(details.getAttribute("open"), "");
});

// The morph keeps the live open of a kept details, but a bound open follows
// its signal, as after a replacement.
test("a bound open on a kept details follows its signal after an update", async () => {
  const details = () => h("details", { open: "", ...bound("open", "c.0", [[9, "b", true]]) }, h("summary", {}, "more"));
  const old = details();
  const { render, content, signals } = page([old]);
  old.removeAttribute("open"); // the visitor closed it
  await render(() => [details()]);
  assert.equal(content()[0], old);
  assert.equal(old.getAttribute("open"), "", "the signal is true");
  signals.get("9").set(false);
  await settle();
  assert.equal(old.getAttribute("open"), null);
  signals.get("9").set(true);
  await settle();
  assert.equal(old.getAttribute("open"), "");
});

// aria-current the runtime set on a kept link, which the answer then writes
// itself, is the application's: the marking pass after the update leaves it.
test("aria-current written by the server on a link the runtime had marked stays", async () => {
  const { fetch, requests } = fakeFetch();
  const link = h("a", { href: "/a" });
  const main = h("main", {}, comment('ts# list 1 [[0,"t",""]]'), link, comment("/ts#"));
  const doc = makeDocument(main);
  withWindow(doc, "http://localhost/a");
  const { signals } = start(doc, table, { fetch });
  assert.equal(link.getAttribute("aria-current"), "page", "marked by the runtime");
  signals.get("0").set("x");
  await settle();
  doc.fragments.set("again", () => [h("a", { href: "/b", "aria-current": "page" })]);
  requests.at(-1).respond(200, "text/html", "again");
  await settle();
  assert.equal(main.childNodes[1], link);
  assert.equal(link.getAttribute("href"), "/b");
  assert.equal(link.getAttribute("aria-current"), "page", "the server's attribute stays");
});

// Scenario "Repeated key".
test("in development a repeated key is reported once per update, without the key", async (t) => {
  const errors = captureErrors(t);
  const twice = () => [h("ul", {}, row("a"), row("a")), h("ol", {}, row("a"), row("a"))];
  const { render } = page([h("ul", {}), h("ol", {})], { dev: true });
  await render(twice);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /^templstack: shard list: keys repeat among the children of a ul element/);
  await render(twice);
  assert.equal(errors.length, 2, "once more for the next update");

  const quiet = page([h("ul", {})]);
  await quiet.render(twice);
  assert.equal(errors.length, 2, "nothing outside development");
});

// Scenarios "Old content gone" and "Marker removed from a kept element".
test("a kept element's old marker is removed and its expression no longer runs", async () => {
  const p = h("p", { title: "a", ...bound("title", "c.0", [[5, "t", "a"]]) });
  const { render, signals } = page([p]);
  await render(() => [h("p", { title: "static" })]);
  assert.equal(p.getAttribute("data-ts-c.0"), null);
  const before = runs.c0;
  signals.get("5").set("b");
  await settle();
  assert.equal(runs.c0, before);
  assert.equal(p.getAttribute("title"), "static");
});

// Scenarios "Kept button fires once" and "Kept element with a new marker".
test("a kept element is bound from the new render's markers, with the response's token", async () => {
  const newToken = "NEWTOKENNEWTOKENNEWTOKENNE";
  const button = h("button", { ...on("click", "c.1", [["1:0", "i", "0"]]) });
  const plain = h("button", { class: "plain" });
  const { doc, render, signals, content } = page([button, plain, ...reactive("c.2", [["1:0", "i", "0"]], "0")]);
  doc.markerToken = newToken;
  await render(
    () => [h("button", { ...on("click", "c.1", [["1:0", "i", "0"]]) }), h("button", { class: "plain", ...on("click", "c.1", [["1:0", "i", "0"]]) }), ...reactive("c.2", [["1:0", "i", "0"]], "0")],
    { "X-Templstack-Token": newToken },
  );
  same(content().slice(0, 2), [button, plain]);
  // Every marker in the content carries the response's token.
  const markers = content().flatMap((node) => (node.nodeType === 1 ? node.attributes.filter((a) => a.name.startsWith("data-ts-")).map((a) => a.value) : [node.data]));
  assert.deepEqual(
    markers.filter((m) => !m.includes(newToken)),
    ["0"],
    "only the reactive text's own text lacks it",
  );
  button.dispatch("click");
  await settle();
  assert.equal(signals.get('"1:0"').get(), 1n, "the kept button fires once");
  plain.dispatch("click");
  await settle();
  assert.equal(signals.get('"1:0"').get(), 2n, "the new handler of a kept element fires");
  assert.equal(content()[3].data, "2");
});

// Scenario "Nested shard after an update".
test("a nested shard is released and bound anew with its kept elements, sending nothing", async () => {
  const inner = () => [comment('ts# inner 1.1 [[7,"t","a"]]'), h("i", {}, ...reactive("c.0", [[7, "t", "a"]], "a")), comment("/ts#")];
  const { render, requests, signals, content } = page(inner());
  const i = content()[1];
  const sent = requests.length;
  await render(inner);
  assert.equal(content()[1], i);
  assert.equal(requests.length, sent + 1, "only the outer shard's request");
  const before = runs.c0;
  signals.get("7").set("b");
  await settle();
  assert.equal(requests.length, sent + 2, "one request of the new inner shard");
  assert.equal(runs.c0, before + 1, "one binding of the text runs");
  assert.equal(i.textContent, "b");
});

// Scenario "Kept value through an update".
test("a value the visitor changed during the request is kept and asked for once more", async () => {
  const content = () => [h("button", { ...on("click", "c.1", [["1:0", "i", "0"]]) }), h("span", {}, ...reactive("c.2", [["1:0", "i", "0"]], "0"))];
  const shard = page(content());
  const span = shard.content()[1];
  const request = await shard.send();
  shard.content()[0].dispatch("click");
  await settle();
  await shard.answer(request, content);
  assert.equal(shard.content()[1], span);
  assert.equal(span.textContent, "1");
  assert.equal(shard.signals.get('"1:0"').get(), 1n);
  assert.equal(shard.requests.length, 2, "one follow-up request");
  assert.deepEqual(shard.requests[1].body.signals, { "1:0": ["i", "1"] });
});

// Scenario "Update fails".
test("a failing update replaces the content, binds it and names the shard", async (t) => {
  const errors = captureErrors(t);
  // An element that throws when an attribute is removed, as a browser may
  // for a node it cannot handle.
  class Stubborn extends Element {
    removeAttribute() {
      throw new DOMException("cannot remove", "InvalidStateError");
    }
    removeAttributeNS() {
      throw new DOMException("cannot remove", "InvalidStateError");
    }
  }
  const old = new Stubborn("p");
  old.setAttribute("data-x", "1");
  const { render, content, signals } = page([old, h("b", {})]);
  const response = () => [h("p", {}, "new"), h("button", { ...on("click", "c.1", [["1:0", "i", "0"]]) })];
  await render(response);
  assert.notEqual(content()[0], old);
  assert.deepEqual(
    content().map((n) => [n.localName, n.textContent, n.getAttribute("data-x")]),
    [
      ["p", "new", null],
      ["button", "", null],
    ],
  );
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /^templstack: shard list could not be updated in place/);
  content()[1].dispatch("click");
  await settle();
  assert.equal(signals.get('"1:0"').get(), 1n, "the replaced content is bound");
});

// Scenario "Same keys in two instances".
test("two instances of a shard side by side match their own rows", async () => {
  const { fetch, requests } = fakeFetch();
  const one = [row("a"), row("b")];
  const two = [row("a"), row("b")];
  const main = h("main", {}, comment('ts# list 1 [[0,"t",""]]'), ...one, comment("/ts#"), comment('ts# list 2 [[1,"t",""]]'), ...two, comment("/ts#"));
  const doc = makeDocument(main);
  const { signals } = start(doc, table, { fetch });
  signals.get("1").set("x");
  await settle();
  doc.fragments.set("again", () => [row("b"), row("a")]);
  requests[0].respond(200, "text/html", "again");
  await settle();
  same(main.childNodes.slice(1, 3), one, "the first instance is untouched");
  same(main.childNodes.slice(5, 7), [two[1], two[0]]);
});
