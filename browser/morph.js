// Updating a shard's content in place (design of add-shard-morph): the old
// nodes are compared with the server's new ones and only what differs
// changes, so an element the visitor works in survives with its focus,
// caret, selection, scroll and typed value. Bindings are not this module's
// business: the runtime releases them before and binds the result after.
//
// After morph every node's type, name, attributes, text and comment data
// equal the new content's, except the live state of form controls (value,
// checked, selected, the selection are not written, but for the case below:
// HTML's dirty flags decide whether a changed default shows),
// liveAttributes, and the style attribute of an element with a Style marker,
// whose new declarations go to its style object instead (style.js).
//
// A single select and a group of radio buttons show the visitor's choice, else
// what the server's page would: morphChoice.js, which writes some marks and
// properties of theirs for it.

import { forgetMark, ownsMark } from "./current.js";
import { keepElements, keyOf } from "./keep.js";
import { optionsIn, selectAround, settler, settling, settlingRadios, unselect } from "./morphChoice.js";
import { answerStyle, forgetAnswer, styled } from "./style.js";
import { attributeList, elementNode, firstChild, get, getAttribute, getAttributeNS, htmlNamespace, insertBefore, localName, moveBefore, nextSibling, nodeType, removeAttributeNS, removeChild, set, setAttributeNS, textNode } from "./dom.js";

/**
 * liveAttributes are, per HTML element name, the attribute the browser
 * changes on its own: a kept element keeps it as it is.
 */
const liveAttributes = new Map([
  ["details", "open"],
  ["dialog", "open"],
]);

const isHtml = (el) => get(el, "namespaceURI") === htmlNamespace;

/**
 * blank reports whether node is a text node of white space only.
 */
const blank = (node) => nodeType(node) === textNode && /^[ \t\n\f\r]*$/.test(node.data);

const inputType = (el) => (getAttribute(el, "type") ?? "text").toLowerCase();

/**
 * frameAttributes decide what an iframe loads and under which sandbox and
 * policy. Attributes are written in order and setting src or srcdoc starts
 * the navigation, so a kept iframe could load the answer's document under
 * the old, looser sandbox; and a policy changed alone does not apply to the
 * document already loaded. An iframe is kept only when they are the same.
 */
const frameAttributes = ["sandbox", "allow", "allowfullscreen", "referrerpolicy", "credentialless", "src", "srcdoc"];

/**
 * declaresShadow reports whether el has a template child that declares a
 * shadow root (shadowrootmode): the page's parser attached it to the old
 * element, closed perhaps and then invisible to shadowRoot.
 */
const declaresShadow = (el) => {
  for (let child = firstChild(el); child !== null; child = nextSibling(child)) {
    if (nodeType(child) === elementNode && localName(child) === "template" && isHtml(child) && getAttribute(child, "shadowrootmode") !== null) return true;
  }
  return false;
};

/**
 * newHandler reports whether next has an inline event handler attribute
 * (onclick, in no namespace) that old lacks or holds with another value.
 * Writing one is a Trusted Types sink (TrustedScript) that a policy for HTML
 * does not cover: the element is replaced by the answer's, whose parser set
 * it. Removing one is no sink: an element that only loses it is kept.
 */
export const newHandler = (old, next) => attributeList(next).some((a) => a.namespaceURI === null && a.name.startsWith("on") && getAttribute(old, a.name) !== a.value);

/**
 * sameKind reports whether old may be kept for next: the same node type,
 * for an element the same name and namespace, for an input the same type. A
 * template is never kept: its content is a fragment, replaced whole. A
 * script (HTML or SVG) is never kept: one the page's parser left unstarted
 * (another type, no text, no src) would run when it gained a type, a src or
 * text, and replacement never runs one. An element hosting a shadow root is
 * never kept: the morph does not reach shadow content, which would stay the
 * old render's. An element whose answer adds or changes an inline event
 * handler (newHandler) is not kept either.
 */
const sameKind = (old, next) => {
  const type = nodeType(old);
  if (type !== nodeType(next)) return false;
  if (type !== elementNode) return true;
  if (localName(old) !== localName(next) || get(old, "namespaceURI") !== get(next, "namespaceURI")) return false;
  const name = localName(old);
  if (name === "script" || get(old, "shadowRoot") !== null || declaresShadow(next) || newHandler(old, next)) return false;
  if (!isHtml(old)) return true;
  if (name === "template") return false;
  if (name === "iframe") return frameAttributes.every((a) => getAttribute(old, a) === getAttribute(next, a));
  return name !== "input" || inputType(old) === inputType(next);
};

/**
 * uniqueKeys reports whether no key repeats among nodes.
 */
const uniqueKeys = (nodes) => {
  const seen = new Set();
  for (const node of nodes) {
    const key = keyOf(node);
    if (key === null) continue;
    if (seen.has(key)) return false;
    seen.add(key);
  }
  return true;
};

/**
 * pair returns, for each new child, the old child it keeps, or null when
 * the new one is inserted. With keyed, a new child with a key keeps the old
 * one with that key, wherever it stands, and old children with a key are
 * never taken by position. A child without a key takes the next free old
 * one at the current place when it is of the same kind. When it is not, one
 * step of look-ahead tells an insertion (the old one fits the next new
 * child: it waits) from a removal (the next old one fits this child); else
 * the old one is replaced. The look-ahead steps over text of white space
 * only on both sides: templ writes " " between inline siblings, so an
 * inserted or removed element comes with its space.
 */
const pair = (olds, news, keyed) => {
  const used = new Set();
  const byKey = new Map();
  if (keyed) for (const old of olds) if (keyOf(old) !== null) byKey.set(keyOf(old), old);
  const positional = (node) => !keyed || keyOf(node) === null;
  let at = 0; // the current place among olds
  // Where the last look-ahead for a removal ended: the place of the first
  // old child from at on that is free, taken by position and no blank text,
  // olds.length for none; -1 before any. It holds while at is not past it:
  // such a child is taken only at at, or by the look-ahead, which moves at
  // there. So a list of keyed rows with a space between them is looked over
  // once, not once per new child that fits none.
  let wall = -1;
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
    // Before the wall only blank text is free, which fits no element and no
    // comment: they go on from the wall.
    let next = wall >= at && nodeType(node) !== textNode ? wall : at;
    for (; next < olds.length; next++) {
      const candidate = olds[next];
      if (used.has(candidate) || !positional(candidate)) continue;
      if (sameKind(candidate, node)) {
        at = next;
        return take(candidate);
      }
      if (!blank(candidate)) break;
    }
    wall = next;
    return null;
  });
};

/**
 * isStyle reports whether the attribute a is the style attribute.
 */
const isStyle = (a) => a.namespaceURI === null && a.name === "style";

/**
 * syncAttributes makes el's attributes next's, except a live attribute. An
 * attribute is named by its namespace and local name, so a kept SVG element
 * that gains xlink:href has it in the XLink namespace, as the parser gives it.
 * The runtime's own marks (current.js: the pending link, aria-current) stay
 * when the answer lacks them; one the answer writes is the application's.
 * The style of an element with a Style marker of the answer's token, or its
 * absence, goes to its style object (style.js), the attribute left as it
 * was; any other style is written as an attribute, which ends what the
 * element took through its style object.
 */
const syncAttributes = (el, next, token) => {
  const live = isHtml(el) ? liveAttributes.get(localName(el)) : undefined;
  const byObject = styled(next, token);
  const wanted = attributeList(next);
  const id = (a) => `${a.namespaceURI ?? ""} ${a.localName}`;
  const ids = new Set(wanted.map(id));
  for (const a of attributeList(el)) {
    const mark = a.namespaceURI === null && ownsMark(el, a.name);
    if (a.name === live || mark || ids.has(id(a)) || (byObject && isStyle(a))) continue;
    if (isStyle(a)) forgetAnswer(el);
    removeAttributeNS(el, a.namespaceURI, a.localName);
  }
  for (const a of wanted) {
    if (a.namespaceURI === null) forgetMark(el, a.name);
    if (isStyle(a)) {
      if (byObject) continue;
      if (getAttributeNS(el, null, "style") !== a.value) forgetAnswer(el);
    }
    if (a.name !== live && getAttributeNS(el, a.namespaceURI, a.localName) !== a.value) setAttributeNS(el, a.namespaceURI, a.name, a.value);
  }
  if (byObject) answerStyle(el, getAttributeNS(next, null, "style") ?? "");
};

/**
 * after returns the node after node among the old children: the next
 * sibling, or past an opaque range (options.opaque(node), its last node).
 */
const after = (node, options) => options.opaque?.(node) ?? nextSibling(node);

/**
 * between returns the old children of parent between start and end, an opaque
 * range as its first node.
 */
const between = (parent, start, end, options) => {
  const olds = [];
  for (let node = start === null ? firstChild(parent) : nextSibling(start); node !== end; node = after(node, options)) olds.push(node);
  return olds;
};

/**
 * leavesOf returns the childless nodes that node is or holds, without those
 * inside an opaque range: every radio button among them.
 */
const leavesOf = (node, options) => (firstChild(node) === null ? [node] : between(node, null, null, options).flatMap((child) => leavesOf(child, options)));

/**
 * update makes the kept node old equal to next. Text and comments are
 * character data, whose data no markup can shadow.
 */
const update = (old, next, options) => {
  if (nodeType(old) !== elementNode) {
    if (old.data !== next.data) old.data = next.data;
    return;
  }
  syncAttributes(old, next, options.token);
  const nodes = Array.from(get(next, "childNodes"));
  const settled = localName(old) === "select" && isHtml(old) ? settler(old) : null;
  morphChildren(old, null, null, nodes, options);
  settled?.();
};

/**
 * morph makes the children of parent between start and end (exclusive; null
 * for the first and the last child) the new nodes, keeping the old nodes
 * that match. Old nodes are moved only to reorder, with moveBefore where the
 * browser has it. options.repeatedKey(parent) is called for a parent whose
 * old or new children repeat a key: they match by position.
 * options.keepReport(message) is told what data-templstack-keep does that
 * the author may not expect (keep.js); options.token is the answer's token,
 * against which the answer's marks are verified. options.opaque(node), when
 * given, returns the node that ends an opaque range that node starts, or
 * undefined: the nodes between them are neither compared, removed nor
 * moved (a block's rows, blockRows.js). When parent is or stands in a
 * select, that is settled at the end (settling), and so are the groups of
 * radio buttons the old and new nodes touch (settlingRadios). A select a
 * signal writes shows the signal's option: its binding lives on, outside the
 * nodes. A bound select among the nodes is bound anew after the morph.
 */
export const morph = (parent, start, end, nodes, options = {}) => {
  const olds = between(parent, start, end, options);
  const changing = options.opaque === undefined ? olds : olds.flatMap((node) => leavesOf(node, options));
  const settled = [settling(parent), settlingRadios(parent, changing, nodes)];
  morphChildren(parent, start, end, nodes, options);
  for (const settle of settled) settle?.();
};

/**
 * morphChildren is morph without settling the select. In a select, an old
 * node with a chosen option is removed last, so that the browser then
 * selects among the answer's options. It is first moved behind the others,
 * where its option wins under both rules for two selected options meeting:
 * browsers and web-platform-tests keep the one inserted, the HTML standard's
 * text the last in the tree (whatwg/html#13461). A marked option inserted
 * above the choice, and a kept choice moved up, rely on the former.
 */
export const morphChildren = (parent, start, end, nodes, options) => {
  const olds = between(parent, start, end, options);
  const keyed = uniqueKeys(olds) && uniqueKeys(nodes);
  if (!keyed) options.repeatedKey?.(parent);
  const kept = pair(olds, nodes, keyed);
  const whole = keepElements(olds, nodes, kept, keyed, options); // data-templstack-keep
  const keeping = new Set(kept);
  const select = selectAround(parent);
  const chosen = [];
  for (const old of olds) {
    if (keeping.has(old)) continue;
    if (select !== null && optionsIn(old).some((option) => get(option, "selected"))) {
      chosen.push(old);
      insertBefore(parent, old, end);
    } else removeChild(parent, old);
  }
  let at = start === null ? firstChild(parent) : nextSibling(start);
  nodes.forEach((node, i) => {
    const old = kept[i];
    if (old === null) {
      if (select !== null) unselect(node);
      insertBefore(parent, node, at);
      return;
    }
    if (old === at) at = after(old, options);
    else moveBefore(parent, old, at);
    if (!whole.has(i)) update(old, node, options);
  });
  for (const old of chosen) removeChild(parent, old);
};
