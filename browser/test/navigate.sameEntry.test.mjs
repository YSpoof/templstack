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
import { follow } from "../expr.js";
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
// shown in place binds the same keys.
const setupEntries = async (t, driver, path = at) => {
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
  const options = { answer, start: bind };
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
}

// A known difference, pre-existing (navigateHistory.js sameEntry): while
// an entry the application pushed is the current one, a link to exactly
// its address adds an entry under the History driver, whose same-entry
// rule holds only for its own entries, and replaces it under the
// Navigation API, as browsers do. The values are what the drivers do.
for (const [driver, entries] of [["history", 3], ["api", 2]]) {
  test(`${driver}: known difference: a link to the address of the application's own current entry gives ${entries} entries`, async (t) => {
    const s = await setupEntries(t, driver);
    s.window.history.pushState(null, "", links.appEntry);
    await settle();
    const taken = await s.click("appEntry");
    assert.deepEqual([taken, s.address(), s.fetched(), s.entries()], [true, `${origin}${links.appEntry}`, [links.appEntry], entries]);
  });
}
