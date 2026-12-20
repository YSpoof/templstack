// While a back or forward makes the focused field's waiting write, the
// traversal wins: a navigation the effects of the state left start (ui.Go)
// is not started (it returns false), no address write of the state left
// reaches the entry reached, and the entry reached is shown. A second back
// by the visitor while the first makes the write ends on the entry it
// reaches. Both drivers; the page of navigate.waitingWriteFake.mjs, with an
// effect on typed that calls ui.Go once typed ends in "x".
//
// | ui.Go to                     | final                                      |
// |------------------------------|--------------------------------------------|
// | /b, another page             | /a, field "", no entry written, Go: false  |
// | /a?q=zz, URL state alone     | /a, field "", no entry written, Go: false  |
// | none; back twice at once     | /a, field "", saved x once                 |
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow } from "../expr.js";
import { open, saved, settle, went } from "./navigate.waitingWriteFake.mjs";

const empty = { q: "", page: "1", typed: "", field: "" };
const kept = (d, before) => d.entries().length === before.length && d.entries().every((e, i) => e === before[i]);

for (const driver of ["history", "api"]) {
  for (const goTo of ["/b", "/a?q=zz"]) {
    test(`${driver}: back while an effect of the typed text calls ui.Go to ${goTo}: the Go is not started; the entry reached is shown`, async (t) => {
      const d = await open(t, driver, { goTo });
      await d.link("toAn");
      await d.answer();
      const before = [...d.entries()];
      await d.type("x");
      await d.go(-1);
      await d.answer();
      await d.wait(3000);
      assert.deepEqual([went, saved], [[false], ["an", "anx", ""]]);
      assert.deepEqual([d.address(), d.state(), d.s.doc.querySelector("h1").textContent], ["/a", empty, "/a"]);
      assert.deepEqual([d.urls(), kept(d, before)], [["/a", "/a?q=an&page=2"], true]);
      if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
    });
  }

  test(`${driver}: a second back while the first makes the waiting write: the entry it reaches is shown`, async (t) => {
    const d = await open(t, driver);
    await d.link("toAn");
    await follow("/a?q=b&page=3", {});
    await settle();
    await d.answer();
    const before = [...d.entries()];
    await d.type("x");
    if (driver === "history") {
      d.s.window.history.go(-1);
      d.s.window.history.go(-1);
    } else {
      const [first, second] = d.entries();
      const one = d.s.window.go({ url: second.url, navigationType: "traverse", key: second.key, cancelable: false });
      const two = d.s.window.go({ url: first.url, navigationType: "traverse", key: first.key, cancelable: false });
      await Promise.all([one, two]);
    }
    await settle();
    await d.answer();
    await d.wait(3000);
    await d.answer();
    assert.deepEqual([d.address(), d.state(), d.shown(), d.pending()], ["/a", empty, "list  1", 0]);
    assert.equal(saved.filter((v) => v === "bx").length, 1, "the typed text seen once");
    assert.deepEqual([d.urls(), kept(d, before)], [["/a", "/a?q=an&page=2", "/a?q=b&page=3"], true]);
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });
}
