// linear: the check that work grows no faster than its input.
import assert from "node:assert/strict";

/**
 * linear fails when the work of work(n), called, grows faster than n: it
 * takes the processor time at n and at 4n, the best of five each, in one
 * run. Linear work takes some 4 times as long at 4n, quadratic work 16
 * times, on a slow or loaded machine as on a fast one: the time is the main
 * thread's own. The collector's threads, whose work jumps with the size of a
 * string, do not count. n is to be large enough that quadratic work would be
 * most of it.
 */
export const linear = (n, work) => {
  const small = work(n);
  const large = work(4 * n);
  let calls = 1;
  const cost = (f) => {
    const start = process.threadCpuUsage();
    for (let i = 0; i < calls; i++) f();
    const { user, system } = process.threadCpuUsage(start);
    return (user + system) / 1000;
  };
  while (cost(small) < 30) calls *= 2;
  let atSmall = Infinity;
  let atLarge = Infinity;
  for (let i = 0; i < 5; i++) {
    atSmall = Math.min(atSmall, cost(small));
    atLarge = Math.min(atLarge, cost(large));
  }
  const ratio = atLarge / atSmall;
  const took = `${calls} calls take ${atSmall} ms at ${n}, ${atLarge} ms at ${4 * n}: ${ratio.toFixed(1)} times`;
  assert.ok(ratio <= 8, `${took}, want some 4 (quadratic work: 16)`);
  return took;
};
