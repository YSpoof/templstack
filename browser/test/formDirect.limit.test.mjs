// The time limit of the hook requests of direct uploads (formDirect.js):
// begin, sign and complete each wait 30 s for their answer read whole;
// past it, or after a network failure, the hook fails its file as a part
// that failed for good does: the field shows the text its begin answered
// (uploadFailed without one), the submission ends with field errors, no
// templstack:error, Failed() "", and the uploads begun are aborted at the
// server through the abort hook, which has no limit. The parts keep their
// 60 s without progress. A lapse belongs to its submission; a read-ahead
// sign that fails with a network error is sent again when a part needs it,
// as before the limits.
import { test } from "node:test";
import assert from "node:assert/strict";
import { capLimits, timeLimit } from "../policy.js";
import { directLimits, uploadFailed } from "../formDirect.js";
import { flush } from "./liveFake.mjs";
import { abortListeners, timers } from "./limitFake.mjs";
import { page, worded } from "./formDirectFake.mjs";
import { tick } from "./liveFake.mjs";


/** fieldError is the field error of a file whose hook word failed. */
const fieldError = (word) => (word === "begin" ? uploadFailed : worded);

for (const word of ["begin", "sign", "complete"]) {
  test(`a ${word} without an answer fails its file at 30 s, as a part that failed for good`, async (t) => {
    const clockOf = timers(t);
    const p = page(t, word);
    await p.send();
    assert.equal(p.words().at(-1), word);
    assert.equal(clockOf.live(timeLimit), 1, "one timer for the hook");
    await tick(timeLimit - 1);
    assert.deepEqual([p.post.pending(), p.post.error("Cover"), p.failures], [true, "", []]);
    await tick(1);
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover")], [false, "", fieldError(word)]);
    assert.deepEqual(p.failures, [], "no templstack:error: the field shows it");
    const aborted = word === "begin" ? [] : ["abort"];
    assert.deepEqual(p.words().slice(p.words().indexOf(word) + 1), aborted, "the uploads begun are aborted, never the hook sent again");
    assert.equal(clockOf.live(timeLimit), 0);
  });

  test(`a ${word} that fails at the network fails its file`, async (t) => {
    timers(t);
    const p = page(t, null, { failFirst: word });
    await p.send();
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", fieldError(word), []]);
    const aborted = word === "begin" ? [] : ["abort"];
    assert.deepEqual(p.words().slice(p.words().indexOf(word) + 1), aborted, "the uploads begun are aborted, never the hook sent again");
  });
}

test("a cancel while a hook waits is silent, also after its limit's moment", async (t) => {
  timers(t);
  const p = page(t, "complete");
  await p.send();
  p.post.cancel();
  await flush();
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "", []]);
  assert.deepEqual(p.words(), ["begin", "sign", "complete", "abort"]);
});

test("a hook answered just before its limit goes on and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "begin");
  await p.send();
  await tick(timeLimit - 100);
  p.answer("begin");
  await flush();
  assert.deepEqual(p.words(), ["begin", "sign", "complete"]);
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed(), p.failures], [false, "", []]);
});

test("a release while a hook waits is silent, also after its limit's moment; the abort hook has no limit", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "complete");
  await p.send();
  p.owner.dispose();
  await flush();
  const abort = p.hooks.find((r) => r.word === "abort");
  assert.equal(abort?.init.signal, undefined, "the abort hook outlives the page, with no signal");
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(timeLimit);
  assert.deepEqual(p.failures, []);
});

test("no abort listener is left after 50 submissions with direct uploads", async (t) => {
  timers(t);
  const spy = abortListeners(t);
  const p = page(t, null);
  await p.send();
  const after = spy.total();
  for (let i = 0; i < 50; i++) await p.send();
  assert.equal(spy.total(), after);
  assert.deepEqual(p.failures, []);
});

test("no timer outlives its page, also when a hook's fetch ignores the abort", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "begin", { ignoreAbort: true });
  await p.send();
  assert.equal(clockOf.live(timeLimit), 1);
  p.owner.dispose();
  await flush();
  assert.equal(clockOf.live(timeLimit), 0, "the release clears the hook's timer");
});

test("a read-ahead sign past its limit is not sent again: the part that needs it fails its file", async (t) => {
  timers(t);
  const p = page(t, "sign", { parts: 5, holdPuts: true });
  await p.send();
  assert.deepEqual(p.words(), ["begin", "sign"], "the read-ahead for part 5 while parts 1 to 4 upload");
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed()], [true, ""], "a read-ahead's failure waits for the part that needs it");
  p.puts.resolve();
  await flush();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", worded, []]);
  assert.deepEqual(p.words(), ["begin", "sign", "abort"], "sign never sent again");
});

test("a sign past its limit in the middle of a file fails its file, sent once", async (t) => {
  timers(t);
  const p = page(t, "sign", { parts: 5 });
  await p.send();
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover")], [false, "", worded]);
  assert.deepEqual(p.words(), ["begin", "sign", "abort"]);
});

test("after a sign past its limit failed the uploads, a new submission of the form succeeds", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "sign");
  await p.send();
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.error("Cover")], [false, worded]);
  p.answered();
  await p.send();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures.length], [false, "", "", 0], "no lapse kept from the failed submission");
  assert.deepEqual(p.words(), ["begin", "sign", "abort", "begin", "sign", "complete"]);
  assert.equal(clockOf.live(timeLimit), 0);
});

test("a read-ahead sign that fails with a network error is sent again by the part that needs it", async (t) => {
  timers(t);
  const p = page(t, null, { parts: 5, holdPuts: true, failFirst: "sign" });
  await p.send();
  assert.deepEqual(p.words(), ["begin", "sign"], "the read-ahead for part 5 fails");
  p.puts.resolve();
  await flush();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.failures], [false, "", []]);
  assert.deepEqual(p.words(), ["begin", "sign", "sign", "complete"]);
});

// The hook limit a form declares (ui.DirectUpload's HookLimit): the tenth
// member of its marker, 0 for none.
const hookMarker = (ms) => `["post",0,"",["Cover"],[],[],[],null,null,${ms}]`;

for (const word of ["begin", "sign", "complete"]) {
  test(`a ${word} waits the declared hook limit, not 30 s, then fails its file`, async (t) => {
    const clockOf = timers(t);
    const p = page(t, word, { mark: hookMarker(120000) });
    await p.send();
    assert.deepEqual([clockOf.live(120000), clockOf.live(timeLimit)], [1, 0]);
    await tick(120000 - 1);
    assert.deepEqual([p.post.pending(), p.post.error("Cover")], [true, ""]);
    await tick(1);
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", fieldError(word), []]);
    assert.equal(clockOf.live(120000), 0);
  });
}

test("a hook limit of 0 (ui.NoLimit) arms no timer: the hook waits for its answer", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "complete", { mark: hookMarker(0) });
  await p.send();
  assert.equal(clockOf.live(timeLimit), 0, "no hook timer");
  await tick(10 * timeLimit);
  assert.deepEqual([p.post.pending(), p.post.error("Cover")], [true, ""]);
  p.answer("complete");
  await flush();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "", []]);
});

test("a part keeps its 60 s without progress under a hook limit", async (t) => {
  const clockOf = timers(t);
  const p = page(t, null, { mark: hookMarker(1000), holdPuts: true });
  await p.send();
  assert.deepEqual(p.words(), ["begin", "sign"]);
  assert.deepEqual([clockOf.live(directLimits.stallMs), clockOf.live(1000)], [1, 0], "the part's stall timer, no hook's");
});

for (const [ms, cap, at] of [
  [120000, 250, 250],
  [100, 250, 100],
]) {
  test(`under a test's cap of ${cap} ms a hook limit of ${ms} ms fails its file at ${at} ms`, async (t) => {
    const clockOf = timers(t);
    capLimits(cap);
    t.after(() => capLimits(null));
    const p = page(t, "begin", { mark: hookMarker(ms) });
    await p.send();
    assert.equal(clockOf.live(at), 1);
    await tick(at - 1);
    assert.equal(p.post.pending(), true);
    await tick(1);
    assert.deepEqual([p.post.pending(), p.post.error("Cover"), p.failures], [false, uploadFailed, []]);
  });
}

test("under a test's cap a hook limit of 0 stays unlimited, beside a hook with none declared, capped", async (t) => {
  const clockOf = timers(t);
  capLimits(250);
  t.after(() => capLimits(null));
  const unlimited = page(t, "complete", { mark: hookMarker(0) });
  await unlimited.send();
  assert.deepEqual([clockOf.live(250), clockOf.live(timeLimit)], [0, 0], "no timer for the hook of limit 0");
  const declared = page(t, "complete");
  await declared.send();
  assert.deepEqual([clockOf.live(250), clockOf.live(timeLimit)], [1, 0], "the default 30 s is capped");
  await tick(250);
  assert.deepEqual([declared.post.pending(), declared.post.error("Cover"), declared.failures], [false, worded, []]);
  assert.deepEqual([unlimited.post.pending(), unlimited.post.error("Cover")], [true, ""], "still waiting past the cap");
  await tick(10 * timeLimit);
  assert.deepEqual([unlimited.post.pending(), unlimited.post.failed(), unlimited.failures], [true, "", []]);
  unlimited.answer("complete");
  await flush();
  assert.deepEqual([unlimited.post.pending(), unlimited.post.failed(), unlimited.post.error("Cover"), unlimited.failures], [false, "", "", []]);
});
