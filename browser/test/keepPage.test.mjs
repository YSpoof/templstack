// Kept elements across a navigation in place (add-keep-navigation), on the
// fake DOM: swapPage with keepPage.js's matching and move. Element identity
// (===) proves that an element was kept. Marks are written as Keep() renders
// them, with the token of their page: T1 for the page on screen, whose marks
// are verified as the walk does when it binds the page, T2 for the
// destination.
import { test } from "node:test";
import assert from "node:assert/strict";
import { swapPage } from "../navigatePage.js";
import { keepReport, leaveKept } from "../keepPage.js";
import { verifyKeep } from "../keep.js";
import "./fakeDomExtra.mjs"; // scroll offsets, blur, createComment
import { h, makeDocument, moves, svg, useMoveBefore, withToken } from "./fakeDom.mjs";

const keep = { "data-templstack-keep": "" };

// shownPage returns the page on screen with body, its marks in token form
// and verified; nextPage the destination, its marks in token form.
const shownPage = (body, { html = {}, bodyAttributes = {} } = {}) => {
  const document = withToken(makeDocument(h("html", html, h("head"), h("body", bodyAttributes, body))), "T1");
  for (const el of document.querySelectorAll("[data-templstack-keep]")) verifyKeep(el, "T1");
  return document;
};
const nextPage = (body) => withToken(makeDocument(h("html", {}, h("head"), h("body", {}, body))), "T2");

// swap shows a destination whose body holds next in place of a document
// whose body holds shown; it returns the document and the reports.
const swap = (shown, next, { html = {}, body = {} } = {}) => {
  const document = shownPage(shown, { html, bodyAttributes: body });
  const reports = [];
  swapPage(document, nextPage(next), null, "T2", (reason) => reports.includes(reason) || reports.push(reason));
  return { document, reports };
};

const bodies = (document) => document.documentElement.childNodes.filter((n) => n.localName === "body");

// Scenario "Element at another place".
test("a kept element stays the same node, at the destination's place, with its state", () => {
  const field = h("textarea", { id: "note" });
  const panel = h("aside", { id: "panel", ...keep }, field);
  field.value = "typed";
  panel.expando = "mine";
  const theirs = h("aside", { id: "panel", ...keep }, h("textarea", { id: "note" }));
  const { document, reports } = swap([panel, h("main", {}, "one")], [h("main", {}, "two"), h("footer", {}, theirs)]);
  assert.equal(document.getElementById("panel"), panel);
  assert.equal(panel.parentNode.localName, "footer");
  assert.equal(panel.expando, "mine");
  assert.equal(field.value, "typed");
  assert.equal(theirs.parentNode, null); // never connected
  assert.equal(bodies(document).length, 1);
  assert.equal(document.body.textContent, "two");
  assert.deepEqual(reports, []);
});

test("data-templstack-key names a kept element before its id", () => {
  const player = h("audio", { "data-templstack-key": "radio", id: "a", ...keep });
  const { document } = swap(player, h("audio", { "data-templstack-key": "radio", id: "b", ...keep }));
  assert.equal(document.body.childNodes[0], player);
});

// Scenarios "Destination without the element" and "Destination drops the
// attribute".
test("the destination decides: without the element or the attribute, nothing is kept", () => {
  const panel = h("aside", { id: "panel", ...keep });
  const gone = swap(panel, h("main", {}, "two"));
  assert.equal(gone.document.getElementById("panel"), null);
  const theirs = h("aside", { id: "panel" });
  const dropped = swap(h("aside", { id: "panel", ...keep }), theirs);
  assert.equal(dropped.document.getElementById("panel"), theirs);
  assert.deepEqual([...gone.reports, ...dropped.reports], []);
});

// Scenario "Other element name".
test("an element of another name is not kept, and development says so", () => {
  const theirs = h("section", { id: "w", ...keep });
  const { document, reports } = swap(h("div", { id: "w", ...keep }), theirs);
  assert.equal(document.getElementById("w"), theirs);
  assert.deepEqual(reports, ["otherName"]);
});

test("a list-form element of another name than the page left's is not reported", () => {
  const theirs = h("nav", { id: "w", class: "closed", "data-templstack-keep": "class" });
  const { reports } = swap(h("div", { id: "w", class: "open" }), theirs);
  assert.equal(theirs.getAttribute("class"), "closed");
  assert.deepEqual(reports, []);
});

test("an SVG element is not kept for an HTML one of the same name", () => {
  const theirs = h("a", { id: "w", ...keep });
  const { document } = swap(svg("a", { id: "w", ...keep }), theirs);
  assert.equal(document.getElementById("w"), theirs);
});

// Scenario "Empty key".
test("an empty key keeps nothing, and development says so", () => {
  const theirs = h("div", { id: "w", "data-templstack-key": "", ...keep });
  const { document, reports } = swap(h("div", { id: "w", "data-templstack-key": "", ...keep }), theirs);
  assert.equal(document.body.childNodes[0], theirs);
  assert.deepEqual(reports, ["noKey"]);
});

// Scenario "Nested kept elements".
test("a kept element inside a kept element goes with it and is not matched on its own", () => {
  const b = h("div", { id: "b", ...keep });
  const a = h("div", { id: "a", ...keep }, b);
  const { document } = swap(a, [h("div", { id: "b", ...keep }), h("div", { id: "a", ...keep })]);
  assert.equal(document.getElementById("a"), a);
  assert.equal(b.parentNode, a);
  assert.notEqual(document.body.childNodes[0], b); // the destination's own b
});

// Scenario "Key repeated by data".
test("a key that any element repeats keeps nothing, on either side", () => {
  const theirs = h("div", { id: "chat", ...keep });
  const there = swap(h("div", { id: "chat", ...keep }), [theirs, h("p", { id: "chat" }, "comment")]);
  assert.equal(there.document.body.childNodes[0], theirs);
  assert.deepEqual(there.reports, ["repeated"]);
  const ours = h("div", { id: "chat", ...keep });
  const here = swap([h("div", { id: "chat", ...keep }), h("p", { "data-templstack-key": "chat" })], ours);
  assert.equal(here.document.body.childNodes[0], ours);
  assert.deepEqual(here.reports, ["repeated"]);
});

// The planted-key case: user HTML that writes the attribute itself has no
// token of its render, on either page, and keeps nothing.
test("a planted mark keeps nothing, on the page left or on the destination", () => {
  const theirs = h("aside", { id: "player", ...keep }, "site's player");
  const document = shownPage(h("main"));
  const planted = h("aside", { id: "player", "data-templstack-keep": "" }, "planted");
  document.body.appendChild(planted); // after the walk: never verified
  const reports = [];
  swapPage(document, nextPage(theirs), null, "T2", (reason) => reports.push(reason));
  assert.equal(document.getElementById("player"), theirs);
  assert.equal(document.contains(planted), false);
  assert.deepEqual(reports, []);
  // A planted mark on the destination, or one with the page left's token.
  for (const value of ["", "T1", "FORGED"]) {
    const page = shownPage(h("aside", { id: "player", ...keep }, "kept"));
    const kept = page.getElementById("player");
    const next = makeDocument(h("html", {}, h("head"), h("body", {}, h("aside", { id: "player", "data-templstack-keep": value }, "planted"))));
    const said = [];
    swapPage(page, next, null, "T2", (reason) => said.push(reason));
    assert.notEqual(page.getElementById("player"), kept, value);
    assert.equal(page.getElementById("player").textContent, "planted", value);
    assert.deepEqual(said, ["unverified"], value);
  }
});

test("data-templstack-keep on html or body keeps nothing and is reported", () => {
  const { reports } = swap(h("p"), h("p"), { body: keep });
  assert.deepEqual(reports, ["onBody"]);
  assert.deepEqual(swap(h("p"), h("p"), { html: keep }).reports, ["onBody"]);
});

// Scenarios "Menu stays open" and "A name the list form does not keep".
test("the list form copies the listed names from the page on screen, the destination's list decides", () => {
  const mine = h("nav", { id: "menu", class: "open", href: "/mine", "data-x": "1", "data-templstack-keep": "class" }, "old links");
  const theirs = h("nav", { id: "menu", class: "closed", href: "/theirs", "aria-expanded": "false", "data-templstack-keep": "class href aria-expanded data-x" }, "new links");
  const { document, reports } = swap(mine, theirs);
  assert.equal(document.getElementById("menu"), theirs);
  assert.equal(theirs.getAttribute("class"), "open");
  assert.equal(theirs.getAttribute("href"), "/theirs");
  assert.equal(theirs.getAttribute("aria-expanded"), null); // absent on screen
  assert.equal(theirs.getAttribute("data-x"), "1");
  assert.equal(theirs.textContent, "new links");
  assert.deepEqual(reports, ["ignoredName"]);
});

// Review finding 2: the page's element must be a verified kept element in
// both forms, the list form too.
test("the list form copies only from a verified kept element of the page left", () => {
  for (const mine of [h("nav", { id: "menu", class: "open" }), h("nav", { id: "menu", class: "open", "data-templstack-keep": "x" })]) {
    const theirs = h("nav", { id: "menu", class: "closed", "data-templstack-keep": "class" });
    const document = shownPage(h("main"));
    document.body.appendChild(mine); // never verified: plain or planted
    swapPage(document, nextPage(theirs), null, "T2");
    assert.equal(theirs.getAttribute("class"), "closed");
  }
});

test("the list form copies nothing from an element of another name or a repeated key", () => {
  const theirs = h("nav", { id: "menu", class: "closed", "data-templstack-keep": "class" });
  swap(h("div", { id: "menu", class: "open" }), theirs);
  assert.equal(theirs.getAttribute("class"), "closed");
  swap([h("nav", { id: "menu", class: "open" }), h("p", { id: "menu" })], theirs);
  assert.equal(theirs.getAttribute("class"), "closed");
});

// Scenario "Scrolled list" and "Kept elements move with moveBefore".
test("the move uses moveBefore where there is one; focus and scroll stay", () => {
  const field = h("input", { id: "f" });
  const panel = h("aside", { id: "panel", ...keep }, field);
  const document = shownPage(panel);
  field.focus();
  panel.scrollTop = 300;
  const before = moves.count;
  swapPage(document, nextPage(h("aside", { id: "panel", ...keep })), null, "T2");
  assert.equal(moves.count, before + 1);
  assert.equal(document.activeElement, field);
  assert.equal(panel.scrollTop, 300);
  leaveKept(document);
  assert.equal(document.activeElement, null);
});

// Scenario "Frame without moveBefore".
test("without moveBefore the node, its values and offsets stay; a frame is reported once per document", (t) => {
  useMoveBefore(false);
  t.after(() => useMoveBefore(true));
  const field = h("textarea", { id: "f" });
  const panel = h("aside", { id: "panel", ...keep }, field, h("iframe", { srcdoc: "<input>" }));
  const document = shownPage(panel);
  field.value = "typed";
  field.focus();
  panel.scrollTop = 300;
  panel.scrollLeft = 7;
  const next = () => nextPage(h("aside", { id: "panel", ...keep }, h("iframe", { srcdoc: "<input>" })));
  const reports = [];
  swapPage(document, next(), null, "T2", (reason) => reports.push(reason));
  swapPage(document, next(), null, "T2", (reason) => reports.push(reason));
  assert.equal(document.getElementById("panel"), panel);
  assert.equal(field.value, "typed");
  assert.equal(document.activeElement, null); // lost with the remove
  assert.deepEqual([panel.scrollTop, panel.scrollLeft], [300, 7]);
  assert.deepEqual(reports, ["frame"]);
});

// refusing makes holder refuse to take in the nodes refused says, by both
// ways in, once the swap has put its placeholders in.
const refusing = (holder, refused) => {
  const base = Object.getPrototypeOf(holder);
  Object.setPrototypeOf(
    holder,
    Object.create(base, {
      moveBefore: { value: () => { throw new Error("refused"); } },
      insertBefore: { value(node, ref) { if (refused(node)) throw new Error("refused"); return base.insertBefore.call(this, node, ref); } },
    }),
  );
  return holder;
};

// Scenario "Move throws".
test("a move that fails shows the destination's element, and the page has one body", () => {
  const panel = h("aside", { id: "panel", ...keep });
  const theirs = h("aside", { id: "panel", ...keep });
  const holder = h("main", {}, theirs);
  const document = shownPage(panel);
  const next = nextPage(holder);
  refusing(holder, (node) => node === panel);
  swapPage(document, next, null, "T2");
  assert.equal(document.getElementById("panel"), theirs);
  assert.equal(bodies(document).length, 1);
});

// Review finding 4: when the fallback to the destination's own element
// throws too, the other pairs still move, no placeholder stays, and the
// swap does not throw.
test("a pair whose move and fallback both fail leaves the others kept and no placeholder", () => {
  const first = h("aside", { id: "first", ...keep });
  const second = h("aside", { id: "second", ...keep });
  const holder = h("main", {}, h("aside", { id: "first", ...keep }));
  const document = shownPage([first, second]);
  const next = nextPage([holder, h("footer", {}, h("aside", { id: "second", ...keep }))]);
  refusing(holder, (node) => node.localName === "aside");
  swapPage(document, next, null, "T2");
  assert.equal(document.getElementById("second"), second);
  assert.equal(document.body.contains(first), false);
  assert.equal(holder.childNodes.filter((n) => n.nodeType === 8).length, 0, "no placeholder left");
  assert.equal(bodies(document).length, 1);
});

// Review finding 3: while a kept node moves (custom element callbacks run
// inside the move), document.body and getElementById already resolve in
// the new body.
test("during the move document.body is the new body", () => {
  const panel = h("aside", { id: "panel", ...keep });
  const holder = h("main", { id: "spot" }, h("aside", { id: "panel", ...keep }));
  const document = shownPage([panel, h("p", { id: "spot" })]);
  const next = nextPage(holder);
  const seen = [];
  const base = Object.getPrototypeOf(holder);
  Object.setPrototypeOf(
    holder,
    Object.create(base, {
      moveBefore: {
        value(node, ref) {
          seen.push(document.body.contains(holder), document.getElementById("spot") === holder);
          return base.moveBefore.call(this, node, ref);
        },
      },
    }),
  );
  swapPage(document, next, null, "T2");
  assert.deepEqual(seen, [true, true]);
  assert.equal(bodies(document).length, 1);
});

// Review finding 7, documented: an id inside a kept subtree comes before
// the destination's own when the kept element stands before it.
test("an id inside a kept element is found before the destination's own", () => {
  const stale = h("p", { id: "comments" }, "kept");
  const panel = h("aside", { id: "panel", ...keep }, stale);
  const document = shownPage(panel);
  swapPage(document, nextPage([h("aside", { id: "panel", ...keep }), h("section", { id: "comments" }, "theirs")]), null, "T2");
  assert.equal(document.getElementById("comments"), stale);
});

// Scenario "Kept element without a key", and silence in production.
test("development reports each reason once per navigation; production says nothing", (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.join(" "));
  t.after(() => (console.error = original));
  const report = keepReport(true);
  report("noKey", "first");
  report("noKey", "second");
  report("repeated", "third");
  keepReport(false)("noKey", "silent");
  assert.deepEqual(errors, ["templstack: first", "templstack: third"]);
});

test("leaveKept leaves focus outside kept elements alone", () => {
  const outside = h("input");
  const document = shownPage([outside, h("div", { id: "w", "data-templstack-keep": "class" }, h("input"))]);
  outside.focus();
  leaveKept(document);
  assert.equal(document.activeElement, outside);
});
