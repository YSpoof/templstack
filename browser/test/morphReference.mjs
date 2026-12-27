// TEST ONLY: the pairing of morph.js as it was before commit 0eef05872 made it
// linear for one shape of lists, kept as the reference that the product's
// pair is compared with. It is slow and obviously correct on purpose: do not
// "optimise" it. It changes only when which old children are kept is meant
// to change.
//
// sameKind holds only the rules that the compared lists can reach: HTML
// elements without attributes that matter to it (no script, template, input,
// iframe, handler or shadow root), text and comments.
import { elementNode, localName, nodeType, textNode } from "../dom.js";
import { keyOf } from "../keep.js";

const blank = (node) => nodeType(node) === textNode && /^[ \t\n\f\r]*$/.test(node.data);

const sameKind = (old, next) => nodeType(old) === nodeType(next) && (nodeType(old) !== elementNode || localName(old) === localName(next));

const uniqueKeys = (nodes) => {
  const keys = nodes.map(keyOf).filter((key) => key !== null);
  return new Set(keys).size === keys.length;
};

/**
 * referencePair returns, for each new child, the old child it keeps, or null
 * when the new one is inserted.
 */
export const referencePair = (olds, news) => {
  const keyed = uniqueKeys(olds) && uniqueKeys(news);
  const used = new Set();
  const byKey = new Map();
  if (keyed) for (const old of olds) if (keyOf(old) !== null) byKey.set(keyOf(old), old);
  const positional = (node) => !keyed || keyOf(node) === null;
  let at = 0; // the current place among olds
  const skip = () => {
    while (at < olds.length && (used.has(olds[at]) || !positional(olds[at]))) at++;
  };
  const take = (old) => {
    used.add(old);
    return old;
  };
  return news.map((node, i) => {
    if (!positional(node)) {
      const old = byKey.get(keyOf(node));
      return old !== undefined && !used.has(old) && sameKind(old, node) ? take(old) : null;
    }
    skip();
    if (at === olds.length) return null;
    const old = olds[at];
    if (sameKind(old, node)) return take(old);
    for (let ahead = i + 1; ahead < news.length; ahead++) {
      const following = news[ahead];
      if (positional(following) && sameKind(old, following)) return null;
      if (!blank(following)) break;
    }
    at++;
    skip();
    for (let next = at; next < olds.length; next++) {
      const candidate = olds[next];
      if (used.has(candidate) || !positional(candidate)) continue;
      if (sameKind(candidate, node)) {
        at = next;
        return take(candidate);
      }
      if (!blank(candidate)) break;
    }
    return null;
  });
};
