// Updating a shard's content in place (design of add-shard-morph): the old
// nodes are compared with the server's new ones and only what differs
// changes, so an element the visitor works in survives with its focus,
// caret, selection, scroll and typed value. Bindings are not this module's
// business: the runtime releases them before and binds the result after.
//
// After morph every node's type, name, attributes, text and comment data
// equal the new content's, except the live state of form controls (value,
// checked, selected, the selection are not written, but for the one case
// below: HTML's dirty flags decide whether a changed default shows),
// liveAttributes, and the style attribute of an element with a Style marker,
// whose new declarations go to its style object instead (style.js).
//
// A select shows the visitor's choice, else what the server's page would. The
// browser decides which from the selected attributes, so some are written
// though they do not differ from the answer's: set and removed on an option
// about to enter, whose selection only the parser made (unselect); toggled on
// the option shown where it is not the last marked one, which deselects it
// unless it was chosen (settle, isClean, which disables it meanwhile); and
// written anew on the last marked option when no choice is left. The selected
// property, the one live state this module writes, is written where an
// attribute no longer moves an option the visitor had chosen before: true on
// the marked option in that last case, false on the one the browser fell back
// to when none is marked (settle). It is written too in a select a signal
// writes, on the signal's option, or the one shown, when it is not selected
// (holder).

import { forgetMark, ownsMark } from "./current.js";
import { keepElements, keyOf } from "./keep.js";
import { bindingOf, optionValue } from "./model.js";
import { answerStyle, forgetAnswer, styled } from "./style.js";
import { attributeList, call, elementNode, firstChild, get, getAttribute, getAttributeNS, hasAttribute, htmlNamespace, insertBefore, localName, moveBefore, nextSibling, nodeType, parentNode, removeAttribute, removeAttributeNS, removeChild, set, setAttribute, setAttributeNS, textNode } from "./dom.js";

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
 * selectAround returns the HTML select that parent is or stands in, or null.
 */
const selectAround = (parent) => {
  const select = nodeType(parent) === elementNode ? call(parent, "closest", "select") : null;
  return select !== null && isHtml(select) ? select : null;
};

/**
 * optionsIn returns the HTML options that node is or holds, those inside it
 * that match selector.
 */
const optionsIn = (node, selector = "option") => (nodeType(node) === elementNode ? [node, ...call(node, "querySelectorAll", selector)].filter((el) => localName(el) === "option" && isHtml(el)) : []);

/**
 * unselect takes node, of the answer, out of the select it was parsed in
 * and ends the selection of its options that carry no selected attribute:
 * the parser selects the first option of a select where none carries it.
 * Setting and removing the attribute does it and, unlike a write of the
 * property, leaves the option clean: a later answer's selected counts. It
 * must be out of that select, which would select an option again.
 */
const unselect = (node) => {
  const from = parentNode(node);
  if (from !== null) removeChild(from, node);
  for (const option of optionsIn(node)) {
    if (!get(option, "selected") || hasAttribute(option, "selected")) continue;
    setAttribute(option, "selected", "");
    removeAttribute(option, "selected");
  }
};

/**
 * isClean reports whether option was chosen by neither the visitor nor a
 * script: then it follows its selected attribute, removed and set. It is
 * disabled meanwhile, or the browser, which shows the first enabled option
 * once none is selected, could select it again. Its attributes end as they
 * were; a clean one without a mark ends deselected.
 */
const isClean = (option) => {
  const [mark, disabled] = ["selected", "disabled"].map((name) => getAttribute(option, name));
  if (disabled === null) setAttribute(option, "disabled", "");
  if (mark === null) setAttribute(option, "selected", "");
  removeAttribute(option, "selected");
  const follows = !get(option, "selected");
  setAttribute(option, "selected", mark ?? "");
  const clean = follows && get(option, "selected");
  if (mark === null) removeAttribute(option, "selected");
  if (disabled === null) removeAttribute(option, "disabled");
  return clean;
};

/**
 * settle has the single select show, once its options are the answer's, what
 * a page loaded now would, unless the visitor's choice is still there.
 * choice is the option it showed before. Without a marked option, the shown
 * one is marked and unmarked: the browser then deselects a clean one
 * (isClean) and shows the first enabled one, and leaves a chosen one (dirty)
 * alone. When choice was removed, that one was chosen earlier: deselected, it
 * has the browser show the first enabled one. With marked options, a page
 * shows the last: it is marked anew when choice was removed or lost its
 * selection with its mark, or another option is shown that is clean. A
 * marked one the visitor chose earlier is dirty and does not follow its
 * mark: it is selected.
 */
const settle = (select, choice) => {
  const marked = optionsIn(select, "option[selected]").at(-1);
  const [shown] = get(select, "selectedOptions");
  const removed = choice !== undefined && !call(select, "contains", choice);
  if (marked === undefined) {
    if (shown === undefined) return;
    setAttribute(shown, "selected", "");
    removeAttribute(shown, "selected");
    if (removed && get(shown, "selected")) set(shown, "selected", false);
    return;
  }
  if (shown === marked) return;
  if (!removed && (shown === undefined ? choice === undefined : !isClean(shown))) return;
  const value = getAttribute(marked, "selected");
  removeAttribute(marked, "selected");
  setAttribute(marked, "selected", value);
  if (!get(marked, "selected")) set(marked, "selected", true);
};

/**
 * settler reads what select shows, before its options change, and returns
 * the function that settles it after. A multiple select needs none.
 */
const settler = (select) => {
  if (hasAttribute(select, "multiple")) return () => {};
  const [choice] = get(select, "selectedOptions");
  return () => settle(select, choice);
};

/**
 * signalOf returns the value of the signal that writes select, and by, what
 * tells that the select was bound anew or its signal written since: its
 * two-way binding, or the value attribute a one-way binding writes.
 */
const signalOf = (select) => {
  if (!hasAttribute(select, "data-ts-model")) {
    const value = getAttribute(select, "value") ?? "";
    return { by: value, value };
  }
  const by = bindingOf(select);
  return { by, value: by?.shown() };
};

/**
 * left holds, for a select a signal writes, the option a render left it
 * showing while no option held the signal's value: not the visitor's choice,
 * though a binding that wrote it earlier made it dirty.
 */
const left = new WeakMap();

/**
 * holder is settler for a select a signal writes. The marks of a render
 * inside the select do not know the signal: after it the select shows the
 * option of the signal's value, as its binding would write, also one that
 * just arrived; without one, the option it showed. That stays too when it
 * was another than the signal's before the render already, and no binding
 * wrote the select since: the visitor chose it in a select bound one way,
 * where one that is clean or was left showing (left) gives way to the
 * signal's option as that arrives, or a form's reset set it, which its
 * two-way binding reads a task later. Accepted gap: a visitor who leaves the
 * option left showing and comes back to it between two renders is not told
 * from one who never moved.
 */
const holder = (select) => {
  const [choice] = get(select, "selectedOptions");
  const optionsOf = (value) => optionsIn(select).filter((option) => optionValue(option) === value);
  const before = signalOf(select);
  const held = optionsOf(before.value);
  const twoWay = hasAttribute(select, "data-ts-model");
  const given = held.length > 0 ? held.includes(choice) : left.get(select) === choice; // not by the visitor
  return () => {
    const now = signalOf(select);
    const own = optionsOf(now.value);
    const apart = () => now.by === before.by && !given && (held.length > 0 || (!twoWay && !isClean(choice)));
    const stays = choice !== undefined && call(select, "contains", choice) && (own.length === 0 || own.includes(choice) || apart());
    const option = stays ? choice : own[0];
    if (option === undefined) settle(select, choice);
    else if (!get(option, "selected")) set(option, "selected", true);
    const [shown] = get(select, "selectedOptions");
    if (own.length > 0 || (shown === choice && !given)) left.delete(select);
    else left.set(select, shown);
  };
};

/**
 * settling returns null when parent neither is nor stands in a select; else
 * it is called before the children of parent change, and the function it
 * returns after. Every change of a select's options goes between the two
 * (morph, and blockRows.js show for rows).
 */
export const settling = (parent) => {
  const select = selectAround(parent);
  if (select === null) return null;
  return signalWrites(select) && !hasAttribute(select, "multiple") ? holder(select) : settler(select);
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
 * select, that is settled at the end (settling). One a signal writes shows
 * the signal's option: its binding lives on, outside the nodes. A bound
 * select among the nodes is bound anew after the morph.
 */
export const morph = (parent, start, end, nodes, options = {}) => {
  const settled = settling(parent);
  morphChildren(parent, start, end, nodes, options);
  settled?.();
};

/**
 * signalWrites reports whether select has the marker of a two-way binding
 * (model.js) or of a reactive value (bind.js, "TOKEN b value PAYLOAD"). A
 * value attribute alone, which HTML ignores on a select, is no signal's.
 */
const signalWrites = (select) => hasAttribute(select, "data-ts-model") || attributeList(select).some(({ name, value }) => name.startsWith("data-ts-") && /^\S+ b value /.test(value));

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
  const first = () => (start === null ? firstChild(parent) : nextSibling(start));
  const olds = [];
  for (let node = first(); node !== end; node = after(node, options)) olds.push(node);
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
  let at = first();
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
