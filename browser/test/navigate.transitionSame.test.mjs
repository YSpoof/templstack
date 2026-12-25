// The second transition type of a navigation that shows the page of the path
// already shown: same, beside forward or back, under both drivers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import "./fakeDomExtra.mjs"; // scroll offsets, blur, createComment
import { h } from "./fakeDom.mjs";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { back, link, setup as setupApi } from "./navigateApiFake.mjs";
import { withTransitions } from "./transitionFake.mjs";

const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

// optIn makes the page on screen and every page parsed later carry the
// attribute on html, with value.
const optIn = (s, value = "") => {
  s.doc.documentElement.setAttribute("data-templstack-transition", value);
  const parse = globalThis.DOMParser;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new parse().parseFromString(text);
      doc.documentElement.setAttribute("data-templstack-transition", value);
      return doc;
    }
  };
};

// FormData stands for the browser's: the form's named inputs.
class FormData {
  constructor(form) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value")]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}

// search submits a GET form with one field to action, as the browser would.
const search = (s, action) => {
  s.window.FormData = FormData;
  const form = h("form", { action }, h("input", { name: "q", value: "x" }));
  s.doc.body.appendChild(form);
  const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
  form.dispatchEvent(event);
  s.doc.dispatchEvent(event);
  s.window.fire("submit", event);
};

// Each driver: follow(s, to) follows a link to to on the page on screen;
// jump(s, by) traverses by entries at once.
const drivers = [
  {
    name: "history",
    setup: (t, answer, path = "/a") => setupHistory(t, path, answer === undefined ? {} : { answer }),
    follow: (s, to) => {
      s.doc.body.appendChild(h("a", { href: to, id: `go${to}` }));
      s.click(`go${to}`);
    },
    back: (s) => s.history.back(),
    forward: (s) => s.history.forward(),
    jump: (s, by) => s.history.go(by),
  },
  {
    name: "api",
    setup: (t, answer, path = "/a") => setupApi(t, { answer, path }),
    follow: (s, to, controller) => s.window.go({ url: to, sourceElement: link(s.doc, "toB") }, controller),
    back: (s) => back(s.window),
    forward: (s) => s.window.navigation.forward(),
    jump: (s, by) => {
      const { key, url } = s.window.entries[s.window.navigation.currentEntry.index + by];
      s.window.go({ url, navigationType: "traverse", key, cancelable: false });
    },
  },
];

// typesOf runs the moves in turn, from the document load of path, and returns
// the types of each transition.
const typesOf = async (t, driver, moves, answer, path, mark = "") => {
  const s = await driver.setup(t, answer, path);
  optIn(s, mark);
  const calls = withTransitions(s.doc);
  for (const move of moves) {
    move(s);
    await settle();
  }
  return { s, types: calls.map((c) => c.types) };
};

const same = ["forward", "same"];

for (const driver of drivers) {
  const { name, follow, back, forward, jump } = driver;
  // The types of the links to paths, followed one after another.
  const followed = async (t, paths, from) => (await typesOf(t, driver, paths.map((to) => (s) => follow(s, to)), undefined, from)).types;

  test(`${name}: a link to the path on screen is typed same beside forward; another path is not`, async (t) => {
    const { s, types } = await typesOf(t, driver, [(s) => follow(s, "/a?page=2"), (s) => follow(s, "/b"), (s) => follow(s, "/b?page=2#x")]);
    assert.deepEqual(types, [same, ["forward"], same]);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
  });

  // The value paths: a navigation within one path starts no transition at
  // all (the page is swapped at once); another path is animated as ever.
  test(`${name}: with the value paths a navigation within one path starts no transition`, async (t) => {
    const moves = [(s) => follow(s, "/a?page=2"), back, forward, (s) => follow(s, "/b"), (s) => follow(s, "/b?page=2"), (s) => jump(s, -2)];
    const { s, types } = await typesOf(t, driver, moves, undefined, undefined, " Paths ");
    assert.deepEqual(types, [["forward"], ["back"]], "only the two moves between /a and /b");
    assert.equal(s.doc.body.getAttribute("class"), "/a", "the pages within one path were shown all the same");
  });

  test(`${name}: with the value paths a GET form to the path and a redirect back to it start none`, async (t) => {
    const answer = (r) => {
      const { pathname } = new URL(r.url);
      return pathname === "/save" ? [204, "", "", "", { "X-Templstack-Redirect": "/a?saved=1" }] : [200, "text/html", pathname];
    };
    const { s, types } = await typesOf(t, driver, [(s) => search(s, "/a"), (s) => follow(s, "/save"), (s) => search(s, "/c")], answer, undefined, "paths");
    assert.deepEqual(types, [["forward"]], "only the form to another path");
    assert.equal(s.doc.body.getAttribute("class"), "/c");
  });

  test(`${name}: a GET form to the path on screen is typed same`, async (t) => {
    const { types } = await typesOf(t, driver, [(s) => search(s, "/a"), (s) => search(s, "/c")]);
    assert.deepEqual(types, [same, ["forward"]]);
  });

  test(`${name}: back and forward within one path are typed same, across paths not`, async (t) => {
    const moves = [(s) => follow(s, "/a?page=2"), back, forward, (s) => follow(s, "/b"), back, forward];
    const { types } = await typesOf(t, driver, moves);
    assert.deepEqual(types, [same, ["back", "same"], same, ["forward"], ["back"], ["forward"]]);
  });

  test(`${name}: ui.Go and a redirect compare the path finally shown with the one left`, async (t) => {
    const { follow: go } = await import("../expr.js");
    const redirects = { "/save": "/a?saved=1", "/b": "/c" };
    const answer = (r) => {
      const { pathname } = new URL(r.url);
      return Object.hasOwn(redirects, pathname) ? [204, "", "", "", { "X-Templstack-Redirect": redirects[pathname] }] : [200, "text/html", pathname];
    };
    const { s, types } = await typesOf(t, driver, [() => go("/a?page=2"), (s) => follow(s, "/save"), (s) => follow(s, "/b")], answer);
    assert.deepEqual(types, [same, same, ["forward"]]);
    assert.equal(s.doc.body.getAttribute("class"), "/c");
  });

  // The path compares as current.js compares a link's with the page's: a
  // final slash left out, segments percent-decoded.
  test(`${name}: a final slash and another escaping make no other path`, async (t) => {
    const { types } = await typesOf(t, driver, [(s) => follow(s, "/a/?page=2"), (s) => follow(s, "/a?page=3"), (s) => follow(s, "/x@"), (s) => follow(s, "/x%40?page=2")]);
    assert.deepEqual(types, [same, same, ["forward"], same]);
  });

  // The page on screen is still the one left: the held one was never shown.
  test(`${name}: a navigation superseding a held one compares with the path on screen`, async (t) => {
    const { follow: go } = await import("../expr.js");
    const s = await driver.setup(t);
    optIn(s);
    const calls = withTransitions(s.doc, { hold: true });
    const first = new AbortController();
    follow(s, "/b", first);
    await settle();
    go("/a?x=1");
    first.abort(); // the browser aborts the first navigation's signal
    await settle();
    for (const call of calls) call.release();
    await settle();
    assert.deepEqual(calls.map((c) => c.types), [["forward"], same]);
    assert.equal(s.doc.body.getAttribute("class"), "/a");
  });

  test(`${name}: a traversal of two entries compares its ends, not the entries between`, async (t) => {
    const two = [(s) => jump(s, -2), (s) => jump(s, 2)];
    const around = await typesOf(t, driver, [(s) => follow(s, "/b"), (s) => follow(s, "/a?page=2"), ...two]);
    assert.deepEqual(around.types.slice(2), [["back", "same"], same]);
    const across = await typesOf(t, driver, [(s) => follow(s, "/a?page=2"), (s) => follow(s, "/b"), ...two]);
    assert.deepEqual(across.types.slice(2), [["back"], ["forward"]]);
  });

  test(`${name}: an escaped slash is no separator`, async (t) => {
    assert.deepEqual(await followed(t, ["/x/y", "/x%2Fy", "/x%2Fy?page=2", "/x/y"]), [["forward"], ["forward"], same, ["forward"]]);
  });

  // A segment whose escapes do not decode compares as written.
  test(`${name}: a malformed escape compares as written`, async (t) => {
    assert.deepEqual(await followed(t, ["/m%zz", "/m%zz?page=2", "/m%FF", "/m%FF?page=2"]), [["forward"], same, ["forward"], same]);
  });

  test(`${name}: the root is its own path, and letters keep their case`, async (t) => {
    assert.deepEqual(await followed(t, ["/", "/?q=x", "/a", "/A"]), [["forward"], same, ["forward"], ["forward"]]);
  });

  test(`${name}: a fragment of the document loaded does not count`, async (t) => {
    assert.deepEqual(await followed(t, ["/a?page=2"], "/a#top"), [same]);
    assert.deepEqual(await followed(t, ["/b"], "/a#top"), [["forward"]]);
  });

  test(`${name}: a move to a fragment runs no transition`, async (t) => {
    const { types } = await typesOf(t, driver, [
      (s) => (name === "api" ? s.window.go({ url: "/a#x", hashChange: true }) : s.window.followFragment("#x")),
    ]);
    assert.deepEqual(types, []);
  });
}
