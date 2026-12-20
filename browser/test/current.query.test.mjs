// Links with a query (add-pending-state): a link whose href has no query is
// current by its path whatever the address's query; one with a query only
// when the address holds every pair of it, a pair of a URL-state key at its
// default also on an address without the key. The marks follow a change of
// the address's URL state alone.
import { test } from "node:test";
import assert from "node:assert/strict";
import { markLinks } from "../current.js";
import { queryWriteDelay } from "../urlState.js";
import { start } from "./testStart.mjs";
import { bound, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";

// on builds a document at href holding children, bound as the runtime binds
// a page with its token; with declare, a page that declares the URL state
// page (an int, 1 at first) and q (a string, empty at first).
const on = (href, children, declare = false) => {
  const state = declare ? [h("p", bound("title", "a.0", [[0, "i", "1", ["q", "page", "1"]]])), h("p", bound("title", "a.0", [[1, "t", "", ["q", "q", ""]]]))] : [];
  const doc = makeDocument(h("html", {}, h("body", {}, ...state, ...children)));
  withWindow(doc, href);
  start(doc, { a: [[(s) => String(s.get()), "s"]] });
  return doc;
};

// marked returns the ids of the links of doc that carry aria-current="page".
const marked = (doc) => doc.querySelectorAll("a[aria-current]").filter((a) => a.getAttribute("aria-current") === "page").map((a) => a.getAttribute("id"));

const links = (...hrefs) => hrefs.map(([id, href, attributes = {}]) => h("a", { href, id, ...attributes }));
const pager = (link) => links(...[1, 2, 3, 4, 5].map((n) => [`p${n}`, link(n)]));

test("a pager marks one link on every page, the first page's on the bare address", () => {
  const nav = () => links(["items", "/items"]);
  for (const [address, current] of [
    ["/items", ["items", "p1"]],
    ["/items?page=2", ["items", "p2"]],
    ["/items?page=3", ["items", "p3"]],
  ]) {
    assert.deepEqual(marked(on(origin + address, [...nav(), ...pager((n) => `/items?page=${n}`)], true)), current, address);
  }
  // The recipe's link function writes the search term too, empty or not.
  const recipe = (q) => pager((n) => `/items?q=${q}&page=${n}`);
  assert.deepEqual(marked(on(`${origin}/items`, recipe(""), true)), ["p1"]);
  assert.deepEqual(marked(on(`${origin}/items?page=4`, recipe(""), true)), ["p4"]);
  assert.deepEqual(marked(on(`${origin}/items?page=2&q=go+fast`, recipe("go%20fast"), true)), ["p2"]);
  assert.deepEqual(marked(on(`${origin}/items?q=go`, recipe("go"), true)), ["p1"]);
  // A value the page reads as its default is the default.
  for (const address of ["/items?page=01", "/items?page=", "/items?page=abc"]) {
    assert.deepEqual(marked(on(origin + address, pager((n) => `/items?page=${n}`), true)), ["p1"], address);
  }
  // Without the declared key nothing tells page 1 is the bare address.
  assert.deepEqual(marked(on(`${origin}/items`, pager((n) => `/items?page=${n}`))), []);
});

test("a link without a query is current by its path, whatever the address's query", () => {
  const doc = on(`${origin}/items?page=2&sort=new`, links(["items", "/items"], ["slash", "/items/"], ["other", "/other"]));
  assert.deepEqual(marked(doc), ["items", "slash"]);
});

test("wizard steps: only the step on the address", () => {
  const steps = () => links(["s1", "/signup?step=1"], ["s2", "/signup?step=2"], ["s3", "/signup?step=3"]);
  assert.deepEqual(marked(on(`${origin}/signup?step=2`, steps())), ["s2"]);
  assert.deepEqual(marked(on(`${origin}/signup`, steps())), []);
});

test("every pair of the link is on the address, in any order, each value of a repeated key", () => {
  const filters = () => links(["two", "/list?tag=go&sort=new"], ["both", "/list?tag=a&tag=b"], ["space", "/list?q=a+b"]);
  assert.deepEqual(marked(on(`${origin}/list?tag=go`, filters())), []);
  assert.deepEqual(marked(on(`${origin}/list?sort=new&page=2&tag=go`, filters())), ["two"]);
  assert.deepEqual(marked(on(`${origin}/list?tag=b&x=1&tag=a`, filters())), ["both"]);
  assert.deepEqual(marked(on(`${origin}/list?tag=a`, filters())), []);
  assert.deepEqual(marked(on(`${origin}/list?q=a%20b`, filters())), ["space"]);
  // A declared key holding another value than the link's is not its default.
  assert.deepEqual(marked(on(`${origin}/list?page=2`, links(["first", "/list?page=1"]), true)), []);
});

test("off, the modes and a link with a query in prefix mode", () => {
  const body = () => [
    h("nav", { "data-templstack-current": "prefix" }, links(["section", "/items"], ["sectionPage", "/items?page=2"])),
    h("footer", { "data-templstack-current": "off" }, links(["off", "/items/7?page=2"])),
    ...links(["exact", "/items/7?page=2"], ["exactBare", "/items/7"]),
  ];
  assert.deepEqual(marked(on(`${origin}/items/7?page=2`, body())), ["section", "sectionPage", "exact", "exactBare"]);
  assert.deepEqual(marked(on(`${origin}/items/7`, body())), ["section", "exactBare"]);
});

// A change of the address's URL state alone by a link marks the links for
// the new address, under both drivers.
const declare = (s) => {
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "page", "1"]]])));
  for (const n of [1, 2]) s.doc.body.appendChild(h("a", { href: `/a?page=${n}`, id: `p${n}` }));
  s.doc.body.appendChild(h("a", { href: "/a", id: "here" }));
  // own: a link whose aria-current a binding writes ("none": none).
  s.doc.body.appendChild(h("a", { href: "/a?page=1", id: "own", ...bound("aria-current", "a.1", [[2, "t", "none"]]) }));
  const table = {
    a: [
      [(page) => String(page.get()), "s"],
      [(mark) => (mark.get() === "none" ? false : mark.get()), "s"],
    ],
  };
  s.current.owner = start(s.doc.body, table);
};

const shownPages = () => {
  const current = { owner: null };
  return { current, start: (body, token) => (current.owner?.dispose(), (current.owner = start(body, {}, { token: token ?? "T" }))) };
};

const drivers = {
  history: async (t) => {
    const shown = shownPages();
    const s = { ...(await setupHistory(t, "/a", { start: shown.start })), current: shown.current };
    declare(s);
    const go = async (id) => (s.click(id), await settle());
    return { ...s, go };
  },
  api: async (t) => {
    const shown = shownPages();
    const s = { ...(await setupApi(t, { start: shown.start })), current: shown.current };
    declare(s);
    const go = async (id) => {
      const link = s.doc.getElementById(id);
      s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
      await s.window.go({ url: link.getAttribute("href"), sourceElement: link });
      await settle();
    };
    return { ...s, go };
  },
};

for (const [driver, setup] of Object.entries(drivers)) {
  test(`${driver}: a change of URL state alone marks the links for the new address`, async (t) => {
    const s = await setup(t);
    const here = (doc) => marked(doc).filter((id) => ["p1", "p2", "here"].includes(id));
    assert.deepEqual(here(s.doc), ["p1", "here"]);
    await s.go("p2");
    assert.equal(s.doc.defaultView.location.href, `${origin}/a?page=2`);
    assert.deepEqual(here(s.doc), ["p2", "here"]);
    await s.go("p1");
    assert.deepEqual(here(s.doc), ["p1", "here"]);
  });

  // A binding that decides aria-current makes it the author's, also when
  // the value it gives is the runtime's mark already there.
  test(`${driver}: a bound aria-current stays the author's through changes of URL state`, async (t) => {
    const s = await setup(t);
    const own = s.doc.getElementById("own");
    const mark = s.current.owner.signals.get("2");
    const step = async (value, id, want, message) => {
      if (value !== null) mark.set(value);
      await settle();
      if (id !== null) await s.go(id);
      assert.equal(own.getAttribute("aria-current"), want, message);
    };
    await step(null, null, "page", "the runtime's mark on the bare address");
    await step("page", "p2", "page", "the author's page, not current by the rule");
    await step("false", "p1", "false", "the author's false, current by the rule");
    await step("none", "p2", null, "dropped by the binding: the rule, not current");
    await step(null, "p1", "page", "the rule, current");
  });

  // The marks follow every change of the address: back and forward between
  // entries of the page on screen, and a field's write of URL state.
  test(`${driver}: back and forward over two URL states mark the links for each`, async (t) => {
    const s = await setup(t);
    const here = () => marked(s.doc).filter((id) => ["p1", "p2"].includes(id));
    await s.go("p2");
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
    await settle();
    assert.deepEqual([s.doc.defaultView.location.href, here()], [`${origin}/a`, ["p1"]]);
    if (driver === "history") s.history.forward();
    else await s.window.go({ url: "/a?page=2", navigationType: "traverse", key: "k1" });
    await settle();
    assert.deepEqual([s.doc.defaultView.location.href, here()], [`${origin}/a?page=2`, ["p2"]]);
  });

  test(`${driver}: a field's write of URL state marks the links for the address it wrote`, async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const s = await setup(t);
    const page = s.current.owner.signals.get("0");
    page.set(2n);
    await settle();
    assert.deepEqual(marked(s.doc).filter((id) => ["p1", "p2"].includes(id)), ["p1"], "not before the write");
    t.mock.timers.tick(queryWriteDelay);
    assert.deepEqual([s.doc.defaultView.location.href, marked(s.doc).filter((id) => ["p1", "p2"].includes(id))], [`${origin}/a?page=2`, ["p2"]]);
  });

  test(`${driver}: a change of URL state by a link marks the links in one pass`, async (t) => {
    const s = await setup(t);
    // The runtime calls DOM methods from the prototype: the body gets one
    // that counts the passes over its links.
    let passes = 0;
    const proto = Object.getPrototypeOf(s.doc.body);
    const counting = Object.create(proto, {
      querySelectorAll: {
        value(selector) {
          if (selector === "a[href], area[href]") passes++;
          return proto.querySelectorAll.call(this, selector);
        },
      },
    });
    Object.setPrototypeOf(s.doc.body, counting);
    await s.go("p2");
    assert.equal(passes, 1);
  });
}

test("markLinks marks the links for the address on screen", () => {
  const doc = on(`${origin}/items`, pager((n) => `/items?page=${n}`), true);
  withWindow(doc, `${origin}/items?page=3`);
  markLinks(doc);
  assert.deepEqual(marked(doc), ["p3"]);
});
