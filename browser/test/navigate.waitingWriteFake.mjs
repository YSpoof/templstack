// The fake of the waiting-write tests (navigate.waitingWrite*.test.mjs):
// the region fake's pages under either driver, /a being a list page: URL
// state q (text, "") and page (int, 1), read by the arguments of the shard
// app.list alone, so a change of them is state-only; a local state typed
// ("") behind a field bound with a waiting write (Debounce or Lazy); an
// effect on typed that records each value it sees (saved) and sets q and
// page 1 when it differs from q; an effect on q that sets typed; links to
// /a?q=an&page=2 (id toAn) and to /b?tab= (id toBTab: the layout's URL
// state tab written as its default, which a write of URL state leaves
// out). With query the field is bound to q directly. Fake clock
// (setTimeout); shard requests wait for the test (answer). pages(path) may
// answer a page request with a fakeFetch answer (a flashed page), or hold
// it with false; guard sets the layout's leave guard; goTo adds an effect
// on typed that calls ui.Go to it once typed ends in "x" (went).
import { comment, h, withToken } from "./fakeDom.mjs";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { layout, page, settle, setup as setupHistory, table } from "./navigateRegionFake.mjs";
import { reactive } from "./testStart.mjs";
import { follow } from "../expr.js";

export { settle };

export const saved = [];
// With goTo, an effect on typed navigates there (ui.Go) once typed ends in
// "x"; went records what each such navigation returned.
export const went = [];
const going = { to: null };
table.e9 = [
  [(s) => s.get(), "s"], // e9.0: a signal's value
  [
    (q, page) => (v) => {
      saved.push(v);
      if (v === q.get()) return;
      q.set(v);
      page.set(1n);
    },
    "ss",
  ], // e9.1: the effect on typed
  [(typed) => (v) => typed.set(v), "s"], // e9.2: the effect on q
  [
    () => (v) => {
      if (v.endsWith("x")) follow(going.to, {}).then((result) => went.push(result));
    },
    "",
  ], // e9.3: an effect on typed that navigates
];

const q = ["0:5", "t", "", ["q", "q", ""]];
const pageNumber = ["0:6", "i", "1", ["q", "page", "1"]];
const typed = ["0:7", "t", ""];
const shardToken = "SHARDTOKENSHARDTOKENSHARD2";

const effect = (compute, apply, computeCaptures, applyCaptures) => comment(`ts! ${compute} ${apply} ${JSON.stringify([computeCaptures, applyCaptures])}`);

/**
 * list returns the region nodes of /a: the field bound with options (to q
 * with query, else to typed), the effects, the signals as text and the
 * shard.
 */
const list = (options, query) => [
  ...(going.to === null ? [] : [effect("e9.0", "e9.3", [typed], [])]),
  h("input", { id: "field", "data-ts-model": `${JSON.stringify([query ? q : typed])} ${options}` }),
  effect("e9.0", "e9.1", [typed], [q, pageNumber]),
  effect("e9.0", "e9.2", [q], [typed]),
  h("p", { id: "q" }, ...reactive("e2.0", [q], "")),
  h("p", { id: "page" }, ...reactive("e2.0", [pageNumber], "1")),
  h("p", { id: "typed" }, ...reactive("e2.0", [typed], "")),
  comment(`ts# app.list 2 ${JSON.stringify([q, pageNumber])}`),
  h("span", { id: "list" }, "rendered"),
  comment("/ts#"),
  h("a", { href: "/a?q=an&page=2", id: "toAn" }),
  h("a", { href: "/b?tab=", id: "toBTab" }),
];

const shardPath = "/_templstack/shard/app.list";

/**
 * open shows /a under driver ("history" or "api") with the field bound with
 * options ("debounce:300", "lazy"), to q with query. It returns what a test
 * does and reads.
 */
export const open = async (t, driver, { options = "debounce:300", query = false, pages = () => undefined, guard = false, goTo = null } = {}) => {
  going.to = goTo;
  went.length = 0;
  t.mock.timers.enable({ apis: ["setTimeout"] });
  saved.length = 0;
  const extra = (path) => (path === "/a" ? { region: list(options, query) } : {});
  const s = driver === "history" ? await setupHistory(t, { holdShard: true, extra, guard, answer: pages }) : await openApi(t, extra, pages, guard);
  const { doc, window } = s;
  const entries = () => (driver === "history" ? window.history.entries : window.entries);
  const text = (id) => doc.getElementById(id)?.textContent ?? null;
  const shards = () => s.requests.filter((r) => new URL(String(r.url)).pathname === shardPath);
  const answered = new Set();
  /**
   * turn runs the 0 ms timers (a changed argument's request leaves in one)
   * and settles, three times: an answer may cause another.
   */
  const turn = async () => {
    for (let i = 0; i < 3; i++) {
      t.mock.timers.tick(0);
      await settle();
    }
  };
  return {
    s,
    entries,
    /** urls lists the entries' addresses as path and query. */
    urls: () => entries().map((e) => new URL(e.url).pathname + new URL(e.url).search),
    address: () => new URL(window.location.href).pathname + new URL(window.location.href).search,
    field: () => doc.getElementById("field"),
    /** state is the region's q, page and typed as shown, and the field's text. */
    state: () => ({ q: text("q"), page: text("page"), typed: text("typed"), field: doc.getElementById("field")?.value ?? null }),
    /** sent lists the shard's requests: q, page, and whether it was aborted. */
    sent: () => shards().map((r) => [r.body.args[0][2], r.body.args[1][2], r.aborted]),
    shown: () => text("list"),
    /** answer answers every shard request not answered or aborted yet. */
    answer: async () => {
      for (const r of shards()) {
        if (answered.has(r) || r.aborted) continue;
        answered.add(r);
        const html = `list ${r.body.args[0][2]} ${r.body.args[1][2]}`;
        doc.fragments.set(html, () => [withToken(h("span", { id: "list" }, html), shardToken)]);
        r.respond(200, "text/html", html, "", { "X-Templstack-Token": shardToken });
      }
      await turn();
    },
    /** pending lists the shard requests neither answered nor aborted. */
    pending: () => shards().filter((r) => !answered.has(r) && !r.aborted).length,
    link: async (id) => {
      if (driver === "history") s.click(id);
      else {
        const link = doc.getElementById(id);
        await window.go({ url: link.getAttribute("href"), sourceElement: link });
      }
      await turn();
    },
    /** type focuses the field and types text after what it shows. */
    type: async (more) => {
      const field = doc.getElementById("field");
      field.focus();
      field.typeInto(field.value + more, field.value.length + more.length);
      await turn();
    },
    /** go traverses by step; cancelable is the API driver's event's. */
    go: async (step, cancelable = false) => {
      if (driver === "history") window.history.go(step);
      else {
        const entry = window.entries[window.navigation.currentEntry.index + step];
        await window.go({ url: entry.url, navigationType: "traverse", key: entry.key, cancelable });
      }
      await turn();
    },
    wait: async (ms) => {
      t.mock.timers.tick(ms);
      await turn();
    },
  };
};

/**
 * openApi opens the region fake's /a under the Navigation API driver, bound
 * as the runtime's boot binds it (as navigate.flashed.test.mjs does).
 */
const openApi = async (t, extra, pages, guard) => {
  Object.assign(layout, { extra, guard });
  t.after(() => Object.assign(layout, { extra: null, guard: false }));
  const current = { owner: null };
  let s = null;
  s = await setupApi(t, {
    pageOf: page,
    path: "/a",
    answer: (r) => {
      const path = new URL(String(r.url)).pathname;
      if (path === shardPath) return undefined;
      return pages(path) ?? [200, "text/html", path];
    },
    boot: (doc) => {
      const token = doc.querySelector("script").getAttribute("data-templstack-token");
      current.owner = startRuntime(doc, table, { token, fetch: globalThis.fetch });
    },
    start: (body, token, refresh, region) => {
      if (region !== null) return startPageRegion(s.doc, region, token);
      current.owner.dispose();
      current.owner = startRuntime(body, table, { token });
    },
  });
  t.after(() => current.owner.dispose());
  s.window.confirmed = [];
  s.window.confirm = (message) => (s.window.confirmed.push(message), s.window.answer ?? true);
  return { ...s, current };
};
