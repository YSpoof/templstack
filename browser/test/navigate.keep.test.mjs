// Kept elements across a navigation in place (add-keep-navigation), under
// both drivers: the History driver against navigateHistoryFake.mjs, the
// Navigation API driver against navigateApiFake.mjs. Every page but those
// under /plain/ renders the kept panel.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import "./fakeDomExtra.mjs"; // scroll offsets, blur, createComment
import { comment, fakeFetch, h, moves, on, testBuild, testToken, useMoveBefore, withToken } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { page as historyPage, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { page as apiPage, setup as setupApi } from "./navigateApiFake.mjs";
import { SubmitEvent } from "./formFake.mjs";

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

let clicks = 0;
const table = {
  a: [
    [() => () => { clicks++; }, ""],
    [(s) => () => { s.refresh(); }, "h"],
  ],
};

// panel is the kept element: a field, a button bound to a handler and a
// frame.
const panel = () => h("aside", { id: "panel", "data-templstack-keep": "" }, h("textarea", { id: "note" }), h("button", { id: "inside", ...on("click", "a.0", []) }), h("iframe", { srcdoc: "<input>" }));

// withPanel adds the panel to the body of doc, a page of path; under
// /sharded/ inside the shard keepnav.panel, with a button outside it that
// renders the shard again.
const withPanel = (doc, path) => {
  if (path.startsWith("/sharded/")) {
    doc.body.appendChild(h("button", { id: "again", ...on("click", "a.1", ["keepnav.panel"]) }));
    for (const node of [comment("ts# keepnav.panel 1 []"), panel(), comment("/ts#")]) doc.body.appendChild(node);
  } else if (!path.startsWith("/plain/")) doc.body.appendChild(panel());
  return doc;
};

const redirects = { "/r": "/b" };

// drivers set each driver up on /a with the panel and return the same
// surface: follow(path) goes to path as ui.Go does, back() goes back one entry,
// theirs lists the panels of the parsed destinations, errors what the
// console said. The page on screen is bound as the runtime binds a loaded
// page (with fetch, after before(doc) ran); every destination announces
// testToken, which its marks carry.
const drivers = {
  history: (t, options) => driver(t, setupHistory, historyPage, options),
  api: (t, options) => driver(t, setupApi, apiPage, options),
};

const driver = async (t, setup, page, { respond, before, fetch } = {}) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.join(" "));
  t.after(() => (console.error = original));
  const answer =
    respond ??
    ((r) => {
      const path = new URL(r.url).pathname;
      return Object.hasOwn(redirects, path) ? [204, "", "", "", { "X-Templstack-Redirect": redirects[path] }] : [200, "text/html", path];
    });
  const bind = (body) => start(body, table, { dev: true, fetch });
  const s = setup === setupHistory ? await setupHistory(t, "/a", { answer, start: bind }) : await setupApi(t, { answer, start: bind });
  withPanel(s.doc, "/a");
  before?.(s.doc);
  start(s.doc.body, table, { dev: true, fetch });
  const theirs = [];
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = withToken(withPanel(page(text), text));
      doc.querySelector("script").setAttribute("data-templstack-token", testToken);
      theirs.push(doc.getElementById("panel"));
      return doc;
    }
  };
  const follow = async (path) => {
    await $.follow(path, { replace: false });
    await flush();
  };
  const back = async () => {
    if (setup === setupHistory) s.history.back();
    else s.window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: false });
    await flush();
  };
  return { ...s, errors, theirs, follow, back, kept: s.doc.getElementById("panel") };
};

for (const [name, setup] of Object.entries(drivers)) {
  // Scenarios "Element at another place", "Back and forward" and "Redirect
  // answer".
  test(`${name}: the panel is the same node after a go, a back and a redirect answer`, async (t) => {
    const s = await setup(t);
    const field = s.doc.getElementById("note");
    field.value = "typed";
    s.kept.expando = "mine";
    for (const step of [() => s.follow("/b"), () => s.back(), () => s.follow("/r")]) {
      await step();
      assert.equal(s.doc.getElementById("panel"), s.kept);
      assert.ok(s.started.at(-1).contains(s.kept), "the bound body holds the panel");
    }
    assert.equal(s.path(), "/b");
    assert.equal(s.kept.expando, "mine");
    assert.equal(field.value, "typed");
    assert.equal(s.started.length, 3);
    assert.ok(s.theirs.length >= 3 && s.theirs.every((el) => el.parentNode === null), "the destinations' panels are never connected");
    assert.equal(s.doc.documentElement.childNodes.filter((n) => n.localName === "body").length, 1);
  });

  // Scenario "Destination without the element".
  test(`${name}: a page without the panel ends the keeping`, async (t) => {
    const s = await setup(t);
    await s.follow("/plain/x");
    assert.equal(s.doc.getElementById("panel"), null);
    await s.follow("/b");
    assert.notEqual(s.doc.getElementById("panel"), s.kept);
  });

  // Scenario "Procedure button inside a kept element".
  test(`${name}: nothing inside the panel is bound after the navigation`, async (t) => {
    clicks = 0;
    const s = await setup(t);
    await s.follow("/b");
    s.doc.getElementById("inside").dispatch("click");
    assert.equal(clicks, 0);
    assert.equal(s.errors.filter((e) => /data-templstack-keep are not bound/.test(e)).length, 1);
  });

  // Scenario "Scrolled list" and "Frame without moveBefore".
  test(`${name}: without moveBefore the panel is kept with its offsets`, async (t) => {
    useMoveBefore(false);
    t.after(() => useMoveBefore(true));
    const s = await setup(t);
    s.kept.scrollTop = 300;
    const before = moves.count;
    await s.follow("/b");
    assert.equal(s.doc.getElementById("panel"), s.kept);
    assert.equal(s.kept.scrollTop, 300);
    assert.equal(moves.count, before);
  });

  // Scenario "Destination with another head".
  test(`${name}: a destination loaded as a document keeps nothing`, async (t) => {
    const s = await setup(t);
    const before = moves.count;
    await s.follow(name === "api" ? "/other/c" : "/bare/c"); // another head digest
    assert.equal(s.started.length, 0);
    assert.equal(moves.count, before);
    assert.ok(s.doc.body.contains(s.kept));
  });

  // Scenario "Two quick clicks".
  test(`${name}: a superseded navigation moves nothing; the panel moves once`, async (t) => {
    const waiting = [];
    const s = await setup(t, { respond: (r) => (waiting.push(r), null) });
    const before = moves.count;
    // The browser aborts a navigation another one replaces; the History
    // driver does it itself.
    const first = new AbortController();
    if (name === "api") s.window.go({ url: "/b", sourceElement: s.doc.getElementById("toB") }, first);
    else $.follow("/b", { replace: false });
    await flush();
    $.follow("/c", { replace: false });
    first.abort();
    await flush();
    for (const request of waiting.reverse()) request.respond(200, "text/html", new URL(request.url).pathname, "", { "X-Templstack-Page": testBuild });
    await flush();
    assert.equal(s.path(), "/c");
    assert.equal(s.doc.getElementById("panel"), s.kept);
    assert.equal(moves.count, before + 1);
  });
}

// The planted-key case: a page that shows user HTML writing the attribute
// itself, and not the site's panel: the planted element is not carried into
// the destination's place of the panel.
for (const name of Object.keys(drivers)) {
  test(`${name}: a planted mark on the page left is not carried into the destination`, async (t) => {
    const planted = h("aside", { id: "panel", "data-templstack-keep": "" }, "planted");
    const s = await drivers[name](t, { before: (doc) => doc.getElementById("panel").replaceWith(planted) });
    planted.setAttribute("data-templstack-keep", ""); // the walk rewrote it into the server's form; user HTML has no token
    await s.follow("/b");
    assert.equal(s.doc.contains(planted), false);
    assert.equal(s.doc.getElementById("panel")?.textContent, "", "the destination's own panel");
  });
}

// Scenario "HTML error page" of "Which navigations keep elements".
for (const name of Object.keys(drivers)) {
  test(`${name}: an error page of the application shown in place keeps the panel`, async (t) => {
    const s = await drivers[name](t, { respond: (r) => [new URL(r.url).pathname === "/missing" ? 404 : 200, "text/html", new URL(r.url).pathname] });
    await s.follow("/missing");
    assert.equal(s.path(), "/missing");
    assert.equal(s.doc.getElementById("panel"), s.kept);
  });

  // A kept node that lands inside a shard of the destination is kept by that
  // shard's later updates too: its mark was verified on the page it came
  // from, and the answer marks it with the answer's token.
  test(`${name}: a kept node inside a destination's shard survives the shard's update`, async (t) => {
    const { fetch, requests } = fakeFetch(() => [200, "text/html", "<panel>"]);
    const s = await drivers[name](t, { fetch });
    s.doc.fragments.set("<panel>", () => [h("aside", { id: "panel", "data-templstack-keep": "" }, "the answer's panel")]);
    s.doc.getElementById("note").value = "typed";
    await s.follow("/sharded/x");
    assert.equal(s.doc.getElementById("panel"), s.kept);
    s.doc.getElementById("again").dispatch("click");
    await flush();
    assert.equal(requests.length, 1);
    assert.equal(s.doc.getElementById("panel"), s.kept);
    assert.equal(s.doc.getElementById("note").value, "typed");
    assert.equal(s.kept.textContent.includes("the answer's panel"), false);
  });
}

// Scenario "Focused field in a kept panel": the History driver blurs it;
// under the Navigation API the browser resets focus, which the runtime
// leaves on (no focusReset: "manual").
test("history: focus inside the panel does not survive a go", async (t) => {
  const s = await drivers.history(t);
  const field = s.doc.getElementById("note");
  field.focus();
  await s.follow("/b");
  assert.equal(s.doc.getElementById("note"), field);
  assert.equal(s.doc.activeElement, null);
});

test("api: the browser resets focus after a navigation in place", async (t) => {
  const s = await drivers.api(t);
  const result = await s.window.go({ url: "/b", sourceElement: s.doc.getElementById("toB") });
  assert.equal(result.intercepted, true);
  assert.equal(result.options.focusReset, undefined);
  assert.equal(s.doc.getElementById("panel"), s.kept);
});

// postForm builds a POST form submitted in place (form.js) with one field.
const postForm = (attributes = {}) => h("form", { method: "post", action: "/a", "data-ts-form": '["signup"]', ...attributes }, h("input", { name: "Name", value: "Ann" }));

// Forms: the redirect answer of a POST form submitted in place goes through
// the same show as any navigation, so it keeps the panel; a form inside the
// panel, or a kept form, is never bound and is left to the browser.
for (const name of Object.keys(drivers)) {
  test(`${name}: a POST form's redirect followed in place keeps the panel; a form in a kept element is not bound`, async (t) => {
    const original = globalThis.FormData;
    globalThis.FormData = class {
      constructor(form) {
        this.pairs = form.querySelectorAll("input").map((el) => [el.getAttribute("name"), el.value]);
      }
      [Symbol.iterator]() {
        return this.pairs[Symbol.iterator]();
      }
    };
    t.after(() => (globalThis.FormData = original));
    const outside = postForm();
    const inside = postForm();
    const keptForm = postForm({ id: "keptForm", "data-templstack-keep": "" });
    const posted = [];
    const headers = { "X-Templstack-Redirect": "/b" };
    const fetch = async (url) => {
      posted.push(url);
      return { status: 204, ok: true, headers: { get: (key) => headers[key] ?? null } };
    };
    const before = (doc) => {
      doc.body.appendChild(outside);
      doc.getElementById("panel").appendChild(inside);
      doc.body.appendChild(keptForm);
    };
    const s = await drivers[name](t, { before, fetch });
    for (const form of [inside, keptForm]) {
      const event = new SubmitEvent();
      form.dispatchEvent(event);
      assert.equal(event.defaultPrevented, false, "left to the browser");
    }
    assert.deepEqual(posted, []);
    const event = new SubmitEvent();
    outside.dispatchEvent(event);
    assert.equal(event.defaultPrevented, true);
    await flush();
    await flush();
    assert.equal(posted.length, 1);
    assert.equal(s.path(), "/b");
    assert.equal(s.doc.getElementById("panel"), s.kept);
    assert.ok(s.kept.contains(inside));
  });
}
