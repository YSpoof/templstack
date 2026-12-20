// The window in which a back or forward ignores a navigation the effects of
// the state left start (navigatePage.js typedFirst) ends with the flush of
// the focused field's waiting write. An effect that awaits anything first
// and then calls ui.Go is past it: its navigation takes over, the back is
// dropped. Accepted: the page shown and the address agree, on the Go's
// destination, and the waiting write of the state left is not written to
// the entry the back reached. Both drivers; the page of
// navigate.waitingWriteFake.mjs, whose effect that navigates is replaced by
// one that awaits first (navigate.waitingWriteGo.test.mjs: one that does
// not).
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow } from "../expr.js";
import { table } from "./navigateRegionFake.mjs";
import { open, went } from "./navigate.waitingWriteFake.mjs";

for (const driver of ["history", "api"]) {
  test(`${driver}: back while an effect of the typed text awaits, then calls ui.Go: the Go's page is shown at its address, the entry reached is not written`, async (t) => {
    const navigates = table.e9[3];
    table.e9[3] = [
      () => async (v) => {
        if (!v.endsWith("x")) return;
        await null; // anything awaited, even what is settled already
        went.push(await follow("/b", {}));
      },
      "",
    ];
    t.after(() => (table.e9[3] = navigates));
    const d = await open(t, driver, { goTo: "/b" });
    await d.link("toAn");
    await d.answer();
    await d.type("x");
    await d.go(-1);
    await d.answer();
    await d.wait(3000);
    await d.answer();
    assert.deepEqual(went, [undefined], "the Go is started");
    assert.deepEqual([d.address(), d.s.doc.querySelector("h1").textContent], ["/b", "/b"]);
    assert.deepEqual(d.urls(), ["/a", "/b"], "the entry the back reached keeps its address");
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });
}
