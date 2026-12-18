// The options of handler and model markers: the handler marker's event field
// EVENT/OPTIONS and the model marker's PAYLOAD OPTIONS. The server has the
// same rules (internal/render/options.go); testdata/markers.json pins both.
// Only the canonical form the server writes is accepted.

/**
 * active is written by the generator for a handler that calls
 * e.PreventDefault(): its listener is not passive. notEditable and server
 * come last, after the options older markers carry; server is written for
 * a window handler of a server event (ui.NewEvent), which the page lists on
 * its live connection.
 */
const handlerOptions = ["prevent", "stop", "once", "self", "capture", "passive", "active", "outside", "debounce", "throttle", "keys", "notEditable", "server"];
const modifiers = ["ctrl", "alt", "shift", "meta"];
const namedKeys = new Set([
  "enter", "escape", "tab", "space", "backspace", "delete", "insert", "home", "end", "pageup", "pagedown",
  "arrowup", "arrowdown", "arrowleft", "arrowright",
  "f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f11", "f12",
]);
const maxDelay = 3600000; // one hour, in milliseconds

const isKey = (name) => /^[a-z0-9]$/.test(name) || namedKeys.has(name);

/**
 * nameAndArg splits an option, NAME or NAME:ARG, into its name and its
 * argument, null without one.
 */
const nameAndArg = (item) => {
  const colon = item.indexOf(":");
  return colon < 0 ? [item, null] : [item.slice(0, colon), item.slice(colon + 1)];
};

/**
 * parseDelay returns the milliseconds of text, or null.
 */
const parseDelay = (text) => {
  if (!/^[1-9][0-9]{0,6}$/.test(text)) return null;
  const ms = Number(text);
  return ms <= maxDelay ? ms : null;
};

/**
 * parseKeys returns { key, ctrl, alt, shift, meta } for keys in the
 * canonical form (modifiers in order, then one key), or null.
 */
const parseKeys = (text) => {
  const parts = text.split("+");
  const key = parts.pop();
  if (!isKey(key)) return null;
  let last = -1;
  const keys = { key, ctrl: false, alt: false, shift: false, meta: false };
  for (const part of parts) {
    const at = modifiers.indexOf(part);
    if (at <= last) return null;
    last = at;
    keys[part] = true;
  }
  return keys;
};

/**
 * combinationProblem says why the options may not stand together on a
 * handler of kind, or returns null.
 */
const combinationProblem = (kind, o) => {
  if (o.passive && o.prevent) return "passive and prevent";
  if (o.debounce && o.throttle) return "debounce and throttle";
  if (o.active && (o.prevent || o.passive || o.outside || o.debounce || o.throttle)) return "active with prevent, passive, outside, debounce or throttle";
  if (o.outside && (o.prevent || o.stop || o.self || o.capture)) return "outside with prevent, stop, self or capture";
  if (kind !== "e" && (o.self || o.outside)) return "self or outside off an element";
  if (o.server && (kind !== "w" || o.active || o.keys)) return "server off the window, or with active or keys";
  return null;
};

/**
 * parseHandlerOptions returns the options of a handler marker of kind (e,
 * w or d) as an object: each present option true, debounce and throttle
 * their milliseconds, keys the parsed keys. It throws for options the
 * server never writes.
 */
export const parseHandlerOptions = (kind, text) => {
  if (kind !== "e" && kind !== "w" && kind !== "d") throw new Error(`kind ${kind} takes no options`);
  const options = {};
  let last = -1;
  for (const item of text.split(",")) {
    const [name, arg] = nameAndArg(item);
    const at = handlerOptions.indexOf(name);
    if (at < 0) throw new Error(`unknown option ${JSON.stringify(name)}`);
    if (at <= last) throw new Error(`option ${name} out of order or twice`);
    last = at;
    let value = true;
    if (name === "debounce" || name === "throttle") value = arg === null ? null : parseDelay(arg);
    else if (name === "keys") value = arg === null ? null : parseKeys(arg);
    else if (arg !== null) value = null;
    if (value === null) throw new Error(`malformed option ${name}`);
    options[name] = value;
  }
  const problem = combinationProblem(kind, options);
  if (problem !== null) throw new Error(`options ${problem} cannot stand together`);
  return options;
};

/**
 * parseModelOptions returns { lazy: true } or { debounce: MS } for the
 * options of a model marker, or throws.
 */
export const parseModelOptions = (text) => {
  if (text === "lazy") return { lazy: true };
  const ms = text.startsWith("debounce:") ? parseDelay(text.slice("debounce:".length)) : null;
  if (ms === null) throw new Error(`binding options ${JSON.stringify(text)} are not lazy or debounce:MS`);
  return { debounce: ms };
};

/**
 * keysMatch reports whether the keyboard event matches keys: its key, in
 * either case (KeyboardEvent.key names Escape, PageUp, F1, ...; a letter
 * with shift is upper case), with exactly the modifiers listed, and no
 * input method composing.
 */
export const keysMatch = (keys, event) => {
  // The Enter or Escape that confirms or ends an input method's composition
  // belongs to the composition, not to the page.
  if (typeof event.key !== "string" || event.isComposing === true) return false;
  const pressed = keys.key === "space" ? event.key === " " : event.key.toLowerCase() === keys.key;
  return pressed && modifiers.every((m) => keys[m] === (event[`${m}Key`] === true));
};

/**
 * The options each trigger takes, in the order a marker writes them; mount,
 * flash and failure take none. once and beforeFetch are flags, the others
 * take milliseconds.
 */
const triggerOptions = { visible: ["once"], size: ["debounce", "throttle"], interval: ["every"], leave: ["beforeFetch"], mount: [], flash: [], failure: [] };
const triggerFlags = ["once", "beforeFetch"];

/**
 * parseTrigger returns the field NAME[/OPTIONS] of a trigger marker as {
 * name, once, debounce, throttle, every, beforeFetch }, or throws for a field the server
 * never writes.
 */
export const parseTrigger = (field) => {
  const slash = field.indexOf("/");
  const name = slash < 0 ? field : field.slice(0, slash);
  if (!Object.hasOwn(triggerOptions, name)) throw new Error(`unknown trigger ${JSON.stringify(name)}`);
  const allowed = triggerOptions[name];
  const trigger = { name };
  let last = -1;
  for (const item of slash < 0 ? [] : field.slice(slash + 1).split(",")) {
    const [option, arg] = nameAndArg(item);
    const at = allowed.indexOf(option);
    if (at <= last) throw new Error(`trigger ${name} does not take option ${JSON.stringify(option)} here`);
    last = at;
    let value = arg === null;
    if (!triggerFlags.includes(option)) value = arg === null ? null : parseDelay(arg);
    if (option === "every" && value !== null && value < 100) value = null;
    if (value === null || value === false) throw new Error(`malformed option ${option}`);
    trigger[option] = value;
  }
  if (name === "interval" && !trigger.every) throw new Error("interval needs every:MS");
  if (trigger.debounce && trigger.throttle) throw new Error("debounce and throttle cannot stand together");
  return trigger;
};
