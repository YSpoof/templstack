// What respects a stop of the page's own listener, and what does not
// (docs/runtimeevents.md, "What is not covered" and the paragraph after it):
// Bind, the page's handlers and the following of links and forms respect it,
// the runtime's bookkeeping does not, but for a capture listener on the
// window registered before its own. stoppedEvents.test.mjs has the rest of
// the bookkeeping.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { follow } from "../expr.js";
import { pressEnds, watchPress } from "../press.js";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { bound, h, makeDocument, on, testBuild, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected
import { Fragment, Node, setHome } from "./fakeNode.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { layout, page as pageOf, table as regionTable } from "./navigateRegionFake.mjs";
import { start } from "./testStart.mjs";

// The fake DOM does not propagate and keeps no phases: they are noted as the
// listeners are added.
const listeners = new WeakMap(); // node -> [{ type, listener, capture }]
const captures = (options) => options === true || options?.capture === true;
const { addEventListener, removeEventListener } = Node.prototype;
Object.assign(Node.prototype, {
  addEventListener(type, listener, options) {
    listeners.set(this, [...(listeners.get(this) ?? []), { type, listener, capture: captures(options) }]);
    addEventListener.call(this, type, listener, options);
  },
  removeEventListener(type, listener, options) {
    listeners.set(this, (listeners.get(this) ?? []).filter((l) => l.type !== type || l.listener !== listener || l.capture !== captures(options)));
    removeEventListener.call(this, type, listener, options);
  },
});

/**
 * travel hands an event of type at target on as a browser does: the capture
 * listeners from the top of the composed path down, then the others from the
 * target up (the target's alone with bubbles false), until one stops it. It
 * returns the event.
 */
const travel = (target, type, { bubbles = true, ...fields } = {}) => {
  const path = [];
  for (let node = target; node; node = node.parentNode) path.push(node);
  if (path.at(-1).defaultView) path.push(path.at(-1).defaultView);
  let stopped = false;
  let immediately = false;
  const event = {
    type,
    target,
    isTrusted: true,
    defaultPrevented: false,
    composedPath: () => path,
    preventDefault: () => (event.defaultPrevented = true),
    stopPropagation: () => (stopped = true),
    stopImmediatePropagation: () => (stopped = immediately = true),
    ...fields,
  };
  const run = (node, capture) => {
    event.currentTarget = node;
    for (const l of listeners.get(node) ?? []) if (!immediately && l.type === type && l.capture === capture) l.listener(event);
  };
  for (const node of path.toReversed()) if (!stopped) run(node, true);
  for (const node of bubbles ? path : [target]) if (!stopped) run(node, false);
  return event;
};

const stop = (event) => event.stopImmediatePropagation();

const text = [0, "t", "a"];
const count = [1, "i", "0"];
const table = {
  a0: [
    [(s) => s.get(), "s"], // a0.0: a value
    [(n) => () => n.set(n.get() + 1n), "s"], // a0.1: counts
  ],
};

/**
 * opened is a page of nodes in a window, bound. The page's own script stops
 * the events of the types in stops, with a capture listener on the document
 * that it added before the runtime's, until allow() removes it.
 */
const opened = (stops, ...nodes) => {
  const doc = makeDocument(h("html", {}, h("body", {}, ...nodes)));
  const view = withWindow(doc);
  for (const type of stops) doc.addEventListener(type, stop, true);
  const page = start(doc, table);
  const allow = () => stops.forEach((type) => doc.removeEventListener(type, stop, true));
  return { doc, view, allow, page, signal: (id) => page.signals.get(id).get() };
};

test("Bind does not write text whose input the page stops on the document; the change it lets through does", () => {
  const field = h("input", { "data-ts-model": JSON.stringify([text]) });
  const p = opened(["input"], field);
  field.value = "typed";
  travel(field, "input");
  assert.equal(p.signal("0"), "a");
  travel(field, "change");
  assert.equal(p.signal("0"), "typed");
});

for (const [name, marker] of [
  ["on.Click on an element", on("click", "a0.1", [count])],
  ["on.Document click", { "data-ts-a0.1": `d click ${JSON.stringify([count])}` }],
]) {
  test(`${name}: a click the page stops on the document does not run it`, () => {
    const button = h("button", marker);
    const p = opened(["click"], button);
    travel(button, "click");
    assert.equal(p.signal("1"), 0n);
    p.allow();
    travel(button, "click");
    assert.equal(p.signal("1"), 1n, "one the page leaves alone runs it");
  });
}

// FormData stands for the browser's: the name and value of the form's inputs.
class FormData {
  constructor(form) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value")]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}

const drivers = {
  history: (t) => setupHistory(t, "/a"),
  api: (t) => setupApi(t),
};

/**
 * asked returns how many requests the runtime of driver made for an event of
 * type on the node that build adds to the page: one where it follows it. The
 * page's listener on the document calls preventDefault() on it: with capture
 * true before the runtime's listeners, with false after those the runtime
 * has on the document; with null there is none.
 */
const asked = async (t, driver, build, type, capture) => {
  const s = await drivers[driver](t);
  s.window.FormData = FormData;
  const node = s.doc.body.appendChild(build());
  if (capture !== null) s.doc.addEventListener(type, (event) => event.preventDefault(), capture);
  // Without a composed path, as for a link of the light DOM, the drivers read
  // the target alone. The fake's window is no node: it has its own listeners.
  const event = travel(node, type, { button: 0, submitter: null, composedPath: undefined });
  s.window.fire(type, event);
  await settle();
  return s.requests.length;
};

const link = () => h("a", { href: "/b" });
const replacing = () => h("a", { href: "/b", "data-templstack-replace": "" });
const search = () => h("form", { action: "/b" }, h("input", { name: "q", value: "x" }));

// Under the Navigation API the browser itself leaves a cancelled click of any
// other link: the runtime starts the navigation of a form and of a replacing
// link alone. Without the page's listener each is followed.
for (const [name, driver, build, type, capture] of [
  ["a link", "history", link, "click", true],
  ["a GET form", "history", search, "submit", false],
  ["a GET form", "api", search, "submit", false],
  ["a replacing link", "api", replacing, "click", false],
]) {
  test(`${driver}: ${name} the page's document listener cancels is not followed`, async (t) => {
    assert.equal(await asked(t, driver, build, type, capture), 0);
  });

  test(`${driver}: ${name} the page leaves alone is followed`, async (t) => {
    assert.equal(await asked(t, driver, build, type, null), 1);
  });
}

for (const [name, build] of [["a link", link], ["a replacing link", replacing]]) {
  test(`history: ${name} cancelled by a document listener registered after the runtime is not followed`, async (t) => {
    assert.equal(await asked(t, "history", build, "click", false), 0);
  });

  test(`history: ${name} cancelled by a window listener registered after the runtime is followed: too late`, async (t) => {
    const s = await setupHistory(t, "/a");
    const node = s.doc.body.appendChild(build());
    let taken = null; // whether the page's listener found the click taken
    s.window.addEventListener("click", (event) => {
      taken = event.defaultPrevented;
      event.preventDefault();
    });
    s.window.fire("click", travel(node, "click", { button: 0, composedPath: undefined }));
    await settle();
    assert.deepEqual([taken, s.requests.length], [true, 1]);
  });
}

// A document listener that stops a plain link's click from propagating, as
// on.Document with on.Stop does, keeps it from the window, where the History
// driver listens; the Navigation API's navigate event comes all the same.
test("history: a link whose click a document listener stops is left to the browser", async (t) => {
  const s = await setupHistory(t, "/a");
  s.doc.addEventListener("click", (event) => event.stopPropagation());
  const event = s.click("to/b");
  await settle();
  assert.deepEqual([event.cancelBubble, event.defaultPrevented, s.requests.length], [true, false, 0]);
});

test("api: a link whose click a document listener stops is followed in place", async (t) => {
  const s = await setupApi(t);
  const node = s.doc.body.appendChild(link());
  s.doc.addEventListener("click", (event) => event.stopPropagation());
  const event = travel(node, "click", { button: 0, composedPath: undefined }); // the fake's window hears nothing of it
  const { intercepted } = await s.window.go({ url: "/b", sourceElement: node });
  await settle();
  assert.deepEqual([event.defaultPrevented, intercepted, s.requests.length], [false, true, 1]);
});

/**
 * stoppedClick clicks a link the page's own listener stops: on the document
 * (at "document"), before the driver's window listener hears it, or on the
 * link itself (at "element"), before its document listener does too. The
 * browser then starts the link's navigation, as after any uncancelled click.
 * It returns whether that one was left to the browser. fields are the
 * navigate event's.
 */
const stoppedClick = async (s, node, at = "document", fields = {}) => {
  (at === "document" ? s.doc : node).addEventListener("click", (event) => event.stopPropagation());
  const event = travel(node, "click", { button: 0, composedPath: undefined }); // the fake's window hears nothing of it
  assert.equal(event.defaultPrevented, false);
  const { intercepted, prevented = false } = await s.window.go({ url: node.getAttribute("href"), sourceElement: node, ...fields });
  await settle();
  return !intercepted && !prevented;
};

/** list returns the entries' paths and the current one's index. */
const list = (s) => [s.window.entries.map((e) => new URL(e.url).pathname), s.window.navigation.currentEntry.index];

// The driver starts the navigation of a replacing link itself, from the
// window; for a click stopped before that it does from the navigate event.
for (const precommit of [true, false]) {
  const pc = precommit ? "" : "without precommit: ";
  for (const at of ["document", "element"]) {
    test(`api: ${pc}a replacing link whose click a listener of the ${at} stops replaces the entry, in place`, async (t) => {
      const s = await setupApi(t, { precommit });
      const node = s.doc.body.appendChild(replacing());
      const left = await stoppedClick(s, node, at);
      assert.deepEqual([left, list(s), s.doc.body.getAttribute("class"), s.requests.length, s.window.loads], [false, [["/b"], 0], "/b", 1, []]);
    });

    test(`api: ${pc}a link to the entry a pending back reached, its click stopped on the ${at}, adds an entry after it`, async (t) => {
      let held = false;
      const s = await setupApi(t, { precommit, answer: (r) => (held ? null : [200, "text/html", new URL(r.url).pathname]) });
      await s.window.go({ url: "/b", sourceElement: s.doc.body.appendChild(link()) });
      held = true;
      s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
      await settle();
      assert.deepEqual([list(s), s.doc.body.getAttribute("class")], [[["/a", "/b"], 0], "/b"], "the back is pending");
      held = false;
      const left = await stoppedClick(s, s.doc.body.appendChild(h("a", { href: "/a" })), at);
      assert.deepEqual([left, list(s), s.doc.body.getAttribute("class"), s.window.loads], [false, [["/a", "/a"], 1], "/a", []]);
    });
  }
}

/**
 * guardedPage adds a true leave guard to the page on screen and returns the
 * questions asked, each answered with answer().
 */
const guardedPage = async (s, answer = () => false) => {
  s.doc.body.appendChild(h("form", { "data-ts-a0.0": `g leave ${JSON.stringify([[0, "b", false], "Leave?"])}` }));
  start(s.doc.body, table).signals.get("0").set(true);
  await settle();
  const asked = [];
  s.window.confirm = (message) => (asked.push(message), answer());
  return asked;
};

test("api: a replacing link whose stopped click a leave guard refuses asks once and stays", async (t) => {
  const s = await setupApi(t);
  let answer = false;
  const asked = await guardedPage(s, () => answer);
  const node = s.doc.body.appendChild(replacing());
  await stoppedClick(s, node);
  assert.deepEqual([asked, list(s), s.requests.length], [["Leave?"], [["/a"], 0], 0]);
  answer = true;
  await stoppedClick(s, node);
  assert.deepEqual([asked, list(s), s.requests.length], [["Leave?", "Leave?"], [["/b"], 0], 1]);
});

// A navigate listener of the page, added before the runtime's, cancelled the
// navigation: the driver neither starts its own instead nor begins this one.
for (const [name, build] of [["a link", link], ["a replacing link", replacing]]) {
  test(`api: ${name} whose navigation the page's own navigate listener cancelled is not followed`, async (t) => {
    const s = await setupApi(t);
    const node = s.doc.body.appendChild(build());
    let intercepts = 0;
    await stoppedClick(s, node, "document", { defaultPrevented: true, intercept: () => intercepts++ });
    const marked = [node, s.doc.documentElement].map((el) => el.hasAttribute("data-templstack-pending"));
    assert.deepEqual([intercepts, marked, s.requests.length, list(s)], [0, [false, false], 0, [["/a"], 0]]);
  });
}

// The same for a back: to an entry of the page on screen, whose URL state
// alone differs, and to one the application made on another page, which loads
// as a document.
for (const [name, path, act] of [
  ["an entry of the page on screen", "/a?j=2", (s) => s.window.go({ url: "/a?j=1", sourceElement: s.doc.body.appendChild(h("a", { href: "/a?j=1" })) })],
  ["an entry that loads as a document", "/a", async (s) => (s.window.history.pushState(null, "", "/made"), await s.window.go({ url: "/b", sourceElement: s.doc.body.appendChild(link()) }))],
]) {
  test(`api: a back to ${name} the page's own navigate listener cancelled is left alone`, async (t) => {
    const boot = (doc) => {
      doc.body.appendChild(h("p", { id: "j", ...bound("title", "a0.0", [[0, "i", "0", ["q", "j", "0"]]]) }));
      start(doc.body, { a0: [[(j) => String(j.get()), "s"]] });
    };
    const s = await setupApi(t, { path, boot });
    await act(s);
    await settle();
    const seen = () => [list(s), s.doc.body.getAttribute("class"), s.doc.getElementById("j")?.getAttribute("title"), s.requests.length, s.window.loads.length, s.doc.documentElement.hasAttribute("data-templstack-pending")];
    const before = seen();
    const to = s.window.entries[s.window.navigation.currentEntry.index - 1];
    let intercepts = 0;
    await s.window.go({ url: to.url, navigationType: "traverse", key: to.key, defaultPrevented: true, intercept: () => intercepts++ });
    await settle();
    assert.deepEqual([intercepts, seen()], [0, before]);
  });
}

// The browser aborts the navigation under way before it asks the page's
// listener about the newer one: cancelled, that one takes no one's place.
test("api: a pending back that a navigation the page cancelled aborted loads the page the address shows, as after Stop", async (t) => {
  let held = false;
  const s = await setupApi(t, { answer: (r) => (held ? null : [200, "text/html", new URL(r.url).pathname]) });
  await s.window.go({ url: "/b", sourceElement: s.doc.body.appendChild(link()) });
  held = true;
  s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
  await settle();
  await s.window.go({ url: "/c", sourceElement: s.doc.body.appendChild(h("a", { href: "/c" })), defaultPrevented: true });
  await sleep(5); // past the task that aborted it
  assert.deepEqual([list(s), s.window.loads], [[["/a", "/b"], 0], [["reload", "https://site.test/a"]]]);
});

/**
 * pendingBack is a page /b with entries /a, /made (the application's, made
 * on /a) and /b, whose back to /a, which the browser did not let be
 * cancelled, waits for its page. options are
 * the fake's.
 */
const pendingBack = async (t, precommit, options = {}) => {
  let held = false;
  const s = await setupApi(t, { ...options, precommit, answer: (r) => (held ? null : [200, "text/html", new URL(r.url).pathname]) });
  s.window.history.pushState(null, "", "/made");
  await s.window.go({ url: "/b", sourceElement: s.doc.body.appendChild(link()) });
  held = true;
  s.window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: false });
  await settle();
  return s;
};

// The browser aborted the navigation under way for one the leave guard then
// refuses, which takes no one's place either. A back or forward has moved the
// address already, with precommit handlers or without (it takes none): it
// goes on to its page, as under the History driver, where the refused link
// does not abort it. A push moves the address only where there are none.
for (const precommit of [true, false]) {
  const pc = precommit ? "" : "without precommit: ";
  for (const [name, refused] of [
    ["a link", (s) => s.window.go({ url: "/c", sourceElement: s.doc.body.appendChild(h("a", { href: "/c" })) })],
    ["a replacing link whose click was stopped", (s) => stoppedClick(s, s.doc.body.appendChild(h("a", { href: "/c", "data-templstack-replace": "" })))],
    ["a forward that loads a document", (s) => s.window.go({ url: "/made", navigationType: "traverse", key: "k1" })],
  ]) {
    test(`api: ${pc}a pending back that ${name} the leave guard refused aborted loads the page the address shows`, async (t) => {
      const s = await pendingBack(t, precommit);
      const asked = await guardedPage(s);
      await refused(s);
      await sleep(5); // past the task that aborted it
      assert.deepEqual([asked, list(s), s.window.loads], [["Leave?"], [["/a", "/made", "/b"], 0], [["reload", "https://site.test/a"]]]);
    });
  }

  test(`api: ${pc}a pending redirect that a link the leave guard refused aborted ${precommit ? "leaves the page and its address" : "loads the page the address shows"}`, async (t) => {
    const s = await setupApi(t, { precommit, answer: () => null });
    const asked = await guardedPage(s);
    follow("/b", { redirect: true });
    await settle();
    await s.window.go({ url: "/c", sourceElement: s.doc.body.appendChild(h("a", { href: "/c" })) });
    await sleep(5);
    const kept = [["/a"], 0];
    const moved = [["/a", "/b"], 1];
    assert.deepEqual([asked, list(s), s.doc.body.getAttribute("class"), s.window.loads], [["Leave?"], precommit ? kept : moved, "/a", precommit ? [] : [["reload", "https://site.test/b"]]]);
    assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false);
  });
}

// The navigation the driver starts in place of the browser's own counts as
// the newer one: it takes the back's place, and a Stop of it loads its page.
test("api: a link started again during a pending back takes its place; stopped, the page the address shows loads", async (t) => {
  const s = await pendingBack(t, false);
  await stoppedClick(s, s.doc.body.appendChild(h("a", { href: "/a" })));
  await sleep(5);
  assert.deepEqual([list(s), s.window.loads], [[["/a", "/a"], 1], []]);
  s.window.unloads(); // aborts the one under way, as Stop does
  await sleep(5);
  assert.deepEqual(s.window.loads, [["reload", "https://site.test/a"]]);
});

/**
 * layouts are the options of setupApi for the region fake's pages, bound as
 * the runtime's boot binds them, whose layout has a true leave guard: a link
 * to /c, a page of another layout, asks it once the answer is there.
 */
const layouts = (t) => {
  layout.guard = true;
  let owner = null;
  let doc = null;
  t.after(() => ((layout.guard = false), owner.dispose()));
  return {
    pageOf,
    boot: (first) => {
      doc = first;
      owner = startRuntime(doc, regionTable, { token: doc.querySelector("script").getAttribute("data-templstack-token") });
    },
    start: (body, token, refresh, region) => {
      if (region !== null) return startPageRegion(doc, region, token);
      owner.dispose();
      owner = startRuntime(body, regionTable, { token });
    },
  };
};

// With precommit handlers a link's navigation may end before it moves the
// address: it took no one's place, and a back it aborted has moved the
// address already. Alone it leaves the page and its address.
for (const [name, end, options] of [
  ["the visitor stops", (s, controller) => s.window.stop(controller)],
  ["is redirected to a refused destination", (s) => s.requests.at(-1).respond(204, "", "", "", { "X-Templstack-Page": testBuild, "X-Templstack-Redirect": "//evil.example" })],
  ["a layout's guard refuses", (s) => s.requests.at(-1).respond(200, "text/html", "/c", "", { "X-Templstack-Page": testBuild }), layouts],
]) {
  for (const back of [true, false]) {
    test(`api: ${back ? "a pending back aborted by a link" : "a link alone"} that ${name} before it commits ${back ? "loads the page the address shows" : "loads nothing"}`, async (t) => {
      const fake = options?.(t) ?? {};
      const s = back ? await pendingBack(t, true, fake) : await setupApi(t, { ...fake, answer: () => null });
      const asked = [];
      s.window.confirm = (message) => (asked.push(message), false);
      const controller = new AbortController();
      const before = list(s);
      s.window.go({ url: "/c", sourceElement: s.doc.body.appendChild(h("a", { href: "/c" })) }, controller);
      await settle();
      await sleep(5); // past the task that aborted the back
      assert.deepEqual([s.window.loads, new URL(s.requests.at(-1).url).pathname], [[], "/c"], "the link is under way");
      end(s, controller);
      await settle();
      await sleep(5);
      assert.deepEqual([asked, list(s), s.window.loads], [options ? ["Leave the layout?"] : [], before, back ? [["reload", "https://site.test/a"]] : []]);
      assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false);
    });
  }
}

// Limit: without precommit handlers a replacing link has written the entry
// the back reached before it is refused. The entry gets its address back, and
// nothing loads: the address and the page stay apart.
for (const [name, status, text, headers, options] of [
  ["is redirected to a refused destination", 204, "", { "X-Templstack-Redirect": "//evil.example" }],
  ["a layout's guard refuses", 200, "/c", {}, layouts],
]) {
  test(`api: without precommit: limit: a pending back aborted by a replacing link that ${name} is not loaded: the address is its, the page the one left`, async (t) => {
    const s = await pendingBack(t, false, options?.(t));
    const asked = [];
    s.window.confirm = (message) => (asked.push(message), false);
    const { body } = s.doc;
    const before = list(s);
    const node = body.appendChild(h("a", { href: "/c", "data-templstack-replace": "" }));
    s.window.fire("click", travel(node, "click", { button: 0, composedPath: undefined }));
    await settle();
    assert.deepEqual(list(s), [["/c", "/made", "/b"], 0], "the link is under way");
    const { length } = s.requests;
    s.requests.at(-1).respond(status, "text/html", text, "", { "X-Templstack-Page": testBuild, ...headers });
    await settle();
    await sleep(5);
    assert.deepEqual([asked, list(s), s.window.loads, s.requests.length], [options ? ["Leave the layout?"] : [], before, [], length]);
    assert.deepEqual([s.doc.body === body, s.doc.querySelector("h1").textContent], [true, "/b"], "the page left stays");
  });
}

// Before Chrome 135 the navigate event names no source: the link is known
// from the runtime's document listener alone.
test("api: without sourceElement a replacing link whose click a document listener stops replaces the entry", async (t) => {
  const s = await setupApi(t, { sourceElement: false });
  const left = await stoppedClick(s, s.doc.body.appendChild(replacing()));
  assert.deepEqual([left, list(s), s.requests.length], [false, [["/b"], 0], 1]);
});

for (const [name, build] of [["a link", link], ["a replacing link", replacing]]) {
  test(`api: without sourceElement ${name} whose click a listener of its own stops is left to the browser`, async (t) => {
    const s = await setupApi(t, { sourceElement: false });
    const left = await stoppedClick(s, s.doc.body.appendChild(build()), "element");
    assert.deepEqual([left, s.requests.length], [true, 0]);
  });
}

class ShadowRoot extends Fragment {
  constructor(host) {
    super();
    this.host = host;
  }
}

test("a form in a shadow tree makes the waiting write of its own field as it is submitted, which the window is not told of", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const [field, outside] = [h("input", { "data-ts-model": `${JSON.stringify([text])} debounce:300` }), h("input", { "data-ts-model": `${JSON.stringify([[1, "t", "0"]])} debounce:300` })];
  const [form, host] = [h("form", {}, field), h("x-card")];
  const p = opened([], form, host, outside);
  const root = new ShadowRoot(host);
  setHome(root, p.doc); // as in a browser, a shadow tree's nodes belong to the page's document
  root.appendChild(form);
  for (const [input, typed] of [[field, "typed"], [outside, "too"]]) {
    input.value = typed;
    travel(input, "input");
  }
  assert.deepEqual([p.signal("0"), p.signal("1")], ["a", "0"], "both wait");
  // A submit event is not composed: it ends at the shadow root.
  travel(form, "submit");
  assert.deepEqual([p.signal("0"), p.signal("1")], ["typed", "0"], "the window's listener would have made the focused one's too");
});

/**
 * pressed is a page with a button and a press watcher, whose own script
 * stops the events of the types in stops on the window, before the watcher
 * listens. finger makes the events of a finger on the button; held reports
 * whether a press holds something back.
 */
const pressed = (t, stops = []) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const button = h("button", {});
  const doc = makeDocument(h("html", {}, h("body", {}, button)));
  const view = withWindow(doc);
  for (const type of stops) view.addEventListener(type, stop, true);
  watchPress(doc);
  const finger = (...types) => types.forEach((type) => travel(button, type, { pointerId: 1, isPrimary: true, pointerType: "touch", button: 0, ctrlKey: false }));
  const held = () => pressEnds(doc, null) !== null;
  /** wait lets ms pass, a millisecond at a time, so that a timer set by one that ran runs too. */
  const wait = (ms) => {
    for (let i = 0; i < ms; i++) t.mock.timers.tick(1);
  };
  return { button, doc, view, finger, held, wait };
};

test("a click the page stops on the window leaves the press to end by its wait for the click", (t) => {
  const p = pressed(t, ["click"]);
  p.finger("pointerdown", "pointerup", "click");
  p.wait(349);
  assert.equal(p.held(), true);
  p.wait(1);
  assert.equal(p.held(), false);
});

test("a click the watcher hears ends the press at once", (t) => {
  const p = pressed(t);
  p.finger("pointerdown", "pointerup", "click");
  p.wait(2);
  assert.equal(p.held(), false);
});

test("a pointerdown the page stops on the window begins no press", (t) => {
  const p = pressed(t, ["pointerdown"]);
  p.finger("pointerdown");
  assert.equal(p.held(), false);
  p.finger("pointerup", "click");
  assert.equal(p.held(), false);
});

test("a blur a script dispatches on the window ends a held press, an element's does not", (t) => {
  const p = pressed(t);
  p.finger("pointerdown");
  travel(p.button, "blur", { bubbles: false, isTrusted: false });
  p.wait(2);
  assert.equal(p.held(), true);
  travel(p.view, "blur", { isTrusted: false });
  p.wait(2);
  assert.equal(p.held(), false);
});
