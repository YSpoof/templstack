// A navigation's claim on what was fetched ahead (prefetch.js claim), with
// the press rule and the address forms: a claimed prefetch keeps its slot
// when a press needs one; once the claim is released without a take, a
// press makes room by aborting it, as any visible prefetch. A claim finds a
// prefetch kept under the form of the address the server answers
// (addressOf), and the navigation's take of that form gets it, also after a
// forgetting.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { clock } from "./taskEnd.mjs";
import { createPrefetch, forgetPages, observeLink, visibleDelay } from "../prefetch.js";
import { h, makeDocument } from "./fakeDom.mjs";
import { fakeObservers } from "./prefetchFake.mjs";

const site = "https://site.test";

/**
 * prefetching makes the prefetch of a document with visible links to /p/0
 * and /p/1, links without preload to /c and /d, and addressOf: answers
 * holds each request's answer (undefined: it never answers); requested lists
 * the URLs fetched ahead and aborted those whose signal aborted.
 */
const prefetching = async (t, { addressOf, answers = {} } = {}) => {
  clock(t);
  const io = fakeObservers();
  const visible = ["/p/0", "/p/1"].map((path) => h("a", { href: path, id: `v${path}`, "data-templstack-preload": "visible" }));
  const plain = ["/c", "/d"].map((path) => h("a", { href: path, id: `to${path}` }));
  const doc = makeDocument(h("html", {}, h("body", {}, ...visible, ...plain)));
  doc.defaultView = { navigator: {}, IntersectionObserver: io.Observer };
  const requested = [];
  const aborted = [];
  const prefetch = createPrefetch(doc, {
    active: Promise.resolve(),
    linkOf: (target) => (target?.localName === "a" ? { element: target, href: new URL(target.getAttribute("href"), site).href, preload: target.getAttribute("data-templstack-preload") } : null),
    prefetchable: () => true,
    addressOf,
    fetchAhead: (url, signal) => {
      requested.push(url.pathname);
      signal.addEventListener("abort", () => aborted.push(url.pathname));
      const answer = answers[url.pathname];
      return answer === undefined ? Promise.withResolvers().promise : Promise.resolve(answer);
    },
  });
  for (const link of visible) observeLink(link, { onDispose() {} });
  await settle(); // active: the links are watched
  const el = (id) => doc.getElementById(id);
  const press = (id) => doc.dispatchEvent({ type: "pointerdown", target: el(id), button: 0, pointerType: "mouse" });
  // Both visible links fetched ahead: every slot taken.
  const fillSlots = () => {
    io.show(...visible);
    mock.timers.tick(visibleDelay);
  };
  return { doc, prefetch, press, fillSlots, requested, aborted };
};

test("a press does not take the slot of a prefetch a navigation claimed", async (t) => {
  const s = await prefetching(t);
  s.fillSlots();
  s.prefetch.claim(new URL(`${site}/p/0`));
  s.press("to/c");
  assert.deepEqual([s.requested, s.aborted], [["/p/0", "/p/1"], []]);
});

test("a press makes room by aborting a prefetch whose claim was released without a take", async (t) => {
  const s = await prefetching(t);
  s.fillSlots();
  s.prefetch.claim(new URL(`${site}/p/0`));
  s.prefetch.release();
  s.press("to/d");
  assert.deepEqual([s.requested, s.aborted], [["/p/0", "/p/1", "/d"], ["/p/0"]]);
});

test("a claim finds the prefetch kept under the address the server answers; its take gets it after a forgetting and keeps its slot", async (t) => {
  const answer = { page: "ahead" };
  const s = await prefetching(t, { addressOf: (url) => (url.pathname === "/c" ? new URL(`${site}/c/`) : url), answers: { "/c/": answer } });
  s.press("to/c");
  assert.deepEqual(s.requested, ["/c/"]);
  s.prefetch.claim(new URL(`${site}/c`));
  forgetPages(s.doc);
  const fetched = [];
  const own = (url) => (fetched.push(url.pathname), Promise.resolve({ page: "own" }));
  assert.equal(await s.prefetch.take(new URL(`${site}/c/`), null, own), answer);
  assert.deepEqual(fetched, []);
});
