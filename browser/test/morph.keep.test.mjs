// data-templstack-keep in the morph (add-keep), on the fake DOM. Element
// identity (===) proves that an element was kept. Marks carry the token of
// their render, as { Keep()... } writes them: the page's are verified as the
// walk does, the answer's against the answer's token.
import { test } from "node:test";
import assert from "node:assert/strict";
import { morph } from "../morph.js";
import { copyKept, keepsWhole, keptNames, keyOf, verifyKeep } from "../keep.js";
import { comment, h, makeDocument, serialize, svg } from "./fakeDom.mjs";

const page = (...old) => {
  const start = comment("start");
  const end = comment("end");
  const root = h("main", {}, start, ...old, end);
  makeDocument(root);
  for (const el of root.querySelectorAll("[data-templstack-keep]")) verifyKeep(el, token);
  const repeated = [];
  const reports = [];
  const update = (...nodes) => morph(root, start, end, nodes.flat(), { repeatedKey: (parent) => repeated.push(parent), keepReport: (message) => reports.push(message), token });
  const content = () => root.childNodes.slice(1, -1);
  return { root, update, content, repeated, reports };
};

// token is the render's token of the page and of every answer here.
const token = "TOKEN1";
const keep = { "data-templstack-keep": token };

// Scenario "Playing video": the element, its attributes and its subtree stay
// as the visitor has them; the sibling follows the answer.
test("a whole kept element is left as it is while its sibling updates", () => {
  const inner = h("span", { class: "progress" }, "0:42");
  const video = h("video", { id: "intro", src: "/a.mp4", class: "playing", ...keep }, inner);
  const note = h("p", {}, "old");
  const { update, content } = page(video, note);
  update(h("video", { id: "intro", src: "/b.mp4", ...keep }, h("span", {}, "0:00")), h("p", {}, "new"));
  const [first, second] = content();
  assert.equal(first, video);
  assert.equal(video.getAttribute("src"), "/a.mp4");
  assert.equal(video.getAttribute("class"), "playing");
  assert.equal(video.childNodes[0], inner);
  assert.equal(inner.textContent, "0:42");
  assert.equal(second, note);
  assert.equal(note.textContent, "new");
});

test("a kept element keyed by data-templstack-key moves with a reorder and stays untouched", () => {
  const a = h("div", { "data-templstack-key": "a", ...keep }, "visitor's a");
  const b = h("div", { "data-templstack-key": "b" }, "b");
  const { update, content } = page(a, b);
  update(h("div", { "data-templstack-key": "b" }, "b2"), h("div", { "data-templstack-key": "a", ...keep }, "server's a"));
  assert.deepEqual(content(), [b, a]);
  assert.equal(a.textContent, "visitor's a");
  assert.equal(b.textContent, "b2");
});

// Scenario "Answer drops the attribute", and an answer without the element.
test("an answer without the attribute or without the element wins", () => {
  const kept = h("div", { id: "w", ...keep }, "visitor");
  const { update, content } = page(kept);
  update(h("div", { id: "w" }, "server"));
  assert.equal(content()[0], kept, "matched as any element");
  assert.equal(kept.textContent, "server");
  assert.equal(kept.getAttribute("data-templstack-keep"), null);
  const again = h("div", { id: "w", ...keep }, "visitor");
  const other = page(again);
  other.update(h("p", {}, "gone"));
  assert.equal(other.content()[0].localName, "p");
  assert.equal(again.parentNode, null);
});

test("an answer with another name or a list in place of the whole form does not keep it whole", () => {
  const div = h("div", { id: "w", ...keep }, "visitor");
  const { update, content } = page(div);
  update(h("section", { id: "w", ...keep }, "server"));
  assert.equal(content()[0].localName, "section");
  const listed = h("div", { id: "x", class: "a", ...keep }, "visitor");
  const second = page(listed);
  second.update(h("div", { id: "x", class: "b", "data-templstack-keep": "TOKEN1 class" }, "server"));
  assert.equal(second.content()[0], listed);
  assert.equal(listed.textContent, "server");
  assert.equal(listed.getAttribute("class"), "a", "the list form keeps class");
});

// Scenario "Frame with another source": the review replaces such a frame;
// kept whole, it is left untouched and loads nothing.
test("a whole kept script, iframe with another src and shadow host are left untouched", () => {
  const script = h("script", { id: "s", ...keep }, "x()");
  const frame = h("iframe", { id: "f", src: "/a", ...keep });
  const host = h("div", { id: "h", ...keep });
  host.attachShadow({ mode: "open" });
  const { update, content } = page(script, frame, host);
  update(h("script", { id: "s", ...keep }, "y()"), h("iframe", { id: "f", src: "/b", ...keep }), h("div", { id: "h", ...keep }, "light"));
  assert.deepEqual(content(), [script, frame, host]);
  assert.equal(script.textContent, "x()");
  assert.equal(frame.getAttribute("src"), "/a");
  assert.equal(host.childNodes.length, 0);
});

// Keep wins over what a frame loads; development says how to apply it.
test("a kept frame whose loading attributes change is reported", () => {
  const frame = h("iframe", { id: "f", src: "/a", ...keep });
  const same = h("iframe", { id: "g", src: "/a", ...keep });
  const { update, reports } = page(frame, same);
  update(h("iframe", { id: "f", src: "/b", sandbox: "", ...keep }), h("iframe", { id: "g", src: "/a", ...keep }));
  assert.equal(frame.getAttribute("src"), "/a");
  assert.equal(reports.length, 1);
  assert.match(reports[0], /iframe f/);
});

test("with repeated keys nothing is kept whole", () => {
  const a = h("div", { id: "w", ...keep }, "visitor");
  const b = h("div", { id: "w", ...keep }, "visitor 2");
  const { update, content, repeated } = page(a, b);
  update(h("div", { id: "w", ...keep }, "server"), h("div", { id: "w", ...keep }, "server 2"));
  assert.equal(repeated.length, 1);
  assert.equal(content()[0].textContent, "server");
});

// A planted link's href never reaches the server's element: href is not
// kept, and the absence of rel is not copied either.
test("a list naming href or rel keeps neither, and development reports it once", () => {
  const planted = h("a", { id: "pay", href: "https://evil.example/", "data-templstack-keep": "TOKEN1 href rel" }, "pay");
  const { update, content, reports } = page(planted);
  update(h("a", { id: "pay", href: "/pay", rel: "noopener", "data-templstack-keep": "TOKEN1 href rel" }, "pay"));
  assert.equal(content()[0].getAttribute("href"), "/pay");
  assert.equal(content()[0].getAttribute("rel"), "noopener");
  assert.equal(reports.length, 2);
  assert.match(reports[0], /lists href, which it does not keep/);
});

// Only an attribute in no namespace is kept: a namespaced one of the same
// name on the visitor's element is not a value of it. SVG keeps class.
test("the list copies attributes in no namespace, on SVG elements too", () => {
  const visitor = svg("g", { id: "g", class: "open", "data-templstack-keep": "TOKEN1 class data-x" });
  visitor.setAttributeNS("urn:other", "data-x", "planted"); // qualified name data-x, no prefix
  const { update } = page(visitor);
  update(svg("g", { id: "g", class: "closed", "data-x": "server", "data-templstack-keep": "TOKEN1 class data-x" }));
  assert.equal(visitor.getAttribute("class"), "open");
  assert.equal(visitor.getAttributeNS(null, "data-x"), null, "absent in no namespace on the visitor's element");
});

// Scenarios "Toggled class" and "Removed attribute stays removed".
test("the list form keeps the listed attributes, values and absence, and follows the rest", () => {
  const link = h("a", { href: "/old" }, "old");
  const nav = h("nav", { id: "menu", class: "open", title: "old", "data-templstack-keep": "TOKEN1 class aria-expanded" }, link);
  const { update } = page(nav);
  update(h("nav", { id: "menu", class: "closed", "aria-expanded": "false", title: "new", "data-templstack-keep": "TOKEN1 class aria-expanded" }, h("a", { href: "/new" }, "new")));
  assert.equal(nav.getAttribute("class"), "open");
  assert.equal(nav.getAttribute("aria-expanded"), null, "absent on the visitor's element, absent after");
  assert.equal(nav.getAttribute("title"), "new");
  assert.equal(nav.childNodes[0], link);
  assert.equal(link.getAttribute("href"), "/new");
});

// verified returns el with its mark verified, as the walk does.
const verified = (el) => (verifyKeep(el, token), el);

test("the list keeps only presentation state: class, hidden, open, aria-* and data-*", () => {
  const el = verified(h("div", {
    id: "x",
    class: "z",
    "data-templstack-keep": "TOKEN1 ID class hidden open aria-expanded aria-current data-tab data-ts-ab.0 data-templstack-key href src onclick style rel integrity type name action formaction target nonce",
  }));
  const ignored = [];
  assert.deepEqual(keptNames(el, (name) => ignored.push(name)), ["class", "hidden", "open", "aria-expanded", "data-tab"]);
  assert.deepEqual(ignored, ["ID", "aria-current", "data-ts-ab.0", "data-templstack-key", "href", "src", "onclick", "style", "rel", "integrity", "type", "name", "action", "formaction", "target", "nonce"]);
  assert.equal(keepsWhole(el), false);
  // Every name that starts with data-templstack or data-ts is the
  // framework's: the html element's ready mark data-templstack too.
  assert.deepEqual(keptNames(verified(h("div", { "data-templstack-keep": "TOKEN1 data-templstack data-tsx data-templstackx data-x" }))), ["data-x"]);
  assert.equal(keepsWhole(verified(h("div", { "data-templstack-keep": "TOKEN1  \n" }))), true);
  assert.equal(keepsWhole(h("div", {})), false);
  assert.equal(keyOf(h("div", { id: "i", "data-templstack-key": "k" })), "k");
  const to = h("div", { class: "a", hidden: "" });
  copyKept(h("div", { class: "b" }), to, ["class", "hidden"]);
  assert.equal(serialize(to), '<div class="b"></div>');
});

// Tests the review of add-keep asked for.

test("a list on an iframe naming src or sandbox and on an input naming type does not stop a replacement", () => {
  const frame = h("iframe", { id: "f", src: "/a", "data-templstack-keep": "TOKEN1 src sandbox class" });
  const field = h("input", { id: "i", type: "text", "data-templstack-keep": "TOKEN1 type class" });
  const { update, content } = page(frame, field);
  update(h("iframe", { id: "f", src: "/b", "data-templstack-keep": "TOKEN1 src sandbox class" }), h("input", { id: "i", type: "checkbox", "data-templstack-keep": "TOKEN1 type class" }));
  const [newFrame, newField] = content();
  assert.notEqual(newFrame, frame);
  assert.equal(newFrame.getAttribute("src"), "/b");
  assert.notEqual(newField, field);
  assert.equal(newField.getAttribute("type"), "checkbox");
});

test("switching between the whole and the list form across renders follows the answer's form", () => {
  const el = h("div", { id: "w", class: "visitor", ...keep }, "visitor");
  const { update } = page(el);
  update(h("div", { id: "w", class: "server", "data-templstack-keep": "TOKEN1 class" }, "server"));
  assert.equal(el.textContent, "server", "the list form follows the answer's children");
  assert.equal(el.getAttribute("class"), "visitor");
  el.setAttribute("class", "again");
  update(h("div", { id: "w", class: "server2", ...keep }, "server2"));
  assert.equal(el.textContent, "server2", "the visitor's element has a list: it follows the answer, now whole");
  update(h("div", { id: "w", class: "server3", ...keep }, "server3"));
  assert.equal(el.textContent, "server2", "both whole now: left as it is");
});

test("a repeated key among unrelated siblings turns keeping off", () => {
  const kept = h("div", { id: "w", ...keep }, "visitor");
  const { update, content } = page(kept, h("p", { "data-templstack-key": "k" }), h("p", { "data-templstack-key": "k" }));
  update(h("div", { id: "w", ...keep }, "server"), h("p", { "data-templstack-key": "k" }), h("p", { "data-templstack-key": "k" }));
  assert.equal(content()[0].textContent, "server");
});

test("a kept element under a replaced parent is lost", () => {
  const kept = h("div", { id: "w", ...keep }, "visitor");
  const { update, content } = page(h("section", {}, kept));
  update(h("article", {}, h("div", { id: "w", ...keep }, "server")));
  assert.equal(content()[0].localName, "article");
  assert.equal(content()[0].childNodes[0].textContent, "server");
});

test("an SVG element is kept whole; an answer in another namespace is not its partner", () => {
  const g = svg("g", { id: "g", ...keep }, svg("circle", { r: "1" }));
  const div = h("div", { id: "d", ...keep }, "html");
  const { update, content } = page(svg("svg", {}, g), div);
  update(svg("svg", {}, svg("g", { id: "g", ...keep }, svg("rect", {}))), svg("div", { id: "d", ...keep }, "svg"));
  assert.equal(content()[0].childNodes[0], g);
  assert.equal(g.childNodes[0].localName, "circle");
  assert.notEqual(content()[1], div);
});

test("the look-ahead next to a kept element", () => {
  const kept = h("div", { id: "w", ...keep }, "visitor");
  const p = h("p", {}, "text");
  const { update, content } = page(kept, p);
  update(h("div", { id: "w", ...keep }, "server"), h("span", {}, "inserted"), h("p", {}, "text"));
  const [first, second, third] = content();
  assert.equal(first, kept);
  assert.equal(second.localName, "span");
  assert.equal(third, p);
  assert.equal(kept.textContent, "visitor");
});

test("an empty data-templstack-key is no key for keeping", () => {
  const el = h("div", { "data-templstack-key": "", ...keep }, "visitor");
  const { update, content } = page(el);
  update(h("div", { "data-templstack-key": "", ...keep }, "server"));
  assert.equal(content()[0].textContent, "server");
});

// A planted element (user HTML that writes the attribute itself, without
// the render's token or with a guessed one) never stands in for the
// server's own element with the same key, name and mark.
test("a planted mark without the render's token keeps nothing", () => {
  for (const value of ["", "class", "FORGED", "TOKEN1x"]) {
    const planted = h("div", { id: "player", class: "planted", "data-templstack-keep": value }, "planted");
    const { update, content } = page(planted);
    update(h("div", { id: "player", class: "server", ...keep }, "the server's player"));
    assert.equal(content()[0].textContent, "the server's player", value);
    assert.equal(content()[0].getAttribute("class"), "server", value);
  }
});

test("an answer's mark counts only with the answer's token; the page's needs its own", () => {
  const video = h("video", { id: "intro", "data-templstack-keep": "PAGE" }, "playing");
  const root = h("main", {}, video);
  makeDocument(root);
  verifyKeep(video, "PAGE");
  const reports = [];
  morph(root, null, null, [h("video", { id: "intro", "data-templstack-keep": "PAGE" }, "new")], { token: "ANSWER", keepReport: (m) => reports.push(m) });
  assert.equal(root.childNodes[0].textContent, "new", "a mark with another render's token is no mark");
  assert.match(reports[0], /without the render's token/);
  const again = h("video", { id: "intro", "data-templstack-keep": "PAGE" }, "playing");
  const root2 = h("main", {}, again);
  makeDocument(root2);
  verifyKeep(again, "PAGE");
  morph(root2, null, null, [h("video", { id: "intro", "data-templstack-keep": "ANSWER" }, "new")], { token: "ANSWER" });
  assert.equal(root2.childNodes[0], again);
  assert.equal(again.textContent, "playing");
});
