// One key for a layout and its pages across navigations in place
// (docs/urlstate.md): a page region whose handle binding joins the layout's
// entry shows the entry's value once bound, rendered by the server or by its
// view, although its markup was rendered with another; back in place
// restores the entry's record into a snapshot the layout holds, shared or
// declared by the layout alone.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { stateSignals } from "../urlState.js";
import { settle, setup as setupRegion, text } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";

const draftOf = (id) => [id, "t", "", ["s", "draft", "shared"]];
// rendered is the q the server renders each path for (the fake answers by
// path alone): the address's, which a test sets before it navigates.
const rendered = new Map();
const qOf = (id, path) => [id, "t", rendered.get(path) ?? "", ["q", "q", "", "shared"]];

// extra puts in the layout a text of the shared draft and of the shared q,
// and the layout's own snapshot note; in the region the page's text of
// each, and links that change q.
const extra = (path) => ({
  layout: [
    h("p", { id: "layoutDraft" }, ...reactive("e2.0", [draftOf(5)], "")),
    h("p", { id: "layoutQ" }, ...reactive("e2.0", [qOf(6, path)], qOf(6, path)[2])),
    h("p", { id: "layoutNote" }, ...reactive("e2.0", [[7, "t", "", ["s", "note"]]], "")),
  ],
  region: [
    h("p", { id: "pageDraft" }, ...reactive("e2.0", [draftOf("0:5")], "")),
    h("p", { id: "pageQ" }, ...reactive("e2.0", [qOf("0:6", path)], qOf("0:6", path)[2])),
    h("a", { href: "/b?q=zz", id: "bzz" }),
  ],
});

// withShard is extra with a shard of the region that takes the page's q,
// rendered for the address's value.
const withShard = (path) => {
  const { layout, region } = extra(path);
  const arg = qOf("0:6", path);
  return { layout, region: [...region, comment(`ts# app.echo 0.1 ${JSON.stringify([arg])}`), h("b", { id: "echo" }, `echo ${arg[2]}`), comment("/ts#")] };
};

const shardRequests = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/shard/"));

const signalOf = (s, kind, key) => stateSignals(s.doc, kind).get(key).signal;

test("a region the server renders joins the layout's shared snapshot and shows its value", async (t) => {
  rendered.clear();
  const s = await setupRegion(t, { extra });
  signalOf(s, "s", "draft").set("x");
  await settle();
  assert.deepEqual([text(s.doc, "layoutDraft"), text(s.doc, "pageDraft")], ["x", "x"]);
  s.click("to/b");
  await settle();
  assert.equal(s.doc.querySelector("h1").getAttribute("class"), "/b");
  assert.deepEqual([text(s.doc, "layoutDraft"), text(s.doc, "pageDraft")], ["x", "x"]);
  // URL state: the address the swap reached, on both.
  rendered.set("/b", "zz");
  s.click("bzz");
  await settle();
  assert.deepEqual([text(s.doc, "layoutQ"), text(s.doc, "pageQ")], ["zz", "zz"]);
});

test("a region its view renders joins the layout's shared snapshot and URL state and shows their values", async (t) => {
  const view = {
    default: [
      () => (b) => {
        const d = b.snapshot("draft", "t", "", true);
        const q = b.query("q", "t", "", false, true);
        return `<p id="viewDraft">${b.text("e5.4", [d])}</p><p id="viewQ">${b.text("e5.4", [q])}</p>`;
      },
      ["t", "q", "p"],
    ],
    handles: ["posts.list", "app.save"],
    code: null,
    reads: () => [],
  };
  rendered.clear();
  const s = await setupView(t, { module: view, extra });
  signalOf(s, "s", "draft").set("x");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.deepEqual([text(s.doc, "layoutDraft"), text(s.doc, "viewDraft")], ["x", "x"]);
  assert.deepEqual([text(s.doc, "layoutQ"), text(s.doc, "viewQ")], ["", ""]);
});

test("back in place restores the entry's record into the layout's snapshots, shared and its own", async (t) => {
  rendered.clear();
  const s = await setupRegion(t, { extra });
  const [draft, note] = [signalOf(s, "s", "draft"), signalOf(s, "s", "note")];
  draft.set("a1");
  note.set("n1");
  await settle();
  s.click("to/b");
  await settle();
  // A new entry: the layout's values, shared and its own, stay.
  assert.deepEqual([text(s.doc, "layoutDraft"), text(s.doc, "pageDraft"), text(s.doc, "layoutNote")], ["a1", "a1", "n1"]);
  draft.set("b1");
  note.set("n2");
  await settle();
  s.window.history.back();
  await settle();
  assert.equal(s.doc.querySelector("h1").getAttribute("class"), "/a");
  assert.deepEqual([text(s.doc, "layoutDraft"), text(s.doc, "pageDraft"), text(s.doc, "layoutNote")], ["a1", "a1", "n1"]);
});

test("a region shard that takes the shared URL state asks nothing after a swap: the region was rendered for the address's value", async (t) => {
  rendered.clear();
  const s = await setupRegion(t, { extra: withShard });
  rendered.set("/b", "zz");
  s.click("bzz");
  await settle();
  assert.equal(s.doc.querySelector("h1").getAttribute("class"), "/b");
  assert.equal(shardRequests(s).length, 0);
  assert.deepEqual([text(s.doc, "layoutQ"), text(s.doc, "pageQ"), text(s.doc, "echo")], ["zz", "zz", "echo zz"]);
});

test("back in place to an entry without a record sets the layout's snapshots to their initial values, as its document load shows", async (t) => {
  rendered.clear();
  const s = await setupRegion(t, { extra });
  const [draft, note] = [signalOf(s, "s", "draft"), signalOf(s, "s", "note")];
  draft.set("y".repeat(70000)); // the record is too long: none is kept for /a
  note.set("n1");
  await settle();
  s.click("to/b");
  await settle();
  draft.set("b1");
  note.set("n2");
  await settle();
  s.window.history.back();
  await settle();
  assert.equal(s.doc.querySelector("h1").getAttribute("class"), "/a");
  assert.deepEqual([text(s.doc, "layoutDraft"), text(s.doc, "pageDraft"), text(s.doc, "layoutNote")], ["", "", ""]);
  // Forward: /b's record names both.
  s.window.history.forward();
  await settle();
  assert.deepEqual([text(s.doc, "layoutDraft"), text(s.doc, "pageDraft"), text(s.doc, "layoutNote")], ["b1", "b1", "n2"]);
});

// linked puts q in the layout through the handle without "render" and, on
// the pages pageWords names, in the region with those words; each region
// holds a link of its own page to ?q=b.
const linked = (pageWords) => (path) => {
  const words = pageWords[path];
  const arg = () => ["0:6", "t", rendered.get(path) ?? "", ["q", "q", "", ...words]];
  return {
    layout: [h("p", { id: "layoutQ" }, ...reactive("e2.0", [qOf(6, path)], qOf(6, path)[2]))],
    region: [...(words === undefined ? [] : [h("p", { id: "pageQ" }, ...reactive("e2.0", [arg()], arg()[2]))]), h("a", { href: `${path}?q=b`, id: "qb" })],
  };
};
const asked = (s) => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);

test("a link that changes a render key of a page's handle, shared with its layout, shows the page again", async (t) => {
  rendered.clear();
  const s = await setupRegion(t, { extra: linked({ "/a": ["shared", "render"] }) });
  rendered.set("/a", "b");
  s.click("qb");
  await settle();
  assert.deepEqual([asked(s), s.swaps], [["/a?q=b"], [["/a", "page"]]]);
  assert.deepEqual([text(s.doc, "layoutQ"), text(s.doc, "pageQ")], ["b", "b"]);
});

for (const [who, pageWords] of [
  ["the layout alone binds", {}],
  ["the layout and its page bind without render", { "/a": ["shared"] }],
]) {
  test(`a link that changes a handle's key, which ${who}, fetches nothing`, async (t) => {
    rendered.clear();
    const s = await setupRegion(t, { extra: linked(pageWords) });
    s.click("qb");
    await settle();
    assert.deepEqual([asked(s), s.swaps, s.window.location.href], [[], [["/a", "none"]], "https://site.test/a?q=b"]);
    assert.equal(text(s.doc, "layoutQ"), "b");
    if (pageWords["/a"] !== undefined) assert.equal(text(s.doc, "pageQ"), "b");
  });
}

test("after a page that does not use the handle replaced the one with its render key, a link changing the key fetches nothing", async (t) => {
  rendered.clear();
  const s = await setupRegion(t, { extra: linked({ "/a": ["shared", "render"] }) });
  s.click("to/b");
  await settle();
  s.click("qb");
  await settle();
  assert.deepEqual([asked(s), s.window.location.href], [["/b"], "https://site.test/b?q=b"]);
  assert.equal(text(s.doc, "layoutQ"), "b");
});
