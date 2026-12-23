// A write of a render key (docs/urlstate.md, "Render keys"): Set, or a field
// bound to one, writes the address and renders the page on screen again for
// it, in place: no history entry, the region's States kept as a navigation
// that changes the key keeps them. A plain key's write renders nothing.
// Under both drivers, on a page the server rendered (renderWriteFake.mjs).
// What the visitor types meanwhile is urlState.renderWriteLive.test.mjs's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow, refreshPage } from "../expr.js";
import { prepareLimit } from "../navigatePending.js";
import { maxRedirects } from "../navigateFetch.js";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { shown } from "./keepStatePages.mjs";
import { settle } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";

const click = (s, id) => s.doc.getElementById(id).dispatch("click");
const answerPage = (request, path) => request.respond(200, "text/html", path, "", { "X-Templstack-Page": "build1" });

for (const driver of ["history", "api"]) {
  test(`${driver}: a write of a render key renders the page again for the written address, its States kept, no entry added`, async (t) => {
    const s = await open(t, driver);
    click(s, "stInc");
    await settle();
    const entries = s.entries();
    click(s, "stSetPage");
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.paths(), s.entries()], ["/a?page=2", ["/a?page=2"], entries]);
    assert.equal(shown(s.doc), "1 false  2", "the counter kept");
    assert.equal(s.doc.getElementById("stPeek").textContent, "20", "a State seeded from page starts again");
    assert.deepEqual(s.events.map((e) => [new URL(e.url).search, e.swap, e.render, e.refresh]), [["?page=2", "page", "server", true]]);
    await s.wait(5000);
    assert.equal(s.paths().length, 1, "rendered once");
  });

  test(`${driver}: a write of a key the browser follows renders nothing`, async (t) => {
    const s = await open(t, driver);
    click(s, "setTab");
    await s.wait(queryWriteDelay);
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths(), s.events], ["/a?tab=y", [], []]);
  });

  test(`${driver}: a write back to the rendered value before the render asks for none`, async (t) => {
    const s = await open(t, driver);
    s.signal("page").set(2n);
    s.signal("page").set(1n);
    await s.wait(queryWriteDelay);
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths()], ["/a", []]);
  });

  test(`${driver}: several writes inside a second give one render, for the last value`, async (t) => {
    const s = await open(t, driver);
    s.typed("q", "a");
    await s.wait(queryWriteDelay);
    assert.deepEqual(s.paths(), ["/a?q=a"]);
    for (const text of ["ab", "abc", "abcd"]) {
      s.typed("q", text);
      await s.wait(100);
    }
    assert.equal(s.paths().length, 1, "nothing is written within the gap");
    await s.wait(queryWriteGap);
    assert.deepEqual([s.paths(), s.address(), shown(s.doc)], [["/a?q=a", "/a?q=abcd"], "/a?q=abcd", "0 false abcd 1"]);
  });

  test(`${driver}: a newer write stops the render under way and asks for its own`, async (t) => {
    const s = await open(t, driver);
    s.state.hold = true;
    s.typed("q", "a");
    await s.wait(queryWriteDelay);
    assert.equal(s.requests.length, 1);
    s.state.hold = false;
    s.typed("q", "ab");
    await s.wait(queryWriteGap);
    assert.deepEqual([s.requests[0].aborted, s.paths(), shown(s.doc)], [true, ["/a?q=a", "/a?q=ab"], "0 false ab 1"]);
    assert.equal(s.events.length, 1);
    await s.wait(prepareLimit);
    assert.deepEqual(s.window.loads, []);
  });

  test(`${driver}: a navigation started meanwhile wins`, async (t) => {
    const s = await open(t, driver);
    s.state.hold = true;
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    s.state.hold = false;
    await s.go("other");
    await s.wait(0);
    assert.deepEqual([s.requests[0].aborted, s.address(), s.doc.getElementById("stPage").textContent], [true, "/b?page=2", "2"]);
    await s.wait(5000);
    assert.deepEqual(s.paths(), ["/a?q=a", "/b?page=2"], "nothing is rendered after it");
  });

  test(`${driver}: a write made as a navigation starts asks for no render`, async (t) => {
    const s = await open(t, driver);
    s.signal("q").set("a");
    await follow("/b", {});
    await s.wait(0);
    assert.deepEqual([s.paths(), s.address()], [["/b"], "/b"]);
  });

  test(`${driver}: a navigation that ends with the page still there lets the render go on`, async (t) => {
    const s = await open(t, driver);
    s.state.redirect = "http://[";
    t.mock.method(console, "error", () => {});
    s.typed("q", "a");
    await settle();
    await follow("/a?q=zz", {});
    s.state.redirect = null;
    await s.wait(0);
    assert.deepEqual([s.address(), s.paths().at(-1), shown(s.doc)], ["/a?q=a", "/a?q=a", "0 false a 1"]);
  });

  test(`${driver}: a refresh asked for meanwhile takes the render's place`, async (t) => {
    const s = await open(t, driver);
    s.state.hold = true;
    s.typed("q", "a");
    await s.wait(queryWriteDelay);
    s.state.hold = false;
    refreshPage();
    await s.wait(0);
    assert.deepEqual([s.requests[0].aborted, s.paths(), shown(s.doc)], [true, ["/a?q=a", "/a?q=a"], "0 false a 1"]);
  });

  test(`${driver}: back over an entry a write rendered shows that entry's page`, async (t) => {
    const s = await open(t, driver);
    s.signal("page").set(3n);
    await s.wait(queryWriteDelay);
    await s.go("other");
    await s.wait(0);
    s.window.history.back();
    await s.wait(0);
    assert.deepEqual([s.address(), shown(s.doc), s.window.loads], ["/a?page=3", "0 false  3", []]);
  });

  test(`${driver}: a render that fails loads the address as a document`, async (t) => {
    const s = await open(t, driver);
    const warned = t.mock.method(console, "warn", () => {});
    s.state.fail = true;
    s.typed("q", "a");
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.window.loads], ["/a?q=a", [["reload", "https://site.test/a?q=a"]]]);
    assert.equal(warned.mock.callCount(), 1);
  });

  // What was typed while the render that fails was under way goes into the
  // address first: the document shows it.
  test(`${driver}: a failed render's document holds what was typed meanwhile`, async (t) => {
    const s = await open(t, driver);
    t.mock.method(console, "warn", () => {});
    s.state.hold = true;
    s.typed("q", "a");
    await s.wait(queryWriteDelay);
    s.typed("q", "abc");
    await settle();
    s.requests[0].respond(500, "text/plain", "failed");
    await s.wait(0);
    assert.deepEqual(s.window.loads, [["reload", "https://site.test/a?q=abc"]]);
  });

  test(`${driver}: a failed render of a field's write with a true leave guard keeps the page and asks nothing`, async (t) => {
    const s = await open(t, driver, { box: "layout" });
    t.mock.method(console, "warn", () => {});
    s.signals().get("1").set(true); // the layout's guard
    let asked = 0;
    s.window.confirm = () => (asked++, false);
    s.state.fail = true;
    s.type("a");
    await s.wait(queryWriteDelay);
    await s.wait(5000);
    assert.deepEqual([asked, s.window.loads, s.paths().length], [0, [], 1]);
  });

  test(`${driver}: a render that hangs loads the document at navigation's limit`, async (t) => {
    const s = await open(t, driver);
    t.mock.method(console, "warn", () => {});
    s.state.hold = true;
    s.signal("q").set("a");
    await s.wait(0);
    await s.wait(prepareLimit - 1);
    assert.deepEqual(s.window.loads, []);
    await s.wait(1);
    assert.equal(s.window.loads.length, 1);
  });

  test(`${driver}: a redirect answer to a render replaces the entry with its destination`, async (t) => {
    const s = await open(t, driver);
    s.state.redirect = "/login";
    const entries = s.entries();
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    await s.wait(0);
    assert.deepEqual([s.address(), s.entries(), s.window.loads], ["/login", entries, []]);
  });

  test(`${driver}: a page not shown in place writes the address alone, said once in development`, async (t) => {
    const s = await open(t, driver, { patterns: null, dev: true });
    const errors = t.mock.method(console, "error", () => {});
    for (const text of ["a", "ab"]) {
      s.signal("q").set(text);
      await s.wait(2000);
    }
    assert.deepEqual([s.address(), s.paths(), s.window.loads], ["/a?q=ab", [], []]);
    const said = errors.mock.calls.map((c) => c.arguments.join(" ")).filter((text) => text.includes("cannot be rendered again in place"));
    assert.equal(said.length, 1);
    assert.match(said[0], /the address only \(q\)/);
  });

  test(`${driver}: a write on a page that shows a flash renders it, without the flash`, async (t) => {
    const s = await open(t, driver, { first: "flash /a" });
    assert.notEqual(s.doc.getElementById("flash"), null);
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.paths(), s.doc.getElementById("flash"), shown(s.doc)], ["/a?q=a", ["/a?q=a"], null, "0 false a 1"]);
  });

  // Every order of the writes and the answers of a, "" and of a, ab, a: the
  // page always ends rendered for the written address, and an answer for
  // another address is never shown.
  for (const [texts, last] of [[["a", ""], ""], [["a", "ab", "a"], "a"]]) {
    const orders = (writes, answers, order = "") => (writes === 0 && answers === 0 ? [order] : [...(writes > 0 ? orders(writes - 1, answers + 1, `${order}w`) : []), ...(answers > 0 ? orders(writes, answers - 1, `${order}r`) : [])]);
    for (const order of orders(texts.length, 0)) {
      test(`${driver}: the writes ${JSON.stringify(texts)} and the answers in the order ${order} end at the written address`, async (t) => {
        const s = await open(t, driver);
        s.state.hold = true;
        const left = [...texts];
        const seen = [];
        s.doc.addEventListener("templstack:navigate", () => seen.push([s.address(), s.doc.getElementById("stDraft").textContent]));
        const answer = async () => {
          const r = s.requests.find((r) => !r.aborted && !r.answered);
          if (r === undefined) return;
          r.answered = true;
          answerPage(r, new URL(r.url).pathname + new URL(r.url).search);
          await settle();
        };
        for (const step of order) {
          if (step === "r") await answer();
          else {
            s.signal("q").set(left.shift());
            await s.wait(queryWriteGap);
          }
        }
        for (let i = 0; i < 3; i++) await answer();
        assert.deepEqual([s.address(), shown(s.doc)], [last === "" ? "/a" : `/a?q=${last}`, `0 false ${last} 1`]);
        for (const [address, text] of seen) assert.equal(address, text === "" ? "/a" : `/a?q=${text}`);
        assert.equal(s.doc.documentElement.getAttribute("data-templstack-pending"), null);
      });
    }
  }

  test(`${driver}: a load of the document stops the render under way`, async (t) => {
    const s = await open(t, driver);
    s.state.hold = true;
    s.typed("q", "a");
    await s.wait(queryWriteDelay);
    follow("/file", {});
    await settle();
    assert.equal(s.requests[0].aborted, true);
  });

  // Back to an entry that loads as a document: the page asked for is never
  // shown under its address.
  test(`${driver}: back to an entry that loads as a document stops the render under way`, async (t) => {
    const s = await open(t, driver, { patterns: ["/a"] });
    s.window.holdUnload = true;
    s.window.history.pushState({}, "", "/elsewhere");
    s.window.history.pushState({}, "", "/a?page=7");
    s.state.hold = true;
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    const [request] = s.requests;
    s.back();
    await settle();
    answerPage(request, "/a?q=a");
    await settle();
    assert.deepEqual([request.aborted, shown(s.doc)], [true, "0 false  1"]);
  });

  // -------------------------------------------------------------------------
  // Redirect answers

  test(`${driver}: a redirect to another address of the page is asked for once, written and rendered in its place`, async (t) => {
    const s = await open(t, driver, { box: "id" });
    s.state.redirect = (path) => (path === "/a?q=a%2B" ? "/a?q=a" : null);
    s.type("a+");
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.paths(), s.entries(), shown(s.doc), s.box().value], ["/a?q=a", ["/a?q=a%2B", "/a?q=a"], 1, "0 false a 1", "a"]);
    await s.wait(5000);
    assert.equal(s.paths().length, 2);
  });

  test(`${driver}: what was typed while a render was redirected stays`, async (t) => {
    const s = await open(t, driver, { box: "id" });
    s.state.hold = true;
    s.type("a+");
    await s.wait(queryWriteDelay);
    s.type("a+b");
    await settle();
    s.requests[0].respond(204, "", "", "", { "X-Templstack-Page": "build1", "X-Templstack-Redirect": "/a?q=a" });
    await settle();
    s.type("a+bc");
    await settle();
    answerPage(s.requests[1], "/a?q=a");
    await settle();
    assert.deepEqual([shown(s.doc), s.box().value, s.doc.activeElement === s.box()], ["0 false a 1", "a+bc", true]);
    s.state.hold = false;
    await s.wait(queryWriteGap);
    assert.deepEqual([s.address(), shown(s.doc)], ["/a?q=a%2Bbc", "0 false a+bc 1"]);
  });

  test(`${driver}: a redirect to another page fetches its destination once, so its flash shows`, async (t) => {
    const s = await open(t, driver);
    let fetched = 0;
    s.state.redirect = (path) => (path === "/a?q=a" ? "/login" : null);
    s.state.page = (path) => (path === "/login" ? (fetched++ === 0 ? "flash /login" : "/login") : path);
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    await s.wait(0);
    assert.deepEqual([s.address(), s.paths(), s.entries()], ["/login", ["/a?q=a", "/login"], 1]);
    assert.notEqual(s.doc.getElementById("flash"), null);
  });

  test(`${driver}: redirects that go in a circle end as a navigation to the last`, async (t) => {
    const s = await open(t, driver);
    t.mock.method(console, "warn", () => {});
    s.state.redirect = (path) => (path === "/a?q=a" ? "/a?q=b" : "/a?q=a");
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    await s.wait(0);
    assert.ok(s.paths().length <= 2 * (maxRedirects + 1), `${s.paths().length} requests`);
  });

  // -------------------------------------------------------------------------
  // A page that renders itself again and again

  const loop = async (s, turns) => {
    for (let i = 0; i < turns; i++) {
      s.typed("q", `${s.signal("q").value()}x`);
      await s.wait(queryWriteGap);
    }
  };

  test(`${driver}: a page that writes its render key after each render is rendered five times, then no more, said once`, async (t) => {
    const s = await open(t, driver);
    const errors = t.mock.method(console, "error", () => {});
    await loop(s, 9);
    assert.equal(s.paths().length, 5);
    assert.equal(s.address(), `/a?q=${"x".repeat(9)}`, "the address is written on");
    const said = errors.mock.calls.map((c) => c.arguments.join(" ")).filter((text) => text.includes("rendered no more"));
    assert.equal(said.length, 1);
    assert.match(said[0], /the page \/a writes its render key "q"/);
    // An event of a script is no act of the visitor; a key is, and the page
    // is rendered for what was written.
    s.doc.dispatchEvent({ type: "keydown", target: s.doc.body, isTrusted: false });
    await s.wait(0);
    assert.equal(s.paths().length, 5);
    s.doc.dispatchEvent({ type: "keydown", target: s.doc.body, isTrusted: true });
    await s.wait(0);
    assert.deepEqual([s.paths().length, shown(s.doc)], [6, `0 false ${"x".repeat(9)} 1`]);
  });

  test(`${driver}: a visitor who goes on typing never trips the brake, nor do writes far apart`, async (t) => {
    const s = await open(t, driver);
    for (let i = 0; i < 9; i++) {
      s.doc.dispatchEvent({ type: "keydown", target: s.doc.body, isTrusted: true });
      await loop(s, 1);
    }
    assert.equal(s.paths().length, 9);
    for (let i = 0; i < 9; i++) {
      await s.wait(3000);
      await loop(s, 1);
    }
    assert.equal(s.paths().length, 18);
  });

  test(`${driver}: a navigation starts the brake's count again`, async (t) => {
    const s = await open(t, driver);
    t.mock.method(console, "error", () => {});
    await loop(s, 7);
    assert.equal(s.paths().length, 5);
    await follow("/a?page=2", {});
    await s.wait(0);
    await loop(s, 1);
    assert.deepEqual([s.address(), shown(s.doc)], ["/a?page=2&q=x", "0 false x 2"]);
  });
}
