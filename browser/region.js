// The page region (ui.PageRegion): the output of the page component inside
// its layouts, between <!--ts& TOKEN page--> and <!--/ts& TOKEN-->. It is
// bound under an owner of its own, which ctx.page names inside it: a
// navigation in place whose destination has the same frame (navigatePage.js)
// replaces the region alone and binds it again, and the layouts around it
// stay with their owners, signals, handlers and nodes. Its identities are of
// a scope of their own, "0:N" and shards "0.N" (render.RegionInstance).

import { documentOf } from "./appEvents.js";
import { createOwner } from "./reactive.js";
import { call, commentNode, get, nextSibling, nodeType, ownerDocument, parentNode } from "./dom.js";
import { holdScoped, inScope, redeclaration } from "./wire.js";
import { releaseTable } from "./signalTable.js";
import { readShardMarker } from "./shardMarker.js";
import { bindTableKeys } from "./urlState.js";
import { carryKept, keptSignals, viewStates } from "./regionState.js";
export { keepsState } from "./regionState.js"; // for runtime.js, whose imports stay those of before

/**
 * regionMarker is the kind of the region's comments; regionScope the scope
 * of its identities. browser/testdata/protocol.json holds the marker for
 * both sides.
 */
export const regionMarker = "ts&";
const regionScope = "0";

/**
 * regions holds, per document, the region of the page on screen: { start,
 * end, owner, parent, top, count, states }, parent the context of the
 * layouts around it, top the owner of the whole page, count the regions
 * its page holds, states its States (regionState.js), null when unknown.
 * Only a page with exactly one has a region (regionOf).
 */
const regions = new WeakMap();

/**
 * regionOf returns the region of the page on screen in document, or null:
 * none, more than one, or the page that bound it was released (a body
 * swap, a page without a region).
 */
export const regionOf = (document) => {
  const region = regions.get(document);
  return region !== undefined && region.count === 1 && !region.top.disposed && !region.owner.disposed ? region : null;
};

/**
 * regionOwnerOf returns the owner of the region on screen in the document
 * of ctx's page, or null: a navigation that replaces the region releases
 * it, which tells a caller in the layouts that its redirect was shown
 * (procedure.js, form.js).
 */
export const regionOwnerOf = (ctx) => {
  const root = ctx.root ?? null;
  if (root === null) return null;
  return regionOf(documentOf(root))?.owner ?? null;
};

/**
 * fosterParents are the elements whose content the HTML parser moves out
 * (foster parenting) or drops when it is not of their own children: a
 * region whose comments stand directly in one does not hold what the
 * server put between them (<table>{ children... }</table> with a page of
 * paragraphs), so it is none, and the body is swapped.
 */
const fosterParents = new Set(["table", "thead", "tbody", "tfoot", "tr", "colgroup", "select"]);

/**
 * wellPlaced reports whether the region comment start stands where any
 * content stays.
 */
export const wellPlaced = (start) => {
  const parent = parentNode(start);
  return parent !== null && !fosterParents.has(get(parent, "localName"));
};

/**
 * regionEnd returns the comment that ends the region opened by start, a
 * later sibling, or null.
 */
const regionEnd = (start, token) => {
  for (let node = nextSibling(start); node !== null; node = nextSibling(node)) {
    if (nodeType(node) === commentNode && node.data === `/${regionMarker} ${token}`) return node;
  }
  return null;
};

/**
 * regionContext returns the context the region's content binds with, from
 * parent's, the layouts': an owner of its own, a child of parent's, which
 * ctx.page names, so a handler's run in the region ends when the region is
 * replaced (bind.js); top keeps naming the whole page's (storage signals,
 * two-way bindings). The region starts from the layouts' procedures and
 * forms and adds its own beside them, which go with it.
 */
const regionContext = (parent, more = {}) => {
  const owner = createOwner(parent.signals, parent.owner);
  return { ...parent, ...more, owner, page: owner, top: parent.top ?? parent.page, procedures: new Map(parent.procedures), forms: new Map(parent.forms) };
};

/**
 * bindRegion binds the region that starts at the comment start, of a page
 * bound with ctx, with walk(first, stop, ctx), and returns the node the walk
 * of the page goes on after: its end comment. A region without its end
 * comment, or whose comments stand in a table or select, is reported and
 * its content bound as the page's, its render keys too: start declares the
 * table's entries no marker referred to with the page's context
 * (holdScoped) before it marks the links. Such a page has no region: a
 * navigation swaps the body, which releases them with the page.
 */
export const bindRegion = (start, ctx, walk) => {
  const end = regionEnd(start, ctx.token);
  const document = ownerDocument(start);
  const top = ctx.top ?? ctx.page;
  const known = regions.get(document);
  const count = known !== undefined && known.top === top ? known.count + 1 : 1;
  if (end === null || !wellPlaced(start)) {
    console.error("templstack: the page region skipped", new Error(end === null ? "no end comment" : "its comments stand in a table or select, whose content the parser moved"));
    regions.set(document, { ...known, top, count: 2 });
    return start;
  }
  const inner = regionContext(ctx);
  regions.set(document, { start, end, owner: inner.owner, parent: ctx, top, count, states: ctx.signalTable?.keep ?? null });
  bindTableKeys(inner, true); // the region's render keys go with it (urlState.js)
  walk(nextSibling(start), end, inner);
  return end;
};

/**
 * prepareRegion returns the context of a page region a navigation renders
 * in the browser (blockNavigate.js) before it replaces the region of
 * document: the context startRegion would make, its owner made now, so the
 * captures of the render belong to it, with signals of its own, a scratch
 * registry the render's State calls declare the region's identities in
 * while the region on screen keeps its own. token and signalTable are the
 * answer's.
 */
export const prepareRegion = (document, token, signalTable) =>
  regionContext(regionOf(document).parent, { token, signalTable, redeclaration: redeclaration(regionScope, {}, true), signals: new Map() });

/**
 * startRegion binds the region between start and end, new on screen, of the
 * page next whose render announced token and whose signal table is
 * signalTable, in place of the region of document, which it releases first,
 * with the registry's identities of the region's scope: the new content
 * declares them anew. walk is bindRegion's. Then the layouts' shards whose
 * content changed since their frame was rendered catch up with next, whose
 * visitor tag is visitor (refreshKept). With view, { prepared, live }, the
 * region was rendered in the browser (blockNavigate.js renderView): it binds
 * with the prepared context, whose signals move into the registry, and the
 * live values its markers name. With keep (regionState.js noteKeep), a
 * navigation that changes a render key, the old region's States whose
 * values the new one keeps stay in the registry, where the new markers find
 * them as a shard's new content finds its own (wire.js decodeSignal), or
 * give their values to the view's. It returns the new region's owner.
 */
export const startRegion = (document, { start, end, next, signalTable, visitor, view = null, keep = null }, token, walk) => {
  const old = regionOf(document);
  const states = view === null ? (signalTable.keep ?? null) : viewStates(view.prepared.signals);
  const kept = keptSignals(keep, states);
  old.owner.dispose();
  dropScope(old.parent.signals, regionScope, kept);
  if (view !== null) carryKept(view.prepared, kept);
  // The region's bindings over a layout's signal whose browser value moved
  // since the destination was rendered write on their first run.
  const inner = view === null ? regionContext(old.parent, { token, signalTable, redeclaration: redeclaration(regionScope, {}, true) }) : adopted(old.parent.signals, view);
  regions.set(document, { start, end, owner: inner.owner, parent: old.parent, top: old.top, count: 1, states });
  if (view === null) bindTableKeys(inner, true);
  walk(nextSibling(start), end, inner);
  // The region's shard state no marker referred to is held, and sent back.
  holdScoped(inner, regionScope);
  refreshKept(document, next, token, signalTable, visitor);
  releaseTable(signalTable);
  return inner.owner;
};

/**
 * adopted returns the context a region the browser rendered binds with:
 * prepared's, with the signals its render declared moved into signals, the
 * registry, and live, the values its markers name.
 */
const adopted = (signals, { prepared, live }) => {
  for (const [key, s] of prepared.signals) signals.set(key, s);
  return { ...prepared, signals, live };
};

// ---------------------------------------------------------------------------
// The layouts' shards

/**
 * keptShards holds, per document, the shard instances of the layouts (not
 * of the page region): { name, instance, start, live, busy, apply, renew,
 * stale }, busy() true while a request is under way, live the live
 * instance (live.js joinLive: { gen, failed }) or null.
 * The frame digest covers what the server rendered; an instance whose
 * content was replaced since (a load, a refresh, a poll, a live update, a
 * ride) shows something else, which a page swap must not keep blindly. On
 * a page that names its visitor, a live instance's generation and content
 * are not in it (ui/shard.go writeShard): its generation tells.
 */
const keptShards = new WeakMap();

/**
 * keepShard records the shard instance of shard of a page bound with ctx,
 * when it is one of the layouts, while its owner lives, and returns its
 * record, whose replaced() the instance calls on each new content; null
 * for an instance of the region.
 */
export const keepShard = (ctx, shard) => {
  if (ctx.top !== undefined && ctx.page !== ctx.top) return null;
  const document = ownerDocument(shard.start);
  if (!keptShards.has(document)) keptShards.set(document, new Set());
  const set = keptShards.get(document);
  const record = { ...shard, stale: false, replaced: () => (record.stale = true) };
  set.add(record);
  ctx.owner.onDispose(() => set.delete(record));
  return record;
};

/**
 * refreshKept brings each layout's shard instance whose content was
 * replaced since its frame was rendered in line with next, the page just
 * shown by a page swap: when next holds the same instance with its content
 * rendered, that content is put in place as the instance's own answer
 * would be (the answer's token and signal table), without a request, a
 * request under way cancelled; otherwise (a deferred or lazy placeholder)
 * the instance asks again at once, which aborts a request under way, and
 * keeps what it shows until the answer lands; if that request fails or is
 * refused, the destination's own content of the instance (its placeholder)
 * is shown, as a body swap would have. An instance whose request is under
 * way counts as replaced: its older answer would land after the swap. A
 * live instance, whose content is the server's latest only by its own
 * request, never takes the destination's content: it asks again only when
 * next names another generation than the one it holds (a frame the
 * connection missed), or its last request failed, and then holds next's;
 * generations are random, so only a difference tells. Otherwise its
 * content is the latest, or a frame's request under way brings one at
 * least as new. On a page that names no visitor (visitor, next's tag,
 * absent or "?"), the frame counts a live instance's content as rendered
 * and the same tag stands for every visitor: one whose content was
 * replaced since (a refresh after a sign-in), and a deferred or lazy one,
 * asks again as any replaced or deferred one does.
 */
const refreshKept = (document, next, token, signalTable, visitor) => {
  const set = keptShards.get(document);
  if (set === undefined) return;
  const named = typeof visitor === "string" && visitor !== "" && visitor !== "?";
  for (const record of [...set]) {
    if (!set.has(record)) continue; // released by a content shown above
    // Not live, untouched since the frame, and no request under way,
    // whose older answer would land after the swap.
    const replaced = record.stale || record.busy();
    if (record.live === null && !replaced) continue;
    const found = shardIn(next, token, record);
    const fallback = found === null ? null : { nodes: found.nodes, signalTable: keptTable(signalTable), token };
    // By generation: a live instance on a page that names its visitor, or
    // one whose content is still the one the frame counted, else as any
    // shard (a deferred one's placeholder, a replaced content).
    if (record.live !== null && (named || (!replaced && found?.rendered !== false))) {
      if (found !== null && found.gen === record.live.gen && !record.live.failed()) continue;
      if (found !== null) record.live.gen = found.gen;
      record.renew(fallback);
    } else if (!replaced) continue;
    else if (found !== null && found.rendered && record.live === null) record.apply(found.nodes, signalTable, token);
    else record.renew(fallback);
    record.stale = false;
  }
};

/**
 * keptTable returns a copy of the signal table state, which outlives the
 * release of the original after the binding pass: a fallback binds with it
 * later (refreshKept).
 */
const keptTable = (state) => ({ ...state, signals: state.signals && new Map(state.signals), forms: state.forms && new Map(state.forms) });

/**
 * shardIn returns the instance of shard in the body of next, with the
 * marks of token: { nodes, rendered, gen }, its content nodes, whether
 * they are its content (not the placeholder of a deferred or lazy
 * instance) and its live generation (undefined when not live); or null
 * when next has none.
 */
const shardIn = (next, token, { name, instance }) => {
  const prefix = `ts# ${token} ${name} ${instance} `;
  const walker = call(next, "createTreeWalker", get(next, "body"), 0x80); // NodeFilter.SHOW_COMMENT
  let start = null;
  for (let node = walker.lastChild(); node !== null; node = walker.previousSibling()) if (node.data.startsWith(prefix)) start = node;
  if (start === null) return null;
  const spec = start.data.slice(`ts# ${token} `.length);
  let words;
  try {
    ({ words } = readShardMarker(spec));
  } catch {
    return null;
  }
  const nodes = [];
  let depth = 0;
  for (let node = nextSibling(start); node !== null; node = nextSibling(node)) {
    if (nodeType(node) === commentNode && node.data.startsWith(`ts# ${token} `)) depth++;
    else if (nodeType(node) === commentNode && node.data === `/ts# ${token}` && depth-- === 0) {
      return { nodes, rendered: !words.has("defer") && !words.has("lazy"), gen: words.get("live") };
    }
    nodes.push(node);
  }
  return null;
};

/**
 * dropScope removes from the registry signals the identities declared in
 * the scope instance or in a shard nested in it, but those of kept.
 */
const dropScope = (signals, instance, kept) => {
  for (const key of [...signals.keys()]) {
    if (inScope(JSON.parse(key), instance) && !kept.has(key)) signals.delete(key);
  }
};
