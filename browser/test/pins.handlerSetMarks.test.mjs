// A handler's Set on a followed URL-state key re-marks the links once the
// address is written (urlState.js address writer, navigatePage.js
// urlState.writer): `page.Set(2)` makes ?page=2 current and ?page=1 not,
// under both drivers; the marks wait for the write's debounce.
import { test } from "node:test";
import assert from "node:assert/strict";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { start } from "./testStart.mjs";
import { bound, h, on } from "./fakeDom.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";

const key = [0, "i", "1", ["q", "page", "1"]];
const table = { a: [[(page) => String(page.get()), "s"]], e: [[(page) => () => page.set(2n), "s"], [(page) => () => page.set(1n), "s"]] };

const pager = (doc) => doc.querySelectorAll("a[aria-current]").map((a) => a.getAttribute("id")).filter((id) => /^p\d$/.test(id));

// declare binds page as URL state on the page on screen, with the pager's
// links and a button for each handler.
const declare = (s) => {
  s.doc.body.appendChild(h("p", bound("title", "a.0", [key])));
  for (const n of [1, 2]) s.doc.body.appendChild(h("a", { href: `/a?page=${n}`, id: `p${n}` }));
  s.doc.body.appendChild(h("button", { id: "two", ...on("click", "e.0", [key]) }));
  s.doc.body.appendChild(h("button", { id: "one", ...on("click", "e.1", [key]) }));
  start(s.doc.body, table);
};

for (const driver of ["history", "api"]) {
  test(`${driver}: a handler's Set of a followed key marks the links for the address once it is written`, async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const shown = (body, token) => start(body, {}, { token: token ?? "T" });
    const s = driver === "history" ? await setupHistory(t, "/a", { start: shown }) : await setupApi(t, { start: shown });
    declare(s);
    assert.deepEqual(pager(s.doc), ["p1"]);
    s.doc.getElementById("two").dispatch("click");
    await settle();
    assert.deepEqual(pager(s.doc), ["p1"], "not before the write");
    t.mock.timers.tick(queryWriteDelay);
    assert.equal(s.doc.defaultView.location.href, `${origin}/a?page=2`);
    assert.deepEqual(pager(s.doc), ["p2"]);
    s.doc.getElementById("one").dispatch("click");
    await settle();
    t.mock.timers.tick(queryWriteGap); // a second write waits for the gap since the first
    assert.equal(s.doc.defaultView.location.href, `${origin}/a`);
    assert.deepEqual(pager(s.doc), ["p1"]);
  });
}
