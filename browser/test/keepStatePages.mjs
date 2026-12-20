// The pages of the keepState tests (navigate.keepState*.test.mjs): a page
// region with URL state page and q, render keys, and three States: a
// counter (stCount, constant seed), an open bool (stOpen, constant seed)
// and a draft seeded from q (stDraft), with an effect on the counter and
// one on the draft; and stPeek, s := State(ctx, f(page.Peek())), page a
// render key by a statement's read elsewhere, bumped by stBump. As the server renders it (region, for the region fake's
// extra) and as its view renders it (keepView, the page Page(name) of the
// view fake's pattern /{}); page=5 adds a State under a condition before
// the others, which moves their identities. history and api show such a
// page under each driver.
import * as $ from "../expr.js";
import { untracked } from "../reactive.js";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { comment, h, on } from "./fakeDom.mjs";
import { back as apiBack, link, setup as setupApi } from "./navigateApiFake.mjs";
import { layout, log, page, setup as setupHistory, table } from "./navigateRegionFake.mjs";
import { reactive } from "./testStart.mjs";

table.e2[9] = [(s) => () => s.set(!s.get()), "s"]; // e2.9: a toggle
table.e2[10] = [(name) => (v) => log.push(`effect ${name} ${v}`), "t"]; // e2.10: an effect's apply
table.e2[11] = [(s) => () => s.set(2n), "s"]; // e2.11: page.Set(2)

/** links are the region's links, by id. */
const links = { p1: "/a?page=1", p2: "/a?page=2", p3: "/a?page=3", qe: "/a?q=e", q2: "/a?page=2&q=e", p5: "/a?page=5", p6: "/a?page=6", other: "/b?page=2" };

/**
 * region returns the region's nodes and table as the server renders path:
 * { region, layout } for the region fake's extra.
 */
export const region = (path) => {
  const url = new URL(path, "https://site.test");
  const page = url.searchParams.get("page") ?? "1";
  const q = url.searchParams.get("q") ?? "";
  const shift = page === "5" ? 1 : 0;
  const id = (n) => `0:${n + shift}`;
  const entries = [
    ...(shift ? [["0:1", "i", "0"]] : []),
    [id(1), "i", "0"],
    [id(2), "b", false],
    [id(3), "t", q],
    [id(4), "i", page, ["q", "page", "1", "render"]],
    [id(5), "t", q, ["q", "q", "", "render"]],
    [id(6), "i", String(Number(page) * 10)],
  ];
  const k = [...(shift ? [["0:1", "i", "a1b2c3d4:9", []]] : []), [id(1), "i", "a1b2c3d4:0", []], [id(2), "b", "a1b2c3d4:1", []], [id(3), "t", "a1b2c3d4:2", ["q"]], [id(6), "i", "a1b2c3d4:3", ["page"]]];
  return {
    region: [
      h("p", { id: "stCount" }, ...reactive("e2.0", [[id(1)]], "0")),
      h("button", { id: "stInc", ...on("click", "e2.1", [[id(1)]]) }),
      h("p", { id: "stOpen" }, ...reactive("e2.0", [[id(2)]], "false")),
      h("button", { id: "stToggle", ...on("click", "e2.9", [[id(2)]]) }),
      h("p", { id: "stDraft" }, ...reactive("e2.0", [[id(3)]], q)),
      h("p", { id: "stPage" }, ...reactive("e2.0", [[id(4)]], page)),
      h("p", { id: "stPeek" }, ...reactive("e2.0", [[id(6)]], String(Number(page) * 10))),
      h("button", { id: "stBump", ...on("click", "e2.1", [[id(6)]]) }),
      h("button", { id: "stSetPage", ...on("click", "e2.11", [[id(4)]]) }),
      comment(`ts! e2.8 e2.10 ${JSON.stringify([[[id(1)]], ["count"]])}`),
      comment(`ts! e2.8 e2.10 ${JSON.stringify([[[id(3)]], ["draft"]])}`),
      ...Object.entries(links).map(([key, href]) => h("a", { id: key, href })),
    ],
    layout: [comment(`ts= ${JSON.stringify({ s: entries, k })}`)],
  };
};

const text = (type) => [(s) => String(s.get()), [type]];
table.e31 = [
  text("si"), // e31.0: an int as text
  [(n) => () => n.set(n.get() + 1n), ["si"]], // e31.1: count up
  [(s) => () => s.set(!s.get()), ["sb"]], // e31.2: toggle
  [(s) => s.get(), ["si"]], // e31.3: the count's effect's value
  [(name) => (v) => log.push(`effect ${name} ${v}`), ["t"]], // e31.4: an effect's apply
  text("sb"), // e31.5: a bool as text
  text("st"), // e31.6: a text
  [(s) => s.get(), ["st"]], // e31.7: the draft's effect's value
];

/** viewLinks are the links of the view's page, by id: of its own path. */
const viewLinks = { p2: "?page=2", p3: "?page=3", qe: "?q=e", q2: "?page=2&q=e", p5: "?page=5", p6: "?page=6", other: "/d?page=2" };

/**
 * keepView is the page's view, in the form the generator emits it, for
 * the view fake's pattern /{}: its captures are the name and posts.list.
 */
export const keepView = {
  default: (() => {
    return [(c0) => (b) => {
      let o = "";
      const v_page = $.query(b, "page", "i", 1n, true);
      const v_q = $.query(b, "q", "t", "", true);
      if (untracked(() => v_page.value()) === 5n) $.seed(b.state("i", 0n), [], "a1b2c3d4:9");
      const v_count = $.seed(b.state("i", 0n), [], "a1b2c3d4:0");
      const v_open = $.seed(b.state("b", false), [], "a1b2c3d4:1");
      const v_draft = $.seed(b.state("t", untracked(() => v_q.value())), ["q"], "a1b2c3d4:2");
      const v_peek = $.seed(b.state("i", untracked(() => v_page.value()) * 10n), ["page"], "a1b2c3d4:3");
      o += "<p id=\"stCount\">" + b.text("e31.0", [v_count]) + "</p>";
      o += "<button id=\"stInc\"" + b.on("e", "click", "e31.1", [v_count]) + "></button>";
      o += "<p id=\"stOpen\">" + b.text("e31.5", [v_open]) + "</p>";
      o += "<button id=\"stToggle\"" + b.on("e", "click", "e31.2", [v_open]) + "></button>";
      o += "<p id=\"stDraft\">" + b.text("e31.6", [v_draft]) + "</p>";
      o += "<p id=\"stPage\">" + b.text("e31.0", [v_page]) + "</p>";
      o += "<p id=\"stPeek\">" + b.text("e31.0", [v_peek]) + "</p>";
      o += "<button id=\"stBump\"" + b.on("e", "click", "e31.1", [v_peek]) + "></button>";
      o += b.effect("e31.3", "e31.4", [v_count], ["count"]);
      o += b.effect("e31.7", "e31.4", [v_draft], ["draft"]);
      for (const [key, href] of Object.entries(viewLinks)) o += `<a id="${key}" href="${href.startsWith("/") ? href : `/${c0}${href}`}"></a>`;
      return o;
    }, ["t", "q"]];
  })(),
  handles: ["posts.list"],
  code: null,
  reads: (c0) => [[1, [c0]]],
};

/**
 * shown returns what the region shows: count, open, draft and page.
 */
export const shown = (doc) => ["stCount", "stOpen", "stDraft", "stPage"].map((id) => doc.getElementById(id)?.textContent ?? null).join(" ");

/** effects returns the effects' applies logged so far. */
export const effects = () => log.filter((line) => line.startsWith("effect "));

const answer = (url) => [200, "text/html", url.pathname + url.search];

/**
 * history shows /a of the region fake in development mode, with the
 * region's extra nodes of extra, under the History driver: { doc, window,
 * go(id), back(), forward() }. keepState is what the page's script element
 * says (the region fake's layout.keepState): on for the feature's tests,
 * off as every released server.
 */
export const history = async (t, extra, keepState = true) => {
  const s = await setupHistory(t, { dev: true, extra, keepState, answer: (path, r) => answer(new URL(r.url)) });
  return { doc: s.doc, window: s.window, requests: s.requests, go: (id) => s.click(id), back: () => s.window.history.back(), forward: () => s.window.history.forward() };
};

/** api shows /a the same way under the Navigation API driver. */
export const api = async (t, extra, keepState = true) => {
  log.length = 0;
  Object.assign(layout, { dev: true, extra, keepState });
  t.after(() => Object.assign(layout, { dev: false, extra: null, keepState: false }));
  const current = { owner: null };
  const s = await setupApi(t, {
    pageOf: page,
    answer: (r) => answer(new URL(r.url)),
    boot: (doc) => {
      const token = doc.querySelector("script").getAttribute("data-templstack-token");
      current.owner = startRuntime(doc, table, { token, fetch: globalThis.fetch });
    },
    start: (body, token, refresh, placed) => {
      if (placed !== null) return startPageRegion(s.doc, placed, token);
      current.owner.dispose();
      current.owner = startRuntime(body, table, { token });
    },
  });
  t.after(() => current.owner.dispose());
  const traverse = (way) => {
    const { committed, finished } = s.window.navigation[way]();
    committed.catch(() => {});
    finished.catch(() => {});
  };
  return { doc: s.doc, window: s.window, requests: s.requests, go: (id) => s.window.go({ url: link(s.doc, id).getAttribute("href"), sourceElement: link(s.doc, id) }), back: () => apiBack(s.window), forward: () => traverse("forward") };
};
