// The head region of a page a navigation renders in the browser
// (blockNavigate.js renderView). The server writes the frame document's
// head region in two parts (ui/pagehead.go placeHead):
// <!--ts^ TOKEN-->BEFORE<!--ts^ TOKEN page-->AFTER<!--/ts^ TOKEN-->,
// BEFORE the head's own elements merged with the layouts' ui.Head blocks
// ahead of the page region, AFTER the blocks behind it merged. The page's
// own blocks come from its view, one per ui.Head call, each element as
// [KEY, HTML]: KEY its key (headKey, computed at generation), HTML its
// markup as the server would write it. mergeViewHead folds BEFORE, the
// page's blocks and AFTER as the server folds every block in render order
// (mergeHead), which gives the same list, and writes the result between the
// region's two comments, the separator removed: the swap then shows it as
// a server navigation's region (navigateSwap.js swapHead).
// browser/testdata/headmerge.json pins headKey and mergeHead for both sides.

import { elementNode, get, getAttribute, hasAttribute, insertBefore, localName, nextSibling, nodeType, removeChild } from "./dom.js";
import { headMarker, headMarkers } from "./navigateSwap.js";

/**
 * goSpace is a character Go's unicode.IsSpace accepts: the server trims
 * and splits keys with strings.TrimSpace and strings.Fields, whose white
 * space is not String.prototype.trim's (U+0085 is, U+FEFF is not).
 */
const goSpace = "[\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000]";
const outerSpace = new RegExp(`^${goSpace}+|${goSpace}+$`, "g");
const innerSpace = new RegExp(`${goSpace}+`);

/** asciiLower lowers A to Z alone, as the server's asciiLower does. */
const asciiLower = (s) => s.replace(/[A-Z]/g, (c) => c.toLowerCase());

/**
 * headKey returns the key of a head element, the twin of the server's
 * tag.key (ui/pagehead.go): "title"; for a meta, "meta " and its name, else
 * its property, else its itemprop, trimmed and in lower case (A to Z), or
 * "meta" for none; for a link, "link " and its rel's tokens in lower case,
 * joined by one space. An attribute's value is the one the parser decoded.
 */
export const headKey = (el) => {
  const name = localName(el);
  if (name === "meta") {
    const attribute = ["name", "property", "itemprop"].find((a) => hasAttribute(el, a));
    return attribute === undefined ? "meta" : `meta ${asciiLower(getAttribute(el, attribute)).replace(outerSpace, "")}`;
  }
  if (name === "link") {
    const rel = asciiLower(getAttribute(el, "rel") ?? "").replace(outerSpace, "");
    return `link ${rel === "" ? "" : rel.split(innerSpace).join(" ")}`;
  }
  return name;
};

/**
 * mergeHead merges blocks, each a list of [KEY, VALUE], in order, the twin
 * of the server's mergeHead: each block removes every element before it
 * with a key it holds and keeps its own repeats; of the titles left, all
 * from one block, the last stays.
 */
export const mergeHead = (blocks) => {
  let out = [];
  for (const block of blocks) {
    const keys = new Set(block.map(([key]) => key));
    out = [...out.filter(([key]) => !keys.has(key)), ...block];
  }
  const last = out.findLastIndex(([key]) => key === "title");
  return out.filter(([key], i) => key !== "title" || i === last);
};

/**
 * splitRegion returns the three comments of the head region of next, a
 * frame document whose token is token: { start, separator, end }, the
 * head's direct children in that order, the only ones of the kind; null
 * when it has no such region.
 */
const splitRegion = (next, token) => {
  const head = get(next, "head");
  if (head === null || token === null) return null;
  const markers = headMarkers(head);
  const [start, separator, end] = markers;
  if (markers.length !== 3 || start.data !== `${headMarker} ${token}` || separator.data !== `${headMarker} ${token} page` || end.data !== `/${headMarker} ${token}`) return null;
  return { start, separator, end };
};

/** elementsBetween returns the elements between from and to as [KEY, [ELEMENT]]. */
const elementsBetween = (from, to) => {
  const out = [];
  for (let node = nextSibling(from); node !== to; node = nextSibling(node)) {
    if (nodeType(node) === elementNode) out.push([headKey(node), [node]]);
  }
  return out;
};

/**
 * mergeViewHead writes the head region of next, the frame document a view
 * navigation answered with token: the elements before its separator, the
 * view's blocks ([[KEY, HTML], …] per ui.Head call, in render order), and
 * the elements after it, merged (mergeHead), in place of everything between
 * the region's start and end comments, the separator included. parse(html)
 * returns the nodes of an element's markup, the runtime's parse of markup
 * it rendered. It returns false, changing nothing, when next has no head
 * region in two parts: the swap then copies the title (navigateSwap.js).
 */
export const mergeViewHead = (next, token, blocks, parse) => {
  const region = splitRegion(next, token);
  if (region === null) return false;
  const { start, separator, end } = region;
  const merged = mergeHead([elementsBetween(start, separator), ...blocks.map((block) => block.map(([key, html]) => [key, parse(html)])), elementsBetween(separator, end)]);
  const head = get(next, "head");
  while (nextSibling(start) !== end) removeChild(head, nextSibling(start));
  for (const [, nodes] of merged) for (const node of nodes) insertBefore(head, node, end);
  return true;
};
