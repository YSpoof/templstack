// Comment markers: whether a comment is a marker of this page, and the
// reactive text between two of them, <!--ts$ REF PAYLOAD-->TEXT<!--/ts$-->;
// split from runtime.js, whose walk meets them.

import { text } from "./expr.js";
import { call, commentNode, insertBefore, nextSibling, nodeType, ownerDocument, parentNode, removeChild, textNode } from "./dom.js";
import { bind, own, readsKept } from "./wire.js";
import { between } from "./rerender.js";

export const textStart = "ts$ ";
const textEnd = "/ts$";

/**
 * commentMarker returns what follows prefix and the page's token in a
 * comment marker, or null when the comment is not a marker of this page.
 * Data can place comments (some sanitizers keep them), so a comment without
 * the token is ignored, silently but in development. ctx.token is null when
 * the page has no valid token: then no marker counts.
 */
export const commentMarker = (node, prefix, ctx) => {
  const rest = node.data.slice(prefix.length);
  if (ctx.token !== null && rest.startsWith(`${ctx.token} `)) return rest.slice(ctx.token.length + 1);
  const doc = ownerDocument(node);
  if (ctx.dev && !reportedDocuments.has(doc)) {
    reportedDocuments.add(doc);
    console.error("templstack: a comment marker without the page's token ignored");
  }
  return null;
};
const reportedDocuments = new WeakSet();

/**
 * isEnd reports whether node is the end comment of a region opened with
 * end's prefix: with a token it carries the token too, so a forged end
 * comment cannot move where a region ends.
 */
export const isEnd = (node, end, ctx) => {
  return nodeType(node) === commentNode && ctx.token !== null && node.data === `${end} ${ctx.token}`;
};

/**
 * isStart reports, without reporting anything, whether node opens a region
 * with prefix on this page.
 */
export const isStart = (node, prefix, ctx) => {
  return nodeType(node) === commentNode && ctx.token !== null && node.data.startsWith(`${prefix}${ctx.token} `);
};

const sameText = (nodes, s) => nodes.every((n) => nodeType(n) === textNode) && nodes.map((n) => n.data).join("") === s;

/**
 * bindText sets up the reactive text that starts at the comment start; spec
 * is its "REF PAYLOAD". The walk goes on with the next sibling: the nodes up
 * to the end comment are text on a correctly rendered page.
 */
export const bindText = (start, spec, ctx) => {
  let end = nextSibling(start);
  while (end && !isEnd(end, textEnd, ctx)) end = nextSibling(end);
  if (!end) {
    console.error(`templstack: binding ${spec.split(" ", 1)[0]} skipped`, new Error("no end comment"));
    return;
  }
  bind(spec, ctx, (ref, fn, captures) => {
    let first = true;
    let skipped = false;
    let stop = null;
    stop = own(ctx, () => {
      const initial = first;
      first = false;
      const value = fn(...captures);
      // The generator never shows a struct or slice as text; a page that
      // does is malformed.
      if (typeof value === "object" && value !== null) {
        console.error(`templstack: binding ${ref} skipped`, new Error("a struct or slice cannot be shown as text"));
        skipped = true;
        stop?.();
        return;
      }
      const next = text(value);
      // The first run only subscribes: the server's text is trusted. The
      // HTML parser rewrites carriage returns and NUL, so comparing could
      // differ on a correct page. Except where the server rendered a value
      // the browser has changed since (a shard rendered again).
      if (initial && !readsKept(ctx)) return;
      const nodes = between(start, end);
      if (nodes === null) {
        console.error(`templstack: binding ${ref} stopped`, new Error("its end comment was moved"));
        stop();
        return;
      }
      if (sameText(nodes, next)) return;
      for (const node of nodes) removeChild(parentNode(start), node);
      insertBefore(parentNode(end), call(ownerDocument(start), "createTextNode", next), end);
    }, ref);
    if (skipped) stop();
  });
};
