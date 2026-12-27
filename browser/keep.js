// Elements the visitor's version of wins (design of add-keep): the template
// writes { Keep()... }, the attribute data-templstack-keep="TOKEN", to keep
// an element and its subtree as they are when a shard's answer has the same
// element marked the same way; { Keep("class")... },
// data-templstack-keep="TOKEN class", to have the element follow the answer
// but keep those attributes' values. The answer must carry the mark too, so
// a later render can end the keeping. A mark counts only with the token of
// the render it came with, which content from user data cannot know: a
// planted data-templstack-keep is ignored. A whole kept element is static:
// the runtime binds nothing on or inside it. add-keep-navigation applies the
// same rule across a navigation in place (keepPage.js).

import { attributeList, commentNode, elementNode, firstChild, get, getAttribute, getAttributeNS, localName, nextSibling, nodeType, ownerDocument, parentNode, removeAttributeNS, setAttributeNS } from "./dom.js";

export const keepAttribute = "data-templstack-keep";
const keyAttribute = "data-templstack-key";

/**
 * keyOf returns an element's key, data-templstack-key, else its id; null
 * for none and for other nodes: what names an element among its siblings
 * when a shard's content is updated in place (morph.js).
 */
export const keyOf = (node) => {
  if (nodeType(node) !== elementNode) return null;
  return getAttribute(node, keyAttribute) ?? getAttribute(node, "id");
};

/**
 * marked reports an element that carries data-templstack-keep, verified or
 * not.
 */
export const marked = (node) => nodeType(node) === elementNode && getAttribute(node, keepAttribute) !== null;

/**
 * marks holds each element whose mark was verified: the mark's value and the
 * names after the token. An element counts as kept only while its attribute
 * still holds that value; the entry stays when the element moves.
 */
const marks = new WeakMap();

/**
 * verifyKeep reports whether el carries a verified mark: one verified
 * before and unchanged since, or one that carries token, the token of the
 * render el came with (null: none), which it then remembers.
 */
export const verifyKeep = (el, token) => {
  const value = getAttribute(el, keepAttribute);
  if (value === null) return false;
  if (marks.get(el)?.value === value) return true;
  if (token === null || (value !== token && !value.startsWith(`${token} `))) return false;
  marks.set(el, { value, names: value.slice(token.length).trim() });
  return true;
};

/**
 * isKept reports an element whose mark was verified and is unchanged.
 */
export const isKept = (node) => {
  const mark = marks.get(node);
  return mark !== undefined && mark.value === getAttribute(node, keepAttribute);
};

/**
 * keepable reports a name the list form keeps: what a visitor changes on a
 * page is presentation state (class, hidden, open, aria-* but aria-current,
 * data-* but the framework's: every name that starts with data-ts or
 * data-templstack), never where a link goes, what loads or runs, or what a
 * form sends. render.KeepName is the server's rule (names.json keepNames).
 */
export const keepable = (name) =>
  /^[a-z0-9-]+$/.test(name) &&
  (name === "class" ||
    name === "hidden" ||
    name === "open" ||
    (name.startsWith("aria-") && name.length > 5 && name !== "aria-current") ||
    (name.startsWith("data-") && name.length > 5 && !name.startsWith("data-ts") && !name.startsWith("data-templstack")));

/**
 * keptNames returns the attribute names a verified mark lists that the list
 * form keeps; none for an element without one. ignored(name) is told each
 * other name listed (the generator refuses them; Go code may not).
 */
export const keptNames = (el, ignored = () => {}) => {
  if (!isKept(el)) return [];
  const names = marks
    .get(el)
    .names.split(" ")
    .filter((name) => name !== "");
  for (const name of names) if (!keepable(name)) ignored(name);
  return names.filter(keepable);
};

/**
 * keepsWhole reports an element with a verified mark that lists no
 * attribute: the whole element is kept.
 */
export const keepsWhole = (node) => isKept(node) && marks.get(node).names === "";

/**
 * wholeAround returns the whole kept element that is el or holds it, below
 * stop (null: up to the root), or null.
 */
export const wholeAround = (el, stop = null) => {
  for (let node = el; node !== null && node !== stop; node = parentNode(node)) if (keepsWhole(node)) return node;
  return null;
};

/**
 * sameName reports two elements of the same local name and namespace.
 */
export const sameName = (a, b) => localName(a) === localName(b) && get(a, "namespaceURI") === get(b, "namespaceURI");

/**
 * copyKept gives to the values, or the absence, that names have on from,
 * as attributes in no namespace: every name a list keeps is one, and a
 * namespaced attribute of the same name is another attribute.
 */
export const copyKept = (from, to, names) => {
  for (const name of names) {
    const value = getAttributeNS(from, null, name);
    if (value === null) removeAttributeNS(to, null, name);
    else if (getAttributeNS(to, null, name) !== value) setAttributeNS(to, null, name, value);
  }
};

/**
 * unverifiedText is the development report of a mark without the token.
 */
export const unverifiedText = "data-templstack-keep without the render's token is ignored; write { Keep()... } in the template";

/**
 * noKeyText is the development report of a mark on an element without a key;
 * keepPage.js appends " across the navigation".
 */
export const noKeyText = "an element with data-templstack-keep has no data-templstack-key or id, or an empty one; it is not kept";

/**
 * keepElements applies the rule to one level of a morph: olds are the old
 * children, news the answer's, kept the morph's pairing (news index -> old
 * or null), keyed whether keys are unique on both sides. options.token is
 * the answer's token, against which its marks are verified; an old element
 * counts only with a verified mark. A whole kept element is paired with
 * its old self, also one the morph would replace (a script, a frame whose
 * source changed, a shadow host: left untouched, nothing of it runs or
 * loads anew); it returns the indexes of those, which the morph leaves as
 * they are. For the list form, on an element the morph keeps, the
 * visitor's listed attributes are copied onto the answer's element, which
 * the morph then follows.
 * options.keepReport(message) is told what the author may not expect: a
 * mark without the answer's token, a mark on an element without a key, a
 * name a list holds that it does not keep, a kept frame whose answer would
 * load something else.
 */
export const keepElements = (olds, news, kept, keyed, options = {}) => {
  const report = options.keepReport ?? (() => {});
  const token = options.token ?? null;
  const whole = new Set();
  if (!keyed) return whole;
  const byKey = new Map();
  // An empty key names nothing worth keeping: an element written with
  // data-templstack-key={ "" } by mistake.
  const named = (node) => (keyOf(node) ?? "") !== "";
  for (const old of olds) if (isKept(old) && named(old)) byKey.set(keyOf(old), old);
  news.forEach((node, i) => {
    if (!marked(node)) return;
    if (!verifyKeep(node, token)) {
      report(unverifiedText);
      return;
    }
    if (!named(node)) {
      report(noKeyText);
      return;
    }
    const old = byKey.get(keyOf(node));
    if (old === undefined || !sameName(old, node)) return;
    if (keepsWhole(node) && keepsWhole(old)) {
      // The morph refused the frame: the answer's loads something else.
      if (kept[i] !== old && localName(old) === "iframe") {
        report(`the kept iframe ${keyOf(old)} stays as it is although the answer changes what it loads; drop Keep() or change its key to apply that`);
      }
      kept[i] = old;
      whole.add(i);
    } else if (kept[i] === old && !keepsWhole(node)) {
      copyKept(old, node, keptNames(node, (name) => report(`Keep lists ${name}, which it does not keep; it keeps class, hidden, open, aria-* and data-*`)));
    }
  });
  return whole;
};

/**
 * hasMarker reports whether a binding marker stands on or inside node: an
 * attribute data-ts-*, or a comment marker the walk binds (runtime.js
 * commentKinds): ts$, ts!, ts#, a block's ts%, its rows' ts%r, the page
 * region's ts&.
 */
const hasMarker = (node) => {
  if (nodeType(node) === commentNode) return /^ts(?:[$!#&]|%r?) /.test(node.data);
  if (nodeType(node) !== elementNode) return false;
  if (attributeList(node).some((a) => a.name.startsWith("data-ts-"))) return true;
  for (let child = firstChild(node); child !== null; child = nextSibling(child)) if (hasMarker(child)) return true;
  return false;
};

const reported = new WeakSet(); // documents with the report of markers inside
const unverifiedReported = new WeakSet(); // documents with the report of a mark without the token

/**
 * staticKept verifies the mark of node, an element the walk reaches, against
 * token, the token of the render it came with, and reports whether the walk
 * must leave node alone: a whole kept element. In development it reports,
 * once per document, a mark without the token, which is ignored, and a
 * whole kept element that holds markers: they are never bound.
 */
export const staticKept = (node, token, dev) => {
  if (!marked(node)) return false;
  const doc = ownerDocument(node);
  if (!verifyKeep(node, token)) {
    if (dev && !unverifiedReported.has(doc)) {
      unverifiedReported.add(doc);
      console.error(`templstack: ${unverifiedText}`);
    }
    return false;
  }
  if (!keepsWhole(node)) return false;
  if (dev && !reported.has(doc) && hasMarker(node)) {
    reported.add(doc);
    console.error("templstack: bindings inside an element with data-templstack-keep are not bound; it is kept as it is");
  }
  return true;
};
