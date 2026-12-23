// What a refresh of the page keeps of the view (refresh-keeps-open-dialogs):
// the open dialogs and popovers, opened again the same way on the elements
// of the new page with their ids; the focus and its selection; the scroll.
// The refresh's sequence is navigate.refresh.test.mjs's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { noteView, restoreView } from "../carryView.js";
import { h, makeDocument } from "./fakeDom.mjs";
import { scrolling } from "./fakeDomExtra.mjs"; // also isConnected, dialogs and popovers

// reopen opens what noted names on the page of doc, as the refresh does.
const reopen = (doc, open) => restoreView(doc, { focus: null, scroll: null, open });

// refresh-keeps-open-dialogs: what is open on the old page opens again, the
// same way, on the element of the new page with its id and tag.
test("open dialogs and popovers with a unique id open again the same way", () => {
  const old = makeDocument(
    h(
      "html",
      {},
      h(
        "body",
        {},
        h("dialog", { id: "modal" }),
        h("dialog", { id: "plain" }),
        h("div", { id: "pop", popover: "" }),
        h("dialog", {}),
        h("dialog", { id: "twice" }),
        h("p", { id: "twice" }),
        h("dialog", { id: "gone" }),
        h("dialog", { id: "retagged" }),
        h("div", { id: "unpopped", popover: "" }),
        h("dialog", { id: "closed" }),
      ),
    ),
  );
  const at = (doc, id) => doc.querySelectorAll(`[id=${id}]`)[0];
  at(old, "modal").showModal();
  at(old, "plain").show();
  at(old, "pop").showPopover();
  old.querySelectorAll("dialog")[2].show(); // the one without an id
  at(old, "twice").show();
  at(old, "gone").show();
  at(old, "retagged").show();
  at(old, "unpopped").showPopover();
  const noted = noteView(old).open;
  assert.deepEqual(
    noted.map(({ el, ...rest }) => [el === at(old, rest.id), rest]),
    [
      { id: "modal", tag: "dialog", method: "showModal" },
      { id: "plain", tag: "dialog", method: "show" },
      { id: "pop", tag: "div", method: "showPopover" },
      { id: "gone", tag: "dialog", method: "show" },
      { id: "retagged", tag: "dialog", method: "show" },
      { id: "unpopped", tag: "div", method: "showPopover" },
    ].map((rest) => [true, rest]),
  );
  const next = makeDocument(
    h(
      "html",
      {},
      h(
        "body",
        {},
        h("dialog", { id: "modal" }),
        h("dialog", { id: "plain" }),
        h("div", { id: "pop", popover: "" }),
        h("dialog", { id: "twice" }),
        h("div", { id: "retagged" }),
        h("div", { id: "unpopped" }),
        h("dialog", { id: "closed" }),
      ),
    ),
  );
  reopen(next, noted);
  const state = (id) => {
    const el = at(next, id);
    return [el.hasAttribute("open"), el.matches(":modal"), el.matches(":popover-open")];
  };
  assert.deepEqual(
    ["modal", "plain", "pop", "twice", "retagged", "unpopped", "closed"].map(state),
    [
      [true, true, false],
      [true, false, false],
      [false, false, true],
      [false, false, false],
      [false, false, false],
      [false, false, false],
      [false, false, false],
    ],
  );
});

// A modal dialog opened again focuses its first field, the caret at the
// end: the selection noted before the refresh still returns.
test("a field focused already gets its selection back", () => {
  const doc = makeDocument(h("html", {}, h("body", {}, h("input", { id: "field" }))));
  const field = doc.getElementById("field");
  field.typeInto("hello", 5);
  field.focus();
  field.setSelectionRange(1, 3, "forward");
  const noted = noteView(doc);
  field.setSelectionRange(5, 5);
  restoreView(doc, noted);
  assert.deepEqual([doc.activeElement === field, field.selectionStart, field.selectionEnd, field.selectionDirection], [true, 1, 3, "forward"]);
});

// The scroll is put back at once, not animated by a smooth scroll-behavior;
// an engine that refuses the options object gets the two numbers.
test("the scroll is put back instantly, or with two numbers where the options are refused", (t) => {
  const doc = makeDocument(h("html", {}, h("body", {})));
  const root = doc.documentElement;
  t.after(() => Object.assign(scrolling, { calls: [], refuseOptions: false }));
  scrolling.calls = [];
  restoreView(doc, { focus: null, scroll: [4, 150], open: [] });
  assert.deepEqual([scrolling.calls, root.scrollLeft, root.scrollTop], [[[{ left: 4, top: 150, behavior: "instant" }]], 4, 150]);
  Object.assign(scrolling, { calls: [], refuseOptions: true });
  restoreView(doc, { focus: null, scroll: [0, 30], open: [] });
  assert.deepEqual([scrolling.calls, root.scrollLeft, root.scrollTop], [[[{ left: 0, top: 30, behavior: "instant" }], [0, 30]], 0, 30]);
});

// A dialog or popover the new page does not render (under a hidden element
// or in a closed details) stays closed: a modal one would make the page
// inert with nothing on screen.
test("a dialog or popover the new page does not render is not opened again", () => {
  const page = (...wrapped) => makeDocument(h("html", {}, h("body", {}, ...wrapped)));
  const old = page(h("dialog", { id: "a" }), h("dialog", { id: "b" }), h("div", { id: "c", popover: "" }), h("dialog", { id: "d" }));
  for (const id of ["a", "b", "d"]) old.getElementById(id).showModal();
  old.getElementById("c").showPopover();
  const noted = noteView(old).open;
  const next = page(
    h("section", { hidden: "" }, h("dialog", { id: "a" })),
    h("details", {}, h("summary", {}), h("dialog", { id: "b" })),
    h("section", { hidden: "" }, h("div", { id: "c", popover: "" })),
    h("details", { open: "" }, h("dialog", { id: "d" })),
  );
  reopen(next, noted);
  const state = (id) => [next.getElementById(id).hasAttribute("open"), next.getElementById(id).matches(":popover-open")];
  assert.deepEqual(["a", "b", "c", "d"].map(state), [[false, false], [false, false], [false, false], [true, false]]);
  assert.equal(next.getElementById("d").matches(":modal"), true);
});

// A popover or dialog whose new render carries hidden (its state was reset:
// a toast back to empty and hidden) stays closed: open, it would sit in the
// top layer with nothing on screen, and no effect runs to close it. One the
// new render shows opens again; one the new page's code opened is left.
test("a dialog or popover whose new render is hidden is not opened again", () => {
  const page = (...els) => makeDocument(h("html", {}, h("body", {}, ...els)));
  const old = page(h("div", { id: "toast", popover: "" }), h("div", { id: "shown", popover: "" }), h("div", { id: "own", popover: "" }), h("dialog", { id: "modal" }));
  for (const id of ["toast", "shown", "own"]) old.getElementById(id).showPopover();
  old.getElementById("modal").showModal();
  const noted = noteView(old).open;
  const next = page(
    h("div", { id: "toast", popover: "", hidden: "" }),
    h("div", { id: "shown", popover: "" }),
    h("div", { id: "own", popover: "" }),
    h("dialog", { id: "modal", hidden: "" }),
  );
  next.getElementById("own").showPopover(); // the new page's own code
  reopen(next, noted);
  const state = (id) => [next.getElementById(id).hasAttribute("open"), next.getElementById(id).matches(":popover-open")];
  assert.deepEqual(["toast", "shown", "own", "modal"].map(state), [[false, false], [false, true], [false, true], [false, false]]);
});

// A modal dialog inside a kept element that a browser without moveBefore
// moved (removed and inserted again) is open but no longer modal: it is
// made modal again, the same node.
test("a kept modal dialog moved without moveBefore is modal again", () => {
  const dialog = h("dialog", { id: "a" });
  const kept = h("div", {}, dialog);
  const doc = makeDocument(h("html", {}, h("body", {}, kept)));
  dialog.showModal();
  const noted = noteView(doc).open;
  doc.body.insertBefore(kept, null); // removed, then inserted
  assert.deepEqual([dialog.hasAttribute("open"), dialog.matches(":modal")], [true, false]);
  reopen(doc, noted);
  assert.deepEqual([dialog.hasAttribute("open"), dialog.matches(":modal")], [true, true]);
});
