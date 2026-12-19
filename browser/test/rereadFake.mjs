// A read that got no answer is sent again (shardTiming.js reread): what the
// tests of the failure that follows once its retries are used up share.
// They mock the timers with liveFake.mjs withTimers (Math.random at 0).
import { readRetries, readWaits } from "../liveRetry.js";
import { flush, tick } from "./liveFake.mjs";

/**
 * retryWaits are the waits before each retry.
 */
export const retryWaits = Array.from({ length: readRetries }, (_, n) => Math.min(readWaits.first * 2 ** n, readWaits.max));

/**
 * outlast moves the clock past every retry of a read whose fetch fails
 * each time without an answer.
 */
export const outlast = async () => {
  for (const wait of retryWaits) await tick(wait);
};

/**
 * noAnswer fails the latest of requests() without an answer, and each of
 * its retries, until the read fails.
 */
export const noAnswer = async (requests) => {
  for (const wait of [...retryWaits, 0]) {
    requests().at(-1).fail(new TypeError("Failed to fetch"));
    await flush();
    await tick(wait);
  }
};
