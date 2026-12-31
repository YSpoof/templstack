// The page of the tests of the "session gone" signal (sessionGone.test.mjs,
// sessionGone.news.test.mjs): followFake's, with the signal open.
import * as $ from "../expr.js";
import { openSessionGone } from "../sessionGone.js";
import { start as startPage } from "./followFake.mjs";
import { connId, flush, line } from "./liveFake.mjs";

export const gone = { "X-Templstack-Session": "gone" };
export const goneRefresh = { "X-Templstack-Session": "gone refresh" };
export const attribute = "data-templstack-session";
export const refused = (headers) => [401, "text/plain", "no", "", headers];
export const table = { a: [[(s) => s.get(), "s"]] };

const storage = () => {
  const kept = new Map();
  return { getItem: (key) => kept.get(key) ?? null, setItem: (key, value) => kept.set(key, String(value)) };
};

// signalled opens the signal on page: mark() is the attribute, refreshes()
// how often the page fetched itself again, went where it was taken.
export const signalled = (page) => {
  let refreshed = 0;
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {}, refresh: async () => refreshed++ });
  page.view.sessionStorage = storage();
  openSessionGone(page.doc, page.view);
  return Object.assign(page, {
    went,
    mark: () => page.doc.documentElement.getAttribute(attribute),
    refreshes: () => refreshed,
    // answerLive answers the live request with kept names and headers.
    answerLive: async (kept, headers = {}) => {
      page.live.at(-1).respond(200, "application/x-ndjson", headers);
      page.live.at(-1).send(line(["open", kept, [], 30_000, connId]));
      await flush();
    },
    restart: async () => {
      await page.lose();
      await page.again();
    },
  });
};

export const start = async (t, options) => signalled(await startPage(t, { table, ...options }));

export const seen = (page) => [page.mark(), page.refreshes()];
