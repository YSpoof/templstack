// A navigation that changes a render key (docs/urlstate.md, "Render keys") is
// an ordinary navigation in place to the same page, under both drivers: the
// leave guard is asked, the page is scrolled to the top unless the link says
// data-templstack-noscroll, the link carries the pending mark meanwhile,
// ui.Go and ui.Replace fetch and render it, and a newer navigation aborts it.
// A change of a followed key alone asks nothing, scrolls nothing and fetches
// nothing.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { follow } from "../expr.js";
import { pendingAttribute } from "../navigatePage.js";
import { origin, pageHeader, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { page as apiPage, setup as setupApi } from "./navigateApiFake.mjs";

const answer = (r) => [200, "text/html", new URL(r.url).pathname + new URL(r.url).search];
const held = () => null;

// declare binds, on the page on screen, page as a render key (an int, 1 at
// first) and tab as a followed key (a text, "a" at first), a leave guard
// that holds while the bool signal 2 does, and adds the links of the tests.
const declare = (s) => {
  s.doc.body.appendChild(h("p", { id: "shown", ...bound("title", "a.0", [[0, "i", "1", ["q", "page", "1", "render"]]]) }));
  s.doc.body.appendChild(h("p", bound("title", "a.1", [[1, "t", "a", ["q", "tab", "a"]]])));
  s.doc.body.appendChild(h("form", { id: "draft", "data-ts-a.2": `g leave ${JSON.stringify([[2, "b", true], "Leave the page?"])}` }));
  const links = [
    ["p2", "/a?page=2", {}],
    ["p3", "/a?page=3", {}],
    ["tab", "/a?tab=b", {}],
    ["both", "/a?page=2&tab=b", {}],
    ["still", "/a?page=2", { "data-templstack-noscroll": "" }],
  ];
  for (const [id, href, attributes] of links) s.doc.body.appendChild(h("a", { href, id, ...attributes }));
  const text = [(v) => String(v.get()), "s"];
  s.current.owner = start(s.doc.body, { a: [text, text, [(on) => on.get(), "s"]] });
};

const shownPages = (options) => {
  const current = { owner: null };
  return {
    current,
    options: {
      answer,
      ...options,
      start: (body, token) => {
        current.owner?.dispose();
        current.owner = start(body, {}, { token: token ?? "T" });
      },
    },
  };
};

// Both drivers behind one surface: click(id) follows a link; scrolled() says
// whether the navigations since scrolled(0) went to the top; address,
// entries and asked (the leave guard's questions, all refused unless
// accept) as the tests read them.
const history = async (t, options, accept = false) => {
  const shown = shownPages(options);
  const s = { ...(await setupHistory(t, "/a", shown.options)), current: shown.current };
  declare(s);
  s.window.scrollTo(0, 600);
  const asked = [];
  s.window.confirm = (message) => (asked.push(message), accept);
  return { ...s, asked, click: (id) => s.click(id), address: () => s.window.location.href, entries: () => s.history.entries.length, scrolled: () => (s.window.scrollY === 0 ? "top" : "kept") };
};
const api = async (t, options, accept = false) => {
  const pageOf = (path) => Object.assign(apiPage(path), { title: `Title ${path}` });
  const shown = shownPages({ pageOf, ...options });
  const s = { ...(await setupApi(t, shown.options)), current: shown.current };
  declare(s);
  const asked = [];
  s.window.confirm = (message) => (asked.push(message), accept);
  const scrolls = [];
  const go = s.window.go;
  s.window.go = async (...args) => {
    const result = await go(...args);
    scrolls.push(...(result.scrolls ?? []));
    return result;
  };
  const click = (id) => {
    const link = s.doc.getElementById(id);
    s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
    return s.window.go({ url: link.getAttribute("href"), sourceElement: link });
  };
  return { ...s, asked, click, address: () => s.window.location.href, entries: () => s.window.entries.length, scrolled: () => (scrolls.length > 0 ? "top" : "kept") };
};

const paths = (s) => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);
const flush = async () => {
  for (let i = 0; i < 3; i++) await settle();
};
// reply answers the request r as the page of its address.
const reply = async (r) => {
  r.respond(200, "text/html", new URL(r.url).pathname + new URL(r.url).search, "", pageHeader);
  await flush();
};

for (const [driver, setup] of [["history", history], ["api", api]]) {
  // (a) The leave guard.
  test(`${driver}: a link that changes a render key asks the leave guard, and a refusal keeps the page`, async (t) => {
    const s = await setup(t);
    await s.click("p2");
    await settle();
    assert.deepEqual([s.asked, s.requests.length, s.address(), s.doc.body.getAttribute("class")], [["Leave the page?"], 0, `${origin}/a`, "/a"]);
  });

  test(`${driver}: a link that changes a render key and a followed key at once asks the leave guard`, async (t) => {
    const s = await setup(t);
    await s.click("both");
    await settle();
    assert.deepEqual([s.asked, s.requests.length, s.address()], [["Leave the page?"], 0, `${origin}/a`]);
  });

  test(`${driver}: a confirmed leave shows the page of the render key's new value`, async (t) => {
    const s = await setup(t, undefined, true);
    await s.click("p2");
    await settle();
    assert.deepEqual([s.asked, paths(s), s.address(), s.doc.body.getAttribute("class")], [["Leave the page?"], ["/a?page=2"], `${origin}/a?page=2`, "/a?page=2"]);
  });

  test(`${driver}: a link that changes a followed key alone does not ask the leave guard`, async (t) => {
    const s = await setup(t);
    await s.click("tab");
    await settle();
    assert.deepEqual([s.asked, s.requests.length, s.address()], [[], 0, `${origin}/a?tab=b`]);
  });

  // (b) The scroll.
  test(`${driver}: a link that changes a render key scrolls to the top`, async (t) => {
    const s = await setup(t, undefined, true);
    await s.click("p2");
    await settle();
    assert.equal(s.scrolled(), "top");
  });

  test(`${driver}: with data-templstack-noscroll a render key's link keeps the scroll position`, async (t) => {
    const s = await setup(t, undefined, true);
    await s.click("still");
    await settle();
    assert.deepEqual([s.scrolled(), paths(s), s.address()], ["kept", ["/a?page=2"], `${origin}/a?page=2`]);
  });

  test(`${driver}: a link that changes a followed key alone keeps the scroll position`, async (t) => {
    const s = await setup(t, undefined, true);
    await s.click("tab");
    await settle();
    assert.deepEqual([s.scrolled(), s.requests.length], ["kept", 0]);
  });

  // (c) The pending mark.
  test(`${driver}: the link of a render key's navigation is marked pending while it is under way, and not after`, async (t) => {
    const s = await setup(t, { answer: held }, true);
    const link = s.doc.getElementById("p2");
    s.click("p2");
    await flush();
    assert.deepEqual([s.requests.length, link.getAttribute(pendingAttribute)], [1, ""]);
    await reply(s.requests[0]);
    assert.deepEqual([link.hasAttribute(pendingAttribute), s.doc.body.getAttribute("class")], [false, "/a?page=2"]);
  });

  // (d) ui.Go and ui.Replace.
  test(`${driver}: ui.Go to another value of a render key fetches and shows the page in a new entry`, async (t) => {
    const s = await setup(t, undefined, true);
    await follow("/a?page=3", { replace: false });
    await settle();
    assert.deepEqual([paths(s), s.doc.body.getAttribute("class"), s.address(), s.entries()], [["/a?page=3"], "/a?page=3", `${origin}/a?page=3`, 2]);
  });

  test(`${driver}: ui.Replace to another value of a render key fetches and shows the page in the entry`, async (t) => {
    const s = await setup(t, undefined, true);
    await follow("/a?page=3", { replace: true });
    await settle();
    assert.deepEqual([paths(s), s.doc.body.getAttribute("class"), s.address(), s.entries()], [["/a?page=3"], "/a?page=3", `${origin}/a?page=3`, 1]);
  });

  test(`${driver}: ui.Go to another value of a followed key alone fetches nothing`, async (t) => {
    const s = await setup(t, undefined, true);
    await follow("/a?tab=b", { replace: false });
    await settle();
    assert.deepEqual([s.requests.length, s.address()], [0, `${origin}/a?tab=b`]);
  });

  // (f) A newer navigation.
  test(`${driver}: a navigation to a render key's value under way is aborted by a newer one, and the newer is shown`, async (t) => {
    const s = await setup(t, { answer: held }, true);
    s.click("p2");
    await flush();
    s.click("p3");
    await flush();
    assert.deepEqual([paths(s), s.requests[0].aborted], [["/a?page=2", "/a?page=3"], true]);
    await reply(s.requests[1]);
    assert.deepEqual([s.doc.body.getAttribute("class"), s.address(), s.entries()], ["/a?page=3", `${origin}/a?page=3`, 2]);
  });
}
