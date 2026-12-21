// An entry is its address's text, under both drivers, as in a normal load: a
// link or GET form to the address on screen, as written, is the same entry
// (replaced); a link to any other text adds one, also when only followed
// keys and a fragment differ, and ui.Go always adds one. Whether two
// addresses are the same state decides only what is fetched. A link to a
// fragment of the address on screen is the browser's, and so is one that
// drops the fragment on screen. A link that a redirect brings back to the
// address on screen adds an entry: the browser decides by the address the
// link asked for.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { backOr, follow } from "../expr.js";
import { withTransitions } from "./transitionFake.mjs";
import { start } from "./testStart.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";

const at = "/a?j=0&k=1";
const links = {
  same: at,
  swapped: "/a?k=1&j=0",
  changed: "/a?j=0&k=2",
  changedFragment: "/a?j=0&k=2#sec",
  fragment: "/a?j=0&k=1#sec",
  redirected: "/r",
  empty: "",
  question: "?",
  appEntry: "/a?app=1",
};

// The page answers its own address; /r redirects to the address on screen.
const answer = (r) => {
  const url = new URL(r.url);
  if (url.pathname === "/r") return [204, "", "", "", { "X-Templstack-Redirect": at }];
  return [200, "text/html", url.pathname + url.search];
};

// FormData as browsers build it from the form's named inputs.
class FormData {
  constructor(form) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value")]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}

// setupEntries starts driver at path (at by default) with j and k bound as
// followed keys and a link to each of links: before the driver installs, as
// the runtime binds, where the fake lets a test (Navigation API). Every page
// shown in place binds the same keys. before(window) runs before the
// History driver installs.
const setupEntries = async (t, driver, path = at, before = undefined) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const current = { owner: null };
  const bind = (body) => {
    body.appendChild(h("p", bound("title", "a.0", [[0, "i", "0", ["q", "j", "0"]]])));
    body.appendChild(h("p", bound("title", "a.0", [[1, "i", "1", ["q", "k", "0"]]])));
    current.owner?.dispose();
    current.owner = start(body, { a: [[(v) => String(v.get()), "s"]] });
  };
  const declare = (doc) => {
    bind(doc.body);
    for (const [id, href] of Object.entries(links)) doc.body.appendChild(h("a", { href, id }));
  };
  const options = { answer, start: bind, before };
  const s = driver === "history" ? await setupHistory(t, path, options) : await setupApi(t, { path, boot: declare, ...options });
  if (driver === "history") declare(s.doc);
  s.window.FormData = FormData;
  // click returns whether the driver took the click over.
  const click = async (id) => {
    let taken;
    if (driver === "history") taken = s.click(id).defaultPrevented;
    else {
      const link = s.doc.getElementById(id);
      s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
      const href = new URL(link.getAttribute("href"), s.window.location.href);
      const hashChange = href.hash !== "" && href.href.replace(/#.*$/, "") === s.window.location.href.replace(/#.*$/, "");
      taken = (await s.window.go({ url: href.href, sourceElement: link, hashChange })).intercepted;
    }
    await settle();
    return taken;
  };
  // submit submits a GET form to action with fields, as the visitor does,
  // and returns whether the driver took it over.
  const submit = async (action, fields) => {
    const form = s.doc.body.appendChild(h("form", { action }, ...Object.entries(fields).map(([name, value]) => h("input", { name, value }))));
    const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    s.window.fire("submit", event);
    await settle();
    return event.defaultPrevented;
  };
  const back = async () => {
    if (driver === "history") s.history.back();
    else await s.window.navigation.back();
    await settle();
  };
  const entries = () => (driver === "history" ? s.history.entries.length : s.window.entries.length);
  const fetched = () => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);
  return { ...s, click, submit, back, entries, fetched, address: () => s.window.location.href };
};

// Row: link → [taken over, address after, fetched, entries].
const rows = [
  ["same", "the address on screen as written replaces the entry", [true, `${origin}${at}`, [at], 1]],
  ["empty", "an empty href (the address on screen) replaces the entry", [true, `${origin}${at}`, [at], 1]],
  ["swapped", "the same pairs in another order adds an entry", [true, `${origin}/a?k=1&j=0`, [], 2]],
  ["changed", "a changed followed key adds an entry", [true, `${origin}/a?j=0&k=2`, [], 2]],
  ["question", "an href of ? (an empty query, another text) adds an entry", [true, `${origin}/a?`, [], 2]],
  ["changedFragment", "a changed followed key and a fragment adds an entry", [true, `${origin}/a?j=0&k=2#sec`, ["/a?j=0&k=2"], 2]],
  ["redirected", "an address a redirect brings back to the one on screen adds an entry", [true, `${origin}${at}`, ["/r", at], 2]],
];

for (const driver of ["history", "api"]) {
  for (const [id, why, want] of rows) {
    test(`${driver}: a link to ${why}`, async (t) => {
      const s = await setupEntries(t, driver);
      const taken = await s.click(id);
      assert.deepEqual([taken, s.address(), s.fetched(), s.entries()], want);
    });
  }

  // The fakes do not play the browser's own fragment navigation: the
  // address after it proves nothing, only that the driver left it alone.
  test(`${driver}: a link to a fragment alone is the browser's`, async (t) => {
    const s = await setupEntries(t, driver);
    const taken = await s.click("fragment");
    assert.deepEqual([taken, s.fetched(), s.entries()], [false, [], 1]);
  });

  // At /a?j=0&k=1#x an empty href is the address without the fragment,
  // which browsers load as a document (navigateRules.js
  // differsOnlyInFragment): the driver leaves it to the browser.
  test(`${driver}: at an address with a fragment, a link with an empty href is the browser's`, async (t) => {
    const s = await setupEntries(t, driver, `${at}#x`);
    const taken = await s.click("empty");
    assert.deepEqual([taken, s.fetched(), s.entries()], [false, [], 1]);
  });

  test(`${driver}: a GET form whose action makes the address on screen replaces the entry`, async (t) => {
    const s = await setupEntries(t, driver);
    const taken = await s.submit("/a", { j: "0", k: "1" });
    assert.deepEqual([taken, s.address(), s.fetched(), s.entries()], [true, `${origin}${at}`, [at], 1]);
  });

  test(`${driver}: ui.Go to the address on screen adds an entry`, async (t) => {
    const s = await setupEntries(t, driver);
    assert.notEqual(await follow(at, {}), false);
    await settle();
    assert.deepEqual([s.address(), s.fetched(), s.entries()], [`${origin}${at}`, [at], 2]);
  });

  test(`${driver}: back from the entry a changed followed key and a fragment added fetches nothing`, async (t) => {
    const s = await setupEntries(t, driver);
    await s.click("changedFragment");
    await s.back();
    assert.deepEqual([s.address(), s.fetched(), s.entries()], [`${origin}${at}`, ["/a?j=0&k=2"], 2]);
  });

  // An entry the application pushed on the page on screen is that page's
  // entry: a link to exactly its address replaces it, as a load does.
  test(`${driver}: a link to the address of the application's own current entry replaces it`, async (t) => {
    const s = await setupEntries(t, driver);
    s.window.history.pushState(null, "", links.appEntry);
    await settle();
    const taken = await s.click("appEntry");
    assert.deepEqual([taken, s.address(), s.fetched(), s.entries()], [true, `${origin}${links.appEntry}`, [links.appEntry], 2]);
  });
}

// The replaced entry's state: a load leaves null, and so does the
// Navigation API (an intercepted replace writes no classic state; its fake
// does not play history.state). The History driver writes its mark alone:
// the application's state goes, whatever it was, also members it merged
// into the runtime's entry. The entry keeps its place: one the application
// pushed comes after the runtime's entry at index 0; one it made of that
// entry in place (its state cleared) is at index 0.
for (const [kind, make, id, index] of [
  ["the application pushed with an object state", (history) => history.pushState({ app: 1 }, "", links.appEntry), "appEntry", 1],
  ["the application pushed with a string state", (history) => history.pushState("app", "", links.appEntry), "appEntry", 1],
  ["the runtime's, with the application's members", (history) => history.replaceState({ app: 1 }, ""), "same", 0],
  ["the application made in place, its state cleared", (history) => history.replaceState(null, ""), "same", 0],
]) {
  test(`history: the entry ${kind}, replaced by a link, keeps none of its state and its place`, async (t) => {
    const s = await setupEntries(t, "history");
    make(s.window.history);
    await settle();
    const entries = s.entries();
    await s.click(id);
    const { templstack, ...rest } = s.history.state;
    assert.deepEqual([rest, typeof templstack.key, templstack.index, s.entries()], [{}, "string", index, entries]);
  });
}

// data-templstack-replace and ui.Replace take the current entry, the runtime's
// with the application's members merged into it, and write the runtime's mark
// alone: the documented drop of the application's state (History driver),
// also when the replace changes URL state only.
for (const [kind, replacing] of [
  ["a link with data-templstack-replace to another page", async (s) => {
    s.doc.body.appendChild(h("a", { href: "/c", id: "replaceC", "data-templstack-replace": "" }));
    await s.click("replaceC");
  }],
  ["ui.Replace to another page", () => follow("/c", { replace: true })],
  ["ui.Replace of URL state only", () => follow(links.changed, { replace: true })],
]) {
  test(`history: ${kind} on a runtime entry holding application members leaves the runtime's mark alone`, async (t) => {
    const s = await setupEntries(t, "history");
    s.window.history.replaceState({ app: 1 }, "");
    await settle();
    const before = s.history.state;
    assert.equal(before.app, 1, "the application's member is there");
    const entries = s.entries();
    await replacing(s);
    await settle();
    const { templstack, ...rest } = s.history.state;
    assert.deepEqual([rest, typeof templstack.key, templstack.index, s.entries()], [{}, "string", before.templstack.index, entries]);
  });
}

// The Navigation API fake cannot show history.state (an intercepted replace
// writes no classic state there), so the state drop is not asserted: what it
// can show is that a link to the current entry's address is a navigation of
// type replace, which adds no entry.
test("api: a link to the current entry's address is a navigation of type replace and adds no entry", async (t) => {
  const s = await setupEntries(t, "api");
  const types = [];
  s.window.navigation.addEventListener("navigate", (event) => types.push(event.navigationType));
  await s.click("same");
  assert.deepEqual([types, s.entries(), s.address()], [["replace"], 1, `${origin}${at}`]);
});

// After the replace of an entry the application pushed after the runtime's
// first entry, ui.BackOr goes back to that entry, typed back.
test("history: backOr from a replaced application entry goes back, typed back", async (t) => {
  const s = await setupEntries(t, "history");
  s.doc.documentElement.setAttribute("data-templstack-transition", "");
  const parse = globalThis.DOMParser;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new parse().parseFromString(text);
      doc.documentElement.setAttribute("data-templstack-transition", "");
      return doc;
    }
  };
  const calls = withTransitions(s.doc);
  s.window.history.pushState(null, "", links.appEntry);
  await settle();
  await s.click("appEntry");
  backOr("/list");
  await settle();
  assert.deepEqual([s.address(), s.history.index, calls.map((c) => c.types?.[0])], [`${origin}${at}`, 0, ["forward", "back"]]);
});

// During a pending back the current entry is another page's: a link to its
// address adds an entry, whether that entry is the runtime's or one the
// application made on that page (shown in place once its page answers).
for (const [kind, appEntry, want] of [
  ["the runtime's", false, ["/b", "/b"]],
  ["the application's", true, ["/b", "/b", "/b"]],
]) {
  test(`history: a link to the address of ${kind} entry of another page during a pending back to it adds an entry`, async (t) => {
    const answers = { "/a": true };
    const s = await setupHistory(t, "/b", { answer: (r) => (answers[new URL(r.url).pathname] ? [200, "text/html", new URL(r.url).pathname] : null) });
    if (appEntry) s.history.pushState({ app: 1 }, "", "/b"); // the application, on /b
    s.click("to/a");
    await settle();
    s.history.back(); // /b is requested and stays pending; /a is still shown
    await settle();
    answers["/b"] = true;
    s.click("to/b");
    await settle();
    assert.deepEqual([s.history.entries.map((e) => new URL(e.url).pathname), s.history.index], [want, want.length - 1]);
  });
}

// backs counts the History driver's calls of history.back from now on.
const countBacks = (s) => {
  const backs = [];
  s.history.back = () => backs.push(1);
  return backs;
};

// Entries of one address share its note. The first entry made the
// application's in place, then an entry pushed at its address: back on the
// first, a link to that address replaces it at index 0, and ui.BackOr does
// not go back from it (a back there leaves the site).
for (const [kind, before, make] of [
  ["cleared in place, then pushed at its address", undefined, (history) => (history.replaceState(null, ""), history.pushState(null, "", at))],
  ["cleared in place, then pushed at a fragment of its address", undefined, (history) => (history.replaceState(null, ""), history.pushState(null, "", `${at}#modal`))],
  ["unmarked at load, then pushed at its address", (window) => window.history.replaceState("home", ""), (history) => history.pushState(null, "", at)],
]) {
  test(`history: the first entry ${kind}: a link to its address keeps index 0 and backOr does not go back`, async (t) => {
    const s = await setupEntries(t, "history", at, before);
    make(s.window.history);
    await settle();
    await s.back();
    await s.click("same");
    const { index } = s.history.state.templstack;
    const backs = countBacks(s);
    backOr("/list");
    await settle();
    assert.deepEqual([index, backs.length], [0, 0]);
  });
}

// A replace that changes URL state only (ui.Replace) on an entry the
// application pushed keeps its place after the runtime's first entry:
// ui.BackOr goes back from it.
test("history: ui.Replace of URL state on a pushed application entry keeps its place", async (t) => {
  const s = await setupEntries(t, "history");
  s.window.history.pushState(null, "", at);
  await settle();
  await follow(links.changed, { replace: true });
  await settle();
  const backs = countBacks(s);
  backOr("/list");
  await settle();
  assert.deepEqual([s.history.entries.length, backs.length], [2, 1]);
});
