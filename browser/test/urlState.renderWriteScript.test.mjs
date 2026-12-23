// Whose a move is, and what becomes of one that is not made
// (docs/urlstatewrites.md, "Writing a render key"; navigateMove.js, writer.js): a
// move to a value typed and not rendered yet is one; a handler that goes on
// after an await goes on with the visitor's move it made; any other write
// that is dropped says so; an event a script makes the browser fire is the
// visitor's only where they acted; and another entry of the page ends the
// move that was for the one before. Under both drivers
// (renderWriteRecord.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { follow } from "../expr.js";
import { queryWriteGap } from "../urlState.js";
import { h, on } from "./fakeDom.mjs";
import { settle, table } from "./navigateRegionFake.mjs";
import { openRecord, visit } from "./renderWriteRecord.mjs";

// e2.20: as e2.17, after a browser call.
table.e2[20] = [(page, q) => async (e, run) => {
  page.set(2n);
  await $.copyText(run, "x");
  q.set("z");
}, "ss"];

const one = ["/a", "1", "1"];
const answerPage = (request, path) => request.respond(200, "text/html", path, "", { "X-Templstack-Page": "build1" });
const calls = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/call/"));

/** defined gives navigator the member name for the test t. */
const defined = (t, name, value) => {
  const was = Object.getOwnPropertyDescriptor(globalThis.navigator, name);
  Object.defineProperty(globalThis.navigator, name, { configurable: true, value });
  t.after(() => (was === undefined ? delete globalThis.navigator[name] : Object.defineProperty(globalThis.navigator, name, was)));
};

for (const driver of ["history", "api"]) {
  const warnings = (t) => {
    const { mock } = t.mock.method(console, "warn", () => {});
    return () => mock.calls.map((c) => String(c.arguments[0])).filter((text) => text.includes("was dropped"));
  };

  // -------------------------------------------------------------------------
  // A value typed, whose render is held back

  const go = { nodes: () => [h("button", { id: "go", ...on("click", "e2.19", [["0:5"]]) })] };
  for (const answer of [true, false]) {
    test(`${driver}: a button that sets the text typed and not rendered ${answer ? "asks and renders it" : "asks; declined, all stays"}`, async (t) => {
      const s = await openRecord(t, driver, { page: go, answer });
      s.type("abc");
      await s.wait(queryWriteGap);
      assert.deepEqual([s.address(), s.paths(), s.asked], ["/a?q=abc", [], []]);
      await s.click("go");
      assert.deepEqual([s.asked, s.paths(), s.address(), s.at("stDraft").textContent, s.at("draft").value], [["Leave?"], answer ? ["/a?q=abc"] : [], "/a?q=abc", answer ? "abc" : "", answer ? "" : "typed"]);
    });
  }

  test(`${driver}: a write of the value the page was rendered for is nothing`, async (t) => {
    const s = await openRecord(t, driver);
    s.act(() => s.signal("page").set(1n));
    s.signal("page").set(1n);
    await s.wait(5000);
    assert.deepEqual([s.asked, s.now(), s.paths()], [[], one, []]);
  });

  // -------------------------------------------------------------------------
  // A handler that goes on

  test(`${driver}: what a handler sets after its call goes on with its move: one question, one leave, one page`, async (t) => {
    const s = await openRecord(t, driver, { page: { nodes: () => [h("button", { id: "two", ...on("click", "e2.17", [["0:4"], ["0:5"], "app.next"]) })] } });
    await s.click("two");
    assert.deepEqual([s.asked, s.paths()], [["Leave?"], []], "the page waits for the call");
    calls(s)[0].respond(200, "application/json", '["i","1"]');
    await s.wait(0);
    assert.deepEqual([s.asked, s.left, s.paths(), s.now(), s.signal("q").value()], [["Leave?"], [1], ["/a?q=z&page=2"], ["/a?q=z&page=2", "2", "2"], "z"]);
  });

  test(`${driver}: a page asked for already is asked for again with what the handler sets then`, async (t) => {
    const written = Promise.withResolvers();
    defined(t, "clipboard", { writeText: () => written.promise });
    const s = await openRecord(t, driver, { page: { nodes: () => [h("button", { id: "two", ...on("click", "e2.20", [["0:4"], ["0:5"]]) })] } });
    s.state.hold = true;
    await s.click("two");
    assert.deepEqual(s.paths(), ["/a?page=2"]);
    written.resolve();
    await s.wait(0);
    assert.deepEqual([s.requests[0].aborted, s.paths()], [true, ["/a?page=2", "/a?q=z&page=2"]]);
    answerPage(s.requests[1], "/a?q=z&page=2");
    await settle();
    assert.deepEqual([s.asked, s.left, s.now()], [["Leave?"], [1], ["/a?q=z&page=2", "2", "2"]]);
  });

  test(`${driver}: another write during the visitor's move is dropped and says so`, async (t) => {
    const s = await openRecord(t, driver, { dev: true });
    const said = warnings(t);
    s.state.hold = true;
    await s.click("stSetPage");
    s.signal("q").set("timer");
    await s.wait(0);
    assert.deepEqual([s.paths(), said().length], [["/a?page=2"], 1]);
    assert.match(said()[0], /a write of "q" that no event of the visitor's made was dropped: a move of the visitor's is under way/);
    answerPage(s.requests[0], "/a?page=2");
    await settle();
    assert.deepEqual(s.now(), ["/a?page=2", "2", "2"]);
  });

  test(`${driver}: a timer's write in the task of a click is not the click's`, async (t) => {
    const s = await openRecord(t, driver);
    visit(s.at("stSetPage"), "click");
    s.signal("q").set("timer");
    await s.wait(0);
    assert.deepEqual([s.asked, s.paths()], [["Leave?"], ["/a?page=2"]]);
  });

  // -------------------------------------------------------------------------
  // Events a script makes the browser fire

  for (const type of ["submit", "reset", "toggle", "beforetoggle", "copy", "cut", "paste"]) {
    const form = { nodes: () => [h("form", { id: "form", ...on(type, "e2.11", [["0:4"]]) })] };
    const fire = (s) => visit(s.at("form"), type);

    test(`${driver}: a ${type} without an act of the visitor's is a script's`, async (t) => {
      defined(t, "userActivation", { isActive: false });
      const s = await openRecord(t, driver, { page: form });
      fire(s);
      await s.wait(5000);
      assert.deepEqual([s.asked, s.now()], [[], one]);
    });

    test(`${driver}: a ${type} after one, or while the handler of one runs, is the visitor's`, async (t) => {
      defined(t, "userActivation", { isActive: true });
      const s = await openRecord(t, driver, { page: form, answer: false });
      fire(s);
      await s.wait(0);
      assert.equal(s.asked.length, 1);
      globalThis.navigator.userActivation.isActive = false;
      s.act(() => fire(s));
      await s.wait(0);
      assert.equal(s.asked.length, 2);
    });
  }

  // A script can focus a field or scroll a page at any time, also soon after
  // an act of the visitor's: no gesture, whatever the activation says.
  for (const type of ["focus", "blur", "scroll"]) {
    test(`${driver}: a ${type} is a script's, also after an act of the visitor's`, async (t) => {
      defined(t, "userActivation", { isActive: true });
      const s = await openRecord(t, driver, { dev: true, page: { nodes: () => [h("input", { id: "free", ...on(type, "e2.11", [["0:4"]]) })] } });
      const said = warnings(t);
      visit(s.at("free"), type);
      await s.wait(5000);
      assert.deepEqual([s.asked, s.now(), s.paths(), said().length], [[], one, [], 1]);
      assert.match(said()[0], /a write of "page" that no event of the visitor's made was dropped/);
    });
  }

  // -------------------------------------------------------------------------
  // A page that is replaced

  for (const [what, why, early] of [
    ["while a navigation is under way", "a navigation is under way", true],
    ["right before the next page is shown", "another page was shown before", false],
  ]) {
    test(`${driver}: a write made ${what} makes no move and says so once`, async (t) => {
      const s = await openRecord(t, driver, { dev: true, draft: "", guarded: false });
      const said = warnings(t);
      s.state.hold = true;
      const gone = follow("/b", {});
      await s.wait(0);
      for (let i = 0; i < 2; i++) {
        visit(s.at("stSetPage"), "click");
        if (early) await s.wait(0);
      }
      answerPage(s.requests[0], "/b");
      await settle();
      await gone;
      await s.wait(5000);
      assert.deepEqual([s.now(), s.paths(), said()], [["/b", "1", "1"], ["/b"], [`templstack: a write of "page" that an event of the visitor's made was dropped: ${why}`]]);
    });
  }

  // -------------------------------------------------------------------------
  // Another entry

  test(`${driver}: a link that changes a followed key alone ends the move under way`, async (t) => {
    const s = await openRecord(t, driver, { page: { nodes: () => [h("a", { id: "tabz", href: "/a?tab=z" })] } });
    s.state.hold = true;
    await s.click("stSetPage");
    const entries = s.entries();
    await s.go("tabz");
    await s.wait(0);
    assert.equal(s.requests[0].aborted, true);
    answerPage(s.requests[0], "/a?page=2");
    await s.wait(5000);
    assert.deepEqual([s.now(), s.signal("tab").value(), s.asked, s.paths(), s.entries() - entries, s.at("draft").value], [["/a?tab=z", "1", "1"], "z", ["Leave?"], ["/a?page=2"], 1, "typed"]);
    assert.equal(s.doc.documentElement.getAttribute("data-templstack-pending"), null);
  });

  for (const [what, enter] of [
    ["a fragment link", async (s) => {
      if (driver === "history") return s.window.followFragment("#x");
      const { intercepted } = await s.window.go({ url: "/a#x", hashChange: true });
      assert.equal(intercepted, false);
      s.window.history.pushState(null, "", "/a#x"); // as the browser commits it
    }],
    ["an entry of the application", async (s) => s.window.history.pushState({}, "", "/a#x")],
  ]) {
    test(`${driver}: ${what} during a move ends it: the new entry keeps its address`, async (t) => {
      const s = await openRecord(t, driver);
      s.state.hold = true;
      await s.click("stSetPage");
      await enter(s);
      await s.wait(0);
      assert.equal(s.requests[0].aborted, true);
      answerPage(s.requests[0], "/a?page=2");
      await s.wait(5000);
      assert.deepEqual([new URL(s.window.location.href).hash, s.now(), s.paths(), s.doc.documentElement.getAttribute("data-templstack-pending")], ["#x", one, ["/a?page=2"], null]);
    });
  }
}
