// Element references (add-refs): data-ts-ref="TOKEN ID" names an element, and
// a capture of type r decodes to an object whose methods call one DOM method
// on the element the identity names when the method runs. Nothing else of
// the element is reachable from a handler.

import { call, get, has, localName } from "./dom.js";

/**
 * methods are the DOM methods a ref offers, with their constant arguments.
 * scrollIntoView scrolls as little as needed.
 */
const methods = {
  focus: [],
  blur: [],
  select: [],
  scrollIntoView: [{ block: "nearest", inline: "nearest" }],
  click: [],
  showModal: [],
  show: [],
  close: [],
  showPopover: [],
  hidePopover: [],
  reset: [],
  requestSubmit: [],
};

/**
 * registries holds, per page, the element each ref identity names, as
 * { el }. A page is known by its signals map, which its shards share,
 * as ref identities are numbered with the signals'.
 */
const registries = new WeakMap();
const registry = (page) => {
  if (!registries.has(page)) registries.set(page, { refs: new Map(), logged: new Set() });
  return registries.get(page);
};

/**
 * bindRef makes the ref id name el while ctx's owner lives. The latest
 * binding wins: a shard rendered again binds its new content before the old
 * content's owner is disposed, and disposing removes only its own entry.
 */
export const bindRef = (el, id, ctx) => {
  const { refs } = registry(ctx.signals);
  const key = String(id);
  const entry = { el };
  refs.set(key, entry);
  ctx.owner.onDispose(() => {
    if (refs.get(key) === entry) refs.delete(key);
  });
};

/**
 * decodeRef returns the object translated code calls for the ref id, a
 * valid identity or null.
 */
export const decodeRef = (id, ctx) => {
  if (id === null) throw new Error("malformed element reference");
  const key = String(id);
  const { refs, logged } = registry(ctx.signals);
  /**
   * say logs message once per ref and method, in development mode only.
   */
  const say = (name, message) => {
    if (!ctx.dev || logged.has(`${key} ${name}`)) return;
    logged.add(`${key} ${name}`);
    console.error(`templstack: ref ${key}: ${message}`);
  };
  const run = (name, args) => () => {
    const el = refs.get(key)?.el;
    if (el === undefined || get(el, "isConnected") !== true) return;
    if (!has(el, name)) {
      say(name, `<${localName(el)}> has no method ${name}`);
      return;
    }
    // A method may refuse the element's state: showPopover without the
    // popover attribute, showModal on an open dialog. It then does nothing,
    // and the handler goes on.
    try {
      call(el, name, ...args);
    } catch (error) {
      say(name, `${name} failed: ${error?.name ?? error}`);
    }
  };
  return Object.fromEntries(Object.entries(methods).map(([name, args]) => [name, run(name, args)]));
};
