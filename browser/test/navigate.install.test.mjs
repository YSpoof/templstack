// install against a fake window (navigateHistoryFake.mjs): the History
// driver's navigation and page checks.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { setTimeout as sleep } from "node:timers/promises";
import { h } from "./fakeDom.mjs";
import { fragment, listed, origin, pageHeader, setup } from "./navigateHistoryFake.mjs";

/** until waits until check holds, five seconds at most; what names it in the failure. */
const until = async (check, what) => {
  const end = performance.now() + 5000;
  do await settle();
  while (!check() && performance.now() < end);
  assert.ok(check(), `not within 5 s: ${what}`);
};

test("a click navigates in place and binds the new body", async (t) => {
  const { doc, requests, started, navigated, click, path, history } = await setup(t);
  const event = click("to/b");
  assert.equal(event.defaultPrevented, true);
  await settle();
  assert.equal(requests[0].init.headers["X-Templstack-Navigate"], "1");
  assert.deepEqual(navigated, ["/b"]);
  assert.equal(path(), "/b");
  assert.equal(history.entries.length, 2);
  assert.equal(doc.title, "Title /b");
  assert.equal(doc.documentElement.getAttribute("lang"), "/b");
  assert.equal(started.length, 1);
  assert.equal(started[0], doc.body, "startPage gets the new body element");
  assert.equal(doc.body.getAttribute("class"), "/b");
  assert.equal(doc.body.childNodes.length, 7, "no child is lost");
});

// Finding 8.
test("a navigation to the shown URL replaces the entry", async (t) => {
  const { click, history, navigated } = await setup(t);
  click("to/a");
  await settle();
  assert.deepEqual(navigated, ["/a"]);
  assert.equal(history.entries.length, 1);
  assert.ok(history.state.templstack.key);
});

// Finding 2.
test("back aborts a pending navigation, also within the shown page", async (t) => {
  const { window, click, requests, path, navigated } = await setup(t, "/a", { answer: () => null });
  fragment(window, "#x");
  click("to/b");
  window.history.back();
  await settle();
  assert.equal(requests[0].aborted, true);
  assert.equal(path(), "/a");
  assert.deepEqual(navigated, []);
  assert.deepEqual(window.loads, [], "an abort ends silently");
});

test("back to another page shows it in place at its position", async (t) => {
  const { window, click, path, navigated, history } = await setup(t);
  window.scrollTo(0, 300);
  click("to/b");
  await settle();
  assert.deepEqual(window.scrolls.at(-1), [0, 0]);
  window.scrollTo(0, 50);
  history.back();
  await until(() => navigated.length === 2, "the page shown in place");
  assert.deepEqual(navigated, ["/b", "/a"]);
  assert.equal(path(), "/a");
  assert.deepEqual(window.scrolls.at(-1), [0, 300]);
  history.forward();
  await until(() => navigated.length === 3, "the page shown in place");
  assert.deepEqual(window.scrolls.at(-1), [0, 50]);
});

// Finding 3.
test("back and forward between fragment entries restore their positions", async (t) => {
  const { window, history, navigated, doc } = await setup(t);
  window.scrollTo(0, 100);
  fragment(window, "#x");
  assert.ok(history.state.templstack.key, "the fragment entry got a key");
  window.scrollTo(0, 700);
  history.back();
  await until(() => window.scrolls.at(-1)[1] === 100, "the position 100 restored");
  assert.deepEqual(window.scrolls.at(-1), [0, 100]);
  history.forward();
  await until(() => window.scrolls.at(-1)[1] === 700, "the position 700 restored");
  assert.deepEqual(window.scrolls.at(-1), [0, 700]);
  assert.deepEqual(navigated, [], "no fetch within the page");
  const before = doc.getElementById("x").scrolledIntoView ?? 0;
  window.history.replaceState({ templstack: { key: "unknown" } }, "");
  window.fire("popstate", { state: { templstack: { key: "unknown" } } });
  assert.equal(doc.getElementById("x").scrolledIntoView, before + 1, "an entry without a position scrolls to its fragment");
});

// Finding 5: a scroll position is stored against the entry it belongs to.
test("a navigation during a pending back stores each page's position with its own entry", async (t) => {
  const answers = { "/b": true, "/c": true };
  const { window, click, history, requests, path } = await setup(t, "/a", {
    answer: (r) => (answers[new URL(r.url).pathname] ? [200, "text/html", new URL(r.url).pathname] : null),
  });
  window.scrollTo(0, 100);
  await settle();
  click("to/b");
  await settle();
  window.scrollTo(0, 400);
  await settle();
  history.back(); // /a is requested and stays pending; /b is still shown
  await until(() => requests.length === 2, "the request for /a");
  assert.equal(String(requests.at(-1).url), `${origin}/a`);
  click("to/c");
  await settle();
  assert.equal(requests.at(-2).aborted, true);
  const stored = history.entries.map((e) => [new URL(e.url).pathname, e.state.templstack.scroll ?? null]);
  assert.deepEqual(stored, [
    ["/a", [0, 100]],
    ["/c", null],
  ]);
  answers["/a"] = true;
  window.scrollTo(0, 50);
  history.back();
  await until(() => window.scrolls.at(-1)[1] === 100, "the position 100 restored");
  assert.equal(path(), "/a");
  assert.deepEqual(window.scrolls.at(-1), [0, 100], "the first page comes back at its own position");
});

// Review item 2.
test("a click to the shown page during a pending back pushes instead of replacing another entry", async (t) => {
  const answers = { "/b": true };
  const { click, history, path, requests } = await setup(t, "/a", {
    answer: (r) => (answers[new URL(r.url).pathname] ? [200, "text/html", new URL(r.url).pathname] : null),
  });
  const keyA = history.state.templstack.key;
  click("to/b");
  await settle();
  history.back(); // the current entry is /a now; /b is still shown
  await until(() => requests.length === 2, "the request for /a");
  click("to/b");
  await settle();
  assert.equal(path(), "/b");
  assert.deepEqual(
    history.entries.map((e) => new URL(e.url).pathname),
    ["/a", "/b"],
  );
  assert.equal(history.entries[0].state.templstack.key, keyA, "the entry of /a is untouched");
  assert.equal(history.index, 1);
});

// Review item 3.
test("pages with equal digests navigate in place whatever their head elements", async (t) => {
  const { window, click, history, navigated } = await setup(t, "/docs/a");
  click("to/other/c"); // its head names the same stylesheet absolutely
  await settle();
  click("to/docs/b"); // relative again, from another folder than the address
  await settle();
  history.back();
  await until(() => navigated.length === 3, "the page shown in place");
  assert.deepEqual(navigated, ["/other/c", "/docs/b", "/other/c"]);
  assert.deepEqual(window.loads, []);
});

// Review item 4.
test("a failing cancel of a refused response is not an unhandled rejection", async (t) => {
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  const unhandled = [];
  const onUnhandled = (reason) => unhandled.push(reason);
  process.on("unhandledRejection", onUnhandled);
  t.after(() => {
    console.warn = original;
    process.off("unhandledRejection", onUnhandled);
  });
  const { window, click } = await setup(t, "/a", { answer: () => [200, "application/pdf", ""] });
  const fetch = globalThis.fetch;
  globalThis.fetch = async (...args) =>
    Object.assign(await fetch(...args), { body: { cancel: () => Promise.reject(new Error("cancel failed")) } });
  click("to/b");
  await until(() => window.loads.length === 1, "the document load");
  await sleep(5); // an unhandled rejection must not follow
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.deepEqual(unhandled, []);
});

test("scrolling while a back is pending is kept for the page that was shown", async (t) => {
  const answers = { "/b": true };
  const { window, click, history, requests, navigated } = await setup(t, "/a", {
    answer: (r) => (answers[new URL(r.url).pathname] ? [200, "text/html", new URL(r.url).pathname] : null),
  });
  click("to/b");
  await settle();
  window.scrollTo(0, 400);
  await settle();
  history.back(); // /a pending, /b still shown
  await until(() => requests.length === 2, "the request for /a");
  window.scrollTo(0, 900); // the visitor keeps scrolling /b
  await settle();
  requests.at(-1).respond(200, "text/html", "/a", "", pageHeader);
  await settle();
  answers["/b"] = true;
  history.forward();
  await until(() => navigated.length === 3, "the page shown in place");
  assert.deepEqual(window.scrolls.at(-1), [0, 900]);
});

test("pagehide stores the position in the current entry", async (t) => {
  const { window, history } = await setup(t);
  window.scrollTo(0, 300);
  window.fire("pagehide", {});
  assert.deepEqual(history.state.templstack.scroll, [0, 300]);
});

test("a link whose destination redirects loads as a document; a prefetched redirect is not asked again", async (t) => {
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  t.after(() => (console.warn = original));
  const { doc, click, requests, window, navigated } = await setup(t, "/a", {
    answer: (r) => [200, "text/html", "/b", `${origin}/elsewhere`],
  });
  doc.body.setAttribute("data-templstack-preload", "hover");
  doc.dispatchEvent({ type: "pointerover", target: doc.getElementById("to/b") });
  await until(() => requests.length === 1, "the prefetch");
  await settle();
  click("to/b");
  await settle();
  assert.equal(requests.length, 1, "the prefetched redirect is kept: the click goes straight to the document load");
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]], "the browser follows the redirect once");
  assert.deepEqual(navigated, []);
  assert.ok(requests.every((r) => r.init.redirect === "manual"));
});

test("a back or forward to a page that now redirects reloads its entry", async (t) => {
  const original = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = original));
  const answers = { "/b": [200, "text/html", "/b"] };
  const { window, click, history, requests } = await setup(t, "/a", { answer: (r) => answers[new URL(r.url).pathname] ?? null });
  click("to/b");
  await settle();
  delete answers["/b"]; // later requests wait for respond
  history.back();
  await until(() => requests.length === 2, "the request for /a");
  requests.at(-1).respond(200, "text/html", "/a", `${origin}/a2`, pageHeader);
  await settle();
  assert.deepEqual(window.loads, [["replace", `${origin}/a`]]);
});

test("a failed navigation loads the page", async (t) => {
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  t.after(() => (console.warn = original));
  const { window, click } = await setup(t, "/a", { answer: () => [200, "application/pdf", ""] });
  click("to/b");
  await settle();
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.equal(warnings.length, 1);
});

test("plain links to listed pages are followed in place; others load as documents", async (t) => {
  const { window, click, navigated } = await setup(t, "/a", { patterns: listed });
  assert.equal(click("to/other/c").defaultPrevented, false, "not in the list");
  assert.equal(click("to/b").defaultPrevented, true);
  await settle();
  assert.deepEqual(navigated, ["/b"]);
  assert.deepEqual(window.loads, []);
});

test("area links and links inside SVG are followed too", async (t) => {
  const { doc, click } = await setup(t, "/a", { patterns: listed });
  doc.body.appendChild(h("map", {}, h("area", { href: "/c", id: "area" })));
  doc.body.appendChild(h("svg", {}, h("a", { href: "/c", id: "svgLink" }, h("text", { id: "svgText" }))));
  assert.equal(click("area").defaultPrevented, true);
  assert.equal(click("svgText").defaultPrevented, true);
});

test("data-templstack-reload on the link or any ancestor means a normal load; rel, download and target too", async (t) => {
  const { doc, click } = await setup(t, "/a", { patterns: listed });
  const inside = (attrs, linkAttrs = {}) => {
    const id = `l${doc.body.childNodes.length}`;
    doc.body.appendChild(h("nav", attrs, h("div", {}, h("a", { href: "/b", id, ...linkAttrs }))));
    return click(id).defaultPrevented;
  };
  assert.equal(inside({ "data-templstack-reload": "" }), false, "an excluding ancestor");
  assert.equal(inside({ "data-templstack-reload": "off" }), false, "any value");
  assert.equal(inside({ "data-templstack-reload": "" }, { "data-templstack-reload": "off" }), false, "data below cannot undo it");
  assert.equal(inside({}, { "data-templstack-reload": "off" }), false, "on the link itself");
  assert.equal(inside({}, { rel: "nofollow External" }), false, "rel external");
  assert.equal(inside({}, { rel: "nofollow" }), true);
  assert.equal(inside({}, { download: "" }), false);
  assert.equal(inside({}, { target: "_blank" }), false);
});

test("without a target of its own a link takes the first base element's", async (t) => {
  const { doc, click } = await setup(t, "/a", { patterns: listed });
  doc.head.appendChild(h("base", { target: "_blank" }));
  doc.head.appendChild(h("base", { target: "_self" }));
  assert.equal(click("to/b").defaultPrevented, false, "the base target opens a new tab");
  doc.getElementById("to/b").setAttribute("target", "_self");
  assert.equal(click("to/b").defaultPrevented, true, "the link's own target wins");
  doc.getElementById("to/c").setAttribute("target", "");
  assert.equal(click("to/c").defaultPrevented, true, "an empty target of its own too");
});


test("until the page list has loaded, links load as documents", async (t) => {
  const list = Promise.withResolvers();
  const { click, navigated } = await setup(t, "/a", { patterns: list.promise });
  assert.equal(click("to/b").defaultPrevented, false);
  list.resolve(listed);
  await settle();
  assert.equal(click("to/b").defaultPrevented, true);
  await settle();
  assert.deepEqual(navigated, ["/b"]);
});

test("a page list that fails to load is reported once; links load as documents", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  for (const patterns of [Promise.reject(new Error("404")), ["about"], "/a", {}, ["/", "/files/{...}/x"], ["/{x}"], ["/{..}"]]) {
    errors.length = 0;
    const { click } = await setup(t, "/a", { patterns });
    assert.equal(click("to/b").defaultPrevented, false);
    assert.equal(click("to/c").defaultPrevented, false);
    assert.deepEqual(
      errors.map(([message]) => message),
      ["templstack: the page list did not load; links load as documents"],
      String(patterns),
    );
  }
});

test("without a page list (null), links load as documents", async (t) => {
  const { click, requests } = await setup(t, "/a", { patterns: null });
  assert.equal(click("to/b").defaultPrevented, false);
  await settle();
  assert.deepEqual(requests, [], "the runtime requests nothing: the browser loads it once");
});

// refused runs a click on to/b answered by answer and checks that it ends in
// a document load and nothing of the response is shown or bound.
const refused = async (t, options) => {
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  t.after(() => (console.warn = original));
  const { window, doc, click, started, navigated, requests } = await setup(t, "/a", options);
  click("to/b");
  await settle();
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.deepEqual(started, [], "nothing bound");
  assert.deepEqual(navigated, []);
  assert.equal(doc.body.getAttribute("class"), "/a", "nothing shown");
  assert.equal(requests.length, 1);
  return warnings;
};

test("a same-origin HTML response without the page header loads as a document", async (t) => {
  const warnings = await refused(t, { answer: () => [200, "text/html", "/b", "", { "X-Templstack-Page": null }] });
  assert.match(String(warnings[0][1]), /not a page of this build/);
});

test("an attachment with a copied head and markers of its own loads as a document", async (t) => {
  // The fake parser builds /b's page, the same head; the file has no header.
  await refused(t, {
    answer: () => [200, "text/html", "/b", "", { "X-Templstack-Page": null, "Content-Disposition": "attachment; filename=x.html" }],
  });
});

test("a page of another build loads as a document", async (t) => {
  await refused(t, { answer: () => [200, "text/html", "/b", "", { "X-Templstack-Page": "build2" }] });
});

test("a page without a build of its own loads every link as a document", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  for (const build of [null, ""]) {
    errors.length = 0;
    const { click, requests } = await setup(t, "/a", { build });
    assert.equal(click("to/b").defaultPrevented, false);
    assert.deepEqual(requests, []);
    assert.deepEqual(
      errors.map(([message]) => message),
      ["templstack: the page announces no build; links load as documents"],
    );
  }
});

test("a pattern that covers another handler's path costs that handler a second request", async (t) => {
  // A documented cost: /{} covers /export.csv, which another handler serves.
  // The runtime fetches it once, finds no page header and leaves it to the
  // browser, which requests it again: the handler runs twice. Links to such
  // paths carry data-templstack-reload (or sit inside an element that does).
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  t.after(() => (console.warn = original));
  const { window, doc, click, requests } = await setup(t, "/a", {
    patterns: ["/{}"],
    answer: () => [200, "text/csv", "a,b", "", { "X-Templstack-Page": null }],
  });
  doc.body.appendChild(h("a", { href: "/export.csv", id: "export" }));
  assert.equal(click("export").defaultPrevented, true);
  await settle();
  assert.deepEqual(requests.map((r) => new URL(r.url).pathname), ["/export.csv"], "once by the runtime");
  assert.deepEqual(window.loads, [["assign", `${origin}/export.csv`]], "once more by the browser");
  doc.body.appendChild(h("a", { href: "/export.csv", id: "excluded", "data-templstack-reload": "" }));
  assert.equal(click("excluded").defaultPrevented, false, "with data-templstack-reload only the browser requests it");
  assert.equal(requests.length, 1);
});

test("Content-Disposition is not looked at: a page response with the page header is shown", async (t) => {
  // The server never sets X-Templstack-Page on such responses; the header alone
  // decides, so a page of this build sent as an attachment is swapped in.
  const { click, navigated, started } = await setup(t, "/a", {
    answer: () => [200, "text/html", "/b", "", { "Content-Disposition": "attachment; filename=b.html" }],
  });
  click("to/b");
  await settle();
  assert.deepEqual(navigated, ["/b"]);
  assert.equal(started.length, 1);
});

test("a destination with an unclosed noscript in its head loads as a document", async (t) => {
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  t.after(() => (console.warn = original));
  const { window, click, started } = await setup(t, "/a", { answer: () => [200, "text/html", "<head><noscript><img src=x><body><p>kept</p>"] });
  click("to/b");
  await settle();
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.deepEqual(started, []);
  assert.match(String(warnings[0][1]), /unclosed noscript/);
});

test("a malformed mark found in the state at start is no mark: the driver installs fully", async (t) => {
  for (const mark of [{ key: 1, scroll: 1 }, { key: "", scroll: [0, 9] }, { key: "k", scroll: [0, "9"] }, { key: "k", scroll: [0, Infinity] }, { key: "k", scroll: [1, 2, 3] }]) {
    const { window, history } = await setup(t, "/a", { before: (w) => w.history.replaceState({ templstack: mark, app: 1 }, "") });
    await settle();
    assert.deepEqual(window.scrolls, [], JSON.stringify(mark));
    assert.equal(window.listens("pagehide"), true, JSON.stringify(mark));
    assert.equal(window.listens("scroll"), true, JSON.stringify(mark));
    assert.equal(typeof history.state.templstack.key, "string");
    assert.notEqual(history.state.templstack.key, "k");
    assert.equal(history.state.app, 1);
  }
});

test("a key is never empty, also when the random number is 0", async (t) => {
  t.mock.method(Math, "random", () => 0);
  const { history, click } = await setup(t);
  assert.equal(history.state.templstack.key, "0");
  click("to/b");
  await settle();
  assert.equal(history.state.templstack.key, "0");
});

test("a popstate whose mark is malformed is an entry without a mark", async (t) => {
  const { window, history, doc } = await setup(t);
  const before = doc.getElementById("x").scrolledIntoView ?? 0;
  fragment(window, "#x");
  const marks = [{ key: "k", scroll: [0, "x"] }, { key: 7 }];
  for (const mark of marks) {
    window.history.replaceState({ templstack: mark }, "");
    window.fire("popstate", { state: { templstack: mark } });
    assert.notEqual(history.state.templstack.key, mark.key, "a key of its own");
  }
  assert.equal(window.scrolls.some(([, y]) => y === "x"), false);
  assert.equal(doc.getElementById("x").scrolledIntoView, before + 1 + marks.length, "scrolled to the fragment");
});
