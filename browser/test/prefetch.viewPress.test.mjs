// A press's prefetch is taken by its click, whatever the gap between them
// (docs/navigation.md, "Prefetch"): the click sends no second request for
// the page, also when the page's leave handler calls a procedure, whose
// request forgets the pages fetched ahead. Chrome starts the leave handlers
// (a microtask of the navigate event) before it calls the navigation's
// handler, which takes the page (navigateApiFake.mjs checkpoint). Under
// the History driver, and for a page the browser renders: a press and its
// click in one turn, or while the view's module still loads, send one
// page data request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { link } from "./navigateApiFake.mjs";
import { pageHeader } from "./navigateHistoryFake.mjs";
import { answer, drivers, leaving, settle } from "./leaveFake.mjs";
import { settle as settleView, setup as setupView, text, viewRegion } from "./navigateViewFake.mjs";

const pages = (s) => s.requests.map((r) => new URL(r.url).pathname).filter((path) => path === "/b");
const press = (doc, el) => doc.dispatchEvent({ type: "pointerdown", target: el, button: 0, pointerType: "mouse" });

for (const [driver, setup, clickB] of drivers) {
  for (const held of [false, true]) {
    test(`${driver}: a press, then its click on a page whose leave handler calls a procedure: one request for the page${held ? ", unanswered at the click" : ""}`, async (t) => {
      let page;
      const s = await setup(t, { checkpoint: true, start: () => page.owner.dispose(), ...(held ? { answer: () => null } : {}) });
      page = leaving(s.doc);
      press(s.doc, driver === "api" ? link(s.doc, "toB") : s.doc.getElementById("to/b"));
      await settle();
      clickB(s);
      await settle();
      answer(page.calls[0]);
      await settle();
      if (held) {
        s.requests.find((r) => new URL(r.url).pathname === "/b").respond(200, "text/html", "/b", "", pageHeader);
        await settle();
      }
      assert.deepEqual([pages(s), s.doc.body.getAttribute("class")], [["/b"], "/b"]);
    });
  }
}

test("a press and its click in one turn on a page the browser renders: one page data request, rendered in the browser", async (t) => {
  const s = await setupView(t);
  press(s.doc, s.doc.getElementById("to/a"));
  s.click("to/a");
  await settleView();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["POST /a"], ["browser"], "a"]);
});

test("a press and its click while the view's module loads: one page data request once it loaded, rendered in the browser", async (t) => {
  const module = Promise.withResolvers();
  const s = await setupView(t, { loaded: false, module: module.promise });
  press(s.doc, s.doc.getElementById("to/b"));
  s.click("to/b");
  await settleView();
  assert.deepEqual(s.methods(), []);
  module.resolve(viewRegion);
  await settleView();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["POST /b"], ["browser"], "b"]);
});
