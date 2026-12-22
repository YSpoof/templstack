// When the module of a page's view loads (docs/pageviews.md): the first
// navigation to a page whose view module is not loaded yet is the server's
// and starts the module's load; every later one is the browser's. It holds
// however the first navigation got the server's answer: a press or a click
// before the runtime made its view navigation. A link fetched ahead (on
// hover, in either form of a slash tree's address) loads the module first
// and sends the page data request: its click is the browser's. A module
// that failed to load is not loaded again: its route stays the server's.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { hover } from "./navigateHistoryFake.mjs";
import { items, settle, setup, text, viewFile, viewRegion } from "./navigateViewFake.mjs";
import { codeLimit, installCode } from "../code.js";
import { clock } from "./taskEnd.mjs";

const codeName = "code-00112233445566778899aabb.js";

const press = (s, id) => s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById(id), button: 0, pointerType: "mouse" });

test("a press before the view navigation exists, the click after: the server renders it and the view's module loads; the next navigation is the browser's", async (t) => {
  const gate = Promise.withResolvers();
  const s = await setup(t, { loaded: false, gate: gate.promise });
  press(s, "to/b");
  await settle();
  assert.deepEqual(s.methods(), ["GET /b"]);
  gate.resolve();
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.imports], [["GET /b"], ["server"], [s.view]]);
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["GET /b", "POST /a"], ["server", "browser"], "a"]);
});

test("a press and its click before the view navigation exists: the server renders it and the view's module loads; the next navigation is the browser's", async (t) => {
  const gate = Promise.withResolvers();
  const s = await setup(t, { loaded: false, gate: gate.promise });
  press(s, "to/b");
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.imports], [["GET /b"], ["server"], []]);
  gate.resolve();
  await settle();
  assert.deepEqual(s.imports, [s.view]);
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["GET /b", "POST /a"], ["server", "browser"], "a"]);
});

test("a link marked hover to a page whose view is not loaded: the hover loads the module and sends one page data request, the click renders it in the browser", async (t) => {
  const s = await setup(t, { loaded: false });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/b");
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.imports], [["POST /b"], ["browser"], [s.view]]);
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /b", "POST /a"], ["browser", "browser"]]);
});

test("a view module that fails to load after a page fetched ahead: imported once, every navigation the server's", async (t) => {
  const s = await setup(t, { loaded: false, module: new Error("gone") });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/b");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.imports, [s.view]);
  await hover(s.doc, "to/a");
  s.click("to/a");
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.imports], [["GET /b", "GET /a", "GET /b"], ["server", "server", "server"], [s.view]]);
});

for (const [id, address] of [["to/x/", "/x/"], ["to/y", "/y/"]]) {
  test(`a slash tree: ${id} marked hover, whose view is not loaded: the module loads, one page data request to ${address}, rendered in the browser`, async (t) => {
    const s = await setup(t, {
      loaded: false,
      slash: true,
      patterns: ["/", "/{}", "/{}/{}"],
      views: { "/{}": viewFile },
      reads: (path) => [["posts.list", [path.split("/").filter(Boolean).join("/")], "[t]", items(path.split("/").filter(Boolean).join("/"))]],
      answer: (path) => (path === "/" || path.endsWith("/") ? undefined : [204, "", "", "", { "X-Templstack-Redirect": `${path}/` }]),
      extra: () => ({ layout: [h("a", { href: "/x/", id: "to/x/" }), h("a", { href: "/y", id: "to/y" }), h("a", { href: "/z", id: "to/z" })] }),
    });
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    await hover(s.doc, id);
    s.click(id);
    await settle();
    assert.deepEqual([s.methods(), s.renders, s.imports], [[`POST ${address}`], ["browser"], [s.view]]);
    s.click("to/z");
    await settle();
    assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [[`POST ${address}`, "POST /z/"], ["browser", "browser"], "z"]);
  });
}

test("a view's code module that loads past 30 s does not fail the view: navigation's own bound only, no code limit", async (t) => {
  const s = await setup(t, { module: { ...viewRegion, code: codeName }, loaded: false });
  const imported = Promise.withResolvers();
  let asked = false;
  installCode(s.doc, {}, () => ((asked = true), imported.promise));
  clock(t);
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  const hovered = hover(s.doc, "to/b");
  // The hover's own wait passes; then the view's code module is imported.
  for (let i = 0; i < 50 && !asked; i++) {
    mock.timers.tick(10);
    await settle();
  }
  assert.ok(asked);
  mock.timers.tick(codeLimit);
  await hovered;
  await settle();
  imported.resolve({ default: {} });
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual(s.renders.at(-1), "browser", "the view's route is the browser's, not failed by a code limit");
});
