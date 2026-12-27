// The action of a form (formMarker.js addressForms) where the application
// or the page keeps it: one a script wrote stays, also with the form's own
// _form; one in an element kept across the navigation, in a template or in
// an open shadow tree follows the address; one a layout's block writes
// before a redirect's address is shown gets that address.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import "../formRender.js";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { parsing } from "./blockFake.mjs";
import { Element, comment, h } from "./fakeDom.mjs";
import { Fragment } from "./fakeNode.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { layout, page, settle, setup, table } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";

const form = (id, path, name = "app.out") => h("form", { id, method: "post", action: `${path}?_form=${name}`, "data-ts-form": JSON.stringify([name]) });
const action = (el) => el.getAttribute("action");

// ---------------------------------------------------------------------------
// A script's action

test("an action a script wrote stays, with the form's own _form too; the runtime's own is written again", async (t) => {
  const s = await setup(t, { extra: (path) => ({ layout: [form("script", path), form("there", path), form("own", path)] }) });
  const el = (id) => s.doc.getElementById(id);
  el("script").setAttribute("action", "/other?_form=app.out");
  el("there").setAttribute("action", "/b?_form=app.out"); // where the visitor goes next
  const seen = () => ["script", "there", "own"].map((id) => action(el(id)));
  s.click("to/b");
  await settle();
  assert.deepEqual(seen(), ["/other?_form=app.out", "/b?_form=app.out", "/b?_form=app.out"], "a region swap");
  s.click("to/bz");
  await settle();
  assert.deepEqual(seen(), ["/other?_form=app.out", "/b?_form=app.out", "/b?tab=z&_form=app.out"], "a change of URL state");
  el("own").setAttribute("action", "/late?_form=app.out"); // after the runtime wrote it
  await $.go("/d");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/d", "page"]);
  assert.deepEqual(seen(), ["/other?_form=app.out", "/b?_form=app.out", "/late?_form=app.out"], "another swap");
});

test("the server's action stays the server's when a script cleaned the address before the page was bound; one to another path is the script's", async (t) => {
  const written = (id, action) => h("form", { id, method: "post", action, "data-ts-form": '["app.out"]' });
  const s = await setup(t, {
    at: "/a?utm=1",
    first: "/a",
    before: (window) => window.history.replaceState(null, "", "/a"),
    extra: () => ({ layout: [written("own", "/a?utm=1&_form=app.out"), written("script", "/other?utm=1&_form=app.out"), written("noForm", "/a?_form=app.out&utm=1")] }),
  });
  assert.equal(s.window.location.href, "https://site.test/a");
  const seen = () => ["own", "script", "noForm"].map((id) => action(s.doc.getElementById(id)));
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  assert.deepEqual(seen(), ["/b?_form=app.out", "/other?utm=1&_form=app.out", "/a?_form=app.out&utm=1"]);
  s.doc.getElementById("own").setAttribute("action", "/b?utm=2&_form=app.out"); // met already: the last value decides
  await $.go("/d");
  await settle();
  assert.equal(seen()[0], "/b?utm=2&_form=app.out");
});

test("the server's action under a path prefix the address has is the server's", async (t) => {
  const s = await setup(t, { at: "/app/a", first: "/a", patterns: ["/app/{}"], extra: () => ({ layout: [form("own", "/a"), form("script", "/x")] }) });
  await $.go("/app/a?tab=z");
  await settle();
  assert.deepEqual(["own", "script"].map((id) => action(s.doc.getElementById(id))), ["/app/a?tab=z&_form=app.out", "/x?_form=app.out"]);
});

// An address over the limit of formAction.js gets the short action from the
// runtime, but the server may have measured another address: its action, with
// the address's query, is still the server's, not a script's.
test("the server's action is the server's where only the browser's address is over the limit", async (t) => {
  const written = (id, action) => h("form", { id, method: "post", action, "data-ts-form": '["app.out"]' });
  const long = (n) => `q=${"a".repeat(n)}`;
  const seen = (s) => ["own", "script"].map((id) => action(s.doc.getElementById(id)));
  await t.test("under a path prefix the server does not see", async (t) => {
    // 4096 bytes without the prefix, 4100 with it.
    const extra = () => ({ layout: [written("own", `/p?${long(4091)}&_form=app.out`), written("script", `/x?${long(4091)}&_form=app.out`)] });
    const s = await setup(t, { at: `/app/p?${long(4091)}`, first: "/a", patterns: ["/app/{}"], extra });
    await $.go("/app/p?tab=z");
    await settle();
    assert.deepEqual(seen(s), ["/app/p?tab=z&_form=app.out", `/x?${long(4091)}&_form=app.out`]);
  });
  await t.test("after a script's replaceState before the page was bound", async (t) => {
    const s = await setup(t, {
      at: "/a?utm=1",
      first: "/a",
      before: (window) => window.history.replaceState(null, "", `/a?${long(4092)}`),
      extra: () => ({ layout: [written("own", "/a?utm=1&_form=app.out"), written("script", "/other?utm=1&_form=app.out")] }),
    });
    s.click("to/b");
    await settle();
    assert.deepEqual(seen(s), ["/b?_form=app.out", "/other?utm=1&_form=app.out"]);
  });
  await t.test("the short action of a page over the limit", async (t) => {
    const extra = () => ({ layout: [written("own", "?_long=1&_form=app.out"), written("script", "?_long=1&_form=other")] });
    const s = await setup(t, { at: `/a?${long(4092)}`, first: "/a", extra });
    s.click("to/b");
    await settle();
    assert.deepEqual(seen(s), ["/b?_form=app.out", "?_long=1&_form=other"]);
  });
});

// ---------------------------------------------------------------------------
// Kept elements

const panel = (path) => h("aside", { id: "panel", "data-templstack-keep": "" }, form("inPanel", path), form("byScript", path));

test("a form in an element kept across a swap of the body gets the new page's address", async (t) => {
  const s = await setup(t, { extra: (path) => ({ layout: [panel(path)] }) });
  const kept = s.doc.getElementById("inPanel");
  s.doc.getElementById("byScript").setAttribute("action", "/other?_form=app.out");
  s.click("to/c");
  await settle();
  assert.deepEqual(s.swaps, [["/c", "body"]]);
  assert.equal(s.doc.getElementById("inPanel"), kept, "the panel is kept");
  assert.equal(action(kept), "/c?_form=app.out");
  assert.equal(action(s.doc.getElementById("byScript")), "/other?_form=app.out");
  s.click("to/a");
  await settle();
  assert.equal(action(kept), "/a?_form=app.out", "and again");
});

const shardToken = "SHARDTOKENSHARDTOKENSHARD2";

test("a form in a kept element that waits for a Component island gets the page's address", async (t) => {
  const module = { default: [() => (b) => b.island("component", "app.cards", [], null), ["t", "h"]], handles: ["app.cards"], code: null, reads: () => [] };
  const s = await setupView(t, { module, holdShard: true, extra: (path) => ({ region: [comment("ts# app.left 0.9 []"), panel(path), comment("/ts#")] }) });
  const kept = s.doc.getElementById("inPanel");
  assert.equal(action(kept), "/b?_form=app.out");
  const from = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(s.doc.getElementById("panel"), null, "the panel waits, out of the document");
  const request = s.requests.slice(from).find((r) => String(r.url).endsWith("/_templstack/shard/app.cards"));
  request.respond(200, "text/html", `<aside id="panel" data-templstack-keep="${shardToken}"></aside>`, "", { "X-Templstack-Token": shardToken });
  await settle();
  assert.equal(s.doc.getElementById("inPanel"), kept, "the island took the panel");
  assert.equal(action(kept), "/a?_form=app.out");
});

// ---------------------------------------------------------------------------
// Templates and shadow trees

// The fake's elements have no content: a template's, as in a browser.
const contents = new WeakMap();
Object.defineProperty(Element.prototype, "content", { configurable: true, get() { return contents.get(this); } });
const template = (...nodes) => {
  const el = h("template");
  const content = new Fragment();
  for (const node of nodes) content.appendChild(node);
  contents.set(el, content);
  return el;
};
const hosting = (mode, ...nodes) => {
  const el = h("app-card");
  const root = el.attachShadow({ mode });
  for (const node of nodes) root.appendChild(node);
  return el;
};

test("the forms in templates and in open shadow trees follow the address, nested ones too; a closed tree is not reached", async (t) => {
  const mine = {}; // the forms of the first page, by id: the one the layouts stay from
  const made = (id, path) => {
    const el = form(id, path);
    mine[id] ??= el;
    return el;
  };
  const s = await setup(t, {
    extra: (path) => ({
      layout: [
        template(made("template", path), template(made("nested", path))),
        hosting("open", h("p", {}, made("open", path)), hosting("open", made("deep", path)), template(made("templateInShadow", path))),
        hosting("closed", made("closed", path)),
      ],
    }),
  });
  const seen = () => Object.fromEntries(Object.entries(mine).map(([id, el]) => [id, action(el)]));
  const all = (address, closed) => ({ template: address, nested: address, open: address, deep: address, templateInShadow: address, closed });
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  assert.deepEqual(seen(), all("/b?_form=app.out", "/a?_form=app.out"));
  s.click("to/bz");
  await settle();
  assert.deepEqual(seen(), all("/b?tab=z&_form=app.out", "/a?_form=app.out"));
});

// ---------------------------------------------------------------------------
// A redirect

// e6.0: <form { out.Attrs()... }>{ tab.Get() }</form>, a block on the
// layout's URL state tab.
table.e6 = [[(tab, out) => (b) => `<form id="inBlock"${b.formAttrs(out)}>${b.esc(tab.get())}</form>`, ["st", "F"]]];
const tab = [2, "t", "", ["q", "tab", ""]];
const block = (path) => [
  comment(`ts= ${JSON.stringify({ d: [["app.out", false, 0, null, null, null, null]] })}`),
  comment(`ts% e6.0 ${JSON.stringify([tab, ["app.out", {}]])}`),
  form("inBlock", path),
  comment("/ts%"),
];

/**
 * api shows /a of the region fake's pages under the Navigation API driver,
 * bound as the runtime's boot binds them.
 */
const api = async (t, options) => {
  const current = {};
  const boot = (doc) => {
    const token = doc.querySelector("script").getAttribute("data-templstack-token");
    current.owner = startRuntime(doc, table, { token, fetch: globalThis.fetch });
  };
  const s = await setupApi(t, { ...options, pageOf: page, boot, start: (body, token, refresh, region) => startPageRegion(s.doc, region, token) });
  t.after(() => current.owner.dispose());
  return s;
};

for (const [name, show] of [
  ["history", (t, options) => setup(t, options)],
  ["api", api],
  ["api without precommit", (t, options) => api(t, { ...options, precommit: false })],
]) {
  test(`${name}: a form a layout's block writes during a redirect gets the redirect's address`, async (t) => {
    const extra = (path) => ({ layout: block(path) });
    Object.assign(layout, { extra });
    t.after(() => (layout.extra = null));
    const redirected = (url) => (url.pathname === "/r" ? [204, "", "", "", { "X-Templstack-Redirect": `/b${url.search}` }] : [200, "text/html", url.pathname]);
    const s = await show(t, { extra, answer: (first, second) => redirected(new URL((second ?? first).url)) });
    parsing(s.doc);
    await $.go("/r?tab=z");
    await settle();
    await settle();
    assert.equal(s.window.location.href, "https://site.test/b?tab=z");
    const el = s.doc.getElementById("inBlock");
    assert.equal(el.textContent, "z", "the block was rendered again");
    assert.equal(action(el), "/b?tab=z&_form=app.out");
  });
}
