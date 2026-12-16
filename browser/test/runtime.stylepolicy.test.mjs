// Style under a strict policy (add-browser-calls-three, style-object-bounds):
// a policy with style-src 'self' and no style-src-attr 'unsafe-inline'
// leaves the style attribute the server wrote unapplied, while the style
// object stays writable. Only an element with the framework's Style marker
// gets its styles through the style object, parsed from the server's own
// form of the attribute ("name:value;" each); any other element's style
// attribute is written as an attribute, which such a policy blocks.
import { test } from "node:test";
import { setImmediate as settle } from "node:timers/promises";
import assert from "node:assert/strict";
import { morph } from "../morph.js";
import { setStyle, styleProp } from "../style.js";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";
import { blocked, styleWrites } from "./fakeStyle.mjs";

const toggle = (name, ref, payload) => ({ [`data-ts-${ref}`]: `y ${name} ${JSON.stringify(payload)}` });
const table = { a: [[(s) => s.get(), "s"], [(s) => s.get(), "s"]] };

// Scenario "Style attribute not applied": the server's declarations, static
// ones included, reach the style object one by one.
test("a style toggle whose attribute the policy blocked gets its styles at bind", () => {
  styleWrites.length = 0;
  const el = blocked(h("p", { style: "position:fixed;left:40px;top:8px;", ...toggle("left", "a.0", [[0, "t", "40px"]]), ...toggle("top", "a.1", [[1, "t", "8px"]]) }));
  start(withToken(makeDocument(el)), table);
  assert.deepEqual(Object.fromEntries(el.style.properties), { position: "fixed", left: "40px", top: "8px" });
  assert.deepEqual(styleWrites, [
    ["setProperty", "position", "fixed"],
    ["setProperty", "left", "40px"],
    ["setProperty", "top", "8px"],
  ]);
});

// Text that is not the server's form is left alone.
test("a style attribute not in the server's form is not applied", () => {
  styleWrites.length = 0;
  const el = blocked(h("p", { style: "position: fixed; left: 40px", ...toggle("left", "a.0", [[0, "t", "40px"]]) }));
  start(withToken(makeDocument(el)), table);
  assert.equal(el.style.getPropertyValue("position"), "");
});

// morphed returns a kept paragraph morphed into one with next's attributes,
// in a shard answer whose token is testToken.
const morphed = (old, next) => {
  const start = comment("start");
  const end = comment("end");
  const root = h("main", {}, start, old, end);
  makeDocument(root);
  morph(root, start, end, [next], { token: testToken });
  assert.equal(root.childNodes[1], old, "kept");
  return old;
};

// Requirement "Kept style through the style object": only an element with
// the framework's Style marker of the answer's token takes its new style
// through the style object; another one gets the attribute, which a strict
// policy blocks, as on a first load.
test("the morph writes the attribute of a plain element and the style object of a marked one", () => {
  styleWrites.length = 0;
  const plain = morphed(h("p", { style: "width:10px;" }), h("p", { style: "position:fixed;inset:0;" }));
  assert.equal(plain.getAttribute("style"), "position:fixed;inset:0;");
  assert.deepEqual(styleWrites, [], "no style object write");
  const marker = { "data-ts-a.0": `${testToken} y width [[0,"t","20px"]]` };
  const forged = morphed(h("p", { style: "width:10px;" }), h("p", { style: "width:20px;", "data-ts-a.0": `forged y width [[0,"t","20px"]]` }));
  assert.equal(forged.getAttribute("style"), "width:20px;", "a marker without the token is no marker");
  assert.deepEqual(styleWrites, []);
  const marked = morphed(h("p", { style: "width:10px;", ...marker }), h("p", { style: "display:grid;width:20px;", ...marker }));
  assert.deepEqual(Object.fromEntries(marked.style.properties), { display: "grid", width: "20px" });
  assert.equal(marked.getAttribute("style"), "width:10px;", "the attribute was not written");
  assert.deepEqual(styleWrites, [
    ["removeProperty", "width"],
    ["setProperty", "display", "grid"],
    ["setProperty", "width", "20px"],
  ]);
  styleWrites.length = 0;
  const odd = morphed(h("p", { style: "width:10px;", ...marker }), h("p", { style: "width: 20px", ...marker }));
  assert.deepEqual(styleWrites, [], "text not in the server's form: no write");
  assert.equal(odd.style.getPropertyValue("width"), "10px");
});

// Requirement "Empty style value" (style-object-bounds): the element ends
// as the server would render it for the same state. The server writes the
// static declarations, then each reactive value that is not empty; so an
// empty value falls back to the static declaration of the property, or of
// its shorthand, not to nothing. Each case: the static part, the reactive
// properties with their values at render, and the server's attribute.
const cases = [
  ["static only", "display:grid", [], "display:grid;"],
  ["reactive only", "", [["width", "30%"]], "width:30%;"],
  ["same property, a value", "color:red", [["color", "blue"]], "color:red;color:blue;"],
  ["same property, empty", "color:red", [["color", ""]], "color:red;"],
  ["shorthand and longhand", "margin:4px", [["margin-left", "8px"]], "margin:4px;margin-left:8px;"],
];
const styleTable = { e: [[(s) => s.get(), "s"], [(s) => s.get(), "s"]] };
const styledParagraph = (props, attribute) =>
  h("p", { ...(attribute === "" ? {} : { style: attribute }), ...Object.fromEntries(props.map(([name, value], i) => [`data-ts-e.${i}`, `y ${name} ${JSON.stringify([[i, "t", value]])}`])) });

test("after bind the style object is what the browser makes of the server's attribute, with or without a strict policy", () => {
  for (const [label, , props, attribute] of cases) {
    for (const strict of [false, true]) {
      styleWrites.length = 0;
      const el = styledParagraph(props, attribute);
      const want = Object.fromEntries(el.style.properties);
      if (strict) blocked(el);
      start(withToken(makeDocument(el)), styleTable);
      // A Style without reactive pairs writes no marker: under the policy
      // its attribute stays blocked, as any static style attribute.
      const blockedForGood = strict && props.length === 0;
      assert.deepEqual(Object.fromEntries(el.style.properties), blockedForGood ? {} : want, `${label}, strict ${strict}`);
      if (!strict) assert.deepEqual(styleWrites, [], `${label}: nothing written where the attribute applied`);
    }
  }
});

test("a value that becomes empty falls back to the static declaration, and back", async () => {
  const el = styledParagraph([["color", "blue"]], "color:red;color:blue;");
  const { signals } = start(withToken(makeDocument(el)), styleTable);
  assert.equal(el.style.getPropertyValue("color"), "blue");
  signals.get("0").set("");
  await settle();
  assert.equal(el.style.getPropertyValue("color"), "red");
  signals.get("0").set("green");
  await settle();
  assert.equal(el.style.getPropertyValue("color"), "green");
  const empty = styledParagraph([["color", ""]], "color:red;");
  const other = start(withToken(makeDocument(empty)), styleTable);
  assert.equal(empty.style.getPropertyValue("color"), "red", "bind keeps the static value");
  other.signals.get("0").set("blue");
  await settle();
  other.signals.get("0").set("");
  await settle();
  assert.equal(empty.style.getPropertyValue("color"), "red");
});

// A longhand that becomes empty brings its static shorthand back, then
// the other reactive longhands of it that have a value, in the server's
// order.
test("an empty longhand brings back its static shorthand and keeps the other longhands", async () => {
  const el = styledParagraph([["margin-left", "8px"], ["margin-top", "2px"]], "margin:4px;margin-left:8px;margin-top:2px;");
  const { signals } = start(withToken(makeDocument(el)), styleTable);
  styleWrites.length = 0;
  signals.get("0").set("");
  await settle();
  assert.deepEqual(styleWrites, [
    ["removeProperty", "margin-left"],
    ["setProperty", "margin", "4px"],
    ["setProperty", "margin-top", "2px"],
  ]);
});

// answers places el in a region of its own and returns a function that
// morphs it, kept, into next, as a shard answer of testToken does.
const answers = (el) => {
  const start = comment("start");
  const end = comment("end");
  const root = h("main", {}, start, el, end);
  makeDocument(root);
  return (next) => {
    morph(root, start, end, [next], { token: testToken });
    assert.equal(root.childNodes[1], el, "kept");
  };
};
const colorMarker = { "data-ts-e.0": `${testToken} y color [[0,"t",""]]` };

// An answer whose marked element has no style (an empty value, no static
// declarations) leaves it without the styles an earlier answer gave it,
// also for the bindings of its render.
test("a marked element whose answer has no style loses the style of the answer before", () => {
  const el = blocked(h("p", { style: "color:blue;", ...colorMarker }));
  const answer = answers(el);
  answer(h("p", { style: "color:red;", ...colorMarker }));
  assert.equal(el.style.getPropertyValue("color"), "red");
  answer(h("p", { ...colorMarker }));
  const prop = styleProp(el, "color", {}); // the binding of the answer's render
  assert.equal(el.style.getPropertyValue("color"), "", "no color");
  setStyle(el, prop, "green");
  setStyle(el, prop, "");
  assert.equal(el.style.getPropertyValue("color"), "", "red does not come back");
});


// A style written as an attribute in between (an answer without the marker)
// is not taken for the text the element last took through its style object.
test("a marked answer after an unmarked one writes its style again", () => {
  const marker = { "data-ts-e.0": `${testToken} y width [[0,"t","20px"]]` };
  const el = blocked(h("p", { style: "width:10px;", ...marker }));
  const answer = answers(el);
  answer(h("p", { style: "width:20px;", ...marker }));
  answer(h("p", { style: "width:30px;" }));
  assert.equal(el.getAttribute("style"), "width:30px;");
  answer(h("p", { style: "width:20px;", ...marker }));
  assert.equal(el.style.getPropertyValue("width"), "20px");
});

// The runtime removes only the properties it set from the server's text: a
// transition's temporary view-transition-name and what the application's
// own script set stay, and do not stop the server's declarations at bind; a
// binding's value, empty in the next answer, goes.
test("properties the runtime did not set from the server's text survive and do not count", () => {
  const marker = { "data-ts-e.0": `${testToken} y width [[0,"t","10px"]]` };
  const el = blocked(h("p", { style: "display:grid;width:10px;", ...marker }));
  el.style.setProperty("view-transition-name", "templstack-keep-1");
  el.style.setProperty("--own", "1"); // the application's script
  const owner = {};
  styleProp(el, "width", owner);
  assert.equal(el.style.getPropertyValue("width"), "10px", "applied at bind");
  setStyle(el, styleProp(el, "color", owner), "red");
  answers(el)(h("p", { style: "width:20px;", ...marker }));
  assert.deepEqual(Object.fromEntries(el.style.properties), { "view-transition-name": "templstack-keep-1", "--own": "1", width: "20px" });
});
