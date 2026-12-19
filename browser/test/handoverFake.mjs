// The fake of the handover tests (model.handover*.test.mjs): a page with the
// shard "part" (instance 1, argument signal 5) whose content the test renders
// again, an effect marker, and typing into a field.
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected

/** effectComment writes <!--ts! COMPUTE APPLY [[...], [...]]-->. */
export const effectComment = (compute, apply, computeCaptures, applyCaptures) =>
  comment(`ts! ${compute} ${apply} ${JSON.stringify([computeCaptures, applyCaptures])}`);

/**
 * shardPage binds a page with the shard around nodes, in development, and
 * outside after it.
 */
export const shardPage = (table, nodes, outside = []) => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(comment('ts# part 1 [[5,"t","a"]]'), ...nodes, comment("/ts#"), ...outside);
  const owner = start(doc, table, { fetch, dev: true });
  return { doc, requests, signals: owner.signals, owner };
};

/**
 * update renders the shard again with nodes(): its argument changes, and the
 * answer arrives.
 */
export const update = async ({ doc, requests, signals }, nodes) => {
  signals.get("5").set(`v${requests.length}`);
  await settle();
  doc.fragments.set("again", nodes);
  requests.at(-1).respond(200, "text/html", "again");
  await settle();
  await settle();
};

/** typeInto focuses el and types text into it. */
export const typeInto = (doc, el, text) => {
  doc.activeElement = el;
  el.typeInto(text, text.length);
};
