// What a page view writes beyond a block's markup (design-pages-islands.md
// sections 1.2 and 3): the islands it places, the shards whose content only
// the server renders, and the signals bound to the URL, to storage or to a
// snapshot. viewSlots makes the slots of a page view's render (blockSlots.js
// pageSlots) with these parts, which the render context's b.island,
// b.query, b.queryFlag, b.stored and b.snapshot call, and the bind that
// registers the signals' bindings once the region is bound. A block's render
// has none of them: a block renders again in the browser, where it could
// not place an island again under the same instance, and a page whose block
// holds one is no view (the generator's stop).

import { pageSlots } from "./blockSlots.js";
import { untracked } from "./reactive.js";
import { storedState } from "./reactiveReads.js";
import { own, signalInfo } from "./wire.js";
import { encodeArgument, encodeValue, parseValueType } from "./wireValues.js";
import { readShardMarker } from "./shardMarker.js";
import { isShardName } from "./policy.js";
import { bindSignal, isStateKey, put, sameSettled, sharedOf } from "./urlState.js";
import { readFlag, readQuery } from "./urlQuery.js";
import { bindStorage, isStorageKey, storageKinds, storedOf } from "./storageState.js";

/**
 * commentSafe escapes a JSON payload for an HTML comment as the server's
 * CommentEscaper does (internal/render/payload.go).
 */
const commentSafe = (json) => json.replace(/[-<>&]/g, (c) => `\\u00${c.charCodeAt(0).toString(16)}`);

/**
 * placementWord is the word of a placement kind in the browser's render:
 * Component's content is the server's alone, so it loads as Defer's does.
 */
const placementWord = (kind) => {
  switch (kind) {
    case "component":
    case "defer":
      return "defer";
    case "lazy":
      return "lazy";
  }
  throw new Error(`island of kind ${JSON.stringify(kind)}: the kind is component, defer or lazy`);
};

/**
 * viewSlots returns the slots of a page view's render with ctx (pageSlots),
 * its parts and its bind. url is the destination's URL, whose query URL
 * state starts from; null reads an empty query.
 */
export const viewSlots = (ctx, url = null) => {
  const slots = pageSlots(ctx);
  const query = url === null ? "" : url.search.slice(1);
  const bindings = new Map(); // signal -> its binding member, as the server's entry carries it
  let shards = 0;

  /**
   * entryOf writes an island's argument as the server's payload writer
   * does in a render without a signal table: a signal as [ID, TYPE, VALUE],
   * its binding after, any other value encoded. A derived value or a slice
   * cannot be one, as ui refuses them.
   */
  const entryOf = (v, i) => {
    const info = signalInfo.get(v);
    if (info !== undefined) {
      const entry = [info.id, info.typeText, encodeValue(info.type, untracked(() => v.value()))];
      return bindings.has(v) ? [...entry, bindings.get(v)] : entry;
    }
    if (typeof v?.get === "function") throw new Error(`island argument ${i + 1} is a derived value; pass the signals it is derived from`);
    if (Array.isArray(v)) throw new Error(`island argument ${i + 1} is a slice; pass it in a signal or a struct`);
    return encodeArgument(v);
  };

  /** words are the words of a binding after its key and initial: "shared", then "render". */
  const words = (shared, render) => [...(shared ? ["shared"] : []), ...(render ? ["render"] : [])];

  /** declare makes a page state of the view with its binding member. */
  const declare = (typeText, value, binding) => {
    const s = slots.state(typeText, value);
    bindings.set(s, binding);
    return s;
  };

  slots.parts = {
    /**
     * island writes a shard placement: the start comment with the name, the
     * next instance of the region, the placement's word and the handle's
     * words (live with generation 0), the payload of args, then fallback's
     * markup, none for Component, and the end comment. A Component's
     * instance goes into ctx.componentIslands: the server's page holds its
     * content, which its first load brings here, kept elements included
     * (keepPage.js holdKept).
     */
    island(b, kind, handle, args, fallback) {
      const [name, ...words] = typeof handle === "string" ? [handle] : handle;
      if (!isShardName(name)) throw new Error(`island of shard name ${JSON.stringify(name)}`);
      const placed = [placementWord(kind), ...words.map((w) => (w === "live" ? "live=0" : w))];
      const instance = `0.${++shards}`;
      if (kind === "component") (ctx.componentIslands ??= new Set()).add(instance);
      const spec = `${name} ${instance} ${placed.join(" ")} ${commentSafe(JSON.stringify(args.map(entryOf)))}`;
      readShardMarker(spec); // the runtime's own rule: a malformed word throws here
      const body = kind === "component" || fallback === null ? "" : fallback(b);
      return `<!--ts# ${ctx.token} ${spec}-->${body}<!--/ts# ${ctx.token}-->`;
    },
    /**
     * query is Query: a page state of typeText whose value is key's in the
     * URL's query, initial where it holds none of its form, with the binding
     * the server's entry carries: ["q", KEY, INITIAL], then "shared" for a
     * handle's (shared true) and "render" for a render key (render true;
     * urlState.js queryWords).
     */
    query: (b, key, typeText, initial, render = false, shared = false) => declare(typeText, readQuery(query, key, typeText, initial), ["q", key, encodeValue(parseValueType(typeText), initial), ...words(shared, render)]),
    /** queryFlag is QueryFlag: whether the URL's query holds key. */
    queryFlag: (b, key, render = false, shared = false) => declare("b", readFlag(query, key), ["q", key, false, "flag", ...words(shared, render)]),
    /**
     * stored is LocalStorage (kind l), SessionStorage (kind t), Memory
     * (kind m), Broadcast (kind b) or Leader (kind e, its key the name): the
     * view renders initial, as the server does; the bind reads storage.
     */
    stored(b, kind, key, typeText, initial) {
      if (!storageKinds.includes(kind) || !isStorageKey(key)) throw new Error(`storage signal ${JSON.stringify([kind, key])}`);
      return declare(typeText, initial, [kind, key]);
    },
    /** snapshot is Snapshot: initial, which a traversal restores; shared for a handle's. */
    snapshot(b, key, typeText, initial, shared = false) {
      if (!isStateKey(key)) throw new Error(`snapshot of key ${JSON.stringify(key)}`);
      return declare(typeText, initial, ["s", key, ...words(shared, false)]);
    },
  };

  /** snapshots returns the snapshots the render declared, key -> [TYPE, VALUE], as the server's table holds them. */
  slots.snapshots = () => new Map([...bindings].filter(([, [kind]]) => kind === "s").map(([s, [, key]]) => [key, entryOf(s, 0).slice(1, 3)]));

  /**
   * bind registers the view's bindings with ctx, the context its region
   * binds with, before its markers bind, as a server region's entries do:
   * URL state and snapshots in the page's table (urlState.js bindSignal); a
   * storage signal reads storage (storageState.js bindStorage). A storage
   * signal, and a handle's binding of a key a layout bound already, then
   * follows the page's signal of its key both ways; a storage signal is
   * marked as a value the server did not render, so each reader's first
   * run writes the stored value (wire.js readsKept). Each is declared then:
   * an island's payload that names it finds it.
   */
  slots.bind = (ctx) => {
    for (const [s, binding] of bindings) {
      ctx.redeclaration?.done.add(signalInfo.get(s).id);
      const storage = storageKinds.includes(binding[0]);
      (storage ? bindStorage : bindSignal)(s, binding, ctx);
      const shared = (storage ? storedOf : sharedOf).get(s);
      if (shared === undefined) continue; // its own: the key's first, or refused and reported
      // The view rendered s's own value: URL state's is the address's, which
      // the page's signal took as s joined it (urlState.js bindSignal); a
      // snapshot's bindings write the page's on their first run (wire.js
      // readsKept).
      if (storage) storedState(s);
      else if (!sameSettled(s, shared)) ctx.redeclaration?.kept.add(s);
      put(s, untracked(() => shared.value()));
      own(ctx, () => {
        const v = shared.value();
        untracked(() => put(s, v));
      }, `${storage ? "stored" : "shared"} ${binding[1]}`);
      own(ctx, () => {
        const v = s.value();
        untracked(() => put(shared, v));
      }, `${storage ? "stored" : "shared"} ${binding[1]}`);
      // After the two above, which have stopped then: code of the page that
      // still runs leads no more, and the window's signal is left alone.
      if (binding[0] === "e") ctx.owner.onDispose(() => put(s, false));
    }
  };
  return slots;
};

// ---------------------------------------------------------------------------
// The development checks (blockPage.js, navigateCheck.js)

/**
 * shardComment matches a shard's comment in the markup of a check (block.js
 * markup): its start with the fields, or its end.
 */
const shardComment = /<!--(\/?)ts#(?: ([^]*?))?-->/g;

/**
 * startAside returns the start comment of fields, TOKEN NAME INSTANCE
 * WORDS PAYLOAD, as both renders write it, and whether its body is the
 * server's content alone: without the token; a Component's with defer,
 * which the browser writes; live without its generation, which the
 * browser cannot know; each signal entry by its identity, written as a
 * reference or in full. Fields of no shard stay as they are.
 */
const startAside = (fields) => {
  let marker;
  try {
    marker = readShardMarker(fields.slice(fields.indexOf(" ") + 1));
  } catch {
    return [`<!--ts# ${fields}-->`, false];
  }
  const { name, instance, words, payload } = marker;
  const component = !words.has("defer") && !words.has("lazy");
  const placed = [component ? "defer" : [...words.keys()][0]];
  for (const word of ["debounce", "every", "limit"]) if (words.has(word)) placed.push(`${word}=${words.get(word)}`);
  if (words.has("live")) placed.push("live");
  const entries = payload.map((entry) => (Array.isArray(entry) ? entry[0] : entry));
  return [`<!--ts# ${name} ${instance} ${placed.join(" ")} ${JSON.stringify(entries)}-->`, component];
};

/**
 * islandsAside returns html, the markup of a region for a check, with the
 * shards' comments as both renders write them (startAside) and without
 * what only the server renders: a Component's content, nested shards
 * included. Without bodies, every shard's body goes: a region whose islands
 * loaded since it was rendered.
 */
export const islandsAside = (html, bodies = true) => {
  let out = "";
  let at = 0;
  let depth = 0;
  let skipping = 0; // the depth of the shard whose body goes, 0 for none
  // No comment ends after the last "-->": text that starts one there again
  // and again would have the lazy scan run to the end from each start.
  const ended = html.slice(0, html.lastIndexOf("-->") + 3);
  for (const m of ended.matchAll(shardComment)) {
    if (skipping === 0) out += html.slice(at, m.index);
    at = m.index + m[0].length;
    if (m[1] === "") {
      depth++;
      if (skipping !== 0) continue;
      const [start, component] = startAside(m[2] ?? "");
      out += start;
      if (component || !bodies) skipping = depth;
      continue;
    }
    if (skipping === depth) skipping = 0;
    if (skipping === 0) out += "<!--/ts#-->";
    depth--;
  }
  return skipping === 0 ? out + html.slice(at) : out;
};
