// A waiting write (Debounce, Lazy) of the focused field on a back or forward
// within the page, URL state alone, under both drivers: the write is made
// first, so the effects of the state left see what was typed (saved); the
// URL-state write those effects cause is dropped, so neither entry is
// written; then the entry reached is shown as it was. The field leaves no
// late write. The page (navigate.waitingWriteFake.mjs): /a with q and page,
// read by the shard app.list alone; typed behind the field; an effect on
// typed that sets q and page 1, one on q that sets typed.
//
// | sequence                             | shard requests (q, page)                  | final                        |
// |--------------------------------------|-------------------------------------------|------------------------------|
// | report: link ?q=an&page=2, "x", back | an 2, "" 1                                | /a, field "", saved anx once |
// | link, back, "x", forward             | an 2 (aborted), "" 1, an 2                | ?q=an&page=2, field "an"     |
// | field bound to q itself, "x", back   | an 2, "" 1                                | /a, field ""                 |
// | Lazy, "x", back                      | an 2, "" 1                                | /a, field ""                 |
import { test } from "node:test";
import assert from "node:assert/strict";
import { open, saved } from "./navigate.waitingWriteFake.mjs";

const empty = { q: "", page: "1", typed: "", field: "" };

/**
 * settled answers the shard's requests, outlasts every wait (the field's,
 * the address writer's) and answers what they sent.
 */
const settled = async (d) => {
  await d.answer();
  await d.wait(3000);
  await d.answer();
};

/** kept reports whether every entry is the one in before: none written. */
const kept = (d, before) => d.entries().length === before.length && d.entries().every((e, i) => e === before[i]);

for (const driver of ["history", "api"]) {
  // The application's report.
  for (const options of ["debounce:300", "lazy"]) {
    test(`${driver}, ${options}: back with typed text waiting shows the entry reached as it was; the typed text reaches the effects first`, async (t) => {
      const d = await open(t, driver, { options });
      await d.link("toAn");
      await d.answer();
      assert.deepEqual([d.address(), d.state(), d.shown()], ["/a?q=an&page=2", { q: "an", page: "2", typed: "an", field: "an" }, "list an 2"]);
      const before = [...d.entries()];
      await d.type("x");
      assert.deepEqual([d.field().value, d.state().typed, d.sent().length], ["anx", "an", 1], "the write waits");
      await d.go(-1);
      assert.deepEqual(saved, ["an", "anx", ""], "the effect saw the typed text once, then the entry's");
      assert.deepEqual([d.address(), d.state()], ["/a", empty]);
      await settled(d);
      // anx 1 no longer leaves: the entry's restore comes in the same task.
      assert.deepEqual(d.sent(), [
        ["an", "2", false],
        ["", "1", false],
      ]);
      assert.deepEqual([d.address(), d.state(), d.shown(), d.pending()], ["/a", empty, "list  1", 0]);
      assert.deepEqual(saved, ["an", "anx", ""], "no late write");
      assert.equal(kept(d, before), true, "neither entry written");
      assert.deepEqual(d.urls(), ["/a", "/a?q=an&page=2"]);
      if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
    });
  }

  test(`${driver}: forward with typed text waiting shows the entry reached as it was`, async (t) => {
    const d = await open(t, driver);
    await d.link("toAn");
    await d.go(-1);
    await d.answer();
    const before = [...d.entries()];
    await d.type("x");
    await d.go(1);
    assert.deepEqual(saved, ["an", "", "x", "an"]);
    await settled(d);
    // x 1 no longer leaves: the entry's restore comes in the same task.
    assert.deepEqual(d.sent(), [
      ["an", "2", true],
      ["", "1", false],
      ["an", "2", false],
    ]);
    assert.deepEqual([d.address(), d.state(), d.shown(), d.pending()], ["/a?q=an&page=2", { q: "an", page: "2", typed: "an", field: "an" }, "list an 2", 0]);
    assert.deepEqual(saved, ["an", "", "x", "an"], "no late write");
    assert.equal(kept(d, before), true, "neither entry written");
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });

  test(`${driver}: back with typed text waiting in a field bound to URL state itself`, async (t) => {
    const d = await open(t, driver, { query: true });
    await d.link("toAn");
    await d.answer();
    const before = [...d.entries()];
    await d.type("x");
    assert.deepEqual([d.field().value, d.state().q], ["anx", "an"]);
    await d.go(-1);
    assert.deepEqual(saved, ["an", "anx", ""]);
    await settled(d);
    // The effect on typed finds it equal to q: page stays.
    // anx 2 no longer leaves: the entry's restore comes in the same task.
    assert.deepEqual(d.sent(), [
      ["an", "2", false],
      ["", "1", false],
    ]);
    assert.deepEqual([d.address(), d.state(), d.shown(), d.pending()], ["/a", empty, "list  1", 0]);
    assert.equal(kept(d, before), true, "neither entry written");
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });
}
