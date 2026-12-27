// The development check of a page's view (design-page-views.md section 4).
// A page view is the page's body as one browser function, built by the
// block builder (blockRender.js b.block, blockSlots.js pageSlots): its module, view-X.js
// beside the runtime, exports [FUNCTION, TYPES] as an entry of the
// expression table. In development the server writes member v of the
// page's signal table (signalTable.js parseView): the module, the payload
// of the view's captures and the results of every resource read of the
// region's render. Once the page is bound, the view renders the region from
// these alone, in a scratch context, and its markup is compared with the
// server's, so the two renderers are known to agree before a navigation
// renders a page in the browser. Nothing it renders is bound or shown, it
// sends no request, and every failure is a report in the console.

import { createOwner, isNotYet } from "./reactive.js";
import { lookup, resolve } from "./wire.js";
import { setOf } from "./signalTable.js";
import { fillResources, resourceCache } from "./resource.js";
import { renderContext, watchReads } from "./blockRender.js";
import { islandsAside, viewSlots } from "./blockIsland.js";
import { compareMarkup, markup, pageComments } from "./block.js";
import { parseRendered } from "./shardRequest.js";
import { ownerDocument, parentNode } from "./dom.js";

/** shown writes a set for a report: NAME(ARGS), each argument as encoded. */
const shown = (name, args) => `${name}(${args.map((a) => JSON.stringify(a)).join(", ")})`;

/** refuse is the fetch of the check's cache: it sends no request. */
const refuse = () => Promise.reject(new Error("templstack: the check of a page's view sends no request"));

/**
 * scratchOf returns a context for the view's render beside ctx, the page's,
 * which it shares nothing of that a render changes: signals, procedures,
 * owner and resource cache are its own, the cache filled with reads alone.
 * The view's entry is in its table under key; its address is address
 * (formRender.js formAttrs).
 */
const scratchOf = (ctx, owner, key, entry, reads, address) => {
  const signalTable = { problem: null, signals: new Map(), forms: new Map(), resources: reads, view: null };
  const scratch = { ...ctx, location: address, table: { ...ctx.table, [key]: [entry] }, signals: owner.signals, owner, page: owner, procedures: new Map(), shards: new Map(), forms: new Map(), resources: resourceCache(owner, ctx.root, refuse), signalTable };
  fillResources(scratch, signalTable);
  return scratch;
};

/**
 * evaluateDeferred evaluates what the server evaluates at render and a
 * view's render leaves for later, so that its reads count as the view's:
 * each derived value of owner, which the view computes once something reads
 * it (a signal's get reads nothing), and, of the render's live entries, an
 * Effect's value (its first pair) and a leave guard's condition (the entry
 * with a message), which run once the page is bound.
 */
export const evaluateDeferred = (owner, live) => {
  for (const s of owner.signals.values()) s.get();
  for (const entry of live) {
    if (entry.pairs !== undefined) entry.pairs[0][0](...entry.pairs[0][1]);
    else if (entry.message !== undefined) entry.fn(...entry.captures);
  }
};

/**
 * checkPage checks the view of the page bound with ctx; check is { view,
 * start, server }: view the table's member v, start the region's start
 * comment, server the region's markup as the server wrote it (block.js
 * markup); importView(name) imports the view's module (code.js importCode).
 * It reports, in the console: a read the view makes of a set the server's
 * render did not read, each set the server read that the view does not
 * (what the view evaluates later counts: evaluateDeferred), a
 * view that fails, and the first place where the two markups differ, the
 * islands' tokens, generations and Component content aside.
 */
export const checkPage = async (ctx, { view: { file, payload, reads }, start, server }, importView) => {
  // The address the page was shown at: the view renders once its module is
  // loaded, when an in-place navigation may have left the page already.
  const address = ctx.view === undefined ? undefined : new URL(ctx.view.location.href);
  const label = `page ${address?.pathname ?? ""}`;
  const owner = createOwner(new Map());
  try {
    const { default: entry } = await importView(file);
    const key = file.slice("view-".length, -".js".length);
    const scratch = scratchOf(ctx, owner, key, entry, reads, address);
    const [fn, captures] = resolve(`${key}.0`, payload, scratch);
    const [, types] = lookup(`${key}.0`, scratch.table);
    // Each read of a captured resource is noted, by its set.
    const embedded = new Map(reads.map(([name, args]) => [setOf(name, args), shown(name, args)]));
    const read = new Set();
    let missing = null;
    const watched = watchReads(captures, types, payload, (name, encoded) => {
      read.add(setOf(name, encoded));
      if (!embedded.has(setOf(name, encoded))) missing ??= shown(name, encoded);
    });
    let html;
    try {
      // URL state starts from the page's query, as the server's render did.
      const b = renderContext(scratch, viewSlots(scratch, address ?? null), true);
      html = fn(...watched)(b);
      evaluateDeferred(owner, b.live);
    } catch (error) {
      if (!isNotYet(error) || missing === null) throw error;
      console.error(`templstack: ${label}: the browser reads resource ${missing}, which the server's render of the page did not read`);
      return;
    }
    for (const [set, text] of embedded) {
      if (!read.has(set)) console.error(`templstack: ${label}: the server read resource ${text}, which the browser's view does not read`);
    }
    // The islands' comments are compared, a Component's content is the
    // server's alone (blockIsland.js islandsAside).
    const browser = markup(parseRendered(html, ctx.document ?? ownerDocument(start), parentNode(start)), pageComments);
    compareMarkup(islandsAside(server), islandsAside(browser), label);
  } catch (error) {
    console.error(`templstack: ${label}: the view failed`, error);
  } finally {
    owner.dispose();
  }
};
