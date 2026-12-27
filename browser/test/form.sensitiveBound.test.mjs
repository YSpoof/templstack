// A sensitive control whose state a signal writes (a two-way binding,
// data-ts-model) inside a block the browser renders again: the render
// writes the signal's state into its attributes, so after a submission
// they hold what was sent. After a 422 in place the runtime empties the
// control instead of giving it its defaults back; its signal follows, and
// the next render writes the empty state (formSensitive.js restoreSensitive).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected
import { parsing } from "./blockFake.mjs";
import { FakeFormData, SubmitEvent, json, response } from "./formFake.mjs";
import { carriedValues } from "../carry.js";

// b.0: a password input bound to pass with a hint that reads it (the block
// renders again while the visitor types), a radio group bound to mode and a
// select bound to plan.
const table = {
  b: [
    [
      (pass, mode, plan) => (b) =>
        `<input type="password" name="Pass"${b.bind("value", pass, null, "")}><span>${b.esc(String(pass.get().length))}</span>` +
        `<input type="radio" name="Mode"${b.bind("group", mode, "x", "")}><input type="radio" name="Mode"${b.bind("group", mode, "y", "")}>` +
        `<select name="Plan"${b.bind("content", plan, null, "")}>${(b.openSelect(), "")}<option${b.option("a")}>a</option><option${b.option("b")}>b</option>${(b.closeSelect(), "")}</select>`,
      ["st", "st", "st"],
    ],
  ],
};

test("a bound sensitive control is emptied after a 422 in place, and the next render writes it empty", async (t) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const form = h(
    "form",
    { method: "post", action: "/?_form=signin", "data-ts-form": '["signin",0,"",[],["Mode","Plan"]]' },
    comment('ts% b.0 [[1,"t",""],[2,"t",""],[3,"t",""]]'),
    comment("/ts%"),
  );
  const doc = makeDocument(h("html", {}, h("body", {}, form)));
  withWindow(doc, "http://localhost/");
  parsing(doc);
  const fetch = () => Promise.resolve(response(422, json, JSON.stringify({ errors: { Pass: "x" } })));
  const { signals } = start(doc, table, { fetch });
  // The signals the visitor's choices wrote: the block renders them into
  // the attributes.
  signals.get("1").set("pw");
  signals.get("2").set("x");
  signals.get("3").set("a");
  await settle();
  const [pass, x, y] = doc.querySelectorAll("input");
  const plan = doc.querySelector("select");
  assert.deepEqual([pass.getAttribute("value"), x.getAttribute("checked"), plan.querySelector("option").getAttribute("selected")], ["pw", "", ""]);
  form.dispatchEvent(new SubmitEvent(null));
  await settle();
  await settle();
  await settle();
  assert.deepEqual(doc.querySelectorAll("input"), [pass, x, y], "the morph keeps the controls");
  // No option holds the emptied signal's "": the select shows what the
  // server's page shows then, its first enabled option.
  assert.deepEqual([pass.value, x.checked, y.checked, plan.value], ["", false, false, "a"]);
  assert.deepEqual(["1", "2", "3"].map((id) => signals.get(id).get()), ["", "", ""]);
  assert.deepEqual([pass.getAttribute("value") ?? "", x.getAttribute("checked"), plan.querySelectorAll("option").map((o) => o.getAttribute("selected"))], ["", null, [null, null]]);
});

// Every model a two-way binding picks (model.js modelFor), with every kind
// of signal it takes, a struct's field (BindField) and a keyed row's
// (BindAt), lazy and debounced: after a 422 in place, neither the control,
// nor its signal, nor the next render's attributes, nor what a refresh of
// the page carries holds what was sent. A model that refuses an empty
// field (a number or range input over a number) shows its signal's zero,
// which the signal gets: the server's f.Values zeroes a sensitive field.
const field = (tag, attrs, inner = "") => (bind) => `<${tag} id="c" name="F"${attrs}${bind}>${tag === "input" ? "" : `${inner}</${tag}>`}`;
const plain = (form, tag, attrs = "", option = "") => (b, s) => field(tag, attrs)(b.bind(form, s, null, option));
const rows = [
  { name: "text, string", type: "t", initial: "", sent: "pw", markup: plain("value", "input") },
  { name: "password, string", type: "t", initial: "", sent: "pw", markup: plain("value", "input", ' type="password"') },
  { name: "text, string, lazy", type: "t", initial: "", sent: "pw", markup: plain("value", "input", "", "lazy") },
  { name: "text, string, debounced", type: "t", initial: "", sent: "pw", markup: plain("value", "input", "", "debounce:50") },
  { name: "textarea, string", type: "t", initial: "", sent: "pw", markup: (b, s) => `<textarea id="c" name="F"${b.bind("content", s, null, "")}>${b.esc(b.boundText())}</textarea>` },
  {
    name: "select, string",
    type: "t",
    // Its placeholder, the option of "", shows at once, as the signal's "".
    atOnce: (el) => el.querySelector("option").selected,
    initial: "",
    sent: "pw",
    markup: (b, s) => `<select id="c" name="F"${b.bind("content", s, null, "")}>${(b.openSelect(), "")}<option${b.option("")}>-</option><option${b.option("pw")}>pw</option>${(b.closeSelect(), "")}</select>`,
  },
  { name: "number, string", type: "t", initial: "", sent: "1234", markup: plain("value", "input", ' type="number"') },
  { name: "range, string", type: "t", initial: "", sent: "70", markup: plain("value", "input", ' type="range"') },
  { name: "number, int", shows: "0", type: "i", initial: "0", sent: 1234n, markup: plain("value", "input", ' type="number"') },
  { name: "number, int, debounced", shows: "0", type: "i", initial: "0", sent: 1234n, markup: plain("value", "input", ' type="number"', "debounce:50") },
  { name: "number, float", shows: "0", type: "f", initial: "0", sent: 12.5, markup: plain("value", "input", ' type="number"') },
  { name: "range, int", shows: "0", type: "i", initial: "0", sent: 70n, markup: plain("value", "input", ' type="range"') },
  { name: "checkbox, bool", type: "b", initial: false, sent: true, markup: plain("checked", "input", ' type="checkbox"') },
  {
    name: "radio, string",
    type: "t",
    initial: "",
    sent: "x",
    markup: (b, s) => `<input id="c" type="radio" name="F"${b.bind("group", s, "x", "")}><input type="radio" name="F"${b.bind("group", s, "y", "")}>`,
  },
  {
    name: "BindField text, string",
    type: "{Name:t,Age:i}",
    initial: { Name: "", Age: "0" },
    sent: Object.freeze({ Name: "pw", Age: 0n }),
    pick: (v) => v.Name,
    markup: (b, s) => field("input", "")(b.bindField("field", s, "Name", "")),
  },
  {
    name: "BindField number, int",
    type: "{Name:t,Age:i}",
    initial: { Name: "", Age: "0" },
    sent: Object.freeze({ Name: "", Age: 1234n }),
    pick: (v) => v.Age,
    markup: (b, s) => field("input", ' type="number"')(b.bindField("field", s, "Age", "")),
  },
  {
    name: "BindAt number, int",
    type: "[{Key:i,Qty:i}]",
    initial: [{ Key: "1", Qty: "0" }],
    sent: Object.freeze([Object.freeze({ Key: 1n, Qty: 1234n })]),
    pick: (v) => v[0].Qty,
    markup: (b, s) => field("input", ' type="number"')(b.bindAt("field", s, 1n, "Qty", "")),
  },
];

for (const row of rows) {
  test(`a bound sensitive control holds nothing sent after a 422 in place: ${row.name}`, async (t) => {
    await import("../blockMarkers.js"); // b.bindField and b.bindAt, as generated code loads them
    const original = globalThis.FormData;
    globalThis.FormData = FakeFormData;
    t.after(() => {
      globalThis.FormData = original;
    });
    const blocks = { b: [[(s, tick) => (b) => (tick.get(), row.markup(b, s)), [`s${row.type}`, "si"]]] };
    const form = h(
      "form",
      { method: "post", action: "/?_form=signin", "data-ts-form": '["signin",0,"",[],["F"]]' },
      comment(`ts% b.0 ${JSON.stringify([[1, row.type, row.initial], [2, "i", "0"]])}`),
      comment("/ts%"),
    );
    const doc = makeDocument(h("html", {}, h("body", {}, form)));
    withWindow(doc, "http://localhost/");
    parsing(doc);
    const fetch = () => Promise.resolve(response(422, json, JSON.stringify({ errors: { F: "x" } })));
    const owner = start(doc, blocks, { fetch });
    const [s, tick] = [owner.signals.get("1"), owner.signals.get("2")];
    const pick = row.pick ?? ((v) => v);
    const sent = pick(row.sent);
    const text = String(sent);
    s.set(row.sent);
    tick.set(1n); // the block renders the sent state into its attributes
    await settle();
    const control = doc.getElementById("c");
    const holds = (el) => (typeof sent === "boolean" || row.type === "t" && el.getAttribute("type") === "radio" ? el.checked : el.value === text);
    assert.ok(holds(control), "the control holds what is sent");
    form.dispatchEvent(new SubmitEvent(null));
    for (let i = 0; i < 4; i++) await settle();
    assert.ok(!holds(control), "the control");
    if (row.atOnce) assert.ok(row.atOnce(control), "at once");
    if (row.shows !== undefined) assert.equal(control.value, row.shows, "its zero");
    assert.ok(!Object.is(pick(s.get()), sent), "the signal");
    tick.set(2n); // the next render
    await settle();
    const now = doc.getElementById("c");
    const attrs = [now.getAttribute("value"), now.getAttribute("checked"), ...now.querySelectorAll("option").filter((o) => o.getAttribute("value") === text).map((o) => o.getAttribute("selected"))];
    const sentAttr = typeof sent === "boolean" || now.getAttribute("type") === "radio" ? attrs[1] !== null : attrs.includes(text) || attrs.slice(2).includes("");
    assert.ok(!sentAttr, `the next render's attributes ${JSON.stringify(attrs)}`);
    for (const { value } of carriedValues(owner.page).values()) assert.ok(!Object.is(pick(value), sent) && value !== text, "what a refresh carries");
  });
}
