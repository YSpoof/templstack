// Rendering a region again: the content between two comments, a shard's or
// a block's (block.js), is replaced by new markup in place. Shared by the
// shard's answer and the block's render in the browser.

import { insertBefore, nextSibling, parentNode, removeChild } from "./dom.js";
import { morph } from "./morph.js";
import { focusIn, restoreFocus } from "./shardRequest.js";
import { createOwner } from "./reactive.js";
import { check } from "./wireValues.js";

/**
 * between returns the nodes between two comments, or null when end is no
 * longer a later sibling of start: then removing "everything up to end"
 * would remove nodes that are not the binding's.
 */
export const between = (start, end) => {
  if (parentNode(end) !== parentNode(start)) return null;
  const nodes = [];
  for (let n = nextSibling(start); n !== end; n = nextSibling(n)) {
    if (n === null) return null;
    nodes.push(n);
  }
  return nodes;
};

/**
 * rerender shows nodes, the new content of the region between start and
 * end. The old content's bindings (owner content) stop before any node
 * changes; the new nodes are morphed into the old (morph.js), so elements
 * that match are kept, and bind(owner) binds the region anew under a fresh
 * child of ctx.owner, all in this one call. adopt(owner) is told the new
 * owner before the bind, so that a bind that throws still leaves it to the
 * next render again to dispose. When the morph fails, the content is
 * replaced by fresh(), a fresh parse of the same markup. options are morph's
 * (repeatedKey, keepReport, token); label names the region in reports. The
 * focused element inside the region keeps its focus and selection.
 */
export const rerender = ({ start, end, nodes, fresh, content, ctx, adopt, bind, label, options }) => {
  check(between(start, end) !== null, "its end comment was moved");
  const focus = focusIn(start, end);
  content.dispose();
  try {
    morph(parentNode(start), start, end, nodes, options);
  } catch (error) {
    // The morph may have left any mix of old and new nodes: the content is
    // replaced by a fresh parse of the markup.
    console.error(`templstack: ${label} could not be updated in place; its content is replaced`, error);
    const old = between(start, end);
    check(old !== null, "its end comment was moved");
    for (const node of old) removeChild(parentNode(start), node);
    for (const node of fresh()) insertBefore(parentNode(end), node, end);
  }
  const owner = createOwner(ctx.signals, ctx.owner);
  adopt(owner);
  try {
    bind(owner);
  } finally {
    restoreFocus(focus);
  }
};
