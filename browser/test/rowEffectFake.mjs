// The page of the tests of an Effect in a row of a block's list
// (runtime.rowEffect*.test.mjs): a list of two rows, each with an Effect.
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { flush, shard } from "./frameworkEventsFake.mjs";

const rowType = "{Base:i,ID:t}";
/** row is a row of the page's list. */
export const row = (ID, Base) => ({ Base, ID });
/** data is the row p as a marker carries it. */
const data = (p) => ({ Base: String(p.Base), ID: p.ID });

/** sum is the value the rows' Effects watch, unless a test gives another. */
const sum = (p, picks) => p.Base + picks.get();

/**
 * table is the page's table; its Effects add ROW:VALUE to calls, then give
 * then(p, picks, { shown, search, v, run }), search the procedure app.search.
 * With beside, each row has a second Effect, which watches beside(p), adds
 * ROW+:VALUE and then gives besideThen(p, { run }). Rows not keyed match by
 * their place. With whole, a row of Base 3 comes with a second list, so that
 * the block renders its whole region again. search is the type of
 * app.search: "p", or "q" for a resource of that name.
 */
const table = (calls, watched, then, beside, besideThen, keyed, whole, search) => ({
  a: [
    // a.0: keyed rows, each with a State shown, an Effect that sets it to
    // Base + picks, and radio buttons bound to it.
    [
      (rows, picks, search) => (b) => {
        let o = b.list();
        for (const [i, p] of rows.get().entries()) {
          b.row(o.length, keyed ? p.ID : String(i));
          const shown = b.state("t", "2");
          o += `<li${keyed ? ` data-templstack-key="${b.esc(p.ID)}"` : ""}>${b.effect("a.1", "a.2", [p, picks], [p, picks, shown, search])}${beside === null ? "" : b.effect("a.4", "a.5", [p], [p])}`;
          for (const v of ["1", "2", "3", "4"]) o += `<input type="radio" name="${b.esc(p.ID)}"${b.bind("group", shown, v, "")}>`;
          o += `${b.text("a.3", [shown])}</li>`;
          b.rowEnd(o.length);
        }
        o += b.listEnd();
        return whole && rows.get().some((p) => p.Base === 3n) ? o + b.list() + b.listEnd() : o;
      },
      [`s[${rowType}]`, "si", search],
    ],
    [watched, [rowType, "si"]],
    [
      (p, picks, shown, search) => (v, run) => {
        calls.push(`${p.ID}${p.Base}:${v}`);
        shown.set(String(v));
        return then(p, picks, { shown, search, v, run });
      },
      [rowType, "si", "st", search],
    ],
    [(shown) => shown.get(), ["st"]],
    [beside, [rowType]],
    [
      (p) => (v, run) => {
        calls.push(`${p.ID}${p.Base}+:${v}`);
        return besideThen(p, { run });
      },
      [rowType],
    ],
  ],
});

/**
 * network is a fake fetch that ignores aborts of calls: sent are the
 * requests but the streams', requests the calls and resource reads among
 * them, streams the reads of streams (fakeStream.mjs).
 */
const network = () => {
  const { fetch: send, requests: sent } = fakeFetch(null, { ignoreAbort: true });
  const { fetch: read, requests: streams } = streamFetch();
  const requests = [];
  const fetch = (url, init) => {
    if (String(url).includes("/_templstack/stream/")) return read(url, init);
    const answer = send(url, init);
    if (/\/_templstack\/(call|resource)\//.test(String(url))) requests.push(sent.at(-1));
    return answer;
  };
  return { fetch, sent, requests, streams };
};

/**
 * panels is a page with a block that shows one of two panels, by tab (1 or
 * 2), each with the same component: an Effect that watches n and gives
 * then(PANEL, { search, v, run }). With rendered, the browser rendered the
 * first panel. With inRow, the panels stand in the one keyed row of a list.
 */
export const panels = async (t, rendered, then, { inRow = false } = {}) => {
  const errors = captureErrors(t);
  const [tab, n] = [[1, "i", "1"], [2, "i", "0"]];
  const note = (b, name, n, search) => `${b.effect("c.1", "c.2", [n], [name, search])}<b>${name}</b>`;
  const table = {
    c: [
      [
        (tab, n, search) => (b) => {
          const shown = () => note(b, tab.get() === 1n ? "a" : "b", n, search);
          if (!inRow) return `<section>${shown()}</section>`;
          let o = b.list();
          b.row(o.length, "k");
          o += `<section data-templstack-key="k">${shown()}</section>`;
          b.rowEnd(o.length);
          return o + b.listEnd();
        },
        ["si", "si", "p"],
      ],
      [(n) => n.get(), ["si"]],
      [(name, search) => (v, run) => then(name, { search, v, run }), ["t", "p"]],
    ],
  };
  const section = h("section", inRow ? { "data-templstack-key": "k" } : {}, comment(`ts! c.1 c.2 ${JSON.stringify([[n], ["a", "app.search"]])}`), h("b", {}, "a"));
  const doc = makeDocument(h("html", {}, h("body", {}, comment(`ts% c.0 ${JSON.stringify([tab, n, "app.search"])}`), ...(inRow ? [comment(`ts%r ${testToken} `), section, comment(`/ts%r ${testToken}`)] : [section]), comment("/ts%"))));
  parsing(doc);
  const { fetch, requests, streams } = network();
  const owner = start(doc, table, { fetch });
  const signals = { tab: owner.signals.get("1"), n: owner.signals.get("2") };
  for (const at of rendered ? [2n, 1n] : []) {
    signals.tab.set(at);
    await settle();
  }
  assert.deepEqual([section.textContent, errors], ["a", []]);
  return { ...signals, errors, requests, streams, section };
};

/**
 * page is a page with the rows a and b, both of Base 2, and picks 0, whose
 * State starts at 2. With rendered, the block has rendered every row once in
 * the browser, so that the rows' Effects are younger than the block's. With
 * sharded, the list is a shard's content, which replace() has the server
 * render anew. requests are the calls of app.search, streams its reads as a
 * stream (fakeStream.mjs). With resource, app.search is a resource, and
 * requests are its reads.
 */
export const page = async (t, rendered, { watched = sum, then = () => {}, beside = null, besideThen = () => {}, keyed = true, whole = false, sharded = false, resource = false } = {}) => {
  const errors = captureErrors(t);
  const calls = [];
  const rows = [row("a", 2n), row("b", 2n)];
  const json = [1, `[${rowType}]`, rows.map(data)];
  const picks = [2, "i", "0"];
  const content = () => {
    const nodes = rows.map((p, i) => {
      const shown = [3 + i, "t", "2"];
      const radios = ["1", "2", "3", "4"].map((v) => h("input", { type: "radio", name: p.ID, value: v, ...(v === "2" ? { checked: "" } : {}), "data-ts-model": JSON.stringify([shown, v]) }));
      return h("li", keyed ? { "data-templstack-key": p.ID } : {}, comment(`ts! a.1 a.2 ${JSON.stringify([[data(p), picks], [data(p), picks, shown, "app.search"]])}`), ...(beside === null ? [] : [comment(`ts! a.4 a.5 ${JSON.stringify([[data(p)], [data(p)]])}`)]), ...radios, comment(`ts$ a.3 ${JSON.stringify([shown])}`), "2", comment("/ts$"));
    });
    return h("ul", {}, comment(`ts% a.0 ${JSON.stringify([json, picks, "app.search"])}`), comment(`ts%r ${testToken} `), ...nodes, comment(`/ts%r ${testToken}`), comment("/ts% [3,4]"));
  };
  const list = content();
  const doc = makeDocument(h("html", {}, h("body", {}, ...(sharded ? shard("app.list", "9", [[8, "t", ""]], list) : [list]))));
  parsing(doc);
  const parsed = doc.fragments;
  doc.fragments = { get: (html) => (html === "<again>" ? () => [content(), h("hr")] : parsed.get(html)) };
  const { fetch, sent, requests, streams } = network();
  const owner = start(doc, table(calls, watched, then, beside, besideThen, keyed, whole, resource ? "q" : "p"), { fetch });
  const signals = { rows: owner.signals.get("1"), picks: owner.signals.get("2") };
  if (rendered) {
    signals.rows.set([row("a", 1n), row("b", 1n)]);
    await settle();
    signals.rows.set(rows);
    await settle();
  }
  assert.deepEqual(errors, []);
  assert.deepEqual(calls, []);
  /** shown is what each row shows: its text, and the value of its checked button. */
  const shown = () => list.querySelectorAll("li").map((li) => `${li.textContent}/${li.querySelectorAll("input").filter((el) => el.checked).map((el) => el.value)}`);
  assert.deepEqual(shown(), ["2/2", "2/2"]);
  /** answer answers the request i, a call of app.search, with text. */
  const answer = async (i, text) => {
    requests[i].respond(200, "application/json", JSON.stringify(["t", text]));
    await settle();
  };
  const replace = async () => {
    owner.signals.get("8").set("again");
    await flush();
    sent.at(-1).respond(200, "text/html; charset=utf-8", "<again>");
    await flush();
    assert.ok(doc.querySelector("hr"), "the shard shows its answer");
  };
  return { ...signals, owner, calls, errors, shown, requests, answer, streams, replace };
};

/**
 * drawn is a page with a block that shows a list of one keyed row, whose
 * content is draw(at), at the value of the signal at, 0 at the start. A
 * content is a list of: "$", a reactive text; another string, a plain text;
 * { note, at, refs, old }, an Effect whose value is the name note with the
 * signal n, old one without a path; and { el, key, holds }, an element. Two Effects with the same refs
 * ("d.1 d.2" by default) are of one component; at is the scopes its call
 * names, as the generator writes them (blockRender.js enter), one of its own
 * per note by default. An Effect's call adds its value to calls and gives
 * then(NOTE, { search, v, run }). With rendered, the browser rendered the row
 * before. More options: old, the Effects have no paths, as in a block
 * generated before they had them; still, the Effects do not capture at, so
 * that the row's data stays; unattached, the block's first run throws, so that
 * the server's row has no render to pair with; whole(at), the block has a
 * second list, so that a change of it renders the whole region again; bare,
 * the content stands in an element outside rows, with no list;
 * twice(at), a second row has the same key; tag(at), the row's element;
 * server, what the server's row holds where it differs from the block's
 * first render, draw(0).
 */
export const drawn = async (t, rendered, draw, { then = () => {}, old = false, still = false, unattached = false, whole = () => false, bare = false, twice = () => false, tag = () => "li", server = draw(0) } = {}) => {
  const errors = captureErrors(t);
  const calls = [];
  const [at, n] = [[1, "i", "0"], [2, "i", "0"]];
  const watched = [(note, n) => `${note}${n.get()}`, ["t", "si"]];
  const apply = [
    (note, search, at) => (v, run) => {
      calls.push(v);
      return then(note, { search, v, run });
    },
    ["t", "p", "i"],
  ];
  const refsOf = (item) => item.refs ?? "d.1 d.2";
  const attributes = ({ key }) => (key === undefined ? {} : { "data-templstack-key": key });
  /** scoped is what write writes inside the scopes names. */
  const scoped = (b, names, write) => {
    for (const name of names) b.enter(name);
    const o = write();
    for (const _ of names) b.leave();
    return o;
  };
  const effect = (b, item, n, search, at) => {
    const o = b.effect(...refsOf(item).split(" "), [item.note, n], [item.note, search, at], true);
    if (old || item.old) (b.lists.at(-1)?.at(-1) ?? b).live.at(-1).path = undefined;
    return o;
  };
  const content = (b, items, n, search, at) =>
    items
      .map((item) => {
        if (item === "$") return b.text("d.3", [n]);
        if (typeof item === "string") return b.plain(item);
        if (item.note !== undefined) return scoped(b, item.at ?? [`c-${item.note}`], () => effect(b, item, n, search, still ? 0n : at));
        const attrs = Object.entries(attributes(item)).map(([name, value]) => ` ${name}="${value}"`);
        return `<${item.el}${attrs.join("")}>${content(b, item.holds ?? [], n, search, at)}</${item.el}>`;
      })
      .join("");
  let failing = unattached;
  const table = {
    d: [
      [
        (at, n, search) => (b) => {
          const now = Number(at.get());
          if (failing) {
            failing = false;
            throw new Error("the first run fails");
          }
          if (bare) return `<section>${content(b, draw(now), n, search, at.get())}</section>`;
          const list = scoped(b, ["l0"], () => {
            let o = b.list();
            for (const _ of twice(now) ? [0, 1] : [0]) {
              b.row(o.length, "k");
              o += `<${tag(now)} data-templstack-key="k">${content(b, draw(now), n, search, at.get())}</${tag(now)}>`;
              b.rowEnd(o.length);
            }
            return o + b.listEnd();
          });
          return whole(now) ? list + b.list() + b.listEnd() : list;
        },
        ["si", "si", "p"],
      ],
      watched,
      apply,
      [(n) => n.get(), ["si"]],
      watched,
      apply,
    ],
  };
  const served = (items) =>
    items.flatMap((item) => {
      if (item === "$") return [comment(`ts$ d.3 ${JSON.stringify([n])}`), "0", comment("/ts$")];
      if (typeof item === "string") return [item];
      if (item.note !== undefined) return [comment(`ts! ${refsOf(item)} ${JSON.stringify([[item.note, n], [item.note, "app.search", "0"]])}`)];
      return [h(item.el, attributes(item), ...served(item.holds ?? []))];
    });
  const rows = [comment(`ts%r ${testToken} `), h(tag(0), { "data-templstack-key": "k" }, ...served(server)), comment(`/ts%r ${testToken}`)];
  const list = h("ul", {}, comment(`ts% d.0 ${JSON.stringify([at, n, "app.search"])}`), ...(bare ? [h("section", {}, ...served(draw(0)))] : rows), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, list)));
  parsing(doc);
  const { fetch, requests, streams } = network();
  const owner = start(doc, table, { fetch });
  if (unattached) assert.match(String(errors.splice(0)), /the first run fails/);
  const signals = { at: owner.signals.get("1"), n: owner.signals.get("2") };
  for (const other of rendered ? [1n, 0n] : []) {
    signals.at.set(other);
    await settle();
  }
  assert.deepEqual([errors, calls], [[], []]);
  /** answer answers every request sent so far that is not answered. */
  let answered = 0;
  const answer = async () => {
    while (answered < requests.length) requests[answered++].respond(200, "application/json", '["t","x"]');
    await settle();
  };
  return { ...signals, calls, errors, streams, answer };
};

/** kinds are the two ways a row is bound before a test: [title, rendered]. */
export const kinds = [["bound from the server's markup", false], ["bound from the block's render", true]];
