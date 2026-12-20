// A write of URL state whose replaceState throws (a browser past its quota
// of calls, a SecurityError) leaves the address as it was, and so the page
// the drivers think is on screen: a render key written in vain does not
// make the next back a navigation to another page. Both drivers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { queryWriteDelay } from "../urlState.js";

// declare binds on the page on screen page (URL state, an int) and sort (a
// render key, text), and a link to /a?page=2 (id p2); it returns sort's
// signal.
const declare = (s, current) => {
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "page", "1"]]])));
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[1, "t", "", ["q", "sort", "", "render"]]])));
  s.doc.body.appendChild(h("a", { href: "/a?page=2", id: "p2" }));
  current.owner = start(s.doc.body, { a: [[(v) => v.get(), "s"]] });
  return current.owner.signals.get("1");
};

const starts = (current) => ({
  start: (body, token) => {
    current.owner?.dispose();
    current.owner = start(body, {}, { token: token ?? "T" });
  },
});

const drivers = {
  history: async (t) => {
    const current = { owner: null };
    const s = await setupHistory(t, "/a", starts(current));
    const sort = declare(s, current);
    return {
      s,
      sort,
      click: async (id) => s.click(id),
      back: () => s.history.back(),
      fail: (on) => (s.window.failReplace = on),
    };
  },
  api: async (t) => {
    const current = { owner: null };
    const s = await setupApi(t, starts(current));
    const sort = declare(s, current);
    const original = s.window.history.replaceState;
    return {
      s,
      sort,
      click: (id) => {
        const link = s.doc.getElementById(id);
        s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
        return s.window.go({ url: link.getAttribute("href"), sourceElement: link });
      },
      back: () => s.window.navigation.back(),
      fail: (on) => {
        s.window.history.replaceState = on
          ? () => {
              throw new DOMException("too many calls", "SecurityError");
            }
          : original;
      },
    };
  },
};

for (const [driver, open] of Object.entries(drivers)) {
  test(`${driver}: a write of a render key that the browser refused leaves the page on screen the same: back over URL state fetches nothing`, async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    t.mock.method(console, "warn", () => {}); // the refused write is reported
    const d = await open(t);
    await d.click("p2");
    await settle();
    assert.equal(d.s.window.location.href, `${origin}/a?page=2`);
    d.fail(true);
    d.sort.set("x");
    await settle();
    t.mock.timers.tick(queryWriteDelay);
    await settle();
    d.fail(false);
    assert.equal(d.s.window.location.href, `${origin}/a?page=2`, "the address stays");
    const before = d.s.requests.length;
    d.back();
    await settle();
    assert.deepEqual([d.s.window.location.href, d.s.requests.length], [`${origin}/a`, before]);
  });
}
