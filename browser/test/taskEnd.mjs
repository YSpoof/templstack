// The end of a task, for tests: a changed argument of a shard or of a
// resource sends once the task that changed it is over, in a 0 ms timer
// (shardTiming.js changed, resource.js want).
import { mock } from "node:test";
import { setImmediate } from "node:timers/promises";

const realTimeout = globalThis.setTimeout;

/**
 * taskEnd runs the 0 ms timers set so far: with the runner's mock timers on
 * (mock.timers), by ticking them 0 ms; else by waiting for a real 0 ms
 * timer, which runs after those set before it.
 */
export const taskEnd = async () => {
  try {
    mock.timers.tick(0);
    return;
  } catch (error) {
    if (error?.code !== "ERR_INVALID_STATE") throw error;
  }
  const { promise, resolve } = Promise.withResolvers();
  realTimeout(resolve, 0);
  await promise;
};

/**
 * clock turns the runner's mock timers on with options for the test t, as
 * t.mock.timers.enable would, so that taskEnd can tick them; they are reset
 * after t.
 */
export const clock = (t, options = { apis: ["setTimeout"] }) => {
  mock.timers.enable(options);
  t.after(() => mock.timers.reset());
};

/**
 * settle waits for the work under way: an immediate, the end of the task
 * and an immediate after it.
 */
export const settle = async () => {
  await setImmediate();
  await taskEnd();
  await setImmediate();
};
