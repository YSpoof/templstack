// Fakes of the resource tests (resource.js): the expressions translated code
// would hold for templates that read resources, a page whose signal table
// carries results (member r), and the answers of the resource endpoint. The
// generator does not write resource reads yet: the expressions are written
// here by hand, in the form internal/transpile is to give them.
import * as $ from "../expr.js";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { realEvents } from "./frameworkEventsFake.mjs";

/**
 * rowList writes a list of rows as the generator does (blockrows.go): the
 * list's comments around one row per item, keyed by key(item).
 */
const rowList = (b, items, key, row) => {
  let o = b.list();
  for (const item of items) {
    b.row(o.length, key(item));
    o += row(item);
    b.rowEnd(o.length);
  }
  return o + b.listEnd();
};

/** seen records what handlers read. */
export const seen = [];

/**
 * table holds the expressions: q is a captured resource, page a signal.
 */
export const table = {
  c: [
    [(q, page) => q.get(page.get()), ["q", "si"]], // c.0: { posts.Get(ctx, page.Get()) }
    [(q) => (q.pending() ? "busy" : "idle"), ["q"]], // c.1: posts.Pending()
    [(q) => q.failed(), ["q"]], // c.2: posts.Failed()
    [(q, id) => q.get(id), ["q", "i"]], // c.3: { price.Get(ctx, row.ID) }
    [(q, page) => async (e$, run$) => { seen.push((await q.fetch(run$, page.get()))); }, ["q", "si"]], // c.4: handler
    [(q) => () => { q.refresh(); }, ["q"]], // c.5: posts.Refresh() in a handler
    [(q, page) => q.get(page.get()) !== "", ["q", "si"]], // c.6: a class toggle
    [(d) => d.get(), ["st"]], // c.7: shows a derived value
    [(q, page) => `${q.get(page.get())}!`, ["q", "si"]], // c.8: the derived value's expression
    [(p) => async () => { await p.call(); }, ["p"]], // c.9: a procedure call
    [(d) => () => { seen.push(d.get()); }, ["st"]], // c.10: a handler that reads a derived value
    [(q) => q.get(), ["q"]], // c.11: { stats.Get(ctx) }
    [() => (v) => { seen.push(["applied", v]); }, []], // c.12: an effect's function
    [(page) => () => { page.set($.add(page.get(), 1n)); }, ["si"]], // c.13: next page
    [(p, q, page) => async (e$, run$) => { await p.call(); seen.push((await q.fetch(run$, page.get()))); }, ["p", "q", "si"]], // c.14: save, then read
    [(p, page) => async () => { await p.call(); page.set(2n); }, ["p", "si"]], // c.15: save, then page 2
    [(q, page) => q.get(page.get()) === "dirty", ["q", "si"]], // c.16: a leave guard's condition
    [(d) => (e$, run$) => { $.after(run$, 1, 100, () => { seen.push(d.get()); }); }, ["st"]], // c.17: ui.After reads a derived value
    // c.18: for _, p := range posts.Get(ctx, page.Get()) { <li>{ p }</li> }
    [(q, page) => (b) => q.get(page.get()).map((p) => `<li>${b.esc(p)}</li>`).join(""), ["q", "si"]],
    // c.19: for _, id := range ids.Get() { <li data-templstack-key={ id }>{ price.Get(ctx, id) }</li> }
    [(ids, q) => (b) => ids.get().map((id) => `<li data-templstack-key="${b.esc(id)}">${b.text("c.20", [q, id])}</li>`).join(""), ["s[t]", "q"]],
    [(q, id) => q.get(id), ["q", "t"]], // c.20: { price.Get(ctx, id) }
    // c.21: for _, p := range posts.Get(ctx, page.Get()) { <li data-templstack-key={ p.ID }>{ p.Title }<button on.Click(picked.Set(p.Title))></li> }, a list of rows
    [(q, page, picked) => (b) => rowList(b, q.get(page.get()), (p) => p.ID, (p) => `<li data-templstack-key="${b.esc(p.ID)}">${b.esc(p.Title)}<button${b.on("e", "click", "c.22", [picked, p])}>p</button></li>`), ["q", "si", "st"]],
    [(picked, p) => () => { picked.set(p.Title); }, ["st", "{ID:t,Title:t}"]], // c.22: the row's handler, capturing the row
    // c.23: c.19 as a list of rows
    [(ids, q) => (b) => rowList(b, ids.get(), (id) => id, (id) => `<li data-templstack-key="${b.esc(id)}">${b.text("c.20", [q, id])}</li>`), ["s[t]", "q"]],
    [(q, page) => () => { page.set($.add(page.get(), 1n)); q.refresh(); }, ["q", "si"]], // c.24: next page, then posts.Refresh()
    [(q, page) => () => { q.refresh(); page.set($.add(page.get(), 1n)); }, ["q", "si"]], // c.25: posts.Refresh(), then next page
  ],
};

/** posts is the resource most pages of these tests read. */
export const posts = "posts.list";

/** click presses the i-th button of the page p. */
export const click = (p, i = 0) => p.html.querySelectorAll("button")[i].dispatch("click");

/** calls returns the procedure calls the page p sent. */
export const calls = (p) => p.requests.filter((r) => String(r.url).includes("/_templstack/call/"));

/** page0 is the inline entry of signal 0, the page number, at value. */
export const page0 = (value = "1") => [0, "i", value];

/** item answers one set with a text result. */
export const item = (text) => ["t", text];

/**
 * resourcePage binds a document with the nodes build() gives and a signal
 * table of data, through a fake fetch (options.loadFetch too). It returns
 * the document, the owner, the requests to the resource endpoint, the
 * errors logged and the templstack:error events.
 */
export const resourcePage = (t, build, data = {}, { ignoreAbort = false, fetch: through = null } = {}) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const fake = fakeFetch(null, { ignoreAbort });
  const fetch = through === null ? fake.fetch : through(fake.fetch);
  const html = h("html", {}, h("body", {}, ...build()));
  const doc = realEvents(makeDocument(html, comment(`ts= ${JSON.stringify(data)}`)));
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  const resources = () => fake.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
  const texts = () => html.querySelectorAll("p").map((p) => p.textContent);
  return { doc, html, owner, errors, failures, requests: fake.requests, resources, texts };
};

/** text is a p element holding a reactive text of ref with payload. */
export const text = (ref, payload, shown) => h("p", {}, ...reactive(ref, payload, shown));

/** button is a button with a click handler of ref. */
export const button = (ref, payload) => h("button", on("click", ref, payload));

/** respond answers request with status 200 and items. */
export const respond = (request, ...items) => request.respond(200, "application/json", JSON.stringify(items));
