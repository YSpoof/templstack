// The development check of a page's view (design-page-views.md section 4).
// A page view is the page's body as one browser function, built by the
// block builder (blockRender.js pageSlots, b.block): its module, view-X.js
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
import { encodeArgument, lookup, resolve } from "./wire.js";
import { keyOf } from "./signalTable.js";
import { fillResources, resourceCache } from "./resource.js";
import { pageSlots, renderContext } from "./blockRender.js";
import { difference, pageComments } from "./block.js";
import { parseRendered } from "./shardRequest.js";
import { ownerDocument, parentNode } from "./dom.js";

/** setOf names a set of resource name: its arguments' key, as member r's (signalTable.js). */
const setOf = (name, args) => JSON.stringify([name, keyOf(args)]);

/** shown writes a set for a report: NAME(ARGS), each argument as encoded. */
const shown = (name, args) => `${name}(${args.map((a) => JSON.stringify(a)).join(", ")})`;

/** refuse is the fetch of the check's cache: it sends no request. */
const refuse = () => Promise.reject(new Error("templstack: the check of a page's view sends no request"));

/**
 * scratchOf returns a context for the view's render beside ctx, the page's,
 * which it shares nothing of that a render changes: signals, procedures,
 * owner and resource cache are its own, the cache filled with reads alone.
 * The view's entry is in its table under key.
 */
const scratchOf = (ctx, owner, key, entry, reads) => {
  const signalTable = { problem: null, signals: new Map(), forms: new Map(), resources: reads, view: null };
  const scratch = { ...ctx, table: { ...ctx.table, [key]: [entry] }, signals: owner.signals, owner, page: owner, procedures: new Map(), shards: new Map(), forms: new Map(), resources: resourceCache(owner, ctx.root, refuse), signalTable };
  fillResources(scratch, signalTable);
  return scratch;
};

/**
 * checkPage checks the view of the page bound with ctx; check is { view,
 * start, server }: view the table's member v, start the region's start
 * comment, server the region's markup as the server wrote it (block.js
 * markup); importView(name) imports the view's module (code.js importCode).
 * It reports, in the console: a read the view makes of a set the server's
 * render did not read, each set the server read that the view does not, a
 * view that fails, and the first place where the two markups differ.
 */
export const checkPage = async (ctx, { view: { file, payload, reads }, start, server }, importView) => {
  const label = `page ${ctx.view?.location.pathname ?? ""}`;
  const owner = createOwner(new Map());
  try {
    const { default: entry } = await importView(file);
    const key = file.slice("view-".length, -".js".length);
    const scratch = scratchOf(ctx, owner, key, entry, reads);
    const [fn, captures] = resolve(`${key}.0`, payload, scratch);
    const [, types] = lookup(`${key}.0`, scratch.table);
    // Each read of a captured resource is noted, by its set.
    const embedded = new Map(reads.map(([name, args]) => [setOf(name, args), shown(name, args)]));
    const read = new Set();
    let missing = null;
    const watched = captures.map((capture, i) => {
      if (types[i].kind !== "resource") return capture;
      const name = Array.isArray(payload[i]) ? payload[i][0] : payload[i];
      const get = (...args) => {
        const encoded = args.map(encodeArgument);
        read.add(setOf(name, encoded));
        if (!embedded.has(setOf(name, encoded))) missing ??= shown(name, encoded);
        return capture.get(...args);
      };
      return { ...capture, get };
    });
    let html;
    try {
      html = fn(...watched)(renderContext(scratch, pageSlots(scratch), true));
    } catch (error) {
      if (!isNotYet(error) || missing === null) throw error;
      console.error(`templstack: ${label}: the browser reads resource ${missing}, which the server's render of the page did not read`);
      return;
    }
    for (const [set, text] of embedded) {
      if (!read.has(set)) console.error(`templstack: ${label}: the server read resource ${text}, which the browser's view does not read`);
    }
    difference(server, parseRendered(html, ctx.document ?? ownerDocument(start), parentNode(start)), label, pageComments);
  } catch (error) {
    console.error(`templstack: ${label}: the view failed`, error);
  } finally {
    owner.dispose();
  }
};
