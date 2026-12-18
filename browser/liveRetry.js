// The waits and checks of the live connection (live.js) that hold no
// state: how long to wait before a new attempt, which answers refuse a page
// for good, and the form of a connection's id. A restarting stream waits by
// the same backoff (streamRestart.js), and stops at the statuses a polled
// shard stops at (shardTiming.js).

/**
 * silence is how long a connection may go without a line: the server pings
 * every 15 s.
 */
export const silence = 45_000;
/**
 * namesWait is how long an update of the connection's names may go without
 * an answer (liveNames.js), above the server's 10 s for its body: then the
 * connection is made anew.
 */
export const namesWait = 15_000;
/**
 * The waits before a new attempt, in milliseconds. The wait after a loss
 * doubles up to its bound: the one the last open frame named (ui.Reconnect,
 * from boundLimits.min to boundLimits.max), else boundLimits.max.
 */
export const lostFirst = 1000;
export const boundLimits = { min: 1000, max: 30_000 };
export const cappedWait = { first: 60_000, max: 600_000 };
/**
 * earlyGap is the least time between two early attempts (hurry), so a
 * server that does not answer yet is not asked on every hint.
 */
export const earlyGap = 1000;
/**
 * lasting is how long a connection has to stay open to bring the wait after
 * a loss back to its first: a proxy that cuts it right after the open frame
 * would otherwise bring an attempt a second.
 */
export const lasting = 30_000;
export const shutdownSpread = 5000;
/**
 * refusals are the statuses of the request checks: final for the page.
 */
export const refusals = new Set([400, 403, 404, 405, 413, 415]);

/**
 * finalStatus reports an answer status that asking again will not change: a
 * 4xx other than 408 and 429 (signed out, gone). A polled shard polls no
 * more after one (shardTiming.js), a restarting stream stops
 * (streamRestart.js).
 */
export const finalStatus = (status) => status >= 400 && status < 500 && status !== 408 && status !== 429;

/**
 * connIdForm is the form of a connection's id: 16 random bytes in base64url.
 */
export const connIdForm = /^[A-Za-z0-9_-]{22}$/;

/**
 * backoff returns a wait from first doubling n times up to max, plus a random
 * part of up to a tenth; one that would pass bound is the random part less
 * instead, so no wait passes it.
 */
export const backoff = ({ first, max }, n, bound = Infinity) => {
  const base = Math.min(first * 2 ** n, max);
  const spread = Math.floor(Math.random() * (base / 10));
  return base + spread > bound ? base - spread : base + spread;
};

/**
 * retryAfter reads Retry-After in whole seconds, bounded to 1 s and 10
 * minutes; null for none or a date.
 */
export const retryAfter = (response) => {
  const value = response.headers.get("Retry-After");
  if (value === null || !/^[0-9]{1,9}$/.test(value)) return null;
  return Math.min(Math.max(Number(value), 1), 600) * 1000;
};
