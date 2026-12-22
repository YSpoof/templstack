// A link inside an open shadow tree (a custom element's), under both
// drivers side by side, as navigate.apiPendingTraversal.test.mjs does: the
// History driver, the Navigation API driver, and the latter without
// precommit handlers (Safari). At the document a click's target is the
// shadow host; the link is the first element of the event's composed path,
// and its ancestors outside the shadow tree count as a light-DOM link's do.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { Fragment, Node, setHome } from "./fakeNode.mjs";
import { Element, h, svg } from "./fakeDom.mjs";
import { setup } from "./navigateApiFake.mjs";
import { paths, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { start } from "./testStart.mjs";

// The pages of the fake announce no token of their own: the runtime says so.
const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

// As in a browser: a node's root is the top of its tree, a shadow root for a
// node inside one, whose host is not its parent.
Object.defineProperty(Node.prototype, "getRootNode", {
  value() {
    let node = this;
    while (node.parentNode) node = node.parentNode;
    return node;
  },
});
// matches, which the fake leaves out, as closest decides it.
Object.defineProperty(Element.prototype, "matches", {
  value(selector) {
    return this.closest(selector) === this;
  },
});
// As in a browser: a link's host is a part of its URL, a string, also on a
// detached link, whose root is the link itself.
Object.defineProperty(Element.prototype, "host", {
  get() {
    return ["a", "area"].includes(this.localName) ? new URL(this.getAttribute("href") ?? "", "https://site.test").host : undefined;
  },
});
class ShadowRoot extends Fragment {
  #host;
  constructor(host) {
    super();
    this.#host = host;
  }
  get host() {
    return this.#host;
  }
}

const columns = ["history", "api", "apiNoPrecommit"];

// up returns node and its ancestors, as a composed path lists them.
const up = (node) => {
  const chain = [];
  for (let n = node; n; n = n.parentNode) chain.push(n);
  return chain;
};

/**
 * driven starts column at /a; every page answers, its body's class its path.
 * sourceElement false: the navigate event has none (Chrome before 135).
 * It returns shadowClick, clickAt, light(href) (a click on a light-DOM link),
 * hold() (no page answers), back() (a visitor's), list() and body().
 */
const driven = async (t, column, { sourceElement = true } = {}) => {
  const answers = { "/a": true, "/b": true, "/c": true };
  const answer = (r) => (answers[new URL(r.url).pathname] ? [200, "text/html", new URL(r.url).pathname] : null);
  const s = column === "history" ? await setupHistory(t, "/a", { answer }) : await setup(t, { path: "/a", answer, sourceElement, precommit: column === "api" });
  const api = column !== "history";
  /**
   * dispatch clicks with event as a browser does: the document's listeners,
   * then the window's; under the Navigation API, an uncancelled click of no
   * modifier key navigates, its navigate event's sourceElement source.
   * It reports whether the browser's own navigation went on (a document
   * load, or a new tab for a modified click).
   */
  let last = null; // what the last navigate event of a click did
  const dispatch = async (event, href, source, navigates = !event.ctrlKey) => {
    s.doc.dispatchEvent(event);
    s.window.fire("click", event);
    let result = { intercepted: false };
    if (api && !event.defaultPrevented && navigates) result = await s.window.go({ url: new URL(href, s.window.location.href).href, sourceElement: source });
    last = result;
    await settle();
    return !event.defaultPrevented && !result.intercepted;
  };
  const clickEvent = (target, fields) => {
    const event = { type: "click", target, button: 0, defaultPrevented: false, ...fields };
    event.preventDefault = () => (event.defaultPrevented = true);
    return event;
  };
  /**
   * shadowClick clicks a link to href inside an open shadow root, whose host
   * is inside an element of the page: a div with around's attributes, or a
   * link to outer. link: the inner link's attributes; fields: the event's;
   * path false: the event has no composedPath; retargeted: the navigate
   * event's sourceElement is the host (whatwg/html#13384), not the link;
   * closed: the shadow root is closed, so the composed path the document
   * sees starts at the host.
   */
  const shadowClick = (href, { link = {}, around = {}, outer = null, fields = {}, path = true, retargeted = false, closed = false } = {}) => {
    const ancestor = s.doc.body.appendChild(outer === null ? h("div", around) : h("a", { href: outer, ...around }));
    const host = ancestor.appendChild(h("x-card"));
    const root = new ShadowRoot(host);
    const inner = root.appendChild(h("a", { href, ...link }));
    const event = clickEvent(host, fields);
    if (path) {
      const chain = closed ? [] : [inner, root];
      for (let node = host; node; node = node.parentNode) chain.push(node);
      event.composedPath = () => [...chain, s.window];
    }
    return dispatch(event, href, retargeted ? host : inner);
  };
  /**
   * clickAt clicks target, the event's target at the document, with path as
   * its composed path (the window added), on a link to href whose navigate
   * event names source.
   */
  const clickAt = (target, path, href, source) => {
    const event = clickEvent(target);
    event.composedPath = () => [...path, s.window];
    return dispatch(event, href, source);
  };
  const light = (href) => {
    const link = s.doc.body.appendChild(h("a", { href }));
    return dispatch(clickEvent(link), href, link);
  };
  /**
   * lightClick clicks a light-DOM link to /b with attrs, with its composed
   * path or (path false) without one; fields: the event's; navigates false:
   * the browser's navigation is not in this window (a new tab).
   */
  const lightClick = ({ attrs = {}, fields = {}, path = true, navigates = !fields.ctrlKey } = {}) => {
    const link = s.doc.body.appendChild(h("a", { href: "/b", ...attrs }));
    const event = clickEvent(link, fields);
    if (path) event.composedPath = () => [...up(link), s.window];
    return dispatch(event, "/b", link, navigates);
  };
  // outcome is what a click left: whether it was the browser's, the
  // entries, the page, the document loads and the scroll positions set.
  const outcome = (browser) => [browser, list(), s.doc.body.getAttribute("class"), s.window.loads, api ? last?.scrolls : s.window.scrolls];
  const hold = () => {
    for (const path of Object.keys(answers)) answers[path] = false;
  };
  const back = async () => {
    if (api) {
      const to = s.window.entries[s.window.navigation.currentEntry.index - 1];
      s.window.go({ url: to.url, navigationType: "traverse", key: to.key, cancelable: true });
    } else s.history.back();
    await settle();
  };
  const list = () => {
    const [all, index] = api ? [s.window.entries, s.window.navigation.currentEntry.index] : [s.history.entries, s.history.index];
    return [all.map((e) => new URL(e.url).pathname), index];
  };
  return { ...s, answers, shadowClick, clickAt, light, lightClick, outcome, hold, back, list, body: () => s.doc.body.getAttribute("class") };
};

// Rows: what is clicked → [whether the browser's own navigation goes on,
// the entries and the current index, the page on screen], alike under
// every driver.
const inPlace = [false, [["/a", "/b"], 1], "/b"];
const replaced = [false, [["/b"], 0], "/b"];
const browsers = [true, [["/a"], 0], "/a"];
for (const [kind, click, want] of [
  ["a link in an open shadow tree is followed in place", (s) => s.shadowClick("/b"), inPlace],
  ["data-templstack-replace on the link replaces", (s) => s.shadowClick("/b", { link: { "data-templstack-replace": "" } }), replaced],
  ["data-templstack-replace on a light-DOM ancestor of the host replaces", (s) => s.shadowClick("/b", { around: { "data-templstack-replace": "" } }), replaced],
  ["data-templstack-reload on a light-DOM ancestor of the host loads a document", (s) => s.shadowClick("/b", { around: { "data-templstack-reload": "" } }), browsers],
  ["a modified click is the browser's", (s) => s.shadowClick("/b", { fields: { ctrlKey: true } }), browsers],
  ["inside a light-DOM link around the host, the inner link wins", (s) => s.shadowClick("/b", { outer: "/c" }), inPlace],
]) {
  for (const column of columns) {
    test(`${column}: ${kind}`, async (t) => {
      const s = await driven(t, column);
      const browser = await click(s);
      assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...want, []]);
    });
  }
}

// The entry a pending back reached, while the page left is still on screen:
// a link to its address adds an entry after it
// (navigate.apiPendingTraversal.test.mjs), also from a shadow tree.
for (const column of ["api", "apiNoPrecommit"]) {
  test(`${column}: a shadow link to the address of the entry a pending back reached adds an entry after it`, async (t) => {
    const s = await driven(t, column);
    await s.light("/b");
    s.hold();
    await s.back();
    s.answers["/a"] = true;
    const browser = await s.shadowClick("/a");
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [false, [["/a", "/a"], 1], "/a", []]);
  });
}

// A navigate event whose sourceElement is the shadow host, as the HTML
// standard is to give it (whatwg/html#13384): the click's link decides.
for (const column of ["api", "apiNoPrecommit"]) {
  for (const [kind, options] of [
    ["", {}],
    [" inside a light-DOM link around the host", { outer: "/c" }],
  ]) {
    test(`${column}: a shadow link${kind}, sourceElement the host: the inner link is followed in place`, async (t) => {
      const s = await driven(t, column);
      const browser = await s.shadowClick("/b", { ...options, retargeted: true });
      assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
    });
  }
}

// A light-DOM link around a host, the shadow tree's link clicked: the
// browser activates the inner link, the nearest of the real target's
// ancestors with activation behaviour; the outer link's href is never
// followed in place. Open root: the inner link wins, with the attributes
// of its ancestors outside the tree.
for (const column of columns) {
  test(`${column}: open root inside a light-DOM link with data-templstack-replace: the inner link replaces`, async (t) => {
    const s = await driven(t, column);
    const browser = await s.shadowClick("/b", { outer: "/c", around: { "data-templstack-replace": "" } });
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...replaced, []]);
  });
}

// Closed root: the document sees the host as the first node of the path,
// as for a click on the shadow tree's own content, which activates the
// outer link: nothing tells the two apart. Under the Navigation API the
// navigate event names the destination, the inner link's: an intercepted
// navigation goes there, the outer link lending its attributes only,
// whichever element the browser names as source.
for (const column of ["api", "apiNoPrecommit"]) {
  for (const retargeted of [true, false]) {
    test(`${column}: closed root inside a light-DOM link, sourceElement the ${retargeted ? "host" : "inner link"}: the destination the browser names, not the outer href`, async (t) => {
      const s = await driven(t, column);
      const browser = await s.shadowClick("/b", { outer: "/c", closed: true, retargeted });
      assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
    });
  }
}

// Known limit of the Navigation API driver: a replace, or the push to the
// entry a pending back reached, is decided at the click, which shows only
// the host inside the outer link: the driver starts its own navigation to
// the outer href.
for (const column of ["api", "apiNoPrecommit"]) {
  test(`${column}: known limit: closed root inside a light-DOM link with data-templstack-replace: the outer href replaces`, async (t) => {
    const s = await driven(t, column);
    const browser = await s.shadowClick("/b", { outer: "/c", around: { "data-templstack-replace": "" }, closed: true, retargeted: true });
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [false, [["/c"], 0], "/c", []]);
  });

  test(`${column}: known limit: closed root inside a light-DOM link to the address a pending back reached: the outer href is pushed`, async (t) => {
    const s = await driven(t, column);
    await s.light("/b");
    s.hold();
    await s.back();
    s.answers["/a"] = true;
    s.answers["/b"] = true;
    const browser = await s.shadowClick("/b", { outer: "/a", closed: true, retargeted: true });
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [false, [["/a", "/a"], 1], "/a", []]);
  });
}

// Known limit of the History driver: it must cancel the click to follow a
// link in place, and the click shows only the host inside the outer link.
for (const [kind, options, want] of [
  ["", {}, [false, [["/a", "/c"], 1], "/c"]],
  [" with data-templstack-replace", { around: { "data-templstack-replace": "" } }, [false, [["/c"], 0], "/c"]],
]) {
  test(`history: known limit: closed root inside a light-DOM link${kind}: the outer href is followed in place`, async (t) => {
    const s = await driven(t, "history");
    const browser = await s.shadowClick("/b", { ...options, outer: "/c", closed: true });
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...want, []]);
  });
}

// Closed root alone: the browser's, a document load, under both drivers;
// under the Navigation API in place only where the browser names the inner
// link as the navigate event's source.
for (const [column, retargeted, want] of [
  ["history", false, browsers],
  ["api", true, browsers],
  ["apiNoPrecommit", true, browsers],
  ["api", false, inPlace],
  ["apiNoPrecommit", false, inPlace],
]) {
  const source = column === "history" ? "" : `, sourceElement the ${retargeted ? "host" : "inner link"}`;
  test(`${column}: a link in a closed shadow tree${source}`, async (t) => {
    const s = await driven(t, column);
    const browser = await s.shadowClick("/b", { closed: true, retargeted });
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...want, []]);
  });
}

// A shadow link that wraps a slot, its slotted light-DOM content clicked:
// the composed path, the flat tree's ancestors, holds the shadow link the
// browser activates, which the light ancestors of the content do not.
for (const column of columns) {
  test(`${column}: slotted content of a shadow link: the shadow link is followed in place`, async (t) => {
    const s = await driven(t, column);
    const host = s.doc.body.appendChild(h("x-card", {}, h("span", {})));
    const span = host.firstChild;
    const root = new ShadowRoot(host);
    const link = root.appendChild(h("a", { href: "/b" }, h("slot")));
    const browser = await s.clickAt(span, [span, link.firstChild, link, root, ...up(host)], "/b", host);
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
  });

  // The attributes that apply to a link are read on its own ancestors,
  // through the hosts of the shadow trees it is in: a slotted light link's
  // are its light-DOM ones, not those of the shadow elements around the slot.
  test(`${column}: a light-DOM link slotted into a host is followed in place, its own ancestors' attributes counted`, async (t) => {
    const s = await driven(t, column);
    const host = s.doc.body.appendChild(h("x-card", {}, h("a", { href: "/b" })));
    const link = host.firstChild;
    const root = new ShadowRoot(host);
    const wrapper = root.appendChild(h("div", { "data-templstack-replace": "" }, h("slot")));
    const browser = await s.clickAt(link, [link, wrapper.firstChild, wrapper, root, ...up(host)], "/b", link);
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
  });

  test(`${column}: a link two shadow trees deep, data-templstack-replace around the outer host: replaced`, async (t) => {
    const s = await driven(t, column);
    const outerHost = s.doc.body.appendChild(h("div", { "data-templstack-replace": "" }, h("x-outer"))).firstChild;
    const outerRoot = new ShadowRoot(outerHost);
    const innerHost = outerRoot.appendChild(h("x-inner"));
    const innerRoot = new ShadowRoot(innerHost);
    const link = innerRoot.appendChild(h("a", { href: "/b" }));
    const browser = await s.clickAt(outerHost, [link, innerRoot, innerHost, outerRoot, ...up(outerHost)], "/b", outerHost);
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...replaced, []]);
  });

  // A link its own click handler removed: its root is the link itself,
  // whose host is a part of its URL, not a shadow root's.
  test(`${column}: a link its handler detached is followed in place, nothing thrown`, async (t) => {
    const s = await driven(t, column);
    const errors = [];
    const original = console.error;
    console.error = (...args) => errors.push(args.map(String).join(" "));
    t.after(() => (console.error = original));
    const link = s.doc.body.appendChild(h("a", { href: "/b" }));
    const path = up(link);
    s.doc.body.removeChild(link);
    const browser = await s.clickAt(link, path, "/b", link);
    console.error = original;
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads, errors.filter((e) => !e.includes("did not find its own script element"))], [...inPlace, [], []]);
  });
}

// The application's window click listener writes the address with
// replaceState: a navigate event of its own, with no element as source,
// before the click's. The record of the click stays for the click's
// navigate event.
for (const column of ["api", "apiNoPrecommit"]) {
  for (const sourceElement of [true, false]) {
    test(`${column}: a replaceState in a window click listener leaves the click's link to its navigation${sourceElement ? ", sourceElement the host" : ", no sourceElement"}`, async (t) => {
      const s = await driven(t, column, { sourceElement });
      s.window.addEventListener("click", () => s.window.history.replaceState(null, "", s.window.location.href));
      const browser = await s.shadowClick("/b", { retargeted: true });
      assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
    });
  }
}

test("a hover over slotted content of a shadow link fetches the shadow link ahead", async (t) => {
  const s = await driven(t, "history");
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  const host = s.doc.body.appendChild(h("x-card", {}, h("span", {})));
  const span = host.firstChild;
  const root = new ShadowRoot(host);
  const link = root.appendChild(h("a", { href: "/b" }, h("slot")));
  s.doc.dispatchEvent({ type: "pointerover", target: span, composedPath: () => [span, link.firstChild, link, root, ...up(host)] });
  await sleep(150);
  assert.deepEqual(paths(s.requests), ["/b"]);
});

// An event without composedPath (an old harness's, or a synthetic one):
// its target alone, the host, holds no link: the browser's.
test("history: a click without composedPath on the host is the browser's", async (t) => {
  const s = await driven(t, "history");
  const browser = await s.shadowClick("/b", { path: false });
  assert.deepEqual([browser, s.list(), s.body()], browsers);
});

test("a hover over a shadow link fetches it ahead, preload on a light-DOM ancestor", async (t) => {
  const s = await driven(t, "history");
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  const host = s.doc.body.appendChild(h("x-card"));
  const root = new ShadowRoot(host);
  const inner = root.appendChild(h("a", { href: "/b" }));
  s.doc.dispatchEvent({ type: "pointerover", target: host, composedPath: () => [inner, root, host, s.doc.body] });
  await sleep(150);
  assert.deepEqual(paths(s.requests), ["/b"]);
});

// docs/navigation.md, "Prefetch": the watch of visible links walks the page's
// own tree, so a link with preload visible inside a shadow tree is not
// watched (a link of the host's light DOM is), while a press, a hover and a
// touch on it fetch it ahead through the composed path.
test("a link inside a shadow tree is not watched for visible; a press, a hover and a touch fetch it", async (t) => {
  const watching = new Set();
  const Observer = class {
    observe(el) {
      watching.add(el);
    }
    unobserve(el) {
      watching.delete(el);
    }
  };
  const s = await setupHistory(t, "/a", { before: (window) => (window.IntersectionObserver = Observer) });
  s.doc.body.setAttribute("data-templstack-preload", "visible");
  const light = h("a", { href: "/lightlink" });
  const host = s.doc.body.appendChild(h("x-card", {}, light));
  const root = new ShadowRoot(host);
  Object.defineProperty(host, "shadowRoot", { value: root }); // an open root, as a browser gives it
  const [press, hover, touch] = ["/sb", "/sc", "/sd"].map((href) => root.appendChild(h("a", { href })));
  setHome(root, s.doc); // as in a browser, a shadow tree's nodes belong to the page's document
  const owner = start(s.doc.body, {});
  t.after(() => owner.dispose());
  await settle();
  assert.equal(watching.has(light), true, "the light-DOM link is watched");
  assert.deepEqual([press, hover, touch].map((link) => watching.has(link)), [false, false, false], "a link inside the shadow tree is not");
  const event = (type, link, fields = {}) => s.doc.dispatchEvent({ type, target: host, composedPath: () => [link, root, ...up(host)], ...fields });
  event("pointerdown", press, { button: 0, pointerType: "mouse" });
  await settle();
  event("pointerover", hover);
  await sleep(150);
  event("touchstart", touch);
  await settle();
  assert.deepEqual(paths(s.requests), ["/sb", "/sc", "/sd"]);
});

test("targetOf: the composed path's first node, else the target", async () => {
  const { targetOf } = await import("../prefetch.js");
  const inner = h("a");
  assert.equal(targetOf({ target: "host", composedPath: () => [inner, "host"] }), inner);
  assert.equal(targetOf({ target: inner }), inner);
  assert.equal(targetOf({ target: inner, composedPath: () => [] }), inner, "a path read after dispatch");
});

test("closestAcross: past a shadow root to its host's ancestors", async () => {
  const { closestAcross } = await import("../prefetch.js");
  const outer = h("div", { "data-templstack-noscroll": "" }, h("x-card"));
  const root = new ShadowRoot(outer.firstChild);
  const inner = root.appendChild(h("span", {}, h("a", { href: "/b" })));
  assert.equal(closestAcross(inner.firstChild, "[data-templstack-noscroll]"), outer);
  assert.equal(closestAcross(inner.firstChild, "a[href]"), inner.firstChild);
  assert.equal(closestAcross(inner.firstChild, "[data-templstack-reload]"), null);
});

// Light-DOM links with a composed path, as browsers dispatch them: the same
// outcome as the fallback without one, which the older suites run.
for (const [kind, options, want] of [
  ["a plain link", {}, inPlace],
  ["a link with data-templstack-replace", { attrs: { "data-templstack-replace": "" } }, replaced],
  ["a link with data-templstack-noscroll", { attrs: { "data-templstack-noscroll": "" } }, inPlace],
  ["a link with target=_blank", { attrs: { target: "_blank" }, navigates: false }, browsers],
  ["a modified click", { fields: { ctrlKey: true } }, browsers],
]) {
  for (const column of columns) {
    test(`${column}: light DOM, composed path: ${kind} as without a path`, async (t) => {
      const withPath = await driven(t, column);
      const seen = withPath.outcome(await withPath.lightClick(options));
      const without = await driven(t, column);
      assert.deepEqual(seen.slice(0, 3), want);
      assert.deepEqual(seen, without.outcome(await without.lightClick({ ...options, path: false })));
    });
  }
}

// The navigate event names a different link to the same address than the
// one clicked (no browser does): the click's link decides, so that link's
// data-templstack-reload does not count.
for (const column of ["api", "apiNoPrecommit"]) {
  test(`${column}: a navigate event whose source is another link to the same address: the clicked link decides`, async (t) => {
    const s = await driven(t, column);
    const other = s.doc.body.appendChild(h("a", { href: "/b", "data-templstack-reload": "" }));
    const link = s.doc.body.appendChild(h("a", { href: "/b" }));
    const browser = await s.clickAt(link, up(link), "/b", other);
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
  });
}

// A window click listener after the runtime's navigates by script to the
// link's own address; then the click's navigation. With sourceElement the
// script's navigation (no source) is the browser's and the click's link is
// followed in place. Without, the script's navigation, to the click's
// address, takes the click's record and is intercepted; the click's own
// navigation then has none, is left to the browser and aborts it: a
// document load of the right address, the page on screen until it comes
// (without precommit handlers the script's entry has committed).
for (const [column, sourceElement, want] of [
  ["api", true, inPlace],
  ["apiNoPrecommit", true, inPlace],
  ["api", false, [true, [["/a"], 0], "/a"]],
  ["apiNoPrecommit", false, [true, [["/a", "/b"], 1], "/a"]],
]) {
  test(`${column}: a script navigation to the same address in a click listener, ${sourceElement ? "sourceElement" : "no sourceElement"}`, async (t) => {
    const s = await driven(t, column, { sourceElement });
    s.window.addEventListener("click", () => {
      const { committed, finished } = s.window.navigation.navigate(`${s.window.location.origin}/b`);
      committed?.catch(() => {});
      finished?.catch(() => {});
    });
    const browser = await s.light("/b");
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...want, []]);
  });
}

// SVG and image-map links through the path; a link its handler moved into
// a detached fragment, whose root has no host: nothing thrown.
for (const column of columns) {
  test(`${column}: an SVG link, its shape clicked, through the composed path`, async (t) => {
    const s = await driven(t, column);
    const link = s.doc.body.appendChild(svg("svg", {}, svg("a", { href: "/b" }, svg("rect")))).firstChild;
    const shape = link.firstChild;
    const browser = await s.clickAt(shape, up(shape), "/b", link);
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
  });

  test(`${column}: an area link through the composed path`, async (t) => {
    const s = await driven(t, column);
    const area = s.doc.body.appendChild(h("map", { name: "m" }, h("area", { href: "/b" }))).firstChild;
    const browser = await s.clickAt(area, up(area), "/b", area);
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads], [...inPlace, []]);
  });

  test(`${column}: a link its handler moved into a detached fragment is followed in place, nothing thrown`, async (t) => {
    const s = await driven(t, column);
    const errors = [];
    const original = console.error;
    console.error = (...args) => errors.push(args.map(String).join(" "));
    t.after(() => (console.error = original));
    const link = s.doc.body.appendChild(h("a", { href: "/b" }));
    const path = up(link);
    new Fragment().appendChild(link);
    const browser = await s.clickAt(link, path, "/b", link);
    console.error = original;
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads, errors.filter((e) => !e.includes("did not find its own script element"))], [...inPlace, [], []]);
  });
}

// A light-DOM link around a closed root's host, its inner link clicked,
// where the browser names no source: the click's record is the outer
// link's, another address than the destination, so the browser loads the
// destination, the inner link's, as a document.
for (const column of ["api", "apiNoPrecommit"]) {
  test(`${column}: closed root inside a light-DOM link, no sourceElement: a document load of the inner address`, async (t) => {
    const s = await driven(t, column, { sourceElement: false });
    const browser = await s.shadowClick("/b", { outer: "/c", closed: true });
    assert.deepEqual([browser, s.list(), s.body(), s.window.loads, paths(s.requests).includes("/c")], [...browsers, [], false]);
  });
}
