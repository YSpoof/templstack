// A navigation that changes a render key and stays on the page keeps, as a
// refresh does (carryView.js), the open dialogs and popovers and the focus
// with its selection, by id, under both drivers; not the scroll, which goes
// to the top unless the link says data-templstack-noscroll. A navigation to
// another page keeps none of them.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { settle } from "./navigateRegionFake.mjs";
import { api, history, region } from "./keepStatePages.mjs";

/** extra is region's page with a dialog, a field in it and a popover. */
const extra = (path) => {
  const own = region(path);
  const parts = [h("dialog", { id: "panel" }, h("input", { id: "field" })), h("div", { id: "tip", popover: "" }), h("a", { id: "still", href: "/a?page=4", "data-templstack-noscroll": "" })];
  return { ...own, region: [...own.region, ...parts] };
};

/** view returns what the page shows of what a navigation may keep. */
const view = (doc) => {
  const field = doc.getElementById("field");
  return {
    modal: doc.getElementById("panel").matches(":modal"),
    popover: doc.getElementById("tip").matches(":popover-open"),
    focus: doc.activeElement === field,
    selection: field.selectionStart === undefined ? null : [field.selectionStart, field.selectionEnd],
  };
};

for (const [name, open] of [
  ["History", (t) => history(t, extra)],
  ["Navigation API", (t) => api(t, extra)],
]) {
  test(`${name}: a render-key navigation keeps the open dialog and popover and the focus, not the scroll`, async (t) => {
    const s = await open(t);
    const opened = () => {
      s.doc.getElementById("panel").showModal();
      s.doc.getElementById("tip").showPopover();
      const field = s.doc.getElementById("field");
      field.focus();
      field.setSelectionRange?.(1, 2);
    };
    opened();
    const before = view(s.doc);
    // The History driver scrolls the window itself; the Navigation API's
    // fake leaves the scroll to the browser (navigate.apiRegionScroll.test.mjs).
    const scrolls = typeof s.window.scrollTo === "function";
    if (scrolls) s.window.scrollTo(0, 600);
    s.go("p2");
    await settle();
    assert.deepEqual(view(s.doc), before);
    if (scrolls) assert.equal(s.window.scrollY, 0, "to the top");
    if (scrolls) s.window.scrollTo(0, 300);
    s.go("still");
    await settle();
    assert.deepEqual(view(s.doc), before);
    if (scrolls) assert.equal(s.window.scrollY, 300, "noscroll: where it was");
    s.go("other");
    await settle();
    assert.deepEqual(view(s.doc), { modal: false, popover: false, focus: false, selection: before.selection === null ? null : [0, 0] }, "another page keeps none");
  });
}
