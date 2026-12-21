// A link or GET form followed while a back or forward is still pending,
// under the Navigation API driver. The browser has already made the
// traversal's entry current (no precommit handler), but the page on screen
// is still the one being left: a link to the current entry's address is not
// "the address on screen", so it adds an entry after the entry the
// traversal reached, as the History driver does (navigate.sameEntry.test.mjs,
// navigate.install.test.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as sleep } from "node:timers/promises";
import { bound, h } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { start } from "./testStart.mjs";
import { origin, setup } from "./navigateApiFake.mjs";
import { settle as settleHistory, setup as setupHistory } from "./navigateHistoryFake.mjs";

// The pages of the fake announce no token of their own: the runtime says so.
const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

// FormData as browsers build it from the form's named inputs.
class FormData {
  constructor(form) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value")]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}

// The two entries' addresses: with a query, so that a GET form can make
// each exactly.
const A = "/a?q=1";
const B = "/b?q=1";

/**
 * pendingTraversal starts at A, follows a link to B, and, for forward, goes
 * back to A, shown. precommit: whether the browser has precommit handlers.
 * With guarded, a true leave guard is bound on the page on
 * screen. Then it starts the traversal (back to A or forward to B,
 * cancelable as a visitor's), whose page stays pending. It returns the fake
 * with click(href), submit(action, fields), the guard's questions (asked)
 * and list(): the entries' addresses and the current index.
 */
const pendingTraversal = async (t, direction, { guarded = false, precommit = true } = {}) => {
  const answers = { "/b": true, "/c": true };
  const s = await setup(t, { path: A, precommit, answer: (r) => (answers[new URL(r.url).pathname] ? [200, "text/html", new URL(r.url).pathname] : null) });
  s.window.FormData = FormData;
  const click = async (href) => {
    const link = s.doc.body.appendChild(h("a", { href }));
    const event = { type: "click", target: link, button: 0, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    s.doc.dispatchEvent(event);
    s.window.fire("click", event);
    if (!event.defaultPrevented) await s.window.go({ url: new URL(href, s.window.location.href).href, sourceElement: link });
    await settle();
  };
  const submit = async (action, fields) => {
    const form = s.doc.body.appendChild(h("form", { action }, ...Object.entries(fields).map(([name, value]) => h("input", { name, value }))));
    const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    s.window.fire("submit", event);
    await settle();
  };
  await click(B);
  if (direction === "forward") {
    answers["/a"] = true;
    await s.window.go({ url: A, navigationType: "traverse", key: "k0" });
  }
  const asked = [];
  if (guarded) {
    s.doc.body.appendChild(h("form", { "data-ts-a.0": `g leave ${JSON.stringify([[0, "b", false], "A"])}` }));
    start(s.doc.body, { a: [[(dirty) => dirty.get(), "s"]] }).signals.get("0").set(true);
    await settle();
    s.window.confirm = (message) => asked.push(message) > 0;
  }
  answers["/a"] = false;
  answers["/b"] = false;
  const target = direction === "back" ? s.window.entries[0] : s.window.entries[1];
  s.window.go({ url: target.url, navigationType: "traverse", key: target.key, cancelable: true });
  await settle();
  answers["/a"] = true;
  answers["/b"] = true;
  const list = () => [s.window.entries.map((e) => new URL(e.url).pathname + new URL(e.url).search), s.window.navigation.currentEntry.index];
  return { ...s, click, submit, asked, list };
};

// Each case also where the browser has no precommit handlers (Safari): a
// push commits as its navigate event ends.
for (const precommit of [true, false]) {
  const pc = precommit ? "" : "without precommit: ";

  test(`${pc}the traversal is pending: the entry it reached is current, the page left is on screen`, async (t) => {
    const s = await pendingTraversal(t, "back", { precommit });
    assert.deepEqual([s.list(), s.doc.body.getAttribute("class"), s.requests.at(-1).aborted], [[[A, B], 0], "/b", false]);
    await s.click("/c"); // ends the pending request, whose wait would outlast the test
  });

  for (const direction of ["back", "forward"]) {
    // [A, B]: back reaches A, forward reaches B; a link or form to that
    // entry's address adds an entry after it.
    const reached = direction === "back" ? A : B;
    const after = direction === "back" ? [A, A] : [A, B, B];
    const shown = new URL(reached, origin).pathname;

    test(`${pc}${direction}: a link to the address of the entry a pending ${direction} reached adds an entry after it`, async (t) => {
      const s = await pendingTraversal(t, direction, { precommit });
      const traversal = s.requests.at(-1);
      await s.click(reached);
      assert.deepEqual([s.list(), traversal.aborted, s.doc.body.getAttribute("class"), s.window.loads], [[after, after.length - 1], true, shown, []]);
    });

    test(`${pc}${direction}: a GET form to the address of the entry a pending ${direction} reached adds an entry after it`, async (t) => {
      const s = await pendingTraversal(t, direction, { precommit });
      await s.submit(shown, { q: "1" });
      assert.deepEqual([s.list(), s.doc.body.getAttribute("class"), s.window.loads], [[after, after.length - 1], shown, []]);
    });
  }

  test(`${pc}back: a link to another page during a pending back adds its entry after the entry reached`, async (t) => {
    const s = await pendingTraversal(t, "back", { precommit });
    await s.click("/c");
    assert.deepEqual([s.list(), s.doc.body.getAttribute("class"), s.window.loads], [[[A, "/c"], 1], "/c", []]);
  });

  // The page on screen is not the current entry's: its address is other text,
  // so the link adds an entry, as the History driver does
  // (navigate.install.test.mjs "a click to the shown page during a pending
  // back pushes instead of replacing another entry").
  test(`${pc}back: a link to the address on screen during a pending back adds its entry after the entry reached`, async (t) => {
    const s = await pendingTraversal(t, "back", { precommit });
    await s.click(B);
    assert.deepEqual([s.list(), s.doc.body.getAttribute("class"), s.window.loads], [[[A, B], 1], "/b", []]);
  });

  // The back asks; the link followed while it is pending is not asked again
  // (navigate.guard.test.mjs "a navigation the visitor accepted is not asked
  // again until it ends").
  test(`${pc}back: the guard is asked once, by the back, when the link to the entry reached is taken over`, async (t) => {
    const s = await pendingTraversal(t, "back", { guarded: true, precommit });
    await s.click(A);
    assert.deepEqual([s.asked, s.list(), s.doc.body.getAttribute("class")], [["A"], [[A, A], 1], "/a"]);
  });

  // What the runtime asked to be a replace stays one.
  for (const [kind, replace] of [
    ["ui.Replace", () => follow(A, { replace: true })],
    ["a link with data-templstack-replace", (s) => (s.doc.body.setAttribute("data-templstack-replace", ""), s.click(A))],
  ]) {
    test(`${pc}back: ${kind} to the entry reached during a pending back replaces it`, async (t) => {
      const s = await pendingTraversal(t, "back", { precommit });
      await replace(s);
      await settle();
      assert.deepEqual([s.list(), s.doc.body.getAttribute("class")], [[[A, B], 0], "/a"]);
    });
  }

  // Once the traversal's page is on screen, a link to its address is the same
  // entry again.
  test(`${pc}back: once the page of the entry reached is shown, a link to its address replaces it`, async (t) => {
    const s = await pendingTraversal(t, "back", { precommit });
    await s.click("/c");
    await s.window.go({ url: A, navigationType: "traverse", key: "k0" });
    await s.click(A);
    assert.deepEqual([s.list(), s.doc.body.getAttribute("class")], [[[A, "/c"], 0], "/a"]);
  });
}

// Both drivers side by side, so that their lists cannot drift: the History
// driver, the Navigation API driver, and the latter without precommit
// handlers (Safari), where a push commits at once.

const C = "/c?q=1";
const columns = ["history", "api", "apiNoPrecommit"];

/**
 * driven starts column (one of columns) at path (A by default). answers says
 * which paths answer (the others stay pending); bindPage(body) binds each
 * page shown in place; with keys, every page binds j as a followed URL-state
 * key. It returns click(href, controller), submit(action, fields), back() (a
 * visitor's), list() and body().
 */
const driven = async (t, column, { path = A, bindPage, keys = false } = {}) => {
  const answers = { "/a": true, "/b": true, "/c": true };
  const answer = (r) => (answers[new URL(r.url).pathname] ? [200, "text/html", new URL(r.url).pathname + new URL(r.url).search] : null);
  const owner = { current: null };
  const bindKeys = (body) => {
    body.appendChild(h("p", bound("title", "a.0", [[0, "i", "0", ["q", "j", "0"]]])));
    owner.current?.dispose();
    owner.current = start(body, { a: [[(v) => String(v.get()), "s"]] });
  };
  const bind = keys ? bindKeys : bindPage;
  const s =
    column === "history"
      ? await setupHistory(t, path, { answer, start: bind })
      : await setup(t, { path, answer, start: bind, precommit: column === "api", boot: keys ? (doc) => bindKeys(doc.body) : undefined });
  if (keys && column === "history") bindKeys(s.doc.body);
  s.window.FormData = FormData;
  let made = 0;
  const click = async (href, controller = undefined) => {
    const link = s.doc.body.appendChild(h("a", { href, id: `link${++made}` }));
    const event = { type: "click", target: link, button: 0, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    s.doc.dispatchEvent(event);
    s.window.fire("click", event);
    if (column !== "history" && !event.defaultPrevented) s.window.go({ url: new URL(href, s.window.location.href).href, sourceElement: link }, controller);
    await settleHistory();
  };
  const submit = async (action, fields) => {
    const form = s.doc.body.appendChild(h("form", { action }, ...Object.entries(fields).map(([name, value]) => h("input", { name, value }))));
    const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    s.window.fire("submit", event);
    await settleHistory();
  };
  const back = async () => {
    if (column === "history") s.history.back();
    else {
      const to = s.window.entries[s.window.navigation.currentEntry.index - 1];
      s.window.go({ url: to.url, navigationType: "traverse", key: to.key, cancelable: true });
    }
    await settleHistory();
  };
  const entries = () => (column === "history" ? [s.history.entries, s.history.index] : [s.window.entries, s.window.navigation.currentEntry.index]);
  const list = () => {
    const [all, index] = entries();
    return [all.map((e) => new URL(e.url).pathname + new URL(e.url).search), index];
  };
  return { ...s, answers, click, submit, back, list, body: () => s.doc.body.getAttribute("class") };
};

// hold makes every page wait for its answer.
const hold = (s) => {
  for (const path of ["/a", "/b", "/c"]) s.answers[path] = false;
};

// Rows: steps → [what follows, the list per column (one list for all)].
// Without precommit handlers a push to C that is still loading has
// committed: a link to A then comes after it, where the History driver,
// which writes C's entry only at the swap, has none (a link during any
// pending push differs so there).
for (const [steps, act, follow, want] of [
  ["back to A, then a link to C still loading", async (s) => (await s.click(B), hold(s), await s.back(), await s.click(C)), (s) => s.click(A), { history: [[A, A], 1], api: [[A, A], 1], apiNoPrecommit: [[A, C, A], 2] }],
  ["back to A, then a link to C still loading (GET form)", async (s) => (await s.click(B), hold(s), await s.back(), await s.click(C)), (s) => s.submit("/a", { q: "1" }), { history: [[A, A], 1], api: [[A, A], 1], apiNoPrecommit: [[A, C, A], 2] }],
  ["a second back pending", async (s) => (await s.click(B), await s.click(C), hold(s), await s.back(), await s.back()), (s) => s.click(A), [[A, A], 1]],
  ["the back done", async (s) => (await s.click(B), await s.back()), (s) => s.click(A), [[A, B], 0]],
]) {
  for (const column of columns) {
    const list = Array.isArray(want) ? want : want[column];
    test(`${column}: ${steps}: a link or form to A's address gives ${JSON.stringify(list)}`, async (t) => {
      const s = await driven(t, column);
      await act(s);
      s.answers["/a"] = true;
      await follow(s);
      assert.deepEqual([s.list(), s.body(), s.window.loads], [list, A, []]);
    });
  }
}

// A push still loading: the same link again, or a GET form to its address,
// is the same entry, also where the push has committed already.
for (const [kind, again] of [
  ["the same link again", (s) => s.click(C)],
  ["a GET form to its address", (s) => s.submit("/c", { q: "1" })],
]) {
  for (const column of columns) {
    test(`${column}: a link to C still loading, then ${kind}: [A, C]`, async (t) => {
      const s = await driven(t, column);
      hold(s);
      await s.click(C);
      s.answers["/c"] = true;
      await again(s);
      assert.deepEqual([s.list(), s.body(), s.window.loads], [[[A, C], 1], C, []]);
    });
  }
}

// URL state alone (j, 0 by default, which the address leaves out): a push of it, or a back to an entry of it, shows the
// entry at once; a link to its address then replaces it.
const K0 = "/a?j=2";
const K1 = "/a?j=1";
for (const [kind, act, follow, want] of [
  ["a link that changes URL state alone, then the same link", (s) => s.click(K1), (s) => s.click(K1), [[K0, K1], 1]],
  ["a back to an entry of URL state alone, then a link to its address", async (s) => (await s.click(K1), await s.back()), (s) => s.click(K0), [[K0, K1], 0]],
]) {
  for (const column of columns) {
    test(`${column}: ${kind}: ${JSON.stringify(want)}`, async (t) => {
      const s = await driven(t, column, { path: K0, keys: true });
      await act(s);
      await follow(s);
      assert.deepEqual([s.list(), s.window.loads], [want, []]);
    });
  }
}

// A push stopped before it committed leaves the page on screen the current
// entry's: a link to its address replaces it.
test("api: a push stopped in its precommit handler, then a link to the address on screen: [A]", async (t) => {
  const s = await driven(t, "api");
  hold(s);
  const controller = new AbortController();
  await s.click(C, controller);
  s.window.stop(controller);
  await settleHistory();
  await sleep(5);
  s.answers["/a"] = true;
  await s.click(A);
  assert.deepEqual([s.list(), s.body(), s.window.loads], [[[A], 0], A, []]);
});

// A page that fails to bind once its body went in is on screen all the
// same: a link to its address afterwards replaces its entry.
test("api: after a back whose page failed to bind, a link to its address replaces the entry", async (t) => {
  let fail = true;
  const s = await driven(t, "api", {
    bindPage: (body) => {
      if (body.getAttribute("class") === A && fail) {
        fail = false;
        throw new Error("bind failed");
      }
    },
  });
  await s.click(B);
  await s.back();
  assert.deepEqual([s.list(), s.body(), fail], [[[A, B], 0], A, false]);
  await s.click(A);
  assert.deepEqual([s.list(), s.body(), s.window.loads], [[[A, B], 0], A, []]);
});
