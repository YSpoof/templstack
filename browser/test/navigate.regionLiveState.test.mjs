// A layout's live state across a page swap (live-state): the frame digest
// leaves its value out, so the destination's render may start it from
// another value. The kept layout's signal keeps the browser's value: the
// destination's entries never declare it again, its bindings do not run
// with the server's value, and a marker of the new region that captures it
// is bound to the same signal and shows the browser's value at once: the
// region's binding writes on its first run where the server rendered
// another value (wire.js readsKept). So does plain State whose browser
// value moved since the layout was rendered.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { layout, settle, setup, table, text } from "./navigateRegionFake.mjs";

table.e7 = [
  [(s) => (b) => `<i id="blockText">${b.esc(String(s.get()))}</i>`, "s"], // e7.0: if/for body over a signal, as HTML
];

test("a kept layout's live state keeps the browser's value over the destination's initial", async (t) => {
  // The region of /b shows the layout's signal 0 too, as the server
  // rendered it: from the destination's initial.
  const extra = (path) => ({ region: path === "/b" ? [h("span", { id: "echo" }, ...reactive("e2.0", [[0, "i", layout.count]], layout.count))] : [] });
  const s = await setup(t, { extra });
  s.doc.getElementById("inc").dispatch("click");
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "count"), "2");
  const shown = s.doc.getElementById("count").firstChild;
  layout.count = "40"; // the stream moved it on the server
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(text(s.doc, "count"), "2", "not the destination's initial");
  assert.equal(s.doc.getElementById("count").firstChild, shown, "its binding did not write the server's value");
  assert.equal(text(s.doc, "echo"), "2", "the region's marker shows the browser's value at once");
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  assert.deepEqual([text(s.doc, "count"), text(s.doc, "echo")], ["3", "3"], "one signal");
});

test("a region's attribute and block over a kept layout signal show the browser's value at once", async (t) => {
  const entry = () => [[0, "i", layout.count]];
  const extra = (path) => ({
    region:
      path === "/b"
        ? [
            h("meter", { id: "meter", value: layout.count, "data-ts-e2.0": `b value ${JSON.stringify(entry())}` }),
            h("div", { id: "block" }, comment(`ts% e7.0 ${JSON.stringify(entry())}`), h("i", { id: "blockText" }, layout.count), comment("/ts%")),
          ]
        : [],
  });
  const s = await setup(t, { extra });
  for (const n of ["2", "3"]) s.doc.fragments.set(`<i id="blockText">${n}</i>`, () => h("i", { id: "blockText" }, n));
  s.doc.getElementById("inc").dispatch("click");
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  const shown = s.doc.getElementById("count").firstChild;
  layout.count = "40";
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.doc.getElementById("count").firstChild, shown, "the layout's binding did not run again");
  assert.deepEqual([s.doc.getElementById("meter").getAttribute("value"), text(s.doc, "blockText")], ["2", "2"]);
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  assert.deepEqual([s.doc.getElementById("meter").getAttribute("value"), text(s.doc, "blockText")], ["3", "3"]);
});

test("a region's own state keeps the server's value and its rendered text", async (t) => {
  const extra = (path) => ({ region: path === "/b" ? [h("span", { id: "own" }, ...reactive("e2.0", [["0:5", "i", "7"]], "7"))] : [] });
  const s = await setup(t, { extra });
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  const own = s.doc.getElementById("own").childNodes[1];
  assert.equal(text(s.doc, "own"), "7");
  s.click("to/a");
  await settle();
  s.click("to/b");
  await settle();
  assert.equal(text(s.doc, "own"), "7", "declared anew with the server's value");
  assert.notEqual(own, null);
});

// Scenario "Development names the part of the frame that differs": a body
// swap between two pages of one visitor whose frames differ names the
// first part that differs on the console; a page swap says nothing.
for (const differs of [true, false]) {
  test(`development mode on frames that ${differs ? "differ" : "match"}`, async (t) => {
    const parts = (path) => [["start", "a1"], ["ts$ e2.0", differs && path === "/b" ? "bb" : "aa"], ["table 0", "t0"]];
    const s = await setup(t, { parts });
    const lines = [];
    const info = console.info;
    console.info = (line) => lines.push(line);
    t.after(() => (console.info = info));
    s.click("to/b");
    await settle();
    assert.deepEqual(s.swaps.at(-1), ["/b", differs ? "body" : "page"]);
    assert.equal(lines.length, differs ? 1 : 0);
    if (differs) assert.match(lines[0], /their frame differs first at ts\$ e2\.0; .* LiveState/);
  });
}

// After a body swap in development mode, a navigation between two pages
// of one frame replaces the region alone: the page the body swap showed
// is the one compared.
test("development mode: a body swap, then a navigation between two pages of one frame swaps the region", async (t) => {
  const parts = (path) => [["start", path.startsWith("/c") ? "c1" : "a1"], ["table 0", "t0"]];
  const extra = () => ({ region: [h("a", { href: "/c/x", id: "to/cx" })] });
  const s = await setup(t, { parts, extra });
  const info = console.info;
  console.info = () => {};
  t.after(() => (console.info = info));
  s.click("to/c");
  await settle();
  s.click("to/cx");
  await settle();
  assert.deepEqual(s.swaps, [
    ["/c", "body"],
    ["/c/x", "page"],
  ]);
});
