// The check of a page's view from boot (design-page-views.md section 4):
// boot imports the view through its loader on the first load of a page in
// development whose table names one; in production, where the server
// writes no member v, a stray one imports nothing.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { boot } from "../runtime.js";
import { runtimeUrl } from "../ownScript.js";
import "../blockPage.js"; // loaded on demand by the runtime; here ahead, so one task settles a check
import * as posts from "./viewPosts.mjs";
import { comment, h, makeDocument, testToken, withToken, withWindow } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { captureErrors } from "./testStart.mjs";

const file = "view-0123456789abcdef01234567.js";
const listed = ["posts.list", ["new"], "[t]", ["a", "b"]];
const exprs = {
  e: [
    [
      (list, sort) => (b) => {
        let o = b.list();
        for (const t of list.get(sort)) {
          b.row(o.length, t);
          o += `<li data-templstack-key="${b.esc(t)}">${b.esc(t)}</li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["q", "t"],
    ],
    [(n) => n.get(), ["si"]],
    [(n) => () => n.set(n.get() + 1n), ["si"]],
  ],
};

/** page is /posts as the server writes it, in development when dev. */
const page = (dev) => {
  const script = { src: runtimeUrl, "data-templstack-token": testToken, ...(dev ? { "data-templstack-dev": "one" } : {}) };
  const region = [
    h("h1", {}, "Posts by new"),
    h("p", {}, comment('ts$ e.1 [["0:0","i","0"]]'), "0", comment("/ts$"), h("button", { "data-ts-e.2": 'e click [["0:0","i","0"]]' }, "+")),
    h("ul", {}, comment('ts% e.0 ["posts.list","new"]'), comment("ts%r "), h("li", { "data-templstack-key": "a" }, "a"), h("li", { "data-templstack-key": "b" }, "b"), comment("/ts%r"), comment("/ts%")),
  ];
  const table = { r: [listed], v: [file, ["new", "posts.list"], [listed]] };
  const doc = withToken(makeDocument(h("html", {}, h("head", {}, h("script", script)), h("body", {}, comment("ts& page"), ...region, comment("/ts&"), comment(`ts= ${JSON.stringify(table)}`)))));
  withWindow(doc, "https://site.test/posts");
  parsing(doc);
  return doc;
};

/** booted boots doc with a loader that records each name it loads. */
const booted = async (doc) => {
  const loaded = [];
  await boot(doc, async (name) => {
    loaded.push(name);
    if (name === "exprs.js") return { default: exprs };
    if (name === "dev.js") return { install: () => {} };
    if (name === file) return posts;
    throw new Error(`cannot load ${name}`);
  });
  await settle();
  await settle();
  return loaded;
};

const views = (loaded) => loaded.filter((name) => name.startsWith("view-"));
const reports = (errors) => errors.map(([message]) => message).filter((m) => m !== "templstack: navigation is not available");

test("in development boot checks the page's view through its loader, silently when it agrees", async (t) => {
  const errors = captureErrors(t);
  const loaded = await booted(page(true));
  assert.deepEqual(views(loaded), [file]);
  assert.deepEqual(reports(errors), []);
});

test("in production a stray member v loads no view and reports nothing", async (t) => {
  const errors = captureErrors(t);
  const loaded = await booted(page(false));
  assert.deepEqual(views(loaded), []);
  assert.ok(!loaded.includes("dev.js"));
  assert.deepEqual(reports(errors), []);
});
