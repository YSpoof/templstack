// A flash a layout shows is gone after the next navigation, as a fresh load
// of its address shows none (ui.Flashed reads it once): the page whose
// render got it says so (data-templstack-flashed), and every navigation
// from it is fetched, one that changes URL state alone and back and forward
// too; the frame of the answer differs, so the body is replaced. From a
// page without a flash a change of URL state alone still fetches nothing.
// Both drivers, and with navigations the views render.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { follow } from "../expr.js";
import { h } from "./fakeDom.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { layout, page, settle, setup as setupRegion, table } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";

const pagePath = (r) => new URL(String(r.url)).pathname;
const isPage = (r) => !String(r.url).includes("/_templstack/");
const pages = (s) => s.requests.filter(isPage).map((r) => pagePath(r) + new URL(String(r.url)).search);

/**
 * server answers the region fake's page requests: with the page whose render
 * got a flash (in the layout; "flashpage": in the region) once flash says so,
 * else with the page itself.
 */
const server = () => {
  const next = { flash: null };
  const answer = (path) => {
    if (next.flash === null) return undefined;
    const text = `${next.flash} ${path}`;
    next.flash = null;
    return [200, "text/html", text];
  };
  return { next, answer };
};

/**
 * drivers open /a of the region fake under each driver, bound as the
 * runtime's boot binds it, with what a test does on it: follow a link (a
 * click), press a button, go back and forward, push an entry as the
 * application does.
 */
const drivers = {
  history: async (t, answer, { first, extra = null } = {}) => {
    const s = await setupRegion(t, { answer, first, extra });
    return {
      s,
      link: (id) => s.click(id),
      back: () => s.window.history.back(),
      forward: () => s.window.history.forward(),
      entries: () => s.window.history.entries.map((e) => e.url),
      swap: () => s.swaps.at(-1)?.[1],
      pushState: (url) => s.window.history.pushState(null, "", url),
    };
  },
  api: async (t, answer, { first, extra = null } = {}) => {
    layout.extra = extra;
    t.after(() => (layout.extra = null));
    const current = { owner: null };
    let s = null;
    s = await setupApi(t, {
      // The first page is first, when given (a document loaded with a flash).
      pageOf: (text) => {
        const shown = page(first ?? text);
        first = undefined;
        return shown;
      },
      path: "/a",
      answer: (r) => {
        if (pagePath(r) === "/_templstack/call/app.save") return [204, "", "", "", { "X-Templstack-Redirect": "/b" }];
        return answer(pagePath(r), r) ?? [200, "text/html", pagePath(r)];
      },
      boot: (doc) => {
        const token = doc.querySelector("script").getAttribute("data-templstack-token");
        current.owner = startRuntime(doc, table, { token, fetch: globalThis.fetch });
      },
      start: (body, token, refresh, region) => {
        if (region !== null) return startPageRegion(s.doc, region, token);
        current.owner.dispose();
        current.owner = startRuntime(body, table, { token });
      },
    });
    t.after(() => current.owner.dispose());
    // hashChange: the entries differ in their fragment alone.
    const traverse = (step, hashChange = false) => {
      const entry = s.window.entries[s.window.navigation.currentEntry.index + step];
      return s.window.go({ url: entry.url, navigationType: "traverse", key: entry.key, hashChange });
    };
    return {
      s,
      link: (id) => s.window.go({ url: s.doc.getElementById(id).getAttribute("href"), sourceElement: s.doc.getElementById(id) }),
      back: (hashChange) => traverse(-1, hashChange),
      forward: () => traverse(1),
      entries: () => s.window.entries.map((e) => e.url),
      swap: () => s.announced.at(-1)?.swap,
      pushState: (url) => s.window.history.pushState(null, "", url),
    };
  },
};

const flash = (d) => d.s.doc.getElementById("flash")?.textContent ?? null;
const address = (d) => new URL(d.s.window.location.href).pathname + new URL(d.s.window.location.href).search;
const press = (d, id) => d.s.doc.getElementById(id).dispatch("click");
const step = async (action) => {
  await action();
  await settle();
};

for (const [driver, open] of Object.entries(drivers)) {
  test(`${driver}: the flash of the layout is gone after the next navigation, one of URL state alone`, async (t) => {
    const { next, answer } = server();
    const d = await open(t, answer);
    next.flash = "flash";
    await step(() => d.link("to/b"));
    assert.deepEqual([flash(d), d.swap()], ["Saved", "body"]);
    await step(() => d.link("to/bz"));
    assert.deepEqual([flash(d), d.swap(), pages(d.s)], [null, "body", ["/b", "/b?tab=z"]]);
    await step(() => d.link("to/b")); // from a page without a flash: URL state alone, nothing fetched
    assert.deepEqual([d.swap(), pages(d.s)], ["none", ["/b", "/b?tab=z"]]);
  });

  // The review's sequence: a state entry, then a mutation's redirect with
  // a flash to the same page; back to the state entry and forward again
  // show what a fresh load of each address shows.
  test(`${driver}: back from a flashed page to a state entry of the same page is fetched; forward again shows no flash`, async (t) => {
    const { next, answer } = server();
    const d = await open(t, answer);
    await step(() => d.link("to/b"));
    await step(() => d.link("to/bz"));
    next.flash = "flash";
    await step(() => press(d, "save"));
    assert.deepEqual([address(d), flash(d)], ["/b", "Saved"]);
    const before = pages(d.s).length;
    await step(() => d.back());
    assert.deepEqual([address(d), flash(d), pages(d.s).slice(before)], ["/b?tab=z", null, ["/b?tab=z"]]);
    await step(() => d.forward());
    assert.deepEqual([address(d), flash(d)], ["/b", null]);
  });

  test(`${driver}: from a flashed page every back and forward is fetched, to an entry of the same address too`, async (t) => {
    const { next, answer } = server();
    const d = await open(t, answer);
    await step(() => d.link("to/b"));
    next.flash = "flash";
    await step(() => press(d, "save")); // a redirect to the address on screen: an entry of its own
    assert.deepEqual([d.entries().slice(-2), flash(d)], [[d.entries().at(-1), d.entries().at(-1)], "Saved"]);
    let before = pages(d.s).length;
    await step(() => d.back());
    assert.deepEqual([address(d), flash(d), pages(d.s).slice(before)], ["/b", null, ["/b"]]);
    // Forward to the entry the flash was shown on: shown once, not again.
    await step(() => d.forward());
    assert.deepEqual([address(d), flash(d)], ["/b", null]);
    // The application's entry of the same address on a flashed page.
    next.flash = "flash";
    await step(() => press(d, "save"));
    assert.equal(flash(d), "Saved");
    d.pushState("/b");
    before = pages(d.s).length;
    await step(() => d.back());
    assert.deepEqual([address(d), flash(d), pages(d.s).slice(before)], ["/b", null, ["/b"]]);
  });

  test(`${driver}: from a flashed page a back that changes the fragment alone is fetched too`, async (t) => {
    const { next, answer } = server();
    const d = await open(t, answer);
    next.flash = "flash";
    await step(() => d.link("to/b"));
    d.pushState("/b#x"); // the application's entry of a fragment
    const before = pages(d.s).length;
    await step(() => d.back(true));
    assert.deepEqual([address(d), flash(d), pages(d.s).slice(before)], ["/b", null, ["/b"]]);
  });

  // docs/redirects.md: a procedure's redirect pushes an entry, also to an
  // address that differs only in URL state.
  test(`${driver}: a procedure's redirect to an address that differs only in URL state pushes an entry`, async (t) => {
    const { answer } = server();
    const d = await open(t, answer);
    await step(() => d.link("to/b"));
    await step(() => d.link("to/bz"));
    await step(() => press(d, "save"));
    assert.deepEqual(
      d.entries().map((url) => new URL(url).pathname + new URL(url).search),
      ["/a", "/b", "/b?tab=z", "/b"],
    );
  });

  test(`${driver}: from a flashed page ui.Go and a GET form that change URL state alone are fetched`, async (t) => {
    const { next, answer } = server();
    const d = await open(t, answer);
    await step(() => d.link("to/b"));
    next.flash = "flash";
    await step(() => press(d, "save"));
    assert.equal(flash(d), "Saved");
    let before = pages(d.s).length;
    await step(() => follow("/b?tab=y", {}));
    assert.deepEqual([address(d), flash(d), pages(d.s).slice(before)], ["/b?tab=y", null, ["/b?tab=y"]]);
    next.flash = "flash";
    await step(() => press(d, "save"));
    assert.equal(flash(d), "Saved");
    const form = d.s.doc.body.appendChild(h("form", { action: "/b" }, h("input", { name: "tab", value: "w" })));
    d.s.window.FormData = class {
      [Symbol.iterator]() {
        return [["tab", "w"]][Symbol.iterator]();
      }
    };
    before = pages(d.s).length;
    const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    await step(() => d.s.window.fire("submit", event));
    assert.deepEqual([event.defaultPrevented, address(d), flash(d), pages(d.s).slice(before)], [true, "/b?tab=w", null, ["/b?tab=w"]]);
  });

  test(`${driver}: a flash read in the page region alone is gone after the next navigation, one of URL state alone`, async (t) => {
    const { next, answer } = server();
    const d = await open(t, answer);
    next.flash = "flashpage";
    await step(() => d.link("to/b"));
    assert.deepEqual([d.s.doc.getElementById("pageFlash")?.textContent, d.swap()], ["Saved", "page"]);
    await step(() => d.link("to/bz"));
    assert.deepEqual([d.s.doc.getElementById("pageFlash"), d.swap(), pages(d.s)], [null, "page", ["/b", "/b?tab=z"]]);
  });

  test(`${driver}: a document loaded with a flash fetches the first navigation from it, one of URL state alone`, async (t) => {
    const { answer } = server();
    const d = await open(t, answer, { first: "flash /a" });
    assert.equal(flash(d), "Saved");
    await step(() => follow("/a?tab=z", {}));
    assert.deepEqual([flash(d), pages(d.s)], [null, ["/a?tab=z"]]);
  });

  test(`${driver}: the mark in the page's own markup, not on the framework's script element, counts for nothing`, async (t) => {
    const extra = () => ({ layout: [h("p", { "data-templstack-flashed": "" }), h("script", { src: "/app.js", "data-templstack-flashed": "" })] });
    const { answer } = server();
    const d = await open(t, answer, { extra });
    await step(() => follow("/a?tab=z", {}));
    assert.deepEqual([d.swap(), pages(d.s)], ["none", []]);
  });
}

// From a flashed page a back or forward to another fragment of its address
// replaces the page (fetched, or reloaded for an entry the driver does not
// know): no move within the page, so the leave guard asks where the browser
// lets the traversal be cancelled.
for (const [entry, url] of [["the entry of a fragment", "/b#x"], ["an unknown entry of a fragment", "/b#y"]]) {
  test(`api: from a flashed page a cancelable forward to ${entry} asks the leave guard; kept, nothing is fetched or loaded`, async (t) => {
    const { next, answer } = server();
    const d = await drivers.api(t, answer);
    await step(() => d.link("to/b"));
    d.pushState("/b#x"); // the application's entry of a fragment
    await step(() => d.back(true)); // the browser's own: /b#x stays ahead
    layout.guard = true; // the layouts of the page shown next
    t.after(() => (layout.guard = false));
    next.flash = "flash";
    await step(() => d.link("to/b")); // the address on screen: fetched again, with the flash
    const asked = [];
    d.s.window.confirm = (message) => (asked.push(message), false);
    const before = pages(d.s).length;
    const ahead = d.s.window.entries.find((e) => e.url.endsWith(url));
    const kept = await d.s.window.go({ url, navigationType: "traverse", hashChange: true, ...(ahead === undefined ? {} : { key: ahead.key }) });
    await settle();
    assert.deepEqual([kept.prevented, asked, pages(d.s).slice(before), d.s.window.loads, flash(d)], [true, ["Leave the layout?"], [], [], "Saved"]);
  });
}

test("views: the flash of the layout is gone after the next navigation, one of URL state alone: the server answers it, as the frames differ", async (t) => {
  t.after(() => (layout.extra = null));
  let flashNext = true;
  const s = await setupView(t, {
    // The page data request of /b answers the page whose render got a flash, once.
    post: (path) => {
      if (path !== "/b" || !flashNext) return undefined;
      flashNext = false;
      return [200, "text/html", "flash /b"];
    },
  });
  s.click("to/b");
  await settle();
  assert.deepEqual([s.doc.getElementById("flash")?.textContent, s.swaps.at(-1), s.renders.at(-1)], ["Saved", ["/b", "body"], "server"]);
  s.click("to/bz");
  await settle();
  const sent = s.requests.at(-1).init.headers["X-Templstack-Frame"];
  assert.deepEqual([s.doc.getElementById("flash"), s.methods().at(-1), sent, s.swaps.at(-1), s.renders.at(-1)], [null, "POST /b", "frame1flash", ["/b", "body"], "server"]);
  const before = s.methods().length;
  s.click("to/b"); // from a page without a flash: URL state alone, nothing fetched
  await settle();
  assert.deepEqual([s.methods().length, s.swaps.at(-1)[1]], [before, "none"]);
});
