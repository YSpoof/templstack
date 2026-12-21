// A prefetch a navigation took lives as long as that navigation waits for
// it (prefetch.js take): when the navigation ends without it (superseded,
// stopped) and its request never answers, the request is aborted and its
// slot is free again; while the navigation waits, the cache's lifetime does
// not abort it. A claimed prefetch released without a take gives its slot
// up at once: nothing can take it any more.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { clock } from "./taskEnd.mjs";
import { createPrefetch, observeLink, prefetchDelay, visibleDelay } from "../prefetch.js";
import { h, makeDocument } from "./fakeDom.mjs";
import { fakeObservers } from "./prefetchFake.mjs";

const site = "https://site.test";
const cacheLifetime = 30_000;

/**
 * prefetching makes the prefetch of a document with visible links to /p/0
 * and /p/1 and links without preload to /c and /d, whose requests never
 * answer and reject once aborted, as fetch does: requested lists the URLs
 * fetched ahead and aborted those whose signal aborted; answer(path, value)
 * answers path's request. declined marks the
 * rejection as a declined prefetch's, as a view's ahead does
 * (navigateView.js).
 */
const prefetching = async (t, { declined = false } = {}) => {
  clock(t);
  const io = fakeObservers();
  const visible = ["/p/0", "/p/1"].map((path) => h("a", { href: path, id: `v${path}`, "data-templstack-preload": "visible" }));
  const plain = ["/c", "/d"].map((path) => h("a", { href: path, id: `to${path}` }));
  const doc = makeDocument(h("html", {}, h("body", {}, ...visible, ...plain)));
  doc.defaultView = { navigator: {}, IntersectionObserver: io.Observer };
  const requested = [];
  const aborted = [];
  const answers = new Map(); // path -> the resolve of its request
  const prefetch = createPrefetch(doc, {
    active: Promise.resolve(),
    linkOf: (target) => (target?.localName === "a" ? { element: target, href: new URL(target.getAttribute("href"), site).href, preload: target.getAttribute("data-templstack-preload") } : null),
    prefetchable: () => true,
    fetchAhead: (url, signal) => {
      requested.push(url.pathname);
      const { promise, resolve, reject } = Promise.withResolvers();
      answers.set(url.pathname, resolve);
      signal.addEventListener("abort", () => {
        aborted.push(url.pathname);
        reject(declined ? Object.assign(new Error("given up"), { declined }) : signal.reason);
      });
      return promise;
    },
  });
  for (const link of visible) observeLink(link, { onDispose() {} });
  await settle(); // active: the links are watched
  const el = (id) => doc.getElementById(id);
  const press = (id) => doc.dispatchEvent({ type: "pointerdown", target: el(id), button: 0, pointerType: "mouse" });
  const hover = (id) => {
    doc.dispatchEvent({ type: "pointerover", target: el(id) });
    mock.timers.tick(prefetchDelay);
  };
  // Both visible links fetched ahead: every slot taken.
  const fillSlots = () => {
    io.show(...visible);
    mock.timers.tick(visibleDelay);
  };
  // A navigation to path takes its prefetch: { abort(), page }, the
  // navigation's abort and what its take gives; fetched lists the paths of
  // the navigations' own fetches.
  const fetched = [];
  const navigate = (path) => {
    const controller = new AbortController();
    const page = s.prefetch.take(new URL(`${site}${path}`), controller.signal, () => fetched.push(path));
    page.catch(() => {});
    return { abort: () => controller.abort(), page };
  };
  const answer = (path, value) => answers.get(path)(value);
  const s = { prefetch, press, hover, fillSlots, navigate, answer, requested, aborted, fetched };
  return s;
};

test("a taken prefetch that never answers is aborted when its navigation is superseded, and the waiting prefetch starts", async (t) => {
  const s = await prefetching(t);
  s.fillSlots();
  const navigation = s.navigate("/p/0");
  s.press("to/c"); // waits: a taken prefetch keeps its slot
  assert.deepEqual([s.requested, s.aborted], [["/p/0", "/p/1"], []]);
  navigation.abort();
  await settle();
  assert.deepEqual([s.requested, s.aborted], [["/p/0", "/p/1", "/c"], ["/p/0"]]);
});

test("once the navigations that took every slot ended, a hover still fetches", async (t) => {
  const s = await prefetching(t);
  s.press("to/c");
  s.press("to/d");
  const first = s.navigate("/c");
  const second = s.navigate("/d");
  first.abort(); // superseded
  second.abort(); // stopped
  await settle();
  s.hover("v/p/0");
  assert.deepEqual([s.requested, s.aborted], [["/c", "/d", "/p/0"], ["/c", "/d"]]);
});

test("a navigation that already ended takes nothing it would keep running", async (t) => {
  const s = await prefetching(t);
  s.press("to/c");
  const navigation = new AbortController();
  navigation.abort();
  s.prefetch.take(new URL(`${site}/c`), navigation.signal, () => s.fetched.push("/c")).catch(() => {});
  await settle();
  assert.deepEqual([s.aborted, s.fetched], [["/c"], []]);
});

test("a taken prefetch is not aborted at the cache's lifetime while its navigation waits", async (t) => {
  const s = await prefetching(t);
  s.press("to/c");
  const navigation = s.navigate("/c");
  mock.timers.tick(cacheLifetime + 1);
  await settle();
  assert.deepEqual(s.aborted, []);
  navigation.abort();
  await settle();
  assert.deepEqual(s.aborted, ["/c"]);
});

test("a claimed prefetch released after the cache's lifetime gives its slot up", async (t) => {
  const s = await prefetching(t);
  s.fillSlots();
  s.prefetch.claim(new URL(`${site}/p/0`));
  mock.timers.tick(cacheLifetime + 1);
  assert.deepEqual(s.aborted, ["/p/1"]); // nobody waits for it
  s.prefetch.release();
  await settle();
  assert.deepEqual(s.aborted, ["/p/1", "/p/0"]);
});

test("a taken prefetch given up as declined once its navigation ended is not fetched again", async (t) => {
  const s = await prefetching(t, { declined: true });
  s.press("to/c");
  const navigation = s.navigate("/c");
  navigation.abort();
  await settle();
  assert.deepEqual([s.requested, s.aborted, s.fetched], [["/c"], ["/c"], []]);
});

test("a navigation that ends aborts only the prefetch it took: the next navigation's stays", async (t) => {
  const s = await prefetching(t);
  s.press("to/c");
  s.press("to/d");
  const first = s.navigate("/c");
  s.navigate("/d"); // superseding it
  first.abort();
  await settle();
  assert.deepEqual([s.requested, s.aborted, s.fetched], [["/c", "/d"], ["/c"], []]);
});

test("a prefetch only claimed by a navigation that ended stays for the next one, which gets its answer", async (t) => {
  const s = await prefetching(t);
  s.press("to/c");
  s.prefetch.claim(new URL(`${site}/c`));
  const first = new AbortController();
  first.abort(); // ended before its take
  const second = s.navigate("/c");
  const answer = { page: "ahead" };
  s.answer("/c", answer);
  assert.equal(await second.page, answer);
  assert.deepEqual([s.requested, s.aborted, s.fetched], [["/c"], [], []]);
});

test("a claim released without a take is aborted at once: nothing can take it, and the waiting prefetch starts", async (t) => {
  const s = await prefetching(t);
  s.fillSlots();
  s.prefetch.claim(new URL(`${site}/p/0`));
  s.press("to/c"); // waits: a claimed prefetch keeps its slot
  s.prefetch.release();
  await settle();
  assert.deepEqual([s.requested, s.aborted], [["/p/0", "/p/1", "/c"], ["/p/0"]]);
});
