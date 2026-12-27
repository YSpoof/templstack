// A live connection's names changed in place (live-names-in-place): when
// the live names of a page change while its connection is open (liveConnection.js),
// a region swapped under kept layouts, the page sends the whole new set
// with a random token, POST /_templstack/live/names, and the connection
// writes ["names", [KEPT...], [EVENTS...], BOUND, TOKEN] (and
// [RESOURCES...] when the update listed live resources) at the point where
// its frames change from the old names to the new. One update is under way
// at a time; a names frame without its token is not the page's (whoever
// holds the connection's id may send an update).

import { post } from "./procedure.js";

const namesPath = "/_templstack/live/names";

/**
 * newToken returns an update's token: 16 random bytes in base64url.
 */
const newToken = () => btoa(String.fromCharCode(...crypto.getRandomValues(new Uint8Array(16)))).replaceAll("+", "-").replaceAll("/", "_").slice(0, 22);

/**
 * sendNames sends the update of the open connection mine to update,
 * { key, listed }, its body body without the connection's id and the
 * token, through fetch, and marks it under way (mine.pending, with its
 * token) until its names frame (takeNames). It resolves to the answer's
 * status, 0 for none within wait milliseconds, after which the request is
 * aborted.
 */
export const sendNames = async (fetch, mine, update, body, wait) => {
  const token = newToken();
  mine.pending = { ...update, token };
  const late = new AbortController();
  const timer = setTimeout(() => late.abort(), wait);
  try {
    return (await post(fetch, namesPath, JSON.stringify({ conn: mine.id, token, ...body }), AbortSignal.any([mine.controller.signal, late.signal]))).status;
  } catch {
    return 0;
  } finally {
    clearTimeout(timer);
  }
};

/**
 * takeNames ends the update under way of mine whose names frame line is,
 * the one with its token, of five elements, six when the update listed
 * resources, and returns it, { key, listed, token }; null for a names
 * frame mine did not ask for.
 */
export const takeNames = (mine, line) => {
  const update = mine.pending;
  const length = (update?.listed.resources ?? []).length > 0 ? 6 : 5;
  if (update === null || line.length !== length || line[4] !== update.token) return null;
  mine.pending = null;
  return update;
};
