// A navigation's claim on what was fetched ahead for it (prefetch.js
// claim): a prefetch it claimed keeps its slot and its time while the
// navigation may take it; once the claim is released without a take (leave
// work first, the navigation's end), the 30-second stall rule applies to it
// again, so it gives its slot up.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock } from "./taskEnd.mjs";
import { createPrefetch } from "../prefetch.js";
import { h, makeDocument } from "./fakeDom.mjs";
import { settle as settleView, setup as setupView, text, viewRegion } from "./navigateViewFake.mjs";

/**
 * prefetching makes the prefetch of a document whose one link goes to
 * /p: a press fetches it ahead with a request that never answers; aborted
 * lists the requests whose signal aborted.
 */
const prefetching = () => {
  const link = h("a", { href: "/p" });
  const doc = makeDocument(h("html", {}, h("body", {}, link)));
  doc.defaultView = { navigator: {} };
  const aborted = [];
  const prefetch = createPrefetch(doc, {
    active: Promise.withResolvers().promise,
    linkOf: (target) => (target === link ? { element: link, href: "https://site.test/p", preload: null } : null),
    prefetchable: () => true,
    fetchAhead: (url, signal) => {
      signal.addEventListener("abort", () => aborted.push(url.pathname));
      return Promise.withResolvers().promise;
    },
  });
  const press = () => doc.dispatchEvent({ type: "pointerdown", target: link, button: 0, pointerType: "mouse" });
  return { prefetch, press, aborted };
};

test("a prefetch claimed by a navigation is not given up after 30 seconds", (t) => {
  clock(t);
  const { prefetch, press, aborted } = prefetching();
  press();
  prefetch.claim(new URL("https://site.test/p"));
  mock.timers.tick(30_001);
  assert.deepEqual(aborted, []);
});

test("a claim released without a take gives the prefetch back to the stall rule: given up after 30 seconds", (t) => {
  clock(t);
  const { prefetch, press, aborted } = prefetching();
  press();
  prefetch.claim(new URL("https://site.test/p"));
  prefetch.release();
  mock.timers.tick(30_001);
  assert.deepEqual(aborted, ["/p"]);
});

// A prefetch of a page the browser renders waits for its view's module:
// given up meanwhile (30 seconds without an answer), it ends at once,
// declined, and sends nothing once the module loads; the click then sends
// its own page data request.
test("a prefetch given up while its view's module loads ends at once and sends nothing: the click sends its own request", async (t) => {
  const held = Promise.withResolvers();
  const s = await setupView(t, { loaded: false, module: held.promise });
  clock(t);
  s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById("to/b"), button: 0, pointerType: "mouse" });
  await settleView();
  mock.timers.tick(30_001);
  await settleView();
  held.resolve(viewRegion);
  await settleView();
  assert.deepEqual(s.methods(), [], "nothing sent ahead");
  s.click("to/b");
  await settleView();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["POST /b"], ["browser"], "b"]);
});
