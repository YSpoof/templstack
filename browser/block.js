// Blocks: an if, a for or a switch of a template that the browser renders
// again when the state it reads changes (add-reactive-structure). The server
// writes the block's markup between <!--ts% TOKEN REF PAYLOAD--> and
// <!--/ts% TOKEN[ STATES]-->; REF is the block's function in the expression
// table, which gives the block's markup for its captures. The content is
// bound as the server wrote it, and an effect runs the function: when what
// it read changes, the new markup is morphed into the region and bound
// again, as a shard's answer is, with no request.

import { attributeList, commentNode, elementNode, get, htmlNamespace, localName, nextSibling, nodeType, ownerDocument, parentNode, textNode } from "./dom.js";
import { renderContext, segment } from "./blockRender.js";
import { blockState } from "./blockSlots.js";
import { createOwner, isNotYet, untracked } from "./reactive.js";
import { parseRendered } from "./shardRequest.js";
import { between, rerender } from "./rerender.js";
import { bind, isIdentity, lookup, own, readsKept } from "./wire.js";
import { check } from "./wireValues.js";
import { reportSkipped } from "./signalTable.js";
import { blockShown } from "./appEvents.js";
import { asRendered, attach, rowsInPlace, rowsRecord, updateRows } from "./blockRows.js";

export const blockStart = "ts% ";
const foreign = { "http://www.w3.org/2000/svg": "svg", "http://www.w3.org/1998/Math/MathML": "math" };

/**
 * blockEndOf returns the comment that closes the block opened by start, and
 * the identities of state it lists, or throws. Blocks nest only through
 * other regions; inner pairs are skipped all the same.
 */
const blockEndOf = (start, ctx) => {
  const open = `${blockStart}${ctx.token} `;
  const close = `/ts% ${ctx.token}`;
  let depth = 0;
  for (let n = nextSibling(start); n; n = nextSibling(n)) {
    if (nodeType(n) !== commentNode) continue;
    if (n.data.startsWith(open)) depth++;
    else if ((n.data === close || n.data.startsWith(`${close} `)) && depth-- === 0) {
      const states = n.data === close ? [] : JSON.parse(n.data.slice(close.length + 1));
      check(Array.isArray(states) && states.every(isIdentity), "malformed identities of state");
      return [n, states];
    }
  }
  throw new Error("no end comment");
};

/**
 * The framework's comments that markup leaves out: a block's check drops
 * its markers' comments only, so a nested block's or its rows' comments
 * missing on one side is a difference; a page view's check drops the blocks'
 * and rows' comments too, whose payloads differ in a view's render
 * (blockPage.js).
 */
const markerComments = /^\/?ts[$!] /;
export const pageComments = /^\/?ts([$!]|%r?) /;

/**
 * markup writes nodes for the development check without what the framework
 * owns, which differs between the server's markup and the browser's: marker
 * attributes, the comments that comments matches, and the framework's
 * data-templstack attributes.
 */
export const markup = (nodes, comments = markerComments) =>
  nodes
    .map((n) => {
      switch (nodeType(n)) {
        case elementNode: {
          const attributes = attributeList(n)
            .filter(({ name }) => !name.startsWith("data-ts-") && !name.startsWith("data-templstack"))
            .map(({ name, value }) => ` ${name}="${value}"`);
          // An element of another namespace is another element.
          const namespace = get(n, "namespaceURI") ?? htmlNamespace;
          const name = namespace === htmlNamespace ? localName(n) : `${foreign[namespace] ?? namespace}:${localName(n)}`;
          return `<${name}${attributes.join("")}>${markup(Array.from(get(n, "childNodes")), comments)}</${name}>`;
        }
        case textNode:
          return n.data;
        case commentNode:
          return comments.test(n.data) ? "" : `<!--${n.data}-->`;
      }
      return "";
    })
    .join("");

/**
 * difference reports, once per block, where the browser's markup for the
 * values the server rendered, parsed as nodes, differs from the server's: a
 * block the browser renders differently would change on its first render
 * again; comments as for markup. It returns whether they differ.
 */
export const difference = (server, nodes, label, comments = markerComments) => compareMarkup(server, markup(nodes, comments), label);

/**
 * compareMarkup reports, as difference does, where browser, the markup the
 * browser rendered, differs from server's. It returns whether they differ.
 */
export const compareMarkup = (server, browser, label) => {
  if (browser === server) return false;
  let at = 0;
  while (server[at] === browser[at]) at++;
  console.error(`templstack: ${label}: the browser renders it differently from the server: ${JSON.stringify(server.slice(at, at + 80))} on the server, ${JSON.stringify(browser.slice(at, at + 80))} in the browser`);
  return true;
};

/**
 * checkView runs the development check of the page's view (blockPage.js
 * checkPage) once its module is loaded, on demand: a page in production
 * never loads it. A module that fails to load is reported.
 */
export const checkView = (ctx, check, importView) =>
  import("./blockPage.js").then(
    ({ checkPage }) => checkPage(ctx, check, importView),
    (error) => console.error("templstack: the development check of the page's view is not available", error),
  );

/**
 * shownElements returns the elements a render of the block between start
 * and end showed anew, for templstack:content (appEvents.js blockShown):
 * the rows it added or changed, or the region's top-level elements alone
 * when the markup outside rows, or the whole region, was rendered: every
 * row is one of them or inside one. An untouched row is not listed: its
 * element, and what a script did to it, stay. The other choice would be the
 * region's top-level elements on every render: a script's setUp(root) would
 * then run over every row each time.
 */
const shownElements = (start, end, { outside, rows }) => (outside ? (between(start, end) ?? []).filter((n) => nodeType(n) === elementNode) : rows);

/**
 * bindBlock sets up the block that starts at the comment start; spec is its
 * "REF PAYLOAD". walk is the runtime's walk, which binds a region. It returns
 * the node the walk continues after: the end comment, since the content is
 * bound here. A malformed block is reported and its content is bound as
 * ordinary content.
 */
export const bindBlock = (start, spec, ctx, walk) => {
  let end, states;
  try {
    [end, states] = blockEndOf(start, ctx);
  } catch (error) {
    reportSkipped(`templstack: block ${spec.split(" ", 1)[0]} skipped`, error);
    return start;
  }
  let bound = false;
  bind(spec, ctx, (ref, fn, captures) => {
    bound = true;
    const label = `block ${ref}`;
    const [, types] = lookup(ref, ctx.table);
    // The generator refuses a block in SVG or MathML markup, which a parse
    // as HTML would move out of its namespace; one a component brings there
    // is bound as the server wrote it.
    // A foreignObject's children are HTML again.
    const parent = parentNode(start);
    const inside = localName(parent) === "foreignObject" ? undefined : foreign[get(parent, "namespaceURI")];
    if (inside !== undefined) {
      console.error(`templstack: ${label} is inside ${inside} markup; it is not rendered again`);
      walk(nextSibling(start), end, ctx);
      return;
    }
    // In development the server's markup is kept, before any binding marks
    // it, for the check of the first run.
    const server = ctx.dev ? markup(between(start, end)) : null;
    const parse = (html, parent = parentNode(start)) => parseRendered(html, ctx.document ?? ownerDocument(start), parent);
    // The record of the rows the region shows (blockRows.js), or null when
    // none does: the next render of the whole region makes one. Once the
    // parser moved a list's rows, the block renders whole, its rows not
    // split (flat), from then on.
    let flat = false;
    const moved = (found) => {
      if (found && ctx.dev && !flat) console.error(`templstack: ${label}: a loop's rows are not where its markup puts them (a <tr> needs a <tbody>) or inside Keep; the block renders whole`);
      flat ||= found;
      return found;
    };
    let content = createOwner(ctx.signals, ctx.owner);
    let record = rowsRecord(null, content);
    walk(nextSibling(start), end, { ...ctx, owner: record.outside, rows: record });
    if (moved(record.misplaced)) record = null;
    const slots = blockState(ctx);
    let first = true;
    // A repeated key is reported once per render, in development, without
    // the key: it is content.
    let repeatedReported = false;
    const repeatedKey = (parent) => {
      if (!ctx.dev || repeatedReported) return;
      repeatedReported = true;
      console.error(`templstack: ${label}: keys repeat among the children of a ${localName(parent)} element; they match by position`);
    };
    const keepReport = (message) => {
      if (ctx.dev) console.error(`templstack: ${label}: ${message}`);
    };
    const options = { repeatedKey, keepReport, token: ctx.token };
    /**
     * render runs the function with the identities of state to adopt, or
     * null; it returns the render context with the markup as b.html, or null
     * when the function threw (a Go panic): the region stays as it is. A
     * read of a resource still waiting (NotYet) stops it silently: the reads
     * made before it stay tracked, so its answer runs the block again.
     */
    const render = (ids) => {
      slots.begin(ids);
      const b = renderContext(ctx, slots, flat);
      try {
        b.html = fn(...captures)(b);
      } catch (error) {
        if (!isNotYet(error)) console.error(`templstack: ${label} not rendered again`, error);
        return null;
      }
      slots.end();
      segment(b);
      return b;
    };
    /**
     * whole shows the render b in the whole region, as a shard's answer is
     * shown (rerender.js), records its rows and returns whether it did so
     * (not when its flat render threw). A render whose rows the
     * parser moves is made again flat, before anything is bound: a row's
     * markers name its own live list, which the region's walk cannot reach.
     */
    const whole = (b) => {
      let nodes = parse(b.html);
      if (!flat && moved(!rowsInPlace(nodes, b, ctx.token))) {
        b = render(null);
        if (b === null) return false;
        nodes = parse(b.html);
      }
      repeatedReported = false;
      record = null;
      rerender({
        start,
        end,
        nodes,
        fresh: () => parse(b.html),
        content,
        ctx,
        adopt: (owner) => (content = owner),
        label,
        options,
        bind: (owner) => {
          const next = rowsRecord(b.lists, owner);
          walk(nextSibling(start), end, { ...ctx, owner: next.outside, live: b.live, rows: flat ? undefined : next });
          if (!flat && !moved(next.misplaced)) record = attach(next, b);
        },
      });
      return true;
    };
    // What the rows rendered one by one need (blockRows.js updateRows).
    const rows = { parse, walk, ctx, start, end, options };
    own(
      ctx,
      () => {
        const initial = first;
        first = false;
        // The first run adopts the server's state of the body, and changes
        // nothing: the server rendered these values. Unless it read a value
        // the server did not render (wire.js readsKept): then the server's
        // rows were for other values, and their state is made anew. Its rows
        // complete the record of the server's markup only when they are
        // what the server wrote: every signal it read, from its captures or
        // its state, still holds the value its declaration gave (a binding
        // before it may have set one), and the development check found no
        // difference. Else the next render is the whole region's, also
        // after a first run that waited for a resource or threw.
        let b = render(initial ? states : null);
        if (b === null && initial) record = null;
        if (b !== null && initial && !readsKept(ctx)) {
          const differs = server !== null && untracked(() => difference(server, parse(b.html), label));
          const read = [...captures.filter((_, i) => types[i].kind === "signal"), ...slots.signals()];
          record = record === null || differs || !untracked(() => asRendered(read)) ? null : attach(record, b);
          return;
        }
        if (b !== null && initial) {
          record = null;
          b = render(null);
        }
        if (b === null) return;
        untracked(() => {
          repeatedReported = false;
          let changes = null;
          try {
            if (record !== null) changes = updateRows(record, b, rows);
          } catch (error) {
            console.error(`templstack: ${label} could not be updated in place; its content is replaced`, error);
          }
          changes ??= { outside: whole(b), rows: [] };
          // A first run's render is part of the content just bound, which
          // the event of that moment lists (ready, navigate, shard, or the
          // block around).
          if (!initial) blockShown(shownElements(start, end, changes));
        });
      },
      label,
    );
  });
  return bound ? end : start;
};
