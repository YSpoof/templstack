// The head region on a navigation the browser renders (blockNavigate.js
// renderView, viewHead.js): the frame document's region in two parts, the
// layouts' elements before and after the page region, is merged with the
// view's head blocks (b.head, one [[KEY, HTML], …] per ui.Head call) and
// shown by the swap as a server navigation's region. The builder collects
// b.head (blockRender.js headBlock), which the generator does not write
// yet: the view here sets it itself.
import { test } from "node:test";
import assert from "node:assert/strict";
import { headMarker } from "../navigateSwap.js";
import { comment, h } from "./fakeDom.mjs";
import { settle, setup, viewRegion } from "./navigateViewFake.mjs";

const tokenOf = (doc) => doc.head.querySelector("script").getAttribute("data-templstack-token");

/** withRegion puts nodes in a head region of doc, between the comments of its token. */
const withRegion = (doc, nodes) => {
  const token = tokenOf(doc);
  for (const node of [comment(`${headMarker} ${token}`), ...nodes, comment(`/${headMarker} ${token}`)]) doc.head.appendChild(node);
  return doc;
};

/**
 * headView is viewRegion's view, its render setting blocks as b.head, as
 * the builder will.
 */
const headView = (blocks) => {
  const [fn, types] = viewRegion.default;
  return { ...viewRegion, default: [(...captures) => (b) => Object.assign(b, { head: blocks }) && fn(...captures)(b), types] };
};

/**
 * shown returns the head region on screen in s: the elements between its
 * comments, written as markup, and the comments with T for their token.
 */
const shown = (s) =>
  s.doc.head.childNodes.slice(1).map((n) => {
    if (n.nodeType === 8) return n.data.replace(/[A-Z2-7]{26}/, "T");
    const attributes = n.attributes.map((a) => ` ${a.name}="${a.value}"`).join("");
    return `<${n.localName}${attributes}>${n.textContent}`;
  });

/**
 * navigated shows /a, then /b by a server navigation, each page with a head
 * region holding its title, then navigates to /a, which the view renders:
 * the frame document's region holds a description and a title before the
 * separator, a canonical link after it.
 */
const navigated = async (t, module) => {
  const s = await setup(t, { module, loaded: false });
  withRegion(s.doc, [h("title", {}, "A")]);
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new DOMParser().parseFromString(text);
      if (!text.startsWith("view ")) return withRegion(doc, [h("title", {}, "B")]);
      const token = tokenOf(doc);
      return withRegion(doc, [h("meta", { name: "description", content: "layout" }), h("title", {}, "Layout"), comment(`${headMarker} ${token} page`), h("link", { rel: "canonical", href: "/c" })]);
    }
  };
  t.after(() => (globalThis.DOMParser = DOMParser));
  s.click("to/b");
  await settle();
  assert.deepEqual(shown(s), [`${headMarker} T`, "<title>B", `/${headMarker} T`]);
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["server", "browser"]);
  return s;
};

test("the view's head blocks merge between the layouts' elements before and after the page region", async (t) => {
  const s = await navigated(t, headView([[["title", "<title>Post a</title>"]], [["meta description", '<meta name="description" content="post">']]]));
  assert.deepEqual(shown(s), [`${headMarker} T`, "<title>Post a", '<meta name="description" content="post">', '<link rel="canonical" href="/c">', `/${headMarker} T`]);
});

test("a view without head blocks shows the layouts' elements, the separator removed", async (t) => {
  const s = await navigated(t, viewRegion);
  assert.deepEqual(shown(s), [`${headMarker} T`, '<meta name="description" content="layout">', "<title>Layout", '<link rel="canonical" href="/c">', `/${headMarker} T`]);
});
