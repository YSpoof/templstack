// What a refresh of the page keeps (add-refresh-page): the value of each
// two-way binding on an element with an id that the visitor changed, written
// into the new page's binding of the same kind and type on the element with
// that id, unless the server rendered another value for it; and the focus,
// by id. The refresh itself is navigatePage.js's.

import { call, get, getAttribute, localName } from "./dom.js";
import { pendingWrites } from "./handlers.js";
import { twoWayBindings } from "./model.js";
import { sameValue, untracked } from "./reactive.js";
import { restoreFocus, selectionOf } from "./shardRequest.js";
import { decodeValue, signalInfo } from "./wire.js";

/**
 * serverValues returns what gives a root signal's server value, decoded
 * once per signal for one collect or apply: a list bound row by row is
 * decoded once, not once per row.
 */
const serverValues = () => {
  const decoded = new Map();
  return (root) => {
    if (!decoded.has(root)) {
      const { type, initial } = signalInfo.get(root);
      decoded.set(root, decodeValue(type, initial));
    }
    return decoded.get(root);
  };
};

const reported = new Set(); // the repeated ids reported

/**
 * uniqueIds returns id -> binding for the two-way bindings of the page of
 * owner page whose element's id no other binding of the page has. An id on
 * several (a row component with a written id) is carried nowhere, and in
 * development said once per id.
 */
const uniqueIds = (page) => {
  const byId = new Map();
  for (const binding of twoWayBindings(page)) {
    const id = getAttribute(binding.el, "id");
    if (id) byId.set(id, [...(byId.get(id) ?? []), binding]);
  }
  const unique = new Map();
  for (const [id, bindings] of byId) {
    if (bindings.length === 1) unique.set(id, bindings[0]);
    else if (bindings[0].dev && !reported.has(id)) {
      reported.add(id);
      console.error(`templstack: two controls share the id ${JSON.stringify(id)}: nothing is carried for it; ids must be unique`);
    }
  }
  return unique;
};

/**
 * carriedValues returns what the page of owner page carries: id ->
 * { kind, code, value, initial }, for each two-way binding on an element
 * with an id of its own whose value differs from the one the server gave
 * it. A radio group is carried through its checked radio. The writes Lazy
 * and Debounce fields hold back are made first.
 */
export const carriedValues = (page) => {
  for (const { el } of twoWayBindings(page)) pendingWrites.get(el)?.();
  const server = serverValues();
  const carried = new Map();
  for (const [id, { kind, code, radioValue, root, pick }] of uniqueIds(page)) {
    const value = pick(untracked(() => root.value()));
    const initial = pick(server(root));
    if (sameValue(value, initial) || (kind === "radio" && value !== radioValue)) continue;
    carried.set(id, { kind, code, value, initial });
  }
  return carried;
};

/**
 * takes reports whether the control el of the new page takes value: not
 * when it is disabled, by itself or by a fieldset around it, or read-only,
 * nor a select without an option of that value.
 */
const takes = (el, value) => {
  if (call(el, "matches", ":disabled") || el.readOnly === true) return false;
  if (localName(el) !== "select") return true;
  return [...call(el, "querySelectorAll", "option")].some((option) => (getAttribute(option, "value") ?? get(option, "textContent").trim()) === value);
};

/**
 * applyCarried writes each carried value into the binding of the page of
 * owner page on the element with its id, when that binding is the only one
 * with the id, of the same kind and type, the server gave it the value it
 * gave the old one, and the control takes it.
 */
export const applyCarried = (page, carried) => {
  const server = serverValues();
  for (const [id, { el, kind, code, root, pick, write }] of uniqueIds(page)) {
    const old = carried.get(id);
    if (old !== undefined && old.kind === kind && old.code === code && sameValue(old.initial, pick(server(root))) && takes(el, old.value)) write(old.value);
  }
};

/**
 * noteFocus returns the id and the selection of the focused element of
 * document, or null when it has no id.
 */
export const noteFocus = (document) => {
  const el = get(document, "activeElement");
  const id = el === null ? null : getAttribute(el, "id");
  return id ? { id, selection: selectionOf(el) } : null;
};

/**
 * refocus focuses the element of document with the id note names, with its
 * selection.
 */
export const refocus = (document, note) => {
  const el = note === null ? null : call(document, "getElementById", note.id);
  if (el !== null) restoreFocus({ doc: document, el, selection: note.selection });
};
