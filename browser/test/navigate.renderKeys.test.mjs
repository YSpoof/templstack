// Render keys of URL state under both drivers: a key the page reads where
// the browser does not follow it (a statement, a resource read's argument,
// a component's value, the title) carries "render" in its binding. A link,
// a GET form or back and forward that change it show the page again, as a
// navigation between two addresses of one page does: the page is fetched
// with the new address and swapped, its title too. A key whose every read
// is followed stays a change of URL state alone, as before.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // the scrolling element
import { start } from "./testStart.mjs";
import { follow } from "../expr.js";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { page as apiPage, setup as setupApi } from "./navigateApiFake.mjs";
import { bound as boundField, byField } from "../writer.js";
import { queryWriteDelay } from "../urlState.js";

// The answer of a page request: a page whose body class and title name the
// address asked for, query included.
const answer = (r) => [200, "text/html", new URL(r.url).pathname + new URL(r.url).search];

// declare binds, on the page on screen, page as URL state that is a render
// key (an int, 1 at first) and add as a followed presence flag, and adds
// links to /a?page=2 (p2), /a?add= (add) and /a?page=2&add= (both).
const declare = (s) => {
  s.doc.body.appendChild(h("p", { id: "shown", ...bound("title", "a.0", [[0, "i", "1", ["q", "page", "1", "render"]]]) }));
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[1, "b", false, ["q", "add", false, "flag"]]])));
  for (const [id, href] of [["p2", "/a?page=2"], ["add", "/a?add="], ["both", "/a?page=2&add="]]) s.doc.body.appendChild(h("a", { href, id }));
  s.current.owner = start(s.doc.body, { a: [[(v) => String(v.get()), "s"]] });
  return s.current.owner.signals.get("0");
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

const history = async (t, options) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const shown = shownPages(options);
  const s = { ...(await setupHistory(t, "/a", shown.options)), current: shown.current };
  const back = async () => s.history.back();
  return { ...s, page: declare(s), back, address: () => s.window.location.href, entries: () => s.history.entries.length };
};
const api = async (t, options) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  // Each page its own title, as the History driver's fake gives it.
  const pageOf = (path) => Object.assign(apiPage(path), { title: `Title ${path}` });
  const shown = shownPages({ pageOf, ...options });
  const s = { ...(await setupApi(t, shown.options)), current: shown.current };
  const page = declare(s);
  const click = (id) => {
    const link = s.doc.getElementById(id);
    s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
    return s.window.go({ url: link.getAttribute("href"), sourceElement: link });
  };
  const back = () => s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
  return { ...s, page, click, back, address: () => s.window.location.href, entries: () => s.window.entries.length };
};

const paths = (s) => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);

for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a link that changes a render key shows the page again with its title, and announces it`, async (t) => {
    const s = await setup(t);
    const swaps = [];
    s.doc.addEventListener("templstack:navigate", (event) => swaps.push([event.detail.swap, event.detail.render]));
    await s.click("p2");
    await settle();
    assert.deepEqual([s.address(), paths(s), s.entries()], [`${origin}/a?page=2`, ["/a?page=2"], 2]);
    assert.deepEqual([s.doc.body.getAttribute("class"), s.doc.title], ["/a?page=2", "Title /a?page=2"]);
    assert.deepEqual(swaps, [["body", "server"]]);
  });

  test(`${driver}: a link that changes a followed key alone beside a render key fetches nothing`, async (t) => {
    const s = await setup(t);
    await s.click("add");
    await settle();
    assert.deepEqual([s.address(), s.current.owner.signals.get("1").get(), s.requests.length], [`${origin}/a?add=`, true, 0]);
  });

  test(`${driver}: a link that changes a render key and a followed key at once shows the page again`, async (t) => {
    const s = await setup(t);
    await s.click("both");
    await settle();
    assert.deepEqual([s.address(), paths(s), s.doc.body.getAttribute("class")], [`${origin}/a?page=2&add=`, ["/a?page=2&add="], "/a?page=2&add="]);
  });

  test(`${driver}: back over a render key change shows the earlier page again`, async (t) => {
    const s = await setup(t);
    await s.click("p2");
    await settle();
    await s.back();
    await settle();
    assert.deepEqual([s.address(), paths(s), s.doc.body.getAttribute("class")], [`${origin}/a`, ["/a?page=2", "/a"], "/a"]);
  });

  test(`${driver}: a GET form that changes a render key shows the page again`, async (t) => {
    const s = await setup(t);
    s.window.FormData = class {
      constructor(form) {
        this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value")]);
      }
      [Symbol.iterator]() {
        return this.entries[Symbol.iterator]();
      }
    };
    const form = h("form", { action: "/a" }, h("input", { name: "page", value: "4" }));
    s.doc.body.appendChild(form);
    const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    s.window.fire("submit", event);
    await settle();
    assert.deepEqual([event.defaultPrevented, s.address(), paths(s), s.doc.body.getAttribute("class")], [true, `${origin}/a?page=4`, ["/a?page=4"], "/a?page=4"]);
  });

  // Set of a render key (a bound field, a handler) shows the page again for
  // the address with it: no entry is added
  // (urlState.renderWrite.test.mjs).
  test(`${driver}: a change of a render key's signal shows the page again at its address`, async (t) => {
    const s = await setup(t);
    s.page.set(3n);
    await settle();
    t.mock.timers.tick(queryWriteDelay);
    await settle();
    assert.deepEqual([s.address(), paths(s), s.entries(), s.doc.body.getAttribute("class"), s.window.loads], [`${origin}/a?page=3`, ["/a?page=3"], 1, "/a?page=3", []]);
  });

  // The write of a render key makes the entry another page's: back to it
  // from another page shows that page in place, not as a document.
  test(`${driver}: back to an entry whose render key a field wrote shows its page in place`, async (t) => {
    const s = await setup(t);
    byField(boundField, () => s.page.set(3n));
    await settle();
    t.mock.timers.tick(queryWriteDelay);
    await follow("/b", {});
    await settle();
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a?page=3", navigationType: "traverse", key: "k0" });
    await settle();
    assert.deepEqual([s.address(), s.window.loads, paths(s), s.doc.body.getAttribute("class")], [`${origin}/a?page=3`, [], ["/a?page=3", "/b", "/a?page=3"], "/a?page=3"]);
  });

  // The page on screen after the write is the written address's: a change
  // of URL state alone of it ends a navigation under way.
  test(`${driver}: after a field wrote a render key, a change of URL state alone ends a navigation under way`, async (t) => {
    const s = await setup(t, { answer: () => null });
    s.doc.body.appendChild(h("a", { href: "/a?page=3&add=", id: "add3" }));
    byField(boundField, () => s.page.set(3n));
    await settle();
    t.mock.timers.tick(queryWriteDelay);
    follow("/b", {}).catch(() => {});
    await settle();
    assert.deepEqual([paths(s), s.requests[0].aborted], [["/a?page=3", "/b"], true], "the navigation stops the write's render");
    await s.click("add3");
    await settle();
    assert.deepEqual([s.requests[1].aborted, s.address(), s.current.owner.signals.get("1").get()], [true, `${origin}/a?page=3&add=`, true]);
  });
}
