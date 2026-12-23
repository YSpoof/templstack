// The action of a form on a page that stays on screen (formMarker.js
// addressForms): without ui.Action it is the page's address, which the
// frame digest leaves out, so the runtime writes it for the address shown,
// after a swap of the page region alone and after a change of URL state,
// as the server writes it for that address.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { addressForms } from "../formMarker.js";
import { queryWriteDelay, stateSignals } from "../urlState.js";
import { bound, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { settle, setup } from "./navigateRegionFake.mjs";
import { clock } from "./taskEnd.mjs";
import { start } from "./testStart.mjs";

const form = (id, action, marker, ...content) => h("form", { id, method: "post", action, "data-ts-form": JSON.stringify(marker) }, ...content);
const fixed = ["app.save", 0, "", [], [], [], [], null, "/"];

// The layout's forms as the server renders them for path: one without an
// action of its own, an instance of it, one with ui.Action, and one the
// author wrote.
const layoutForms = (path) => [
  form("out", `${path}?_form=app.out`, ["app.out"], h("button", { id: "send" })),
  form("row", `${path}?_form=app.out&_key=a+b`, ["app.out", 0, "a b"]),
  form("fixed", "/?_form=app.save", fixed),
  h("form", { id: "own", method: "post", action: "/a?_form=app.out" }),
];

const actions = (doc) => ["out", "row", "fixed", "own"].map((id) => doc.getElementById(id).getAttribute("action"));
const shown = (address) => [`${address}_form=app.out`, `${address}_form=app.out&_key=a+b`, "/?_form=app.save", "/a?_form=app.out"];

const arrange = (t, options = {}) => setup(t, { extra: (path) => ({ layout: layoutForms(path), region: [form("inside", `${path}?_form=app.in`, ["app.in"])] }), ...options });

test("a region swap writes the kept forms' actions for the address shown", async (t) => {
  const s = await arrange(t);
  const out = s.doc.getElementById("out");
  assert.deepEqual(actions(s.doc), shown("/a?"));
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  assert.equal(s.doc.getElementById("out"), out, "the layout stays");
  assert.deepEqual(actions(s.doc), shown("/b?"));
  assert.equal(s.doc.getElementById("inside").getAttribute("action"), "/b?_form=app.in");
  await $.go("/b?x=%22&_form=old&&y=1");
  await settle();
  assert.deepEqual(actions(s.doc), shown("/b?x=%22&y=1&"), "a query, without _form and empty pairs");
});

test("a change of URL state alone writes the actions of the layouts' and the region's forms", async (t) => {
  const s = await arrange(t, { at: "/b", first: "/b" });
  const pages = () => s.requests.filter((r) => new URL(r.url).pathname === "/b").length;
  s.click("to/bz"); // ?tab=z, a key the layout follows
  await settle();
  assert.equal(pages(), 0, "nothing was fetched");
  assert.deepEqual(actions(s.doc), shown("/b?tab=z&"));
  assert.equal(s.doc.getElementById("inside").getAttribute("action"), "/b?tab=z&_form=app.in");
});

test("a write of URL state to the address writes the actions", async (t) => {
  clock(t);
  const s = await arrange(t);
  s.doc.getElementById("setTab").dispatchEvent({ type: "click", bubbles: true });
  await settle();
  mock.timers.tick(queryWriteDelay);
  await settle();
  assert.equal(new URL(s.window.location.href).search, "?tab=y");
  assert.deepEqual(actions(s.doc), shown("/a?tab=y&"));
});

test("a write of URL state before the navigation is installed writes the actions", async (t) => {
  clock(t);
  const doc = makeDocument(h("html", {}, h("body", {}, ...layoutForms("/a"), h("p", bound("title", "a.0", [[0, "t", "", ["q", "q", ""]]])))));
  const window = withWindow(doc, "https://site.test/a");
  window.history = { state: null, replaceState: (state, _, url) => (window.location = new URL(url)) };
  t.after(() => owner.dispose());
  const owner = start(doc, { a: [[(s) => s.get(), "s"]] });
  stateSignals(doc, "q").get("q").signal.set("x y");
  await settle();
  mock.timers.tick(queryWriteDelay);
  assert.deepEqual(actions(doc), shown("/a?q=x+y&"));
});

test("an action the server did not write is left alone", () => {
  const token = "TESTTOKENTESTTOKENTESTTOAA";
  const marked = (id, action, marker) => h("form", { id, action, "data-ts-form": marker });
  const doc = makeDocument(
    marked("server", "/a?q=1&_form=app.out", `${token} ["app.out"]`),
    marked("shard", "?_form=app.out", `${token} ["app.out"]`),
    marked("script", "/elsewhere", `${token} ["app.out"]`),
    marked("other", "/a?_form=app.outer", `${token} ["app.out"]`),
    marked("broken", "/a?_form=app.out", `${token} ["app.out"`),
    marked("noForm", "/a?_form=app.out", `${token} [1]`),
    marked("noMarker", "/a?_form=app.out", ""),
    h("form", { id: "noAction", "data-ts-form": `${token} ["app.out"]` }),
  );
  addressForms(doc, new URL("https://site.test/a?q=1")); // the page they came with
  addressForms(doc, new URL("https://site.test/b?q=2#top"));
  const action = (id) => doc.getElementById(id).getAttribute("action");
  assert.equal(action("server"), "/b?q=2&_form=app.out");
  assert.equal(action("shard"), "/b?q=2&_form=app.out");
  assert.equal(action("script"), "/elsewhere");
  assert.equal(action("other"), "/a?_form=app.outer");
  for (const id of ["broken", "noForm", "noMarker"]) assert.equal(action(id), "/a?_form=app.out", id);
  assert.equal(action("noAction"), null);
});
