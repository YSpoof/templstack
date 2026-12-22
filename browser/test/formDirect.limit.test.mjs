// The time limit of the hook requests of direct uploads (formDirect.js):
// begin, sign and complete each wait 30 s for their answer read whole;
// past it the uploads fail as on a network failure of that hook, with the
// reason "timeout", and the uploads begun are aborted at the server through
// the abort hook, which has no limit. The parts keep their 60 s without
// progress. A lapse belongs to its submission; a sign that fails with a
// network error is sent again when a part needs it, as before the limits.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { timeLimit } from "../policy.js";
import { bindForm, form } from "../form.js";
import { createOwner } from "../reactive.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { resourceCache } from "../resource.js";
import { flush } from "./liveFake.mjs";
import { abortListeners, timers } from "./limitFake.mjs";

const marker = '["post",0,"",["Cover"]]';

/** formData is the FormData of a form whose file has size bytes. */
const formData = (size) =>
  class {
    [Symbol.iterator]() {
      return [
        ["Title", "Hello"],
        ["Cover", new File([new Uint8Array(size)], "a.png", { type: "image/png" })],
      ][Symbol.iterator]();
    }
  };

const json = (body) => new Response(JSON.stringify(body), { status: 200, headers: { "Content-Type": "application/json" } });

const answers = {
  begin: () => json({ token: "begun:a", partSize: 4, parts: 1, urls: [], header: {}, collect: "", signs: true }),
  sign: () => json({ urls: ["https://store.test/a/1"] }),
  complete: () => json({ stored: "stored:a", expires: Math.floor(Date.now() / 1000) + 86400 }),
  abort: () => new Response(null, { status: 204 }),
};

/**
 * page binds the form "post" with direct uploads through a fake server
 * whose hook hangs never answers (until the request aborts, unless
 * ignoreAbort) until answered(); answer(word)
 * answers a hanging one. Every hook request is recorded. With parts, the
 * file has that many 1-byte parts and begin signs the first four; with
 * holdPuts, every part waits for puts.release(). The first request of the
 * hook failFirst fails with a network error.
 */
const page = (t, hangs, { ignoreAbort = false, parts = 0, holdPuts = false, failFirst = null } = {}) => {
  let hanging = hangs;
  const original = globalThis.FormData;
  globalThis.FormData = formData(parts === 0 ? 4 : parts);
  const own = { ...answers };
  if (parts > 0) {
    own.begin = () => json({ token: "begun:a", partSize: 1, parts, urls: [1, 2, 3, 4].map((n) => `https://store.test/a/${n}`), header: {}, collect: "", signs: true });
    own.sign = () => json({ urls: [`https://store.test/a/5`] });
  }
  const puts = Promise.withResolvers();
  if (!holdPuts) puts.resolve();
  t.after(() => {
    globalThis.FormData = original;
    $.navigateWith(null);
  });
  $.navigateWith({ go: () => Promise.withResolvers().promise, back: () => {} });
  const el = h("form", { method: "post", "data-ts-form": marker }, h("input", { name: "Title" }), h("input", { name: "Cover", type: "file" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/post");
  const hooks = [];
  const held = new Map();
  const fetch = (url, init) => {
    const word = new URL(url).searchParams.get("_upload");
    if (word === null && init.method === "PUT") {
      return puts.promise.then(() => {
        init.onProgress(1, 1);
        return new Response(null, { status: 200 });
      });
    }
    if (word === null) return Promise.resolve(new Response(null, { status: 204, headers: { "X-Templstack-Stay": "1" } }));
    hooks.push({ word, init });
    if (word === failFirst && hooks.filter((r) => r.word === word).length === 1) return Promise.reject(new TypeError("Failed to fetch"));
    if (word !== hanging) return Promise.resolve(own[word]());
    const { promise, resolve, reject } = Promise.withResolvers();
    if (!ignoreAbort) init.signal?.addEventListener("abort", () => reject(init.signal.reason));
    held.set(word, resolve);
    return promise;
  };
  const owner = createOwner(new Map());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, null), view, fetch, loadFetch: fetch };
  const post = form(["post", {}], ctx);
  bindForm(el, marker, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const send = async () => {
    el.dispatchEvent(new SubmitEvent());
    await flush();
  };
  const answered = () => (hanging = null);
  return { post, owner, hooks, failures, send, puts, answered, answer: (word) => held.get(word)(own[word]()), words: () => hooks.map((r) => r.word) };
};

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

for (const word of ["begin", "sign", "complete"]) {
  test(`a ${word} without an answer fails the uploads with timeout at 30 s`, async (t) => {
    const clockOf = timers(t);
    const p = page(t, word);
    await p.send();
    assert.equal(p.words().at(-1), word);
    assert.equal(clockOf.live(timeLimit), 1, "one timer for the hook");
    await tick(timeLimit - 1);
    assert.deepEqual([p.post.pending(), p.failures], [true, []]);
    await tick(1);
    assert.deepEqual([p.post.pending(), p.post.failed()], [false, "timeout"]);
    assert.deepEqual(p.failures, [{ kind: "form", name: "post", status: 0, reason: "timeout" }]);
    const aborted = word === "begin" ? [] : ["abort"];
    assert.deepEqual(p.words().slice(p.words().indexOf(word) + 1), aborted, "the uploads begun are aborted, never the hook sent again");
    assert.equal(clockOf.live(timeLimit), 0);
  });
}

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

test("a read-ahead sign past its limit is not sent again: the part that needs it fails the uploads with timeout", async (t) => {
  timers(t);
  const p = page(t, "sign", { parts: 5, holdPuts: true });
  await p.send();
  assert.deepEqual(p.words(), ["begin", "sign"], "the read-ahead for part 5 while parts 1 to 4 upload");
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed()], [true, ""], "a read-ahead's failure waits for the part that needs it");
  p.puts.resolve();
  await flush();
  assert.deepEqual([p.post.pending(), p.post.failed()], [false, "timeout"]);
  assert.deepEqual(p.words(), ["begin", "sign", "abort"], "sign never sent again");
});

test("a sign past its limit in the middle of a file fails the uploads with timeout, sent once", async (t) => {
  timers(t);
  const p = page(t, "sign", { parts: 5 });
  await p.send();
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed()], [false, "timeout"]);
  assert.deepEqual(p.words(), ["begin", "sign", "abort"]);
});

test("after a sign past its limit failed the uploads, a new submission of the form succeeds", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "sign");
  await p.send();
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed()], [false, "timeout"]);
  p.answered();
  await p.send();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.failures.length], [false, "", 1], "no lapse kept from the failed submission");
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
