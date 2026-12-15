// What a refresh of the page carries (add-refresh-page): the value of a
// two-way binding on an element with an id, when the visitor changed it, onto
// the element of the new page with that id and a binding of the same kind and
// type, unless the server rendered another value for it. The runtime's
// sequence is played here: collect, dispose, start, apply.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { applyCarried, carriedValues } from "../carry.js";
import { bound, comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected, a control's form

const model = (payload, attributes = {}, tag = "input", ...children) => h(tag, { ...attributes, "data-ts-model": JSON.stringify(payload) }, ...children);
const table = { a: [[(s) => s.get(), "s"]] };

// bindBody binds a body of nodes in a document of its own, as a page.
const bindBody = (...nodes) => {
  const body = h("body", {}, ...nodes);
  makeDocument(h("html", {}, body));
  return { body, page: start(body, table, { dev: true }), byId: (id) => body.querySelector(`[id=${id}]`) };
};

// refresh plays a refresh: the new page of nodes takes what the old one
// carries.
const refresh = async (old, ...nodes) => {
  const carried = carriedValues(old.page);
  old.page.dispose();
  const next = bindBody(...nodes);
  applyCarried(next.page, carried);
  await settle();
  return next;
};

const select = (payload, id) => model(payload, { id }, "select", ...["a", "b", "c"].map((v) => h("option", { value: v }, v)));
const person = (name) => [7, "{Name:t,Age:i}", { Name: name, Age: "1" }];
const rows = () => [8, "[{Key:i,Done:b}]", [{ Key: "1", Done: false }, { Key: "2", Done: false }]];
// controls renders one control of each kind, each with an id.
const controls = () => [
  model([[0, "t", "a"]], { id: "text" }),
  model([[1, "i", "3"]], { id: "count", type: "number" }),
  model([[2, "b", false]], { id: "box", type: "checkbox" }),
  model([[3, "t", "x"], "x"], { id: "rx", type: "radio", name: "r" }),
  model([[3, "t", "x"], "y"], { id: "ry", type: "radio", name: "r" }),
  select([[4, "t", "a"]], "pick"),
  model([[5, "t", ""]], { id: "note" }, "textarea"),
  model([[6, "b", false]], { id: "more" }, "details"),
  model([person("Ann"), ["Name"]], { id: "name" }),
  model([rows(), "2", "Done"], { id: "row2", type: "checkbox" }),
];

test("each kind of two-way binding is kept by its id", async () => {
  const old = bindBody(...controls());
  old.byId("text").typeInto("typed", 5);
  old.byId("count").typeInto("7", 1);
  old.byId("box").checked = true;
  old.byId("box").dispatch("change");
  old.byId("ry").checked = true;
  old.byId("ry").dispatch("change");
  old.byId("pick").value = "c";
  old.byId("pick").dispatch("change");
  old.byId("note").typeInto("a note", 6);
  old.byId("more").open = true;
  old.byId("more").dispatch("toggle");
  old.byId("name").typeInto("Zed", 3);
  old.byId("row2").checked = true;
  old.byId("row2").dispatch("change");
  const next = await refresh(old, ...controls());
  const v = (key) => next.page.signals.get(key).get();
  assert.deepEqual([v("0"), v("1"), v("2"), v("3"), v("4"), v("5"), v("6"), v("7").Name, v("8").map((r) => r.Done)], ["typed", 7n, true, "y", "c", "a note", true, "Zed", [false, true]]);
  assert.deepEqual([next.byId("text").value, next.byId("box").checked, next.byId("ry").checked, next.byId("rx").checked, next.byId("more").open], ["typed", true, true, false, true]);
});

test("a control without an id, or a new one of another kind or type, keeps the server's value", async () => {
  const old = bindBody(model([[0, "t", "a"]]), model([[1, "t", "a"]], { id: "kind" }), model([[2, "t", "1"]], { id: "type" }));
  for (const el of old.body.querySelectorAll("input")) el.typeInto("9", 1);
  const next = await refresh(old, model([[0, "t", "a"]]), model([[1, "b", false]], { id: "kind" }, "details"), model([[2, "i", "1"]], { id: "type", type: "number" }));
  assert.deepEqual([next.page.signals.get("0").get(), next.page.signals.get("1").get(), next.page.signals.get("2").get()], ["a", false, 1n]);
});

// The three-way check: the server's own change wins.
test("a value is carried only when the server rendered the same value as before", async () => {
  const old = bindBody(model([[0, "t", "a"]], { id: "same" }), model([[1, "t", "a"]], { id: "changed" }));
  old.byId("same").typeInto("typed", 5);
  old.byId("changed").typeInto("typed", 5);
  const next = await refresh(old, model([[0, "t", "a"]], { id: "same" }), model([[1, "t", "b"]], { id: "changed" }));
  assert.deepEqual([next.byId("same").value, next.byId("changed").value], ["typed", "b"]);
});

// Identities are positional: the tick of row B must not land on row C when
// row A is gone; ids keep it on B.
test("a list that lost its first row keeps each value on its own id", async () => {
  const box = (i, key) => model([[i, "b", false]], { id: `row${key}`, type: "checkbox" });
  const old = bindBody(box(0, "A"), box(1, "B"), box(2, "C"));
  old.byId("rowB").checked = true;
  old.byId("rowB").dispatch("change");
  const next = await refresh(old, box(0, "B"), box(1, "C"));
  assert.deepEqual([next.byId("rowB").checked, next.byId("rowC").checked], [true, false]);
});

test("state a handler set, without a control, is not carried", async () => {
  const old = bindBody(h("p", bound("title", "a.0", [[0, "b", false]])));
  old.page.signals.get("0").set(true); // a dialog opened by code
  const next = await refresh(old, h("p", bound("title", "a.0", [[0, "b", false]])));
  assert.equal(next.page.signals.get("0").get(), false);
});

test("a write a Lazy field holds back is made before the values are read", async () => {
  const old = bindBody(h("input", { id: "lazy", "data-ts-model": `${JSON.stringify([[0, "t", ""]])} lazy` }));
  old.byId("lazy").typeInto("late", 4);
  assert.equal(old.page.signals.get("0").get(), "", "not written yet");
  const next = await refresh(old, h("input", { id: "lazy", "data-ts-model": `${JSON.stringify([[0, "t", ""]])} lazy` }));
  assert.equal(next.page.signals.get("0").get(), "late");
});

// A shard's answer that echoes the value the request sent leaves the value
// the visitor's own: a refresh still carries it.
test("a shard's echo of the visitor's value does not make it the server's", async () => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(h("html", {}, h("body", {}, comment('ts# part 1 [[5,"t","a"]]'), model([["1:0", "t", ""]], { id: "field" }), comment("/ts#"))));
  const body = doc.querySelector("body");
  const page = start(body, table, { fetch });
  const old = { body, page, byId: (id) => body.querySelector(`[id=${id}]`) };
  old.byId("field").typeInto("abc", 3);
  page.signals.get("5").set("b");
  await settle();
  assert.deepEqual(requests[0].body.signals, { "1:0": ["t", "abc"] });
  doc.fragments.set("again", () => [model([["1:0", "t", "abc"]], { id: "field" })]);
  requests[0].respond(200, "text/html", "again");
  await settle();
  const next = await refresh(old, model([["1:0", "t", ""]], { id: "field" }));
  assert.equal(next.byId("field").value, "abc");
});

// An id on several controls (a row component with a written id) carries
// nothing and takes nothing, said once in development; unique ids still
// carry.
test("an id that repeats is not carried, and the report is made once", async (t) => {
  const errors = [];
  const error = console.error;
  console.error = (...args) => errors.push(String(args[0]));
  t.after(() => (console.error = error));
  const rows = () => [0, 1, 2].map((i) => model([[i, "b", false]], { id: "done", type: "checkbox" }));
  const old = bindBody(...rows(), model([[3, "t", ""]], { id: "unique" }));
  old.body.querySelectorAll("[id=done]")[1].checked = true;
  old.body.querySelectorAll("[id=done]")[1].dispatch("change");
  old.byId("unique").typeInto("kept", 4);
  const next = await refresh(old, ...rows(), model([[3, "t", ""]], { id: "unique" }));
  assert.deepEqual(next.body.querySelectorAll("[id=done]").map((box) => box.checked), [false, false, false]);
  assert.equal(next.byId("unique").value, "kept");
  await refresh(next, ...rows());
  assert.deepEqual(errors, ['templstack: two controls share the id "done": nothing is carried for it; ids must be unique']);
});

// A control the new page renders disabled or read-only keeps the server's
// value.
test("a value is not written into a control the new page locks", async () => {
  const controls = (locked) => [
    model([[0, "b", false]], { id: "box", type: "checkbox", ...(locked ? { disabled: "" } : {}) }),
    model([[1, "t", ""]], { id: "text", ...(locked ? { readonly: "" } : {}) }),
  ];
  const old = bindBody(...controls(false));
  old.byId("box").checked = true;
  old.byId("box").dispatch("change");
  old.byId("text").typeInto("typed", 5);
  const next = await refresh(old, ...controls(true));
  assert.deepEqual([next.byId("box").checked, next.byId("text").value], [false, ""]);
});

// A fieldset locks the controls inside it without an attribute of their own.
test("a value is not written into a control a fieldset of the new page disables", async () => {
  const field = (locked) => h("fieldset", locked ? { disabled: "" } : {}, model([[0, "t", ""]], { id: "text" }));
  const old = bindBody(field(false));
  old.byId("text").typeInto("typed", 5);
  const next = await refresh(old, field(true));
  assert.equal(next.byId("text").value, "");
  const open = await refresh(next, field(false));
  assert.equal(open.byId("text").value, "");
});

test("a select's value is not carried when the new select lacks its option", async () => {
  const pick = (...values) => model([[0, "t", "a"]], { id: "pick" }, "select", ...values.map((v) => h("option", { value: v }, v)));
  const old = bindBody(pick("a", "b", "c"));
  old.byId("pick").value = "c";
  old.byId("pick").dispatch("change");
  const next = await refresh(old, pick("a", "b"));
  assert.equal(next.page.signals.get("0").get(), "a");
});

