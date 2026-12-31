// The fakes of the live connection's tests (live.test.mjs,
// runtime.live.test.mjs): a page whose live requests go to a streamed fake
// and whose shard requests go to fakeFetch, with mock timers. The shard
// marker and the timers also serve the tests of a shard's timing and of
// streams.
import { mock } from "node:test";
import { settle } from "./taskEnd.mjs";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";

export const shard = (name, instance, words, payload, ...content) => [comment(`ts# ${[name, instance, ...words].join(" ")} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];
export const cards = (gen = 7, instance = "1") => shard("tool.cards", instance, [`live=${gen}`], [], h("p", {}, "cards"));

export const flush = async () => {
  for (let i = 0; i < 10; i++) await settle();
};

/**
 * withTimers mocks setTimeout, or apis, and Math.random (0 by default).
 */
export const withTimers = (t, random = 0, apis = ["setTimeout"]) => {
  mock.timers.enable({ apis });
  t.mock.method(Math, "random", () => random);
  t.after(() => mock.timers.reset());
};
/**
 * withClock is withTimers with a fake Date too, for waits measured by it.
 */
export const withClock = (t) => withTimers(t, 0, ["setTimeout", "Date"]);
export const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

/**
 * nextWait ticks until the page sends its next live request and returns
 * the wait.
 */
export const nextWait = async (page) => {
  const before = page.live.length;
  let waited = 0;
  while (page.live.length === before) {
    await tick(500);
    waited += 500;
  }
  return waited;
};

/**
 * console records the runtime's console calls for the rest of the test.
 */
export const consoleOf = (t) => {
  const calls = [];
  for (const level of ["error", "warn", "info"]) {
    const original = console[level];
    console[level] = (...args) => calls.push([level, args.join(" ")]);
    t.after(() => (console[level] = original));
  }
  return calls;
};

/**
 * livePage binds a document of nodes; live requests and updates of their
 * names go to streamed fakes, shard requests are answered at once with
 * "<p>new</p>". open shows the document in a window and returns it (a tab
 * of fakeTabs.mjs, or a window of its own).
 */
export const livePage = (nodes, { dev = false, visible = true, wrap = (f) => f, answer, table = {}, open = (doc) => withWindow(doc) } = {}) => {
  const live = streamFetch();
  const names = streamFetch();
  const net = fakeFetch(answer ?? (() => [200, "text/html", "<p>new</p>"]));
  const route = (url) => {
    if (String(url).endsWith("/_templstack/live")) return live;
    return String(url).endsWith("/_templstack/live/names") ? names : net;
  };
  const fetch = wrap((url, init) => route(url).fetch(url, init));
  const doc = makeDocument(h("html", {}, ...nodes));
  const view = open(doc);
  doc.visibilityState = visible ? "visible" : "hidden";
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const owner = start(doc, table, { fetch, loadFetch: fetch, dev });
  return { doc, view, owner, fetch, live: live.requests, names: names.requests, requests: net.requests, state: () => doc.documentElement.getAttribute("data-templstack-live") };
};

/** line is frame as a line of the live connection's answer. */
export const line = (frame) => `${JSON.stringify(frame)}\n`;

/**
 * connId is the id the fake server gives every connection.
 */
export const connId = "k3J9aZ_-0123456789abcd";

/**
 * openFrame returns the open frame that keeps the shards kept and the
 * events, with bound.
 */
export const openFrame = (kept, bound = 30_000, events = [], id = connId) => ["open", kept, events, bound, id];

/**
 * opened answers the live request with 200 and the open frame of kept.
 */
export const opened = async (request, kept, events = []) => {
  request.respond(200);
  request.send(line(openFrame(kept, 30_000, events)));
  await flush();
};

/**
 * swap shows nodes as the new body of page (livePage), bound as a refresh
 * of the page binds it (runtime.js boot): the old page released, the new
 * one started with bodyTable.
 */
export const swap = (page, nodes, bodyTable = {}) => {
  page.owner.dispose();
  const html = page.doc.documentElement;
  for (const node of [...html.childNodes]) html.removeChild(node);
  const body = h("body", {}, ...nodes);
  html.appendChild(body);
  page.owner = start(body, bodyTable, { fetch: page.fetch, loadFetch: page.fetch });
};

export const setVisibility = async (page, state) => {
  page.doc.visibilityState = state;
  page.doc.dispatch("visibilitychange");
  await flush();
};
