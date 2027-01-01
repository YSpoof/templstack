// Snapshots under both drivers (add-snapshots): stored when the page is
// left in place or hidden, restored by back and forward, in place or as a
// document, never on a fresh visit; a reload drops them; moves that keep the
// page store nothing.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { visitorAnswered } from "../visitor.js";
import { start } from "./testStart.mjs";
import { settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";

const storage = () => {
  const items = new Map();
  return { items, getItem: (key) => items.get(key) ?? null, setItem: (key, value) => items.set(key, String(value)), removeItem: (key) => items.delete(key) };
};

// bindPage binds body as the runtime does, with a box bound to the snapshot
// draft and a mark bound to the URL state page (an int) on the pages of /a,
// and returns the draft signal or null.
const bindPage = (current, body) => {
  current.owner?.dispose();
  if (body.getAttribute("class") === "/a") {
    body.appendChild(h("textarea", { id: "box", ...bound("title", "a.0", [[0, "t", "", ["s", "draft"]]]) }));
    body.appendChild(h("p", { id: "pager", ...bound("title", "a.0", [[1, "i", "1", ["q", "page", "1"]]]) }));
  }
  current.owner = start(body, { a: [[(s) => s.get(), "s"]] });
  return current.owner.signals.get("0") ?? null;
};

// The History driver on /a, its entry keyed k-start, with a session storage
// and a navigation type.
const history = async (t, type = "navigate", items = storage(), options = {}) => {
  const current = {};
  // The page is bound before navigation runs, as boot binds it.
  const patterns = Promise.withResolvers();
  const s = await setupHistory(t, "/a", {
    ...options,
    patterns: patterns.promise,
    start: (body) => bindPage(current, body),
    before: (window) => {
      window.sessionStorage = items;
      window.performance = { getEntriesByType: () => [{ type }] };
      window.history.replaceState({ templstack: { key: "kStart" } }, "");
    },
  });
  const draft = () => current.owner?.signals.get("0")?.get();
  current.owner = null;
  const first = bindPage(current, s.doc.body);
  patterns.resolve(["/", "/{}", "/{}/{}"]);
  await settle();
  return { ...s, current, first, draft, items, startKey: "kStart", toB: () => s.click("to/b"), back: async () => s.history.back(), toA: () => s.click("to/a") };
};

// The Navigation API driver on /a, its entry k0.
const api = async (t, type = "navigate", items = storage(), options = {}) => {
  const current = {};
  const patterns = Promise.withResolvers();
  const s = await setupApi(t, { ...options, patterns: patterns.promise, start: (body) => bindPage(current, body) });
  s.window.sessionStorage = items;
  s.window.performance = { getEntriesByType: () => [{ type }] };
  current.owner = null;
  const first = bindPage(current, s.doc.body);
  patterns.resolve(["/", "/{}", "/{}/{}"]);
  await settle();
  const draft = () => current.owner?.signals.get("0")?.get();
  return {
    ...s,
    current,
    first,
    draft,
    items,
    startKey: "k0",
    toB: () => s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }),
    back: () => s.window.go({ url: "/a", navigationType: "traverse", key: "k0" }),
    toA: () => s.window.go({ url: "/a", navigationType: "push", info: undefined, sourceElement: s.doc.querySelector("a[href='/a']") ?? link(s.doc, "toB") }),
  };
};

for (const [driver, setup] of [["history", history], ["api", api]]) {
  // Scenarios "Link after typing" and "Back to the draft".
  test(`${driver}: a draft is stored when the page is left and restored by back`, async (t) => {
    const s = await setup(t);
    s.first.set("half a comment");
    await s.toB();
    await settle();
    const record = JSON.parse(s.items.getItem(`templstack:snapshot:${s.startKey}`));
    assert.deepEqual(record.values, { draft: ["t", "half a comment"] });
    await s.back();
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", "half a comment"]);
  });

  // Scenario "Back from another site": a document loaded by back or forward.
  test(`${driver}: a document loaded by back gets its draft back; a reload drops it`, async (t) => {
    const items = storage();
    const key = driver === "history" ? "kStart" : "k0";
    items.setItem(`templstack:snapshot:${key}`, JSON.stringify({ build: "build1", url: "/a", visitor: "", values: { draft: ["t", "kept"] } }));
    items.setItem("templstack:snapshots", JSON.stringify([key]));
    items.setItem("templstack:snapshotVisitor", "");
    const s = await setup(t, "back_forward", items);
    assert.equal(s.draft(), "kept");
    const again = await setup(t, "reload", items);
    assert.equal(again.draft(), "");
    assert.equal(items.getItem(`templstack:snapshot:${key}`), null);
  });

  test(`${driver}: the page hidden stores its draft`, async (t) => {
    const s = await setup(t);
    s.first.set("typed");
    s.window.fire("pagehide", { persisted: false });
    assert.deepEqual(JSON.parse(s.items.getItem(`templstack:snapshot:${s.startKey}`)).values.draft, ["t", "typed"]);
  });
}

// Scenario "Link to the same page": a fresh visit starts from the server.
test("history: a link back to the page shows the server's value", async (t) => {
  const s = await history(t);
  s.first.set("half");
  s.click("to/b");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", ""]);
});

// Moves that keep the page store nothing.
test("history: a fragment move stores nothing", async (t) => {
  const s = await history(t);
  s.first.set("typed");
  s.window.followFragment("#x");
  await settle();
  assert.equal(s.items.getItem(`templstack:snapshot:${s.startKey}`), null);
});

// The build check's reload discards the page's snapshot on the next load:
// none is stored for it.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a reload stores no snapshot`, async (t) => {
    const { reloadPage } = await import("../expr.js");
    const s = await setup(t);
    s.first.set("typed");
    reloadPage({ ask: false });
    s.window.fire("pagehide", { persisted: false });
    assert.equal(s.items.getItem(`templstack:snapshot:${s.startKey}`), null);
  });
}

// The join with view transitions: back to the draft inside a transition
// restores it in the update, so the new state is captured with it.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a traversal inside a view transition restores the draft in the update`, async (t) => {
    const { withTransitions } = await import("./transitionFake.mjs");
    const s = await setup(t);
    const parse = globalThis.DOMParser;
    t.after(() => (globalThis.DOMParser = parse));
    globalThis.DOMParser = class {
      parseFromString(text) {
        const doc = new parse().parseFromString(text);
        doc.documentElement.setAttribute("data-templstack-transition", "");
        return doc;
      }
    };
    s.doc.documentElement.setAttribute("data-templstack-transition", "");
    const calls = withTransitions(s.doc, { hold: true });
    s.first.set("half a comment");
    s.toB();
    await settle();
    calls[0].release();
    await settle();
    s.back();
    await settle();
    assert.deepEqual([calls.length, calls[1].types, s.doc.body.getAttribute("class")], [2, ["back"], "/b"], "the old page until the update");
    calls[1].release();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", "half a comment"], "restored inside the update");
  });
}

// Finding 1 of the review: a page of another visitor, shown in place or
// loaded as a document, drops every record of the last one; none comes back.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a page of another visitor shown in place drops the records`, async (t) => {
    const s = await setup(t);
    s.first.set("A's draft");
    const parse = globalThis.DOMParser;
    t.after(() => (globalThis.DOMParser = parse));
    globalThis.DOMParser = class {
      parseFromString(text) {
        const doc = new parse().parseFromString(text);
        doc.querySelector("script")?.setAttribute("data-templstack-visitor", "vb");
        return doc;
      }
    };
    await s.toB();
    await settle();
    assert.deepEqual([...s.items.items.keys()].filter((k) => k.startsWith("templstack:snapshot")), [], "dropped when B's page is shown");
    await s.back();
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", ""]);
  });

  // What was typed beside another visitor's content is nobody's to get back.
  test(`${driver}: a page with another visitor's content stores no draft, hidden or left`, async (t) => {
    const s = await setup(t);
    const answered = (asked, headers, content) => visitorAnswered(s.window, asked, new Response(null, { headers }), { content, moved: true });
    const record = () => s.items.getItem(`templstack:snapshot:${s.startKey}`);
    answered("", { "X-Templstack-Visitor": "va" }, false);
    answered("va", {}, true);
    s.first.set("typed");
    s.window.fire("pagehide", { persisted: false });
    assert.equal(record(), null);
    await s.toB();
    await settle();
    assert.equal(record(), null);
  });

  // The page of no one became va's by an answer, and stayed.
  for (const [to, want] of [["va", "A's draft"], ["", ""], ["vb", ""]]) {
    test(`${driver}: a draft of a page that became a visitor's comes back ${want === "" ? `to no page of "${to}"` : "to that one's page"}`, async (t) => {
      const s = await setup(t);
      visitorAnswered(s.window, "", new Response(null, { headers: { "X-Templstack-Visitor": "va" } }), { content: false, moved: true });
      s.first.set("A's draft");
      const parse = globalThis.DOMParser;
      t.after(() => (globalThis.DOMParser = parse));
      globalThis.DOMParser = class {
        parseFromString(text) {
          const doc = new parse().parseFromString(text);
          doc.querySelector("script")?.setAttribute("data-templstack-visitor", to);
          return doc;
        }
      };
      await s.toB();
      await settle();
      await s.back();
      await settle();
      assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", want]);
    });
  }

  test(`${driver}: a document of another visitor restores nothing and drops the records`, async (t) => {
    const items = storage();
    const key = driver === "history" ? "kStart" : "k0";
    items.setItem(`templstack:snapshot:${key}`, JSON.stringify({ build: "build1", url: "/a", visitor: "va", values: { draft: ["t", "A's draft"] } }));
    items.setItem("templstack:snapshots", JSON.stringify([key]));
    items.setItem("templstack:snapshotVisitor", "va");
    const s = await setup(t, "back_forward", items);
    assert.equal(s.draft(), "");
    assert.deepEqual([...items.items.keys()], []);
  });
}

// Finding 2 of the review: a URL-state write changes the entry's address;
// its snapshot follows, so back still brings the draft.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a URL-state write keeps the snapshot of the entry`, async (t) => {
    const { queryWriteDelay } = await import("../urlState.js");
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const s = await setup(t);
    s.first.set("half a comment");
    s.current.owner.signals.get("1").set(5n);
    await settle();
    t.mock.timers.tick(queryWriteDelay);
    assert.equal(s.window.location.href, "https://site.test/a?page=5");
    await s.toB();
    await settle();
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a?page=5", navigationType: "traverse", key: s.startKey });
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", "half a comment"]);
  });
}

// Finding 4: a storage that refuses writes does not stop navigation.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a storage that refuses writes still navigates in place`, async (t) => {
    const items = storage();
    items.setItem = () => {
      throw new DOMException("full", "QuotaExceededError");
    };
    const quiet = console.error;
    console.error = () => {};
    t.after(() => (console.error = quiet));
    const s = await setup(t, "navigate", items);
    s.first.set("typed");
    await s.toB();
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.window.loads ?? []], ["/b", []]);
    await s.back();
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", "typed"]);
  });
}

// Finding 5 of the review: a back that ends up loading the document (the
// page could not be shown in place) still gets the draft back: the next
// document takes the entry's one-shot mark for a back or forward.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a back that falls back to a document load restores the draft`, async (t) => {
    const quiet = console.warn;
    console.warn = () => {};
    t.after(() => (console.warn = quiet));
    const items = storage();
    const answer = (r) => (new URL(r.url).pathname === "/a" ? [200, "application/json", "{}"] : [200, "text/html", new URL(r.url).pathname]);
    const s = await setup(t, "navigate", items, { answer });
    s.first.set("half a comment");
    await s.toB();
    await settle();
    await s.back();
    await settle();
    assert.equal(s.window.loads.length, 1, "loaded as a document");
    const next = await setup(t, s.window.loads[0][0] === "reload" ? "reload" : "navigate", items);
    assert.equal(next.draft(), "half a comment");
    assert.equal(items.getItem("templstack:snapshotTraversal"), null, "the mark is used once");
  });
}

// Missing tests of the review: ui.Go and a link to the entry's URL are
// fresh visits; a redirect met by back shows the destination's own values.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: ui.Go to the page shows the server's value`, async (t) => {
    const { follow } = await import("../expr.js");
    const s = await setup(t);
    s.first.set("half");
    await s.toB();
    await settle();
    await follow("/a");
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", ""]);
  });

  test(`${driver}: back to an entry that now redirects restores nothing`, async (t) => {
    const { testBuild } = await import("./fakeDom.mjs");
    const state = { signedOut: false };
    const answer = (r) => {
      const url = new URL(r.url);
      if (url.pathname === "/a" && url.search === "" && state.signedOut) return [204, "", "", "", { "X-Templstack-Redirect": "/a?signin=1", "X-Templstack-Page": testBuild }];
      return [200, "text/html", url.pathname];
    };
    const s = await setup(t, "navigate", storage(), { answer });
    s.first.set("half");
    await s.toB();
    await settle();
    state.signedOut = true;
    await s.back();
    await settle();
    assert.deepEqual([s.window.location.href, s.doc.body.getAttribute("class"), s.draft()], ["https://site.test/a?signin=1", "/a", ""]);
  });
}

test("api: a link to the entry's URL shows the server's value", async (t) => {
  const s = await api(t);
  s.first.set("half");
  await s.toB();
  await settle();
  await s.toA();
  await settle();
  assert.deepEqual([s.doc.body.getAttribute("class"), s.draft()], ["/a", ""]);
});
