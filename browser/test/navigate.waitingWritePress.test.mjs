// A write that waits for a press (Lazy, Debounce; waitingWrites.js ripen) as the
// page is left meanwhile: made first, as the focused field's
// (navigate.waitingWrite.test.mjs, whose page this is). Both drivers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { leaveByPress } from "./fakePress.mjs";
import { open, saved } from "./navigate.waitingWriteFake.mjs";

for (const driver of ["history", "api"]) {
  for (const options of ["debounce:300", "lazy"]) {
    const waiting = async (t) => {
      const d = await open(t, driver, { options });
      await d.link("toAn");
      await d.answer();
      leaveByPress(d.s.doc, d.field(), "anx", d.s.doc.querySelector("h1"));
      await d.wait(0);
      assert.deepEqual([d.field().value, d.state().typed, saved], ["anx", "an", ["an"]], "the write waits");
      return d;
    };

    test(`${driver}, ${options}: back makes the write that waits for a press, once`, async (t) => {
      const d = await waiting(t);
      await d.go(-1);
      assert.deepEqual([saved, d.address(), d.field().value], [["an", "anx", ""], "/a", ""]);
      await d.wait(3000);
      assert.deepEqual([saved, d.address(), d.field().value], [["an", "anx", ""], "/a", ""], "no late write");
      assert.deepEqual(d.urls(), ["/a", "/a?q=an&page=2"]);
    });

    test(`${driver}, ${options}: a navigation in place makes the write that waits for a press, once`, async (t) => {
      const d = await waiting(t);
      await d.link("to/b");
      assert.deepEqual([saved, d.s.doc.querySelector("h1").textContent], [["an", "anx"], "/b"]);
      await d.wait(3000);
      assert.deepEqual([saved, d.address()], [["an", "anx"], "/b"]);
    });
  }
}
