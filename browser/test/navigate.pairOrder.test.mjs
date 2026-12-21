// Two addresses of one page whose pairs decode alike, in another order, name
// the same state under both drivers: a link from one to the other, and back
// and forward between their entries, fetch nothing, whether the pairs are
// render keys or pairs no Query declares; each entry keeps its own address.
// A render key that really changed is still fetched.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { queryWriteGap } from "../urlState.js";

const answer = (r) => [200, "text/html", new URL(r.url).pathname + new URL(r.url).search];

// declare binds, on the page on screen, a and b as URL state that are
// render keys (ints) and f as a followed one, and adds links.
const links = [
  ["swapped", "/a?b=2&utm=x&f=1&a=1"],
  ["changed", "/a?b=3&utm=x&a=1"],
  ["foreign", "/a?a=1&b=2&utm=y"],
  ["followed", "/a?a=1&utm=x&b=2&f=1"],
];
const declare = (s) => {
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "a", "0", "render"]]])));
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[1, "i", "2", ["q", "b", "0", "render"]]])));
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[2, "i", "0", ["q", "f", "0"]]])));
  for (const [id, href] of links) s.doc.body.appendChild(h("a", { href, id }));
  s.current.owner = start(s.doc.body, { a: [[(v) => String(v.get()), "s"]] });
};

const shownPages = () => {
  const current = { owner: null };
  return {
    current,
    options: {
      answer,
      start: (body, token) => {
        current.owner?.dispose();
        current.owner = start(body, {}, { token: token ?? "T" });
      },
    },
  };
};

const path = "/a?a=1&utm=x&b=2";
const history = async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const shown = shownPages();
  const s = { ...(await setupHistory(t, path, shown.options)), current: shown.current };
  declare(s);
  return { ...s, back: async () => s.history.back(), forward: async () => s.history.forward(), entries: () => s.history.entries.length };
};
const api = async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const shown = shownPages();
  const s = { ...(await setupApi(t, { path, ...shown.options })), current: shown.current };
  declare(s);
  const click = (id) => {
    const link = s.doc.getElementById(id);
    s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
    return s.window.go({ url: link.getAttribute("href"), sourceElement: link });
  };
  return { ...s, click, back: () => s.window.navigation.back(), forward: () => s.window.navigation.forward(), entries: () => s.window.entries.length };
};

const paths = (s) => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);
const address = (s) => s.window.location.href;

for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a link and back and forward between the same pairs in another order fetch nothing`, async (t) => {
    const s = await setup(t);
    await s.click("swapped");
    await settle();
    assert.deepEqual(paths(s), []);
    assert.deepEqual([address(s), paths(s), s.entries(), s.current.owner.signals.get("2").get()], [`${origin}/a?b=2&utm=x&f=1&a=1`, [], 2, 1n]);
    await s.back();
    await settle();
    assert.deepEqual([address(s), paths(s), s.current.owner.signals.get("2").get()], [`${origin}${path}`, [], 0n]);
    await s.forward();
    await settle();
    assert.deepEqual([address(s), paths(s), s.current.owner.signals.get("2").get()], [`${origin}/a?b=2&utm=x&f=1&a=1`, [], 1n]);
  });

  // The address writer keeps a key's place or appends it: a key written
  // away and back moves to the end, and the entry's pairs are those of the
  // entry before it in another order.
  test(`${driver}: back to the same pairs in the order a link gave them, from the order a write gave them, fetches nothing`, async (t) => {
    const s = await setup(t);
    await s.click("followed");
    await settle();
    const a = s.current.owner.signals.get("0");
    for (const value of [0n, 1n]) {
      a.set(value);
      await settle();
      t.mock.timers.tick(queryWriteGap);
    }
    assert.deepEqual([address(s), s.entries()], [`${origin}/a?utm=x&b=2&f=1&a=1`, 2]);
    await s.back();
    await settle();
    assert.deepEqual([address(s), paths(s)], [`${origin}${path}`, []]);
    assert.deepEqual([address(s), paths(s), s.current.owner.signals.get("2").get()], [`${origin}${path}`, [], 0n]);
  });

  for (const [id, why] of [["changed", "a render key that changed in another order"], ["foreign", "a pair no key declares that changed"]]) {
    test(`${driver}: ${why} is fetched`, async (t) => {
      const s = await setup(t);
      await s.click(id);
      await settle();
      assert.deepEqual(paths(s), [links.find(([name]) => name === id)[1]]);
    });
  }
}

// An entry is its address's text: a link to the same pairs in another
// order adds an entry under both drivers, whatever it fetches; only a link
// to the address on screen, as written, is the same entry. Whether two
// addresses are the same state decides only what is fetched.
// setupEntries starts driver at "/a?x=1&y=2", with f and g bound as
// followed keys when keys is set (after the driver starts, as the fakes
// do: so the address's own pairs are no keys), and links to the same pairs
// in another order (swapped) and to the same text (same).
const setupEntries = async (t, driver, keys) => {
  const at = "/a?x=1&y=2";
  const shown = shownPages();
  const s = driver === "history" ? await setupHistory(t, at, shown.options) : await setupApi(t, { path: at, ...shown.options });
  if (keys) {
    s.doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "f", "0"]]])));
    s.doc.body.appendChild(h("p", bound("title", "a.0", [[1, "i", "2", ["q", "g", "0"]]])));
    shown.current.owner = start(s.doc.body, { a: [[(v) => String(v.get()), "s"]] });
  }
  for (const [id, href] of [["swapped", "/a?y=2&x=1"], ["same", at]]) s.doc.body.appendChild(h("a", { href, id }));
  const click = async (id) => {
    if (driver === "history") s.click(id);
    else {
      const link = s.doc.getElementById(id);
      s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
      await s.window.go({ url: link.getAttribute("href"), sourceElement: link });
    }
    await settle();
  };
  const move = async (step) => {
    if (driver === "history") s.history[step]();
    else await s.window.navigation[step]();
    await settle();
  };
  const entries = () => (driver === "history" ? s.history.entries.length : s.window.entries.length);
  return { ...s, click, move, entries };
};

for (const driver of ["history", "api"]) {
  test(`${driver}: with followed keys, a link to the same pairs in another order adds an entry and fetches nothing; back neither`, async (t) => {
    const s = await setupEntries(t, driver, true);
    await s.click("swapped");
    assert.deepEqual([address(s), paths(s), s.entries()], [`${origin}/a?y=2&x=1`, [], 2]);
    await s.move("back");
    assert.deepEqual([address(s), paths(s), s.entries()], [`${origin}/a?x=1&y=2`, [], 2]);
  });

  // The link is fetched, as one to any other address of a page without
  // URL state (before pairs were compared decoded too); back and forward
  // between the two entries are moves within the page shown.
  test(`${driver}: without keys, a link to the same pairs in another order is fetched and adds an entry; back and forward fetch nothing`, async (t) => {
    const s = await setupEntries(t, driver, false);
    await s.click("swapped");
    assert.deepEqual([address(s), paths(s), s.entries()], [`${origin}/a?y=2&x=1`, ["/a?y=2&x=1"], 2]);
    await s.move("back");
    assert.deepEqual([address(s), paths(s)], [`${origin}/a?x=1&y=2`, ["/a?y=2&x=1"]]);
    await s.move("forward");
    assert.deepEqual([address(s), paths(s)], [`${origin}/a?y=2&x=1`, ["/a?y=2&x=1"]]);
  });
}

// A link to the address on screen, as written, is fetched and is the same
// entry under the History driver (as a normal load); the Navigation API
// driver keeps the navigation's own type, which a browser makes replace
// for the URL on screen and this fake leaves push.
test("history: a link to the address on screen as written is fetched and replaces the entry", async (t) => {
  const s = await setupEntries(t, "history", false);
  await s.click("same");
  assert.deepEqual([address(s), paths(s), s.entries()], [`${origin}/a?x=1&y=2`, ["/a?x=1&y=2"], 1]);
});

// The History driver keeps each entry's scroll position by the entry,
// not by its state: two entries whose pairs differ only in order keep
// their own. (Under the Navigation API the browser keeps them.)
for (const keys of [true, false]) {
  test(`history: two entries whose pairs differ only in order keep their own scroll positions (${keys ? "followed keys" : "no key"})`, async (t) => {
    const s = await setupEntries(t, "history", keys);
    s.window.scrollTo(0, 100);
    await settle();
    await s.click("swapped");
    s.window.scrollTo(0, 300);
    await settle();
    await s.move("back");
    assert.equal(s.window.scrollY, 100);
    await s.move("forward");
    assert.equal(s.window.scrollY, 300);
  });
}
