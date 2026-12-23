// A page a navigation renders in the browser (navigateView.js): the render
// of the page's view into the empty page region of the server's answer,
// which the swap then shows as a server's region (navigatePage.js show).
// The view is the page's body as one browser function (blockPage.js),
// [FUNCTION, TYPES] under the key of its module; its captures are the
// page's parameters, then its handles (resources, procedures).

import { lookup, resolve } from "./wire.js";
import { fillResources, resourceStamp } from "./resource.js";
import { isNotYet } from "./reactive.js";
import { renderContext, watchReads } from "./blockRender.js";
import { viewSlots } from "./blockIsland.js";
import { parseRendered } from "./shardRequest.js";
import { pageTable, setOf } from "./signalTable.js";
import { prepareRegion } from "./region.js";
import { pageRegion } from "./navigateSwap.js";
import { get, insertBefore, nextSibling, parentNode } from "./dom.js";
import { mergeViewHead } from "./viewHead.js";

/**
 * renderView renders the view key with payload into the empty page region
 * of parsed, a frame document the server answered for document ({ next,
 * token }), whose resource results fill the page's cache with stamp. listed
 * holds the sets (signalTable.js setOf) the request named: a read of any other set throws
 * an error marked unlisted, which names it, before it is read, so it asks
 * the server for nothing. url is the destination's, whose query the view's
 * URL state starts from (blockIsland.js) and whose address its forms post to. It returns { prepared, live,
 * nodes, bind, snapshots }: the region's context, prepared before the render
 * (region.js prepareRegion), whose owner owns what the captures made, the
 * live values the markers' @N name, the nodes rendered, and bind(ctx), which
 * registers the view's URL state, storage and snapshot signals with the
 * context the region binds with, before its markers, and the snapshots it
 * declared with their first values (blockIsland.js). The view's head blocks, b.head, go into the
 * answer's head region (viewHead.js mergeViewHead). On a throw, a read the
 * answer did not carry (a NotYet) included, the prepared owner is disposed; a
 * NotYet of a resource refreshed since stamp throws an error marked refreshed.
 */
export const renderView = (document, { next, token }, key, payload, stamp, listed, url = null) => {
  const coming = pageRegion(next, token);
  if (coming === null || nextSibling(coming.start) !== coming.end) throw new Error("the answer has no empty page region");
  const signalTable = pageTable(get(next, "body"), token);
  const prepared = prepareRegion(document, token, signalTable);
  let rendering = true;
  try {
    fillResources(prepared, signalTable, stamp);
    const [fn, captures] = resolve(`${key}.0`, payload, prepared);
    const [, types] = lookup(`${key}.0`, prepared.table);
    // Each read of the first render is of a set the request named; later
    // ones (a block run again) read what they need.
    const watched = watchReads(captures, types, payload, (name, encoded) => {
      if (rendering && !listed.has(setOf(name, encoded))) {
        throw Object.assign(new Error(`read ${name}(${encoded.map((a) => JSON.stringify(a)).join(", ")}), which its reads did not list`), { unlisted: true });
      }
    });
    const slots = viewSlots(prepared, url);
    const b = renderContext(prepared, slots, true);
    // While the view renders, the page's address is the destination's
    // (formRender.js formAttrs): the window still shows the page left.
    if (url !== null) prepared.location = url;
    const html = fn(...watched)(b);
    const parent = parentNode(coming.start);
    const parse = (markup, context) => parseRendered(markup, document, context);
    const nodes = parse(html, parent);
    for (const node of nodes) insertBefore(parent, node, coming.end);
    mergeViewHead(next, token, b.head ?? [], (markup) => parse(markup, null));
    return { prepared, live: b.live, nodes, bind: slots.bind, snapshots: slots.snapshots() };
  } catch (error) {
    prepared.owner.dispose();
    // A refresh since the request was sent kept the answer's result out
    // (fillResources): the miss is this navigation's, not the view's.
    if (isNotYet(error) && resourceStamp(prepared) > stamp) throw Object.assign(new Error("a resource it reads was refreshed meanwhile", { cause: error }), { refreshed: true });
    throw error;
  } finally {
    rendering = false;
    delete prepared.location;
  }
};
