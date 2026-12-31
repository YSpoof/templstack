// The answer of a resource request (resource.js): POST
// /_templstack/resource/NAME carries the argument arrays of its sets, and
// its answer holds one item per set, [TYPE, VALUE] or [STATUS], unless it
// redirects or fails as a whole.

import { failure, post, redirectOf } from "./procedure.js";
import { reread } from "./shardTiming.js";
import { askedByNews, refusalText } from "./stale.js";
import { check, decodeTyped } from "./wireValues.js";

const resourcePath = "/_templstack/resource/";

/**
 * failed is the error of a set that failed: short is what Failed() shows,
 * status the answer's HTTP status, 0 when there was none.
 */
export const failed = (name, short, status, cause) => failure(name, short, short, cause, status, "resource");

/**
 * answer sends the request of sets and returns { items }, one { value } or
 * { error } per set, or { redirect }. A request that fails as a whole gives
 * each set its error: network, status N, stale page, malformed response or
 * timeout, once timer (policy.js limitTimer, which aborts signal) fired
 * before the answer was read whole. One that got no answer is sent again
 * while wanted(), a set of it still the latest of its entry and read
 * (reread). byNews: another tab's news caused it (stale.js askedByNews).
 */
export const answer = async (cache, name, sets, signal, wanted, timer, byNews) => {
  const fetch = byNews ? askedByNews(cache.fetch) : cache.fetch;
  const all = (error) => ({ items: sets.map(() => ({ error })) });
  // A timeout reports no status: the answer did not arrive whole.
  const lapsed = (short, status, error) => all(timer.fired() ? failed(name, "timeout", 0, error) : failed(name, short, status, error));
  let response;
  try {
    const text = JSON.stringify(sets.map((entry) => entry.args));
    response = await timer.bound(reread(() => post(fetch, resourcePath + encodeURIComponent(name), text, signal), signal, wanted));
  } catch (error) {
    return lapsed("network", 0, error);
  }
  if (!response.ok) return all(failed(name, refusalText(response), response.status));
  const to = redirectOf(response);
  if (to !== null) return { redirect: to };
  let items;
  try {
    items = await timer.bound(response.json());
    check(Array.isArray(items) && items.length === sets.length, "not one item per set");
  } catch (error) {
    return lapsed("malformed response", response.status, error);
  }
  return { items: items.map((item) => outcomeOf(name, item, response.status)) };
};

/**
 * outcomeOf returns what the item of a set of resource name says, in an
 * answer of status: { value }, or { error } for [STATUS] or an item that
 * does not decode.
 */
export const outcomeOf = (name, item, status) => {
  if (Array.isArray(item) && item.length === 1 && Number.isInteger(item[0]) && item[0] >= 400 && item[0] <= 599) {
    return { error: failed(name, `status ${item[0]}`, item[0]) };
  }
  try {
    return { value: decodeTyped(item) };
  } catch (error) {
    return { error: failed(name, "malformed response", status, error) };
  }
};
