// Blocks: an if, a for or a switch of a template that the browser renders
// again when the state it reads changes (add-reactive-structure). The server
// writes the block's markup between <!--ts% TOKEN REF PAYLOAD--> and
// <!--/ts% TOKEN[ STATES]-->; REF is the block's function in the expression
// table, which gives the block's markup for its captures. The content is
// bound as the server wrote it, and an effect runs the function: when what
// it read changes, the new markup is morphed into the region and bound
// again, as a shard's answer is, with no request.

import { attributeList, get, localName, nextSibling, nodeType, ownerDocument, parentNode } from "./dom.js";
import { blockState, renderContext } from "./blockRender.js";
import { createOwner, isNotYet, untracked } from "./reactive.js";
import { parseRendered } from "./shardRequest.js";
import { between, rerender } from "./rerender.js";
import { bind, check, isIdentity, own, readsKept } from "./wire.js";
import { reportSkipped } from "./signalTable.js";

export const blockStart = "ts% ";
const elementNode = 1;
const htmlNamespace = "http://www.w3.org/1999/xhtml";
const foreign = { "http://www.w3.org/2000/svg": "svg", "http://www.w3.org/1998/Math/MathML": "math" };
const textNode = 3;
const commentNode = 8;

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
 * markup writes nodes for the development check without what the framework
 * owns, which differs between the server's markup and the browser's: marker
 * attributes and comments, and the framework's data-templstack attributes.
 */
const markup = (nodes) =>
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
          return `<${name}${attributes.join("")}>${markup(Array.from(get(n, "childNodes")))}</${name}>`;
        }
        case textNode:
          return n.data;
        case commentNode:
          return /^\/?ts[$!] /.test(n.data) ? "" : `<!--${n.data}-->`;
      }
      return "";
    })
    .join("");

/**
 * difference reports, once per block, where the browser's markup for the
 * values the server rendered differs from the server's: a block the browser
 * renders differently would change on its first render again. parent is the
 * node the block's nodes stand in.
 */
const difference = (server, html, doc, parent, label) => {
  const browser = markup(parseRendered(html, doc, parent));
  if (browser === server) return;
  let at = 0;
  while (server[at] === browser[at]) at++;
  console.error(`templstack: ${label}: the browser renders it differently from the server: ${JSON.stringify(server.slice(at, at + 80))} on the server, ${JSON.stringify(browser.slice(at, at + 80))} in the browser`);
};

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
    let content = createOwner(ctx.signals, ctx.owner);
    walk(nextSibling(start), end, { ...ctx, owner: content });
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
    /**
     * render runs the function with the identities of state to adopt, or
     * null; it returns the render context with the markup as b.html, or null
     * when the function threw (a Go panic): the region stays as it is. A
     * read of a resource still waiting (NotYet) stops it silently: the reads
     * made before it stay tracked, so its answer runs the block again.
     */
    const render = (ids) => {
      slots.begin(ids);
      const b = renderContext(ctx, slots);
      try {
        b.html = fn(...captures)(b);
      } catch (error) {
        if (!isNotYet(error)) console.error(`templstack: ${label} not rendered again`, error);
        return null;
      }
      slots.end();
      return b;
    };
    own(
      ctx,
      () => {
        const initial = first;
        first = false;
        // The first run adopts the server's state of the body, and changes
        // nothing: the server rendered these values. Unless it read a value
        // the server did not render (wire.js readsKept): then the server's
        // rows were for other values, and their state is made anew.
        let b = render(initial ? states : null);
        if (b !== null && initial && !readsKept(ctx)) {
          if (server !== null) untracked(() => difference(server, b.html, ctx.document ?? ownerDocument(start), parentNode(start), label));
          return;
        }
        if (b !== null && initial) b = render(null);
        if (b === null) return;
        untracked(() => {
          const doc = ctx.document ?? ownerDocument(start);
          repeatedReported = false;
          rerender({
            start,
            end,
            nodes: parseRendered(b.html, doc, parentNode(start)),
            fresh: () => parseRendered(b.html, doc, parentNode(start)),
            content,
            ctx,
            adopt: (owner) => (content = owner),
            label,
            options: { repeatedKey, keepReport, token: ctx.token },
            bind: (owner) => walk(nextSibling(start), end, { ...ctx, owner, live: b.live }),
          });
        });
      },
      label,
    );
  });
  return bound ? end : start;
};
