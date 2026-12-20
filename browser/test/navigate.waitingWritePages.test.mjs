// A waiting write (Debounce) of the focused field on a back or forward to
// another page, from a flashed page, and refused by the leave guard; a link
// for comparison. Both drivers unless said. The page is the one of
// navigate.waitingWrite.test.mjs (navigate.waitingWriteFake.mjs).
//
// | sequence                                 | saved  | final                                        |
// |------------------------------------------|--------|----------------------------------------------|
// | /b, back, "x", forward to /b             | x      | /b shown, no entry written                   |
// | /b?tab=, back, "x", forward to /b?tab=   | x      | /b?tab= kept, not written as /b              |
// | /a flashed (a redirect), "x", back to /a | x      | /a fetched, field "", no entry written       |
// | api: /b, back, "x", forward refused      | x      | /a stays; its write lands after its delay:   |
// |                                          |        | address /a?q=x, the entry of the page shown  |
// | link ?q=an&page=2, "x", link to /b       | an anx | /b shown, no address written (made at begin) |
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow } from "../expr.js";
import { open, saved } from "./navigate.waitingWriteFake.mjs";

const empty = { q: "", page: "1", typed: "", field: "" };
const heading = (d) => d.s.doc.querySelector("h1").textContent;
const kept = (d, before) => before.every((e, i) => d.entries()[i] === e);
const pagesSent = (d) => d.s.requests.map((r) => new URL(String(r.url)).pathname).filter((path) => !path.startsWith("/_templstack/"));

for (const driver of ["history", "api"]) {
  test(`${driver}: forward to another page with typed text waiting: the page left's effect sees it once; nothing is written`, async (t) => {
    const d = await open(t, driver);
    await d.link("to/b");
    await d.go(-1);
    assert.equal(heading(d), "/a");
    const before = [...d.entries()];
    await d.type("x");
    await d.go(1);
    assert.deepEqual([saved, heading(d), d.address()], [["x"], "/b", "/b"]);
    await d.answer();
    await d.wait(3000);
    // x 1 no longer leaves: the page is released in the same task.
    assert.deepEqual([d.sent(), pagesSent(d), saved], [[], ["/b", "/a", "/b"], ["x"]]);
    assert.deepEqual([d.address(), d.urls(), kept(d, before)], ["/b", ["/a", "/b"], true]);
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });

  // The address writer would write /b?tab= as /b: nothing may be written.
  test(`${driver}: forward to another page's entry with its URL state written out: the entry keeps its address`, async (t) => {
    const d = await open(t, driver);
    await d.link("toBTab");
    await d.go(-1);
    await d.type("x");
    await d.go(1);
    await d.wait(3000);
    assert.deepEqual([saved, heading(d), d.urls()], [["x"], "/b", ["/a", "/b?tab="]]);
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });

  test(`${driver}: back from a flashed page with typed text waiting: fetched, shown as it was; nothing is written`, async (t) => {
    let flash = false;
    const pages = (path) => {
      if (!flash) return undefined;
      flash = false;
      return [200, "text/html", `flash ${path}`];
    };
    const d = await open(t, driver, { pages });
    flash = true;
    await follow("/a", { redirect: true });
    await d.answer();
    assert.notEqual(d.s.doc.getElementById("flash"), null, "the flashed page");
    assert.deepEqual(d.urls(), ["/a", "/a"]);
    const before = [...d.entries()];
    await d.type("x");
    await d.go(-1);
    assert.deepEqual([saved, d.s.doc.getElementById("flash")], [["x"], null]);
    await d.answer();
    await d.wait(3000);
    // x 1 no longer leaves: the page is released in the same task.
    assert.deepEqual([d.sent(), pagesSent(d)], [[], ["/a", "/a"]]);
    assert.deepEqual([d.address(), d.state(), saved, kept(d, before)], ["/a", empty, ["x"], true]);
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });

  // Yesterday's rule, unchanged: a link makes the write when it begins.
  test(`${driver}: a link with typed text waiting: the effects see it before the page leaves; nothing is written`, async (t) => {
    const d = await open(t, driver);
    await d.link("toAn");
    await d.answer();
    await d.type("x");
    await d.link("to/b");
    assert.deepEqual([saved, heading(d)], [["an", "anx"], "/b"]);
    await d.wait(3000);
    // The History driver writes the scroll position into the entry left.
    assert.deepEqual([d.address(), d.urls(), [...saved]], ["/b", ["/a", "/a?q=an&page=2", "/b"], ["an", "anx"]]);
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });
}

// Only the Navigation API lets a back or forward be refused.
test("api: a forward the leave guard refuses keeps the page and its waiting write, which lands after its delay", async (t) => {
  const d = await open(t, "api", { guard: true });
  await d.link("to/b");
  await d.go(-1);
  await d.type("x");
  d.s.window.answer = false;
  await d.go(1, true);
  assert.deepEqual([d.s.window.confirmed, heading(d), d.address(), d.state(), saved], [["Leave the layout?"], "/a", "/a", { ...empty, field: "x" }, []]);
  await d.wait(300);
  assert.deepEqual([d.state(), saved], [{ q: "x", page: "1", typed: "x", field: "x" }, ["x"]]);
  await d.wait(3000);
  assert.deepEqual([d.address(), d.urls()], ["/a?q=x", ["/a?q=x", "/b"]]);
});
