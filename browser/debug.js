// The debug list (add-debug-signals): one line per signal and derived value
// of the page, ID TYPE = VALUE, in identity order, kept up to date, written
// as text. bind.js imports this module only on a development page whose
// data-ts-debug marker carries the token; production pages never load it.

import { text } from "./expr.js";
import { set } from "./dom.js";
import { own, signalInfo } from "./wire.js";
import { isNotYet, signal } from "./reactive.js";
import { storedOf } from "./storageState.js";

const longest = 500; // characters of one value

const isHighSurrogate = (s, i) => s.charCodeAt(i) >= 0xd800 && s.charCodeAt(i) <= 0xdbff;

/**
 * cut keeps the first longest characters of s, one less where the last
 * would split a surrogate pair, and marks the cut.
 */
const cut = (s) => {
  if (s.length <= longest) return s;
  const end = isHighSurrogate(s, longest - 1) ? longest - 1 : longest;
  return `${s.slice(0, end)}…`;
};

/**
 * show writes v as Go-like text: strings quoted, ints and floats as Format
 * writes them, slices [a, b], structs {Name: "x"}; it stops building once
 * the text is past longest characters, which cut then marks.
 */
const show = (v) => {
  let out = "";
  const add = (part) => {
    out += part;
    return out.length <= longest;
  };
  const write = (x) => {
    if (typeof x === "string") {
      const head = x.length > longest ? x.slice(0, isHighSurrogate(x, longest) ? longest : longest + 1) : x;
      return add(JSON.stringify(head));
    }
    const list = Array.isArray(x);
    if (!list && (x === null || typeof x !== "object")) return add(text(x));
    if (!add(list ? "[" : "{")) return false;
    let first = true;
    for (const key of Object.keys(x)) {
      if (!first && !add(", ")) return false;
      first = false;
      if (!list && !add(`${key}: `)) return false;
      if (!write(x[key])) return false;
    }
    return add(list ? "]" : "}");
  };
  write(v);
  return cut(out);
};

/**
 * byIdentity orders the page's identities by number, then a shard's by
 * text.
 */
const byIdentity = ([a], [b]) => {
  if (typeof a !== typeof b) return typeof a === "number" ? -1 : 1;
  if (typeof a === "number") return a - b;
  return a < b ? -1 : Number(a > b);
};

/**
 * line is the list's line of entry s with identity id.
 */
const line = (id, s) => {
  const type = signalInfo.get(s)?.typeText ?? "derived";
  try {
    return `${id} ${type} = ${show(s.get())}`;
  } catch (error) {
    if (isNotYet(error)) return `${id} ${type} waits for a resource`;
    return `${id} ${type} fails: ${error?.message ?? error}`;
  }
};

/**
 * showSignals keeps el's text the list of ctx's page, while el's part of
 * the page lives. The effect reads every value, so a change rewrites the
 * list; entries added or replaced later (a shard's content) are looked for
 * once a second.
 */
export const showSignals = (el, ctx) => {
  const added = signal(0);
  // The entries the list last read, by identity: a shard rendered again may
  // put a new object under a known identity.
  let shown = [];
  own(
    ctx,
    () => {
      added.get();
      const entries = [...ctx.signals.entries()].map(([key, s]) => [JSON.parse(key), s]).sort(byIdentity);
      shown = [...ctx.signals.values()];
      // A storage signal shows the page's shared one, not the declaration's
      // copy, which keeps the initial value.
      set(el, "textContent", entries.map(([id, s]) => line(id, storedOf.get(s) ?? s)).join("\n"));
    },
    "debug",
  );
  const timer = setInterval(() => {
    const now = [...ctx.signals.values()];
    if (now.length !== shown.length || now.some((s, i) => s !== shown[i])) added.set(added.get() + 1);
  }, 1000);
  ctx.owner.onDispose(() => clearInterval(timer));
};
