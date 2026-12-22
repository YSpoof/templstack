// The time limit of a form's submission in place (form.js): without files
// 30 s from its send until its answer is read whole; with files (a body
// that reports progress) 60 s without upload progress while the body is
// sent (formDirect.js directLimits.stallMs), then 30 s for the answer. The
// marker's TIMELIMIT sets the answer's limit (-1: none). Past a limit the
// submission is aborted and fails with "timeout" as on a network failure,
// and a new submission can be sent; it is never sent again by itself.
// f.Cancel() and the page's release stay silent.
//
// | sequence                                        | what the page sees                     |
// |-------------------------------------------------|----------------------------------------|
// | no answer for 30 s                              | Failed() "timeout", one error event    |
// | an answer at 29.9 s                             | the answer, no timer left              |
// | headers answered, the body never ends           | Failed() "timeout"                     |
// | released or cancelled before the limit          | nothing, then or later                 |
// | TIMELIMIT 300, -1                               | fails at 300 ms; never, no timer       |
// | files: progress every 50 s for 200 s            | still sending                          |
// | files: no progress for 60 s                     | Failed() "timeout"                     |
// | files: the body sent, no answer                 | Failed() "timeout" 30 s later          |
// | a timeout                                       | a second submit is sent                |
// | 50 submissions                                  | no abort listener left on the page's   |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { timeLimit } from "../policy.js";
import { bindForm, form } from "../form.js";
import { directLimits } from "../formDirect.js";
import { uploadFetch } from "../upload.js";
import { createOwner } from "../reactive.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { SubmitEvent, json } from "./formFake.mjs";
import { resourceCache } from "../resource.js";
import { flush } from "./liveFake.mjs";
import { abortListeners, timers } from "./limitFake.mjs";

// The platform's FormData gives a URL-encoded form's entries in the fake
// document; a multipart one's are these.
class FakeFormData {
  [Symbol.iterator]() {
    return [["Title", "Holiday"]][Symbol.iterator]();
  }
}

// page binds the form of marker, with a fetch whose requests wait for an
// answer and reject when aborted (fetch replaces it), and records
// templstack:error.
const page = (t, marker = '["add"]', through = null) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const el = h("form", { method: "post", "data-ts-form": marker }, h("input", { name: "Title", value: "Holiday" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/add");
  const requests = [];
  const waiting = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    requests.push({ url, init, respond: (status, headers = {}, body = null) => resolve(new Response(body, { status, headers })) });
    return promise;
  };
  const fetch = through ?? waiting;
  const owner = createOwner(new Map());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const handle = form([JSON.parse(marker)[0], {}], ctx);
  bindForm(el, marker, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const submit = async () => {
    el.dispatchEvent(new SubmitEvent());
    await flush();
  };
  const state = () => [handle.pending(), handle.failed()];
  return { handle, owner, requests, failures, submit, state };
};

const timedOut = (name = "add") => ({ kind: "form", name, status: 0, reason: "timeout" });

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

test("a submission without an answer fails with timeout at 30 s; a second submit is sent", async (t) => {
  const clockOf = timers(t);
  const p = page(t);
  await p.submit();
  assert.equal(clockOf.live(timeLimit), 1);
  await tick(timeLimit - 1);
  assert.deepEqual([p.state(), p.failures, p.requests[0].init.signal.aborted], [[true, ""], [], false], "nothing before the limit");
  await tick(1);
  assert.equal(p.requests[0].init.signal.aborted, true);
  assert.deepEqual([p.state(), p.failures], [[false, "timeout"], [timedOut()]]);
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(10 * timeLimit);
  assert.equal(p.requests.length, 1, "never sent again by itself");
  await p.submit();
  assert.equal(p.requests.length, 2, "the visitor can submit again");
});

test("an answer just before the limit wins and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const p = page(t);
  await p.submit();
  await tick(timeLimit - 100);
  p.requests[0].respond(422, json, '{"errors":{"Title":"taken"}}');
  await flush();
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(1000);
  assert.deepEqual([p.state(), p.failures], [[false, ""], []]);
});

test("an answer whose body never ends times out", async (t) => {
  timers(t);
  const p = page(t, '["add"]', (url, init) => {
    const body = new ReadableStream({
      start(c) {
        init.signal.addEventListener("abort", () => c.error(new DOMException("aborted", "AbortError")));
      },
    });
    return Promise.resolve(new Response(body, { status: 422, headers: json }));
  });
  await p.submit();
  await tick(timeLimit - 1);
  assert.deepEqual(p.failures, []);
  await tick(1);
  assert.deepEqual([p.state(), p.failures], [[false, "timeout"], [timedOut()]], "status 0 although the headers came");
});

test("a network failure while the body is read reports the headers' status", async (t) => {
  const p = page(t, '["add"]', () => {
    const body = new ReadableStream({
      start(c) {
        c.error(new TypeError("network"));
      },
    });
    return Promise.resolve(new Response(body, { status: 422, headers: json }));
  });
  await p.submit();
  assert.deepEqual(p.failures, [{ kind: "form", name: "add", status: 422, reason: "malformed response" }]);
});

test("a release or a cancel during the wait is silent, also after the limit's moment", async (t) => {
  const clockOf = timers(t);
  const released = page(t);
  await released.submit();
  released.owner.dispose();
  await flush();
  const cancelled = page(t);
  await cancelled.submit();
  cancelled.handle.cancel();
  await flush();
  assert.equal(clockOf.live(timeLimit), 0, "both timers cleared");
  await tick(timeLimit);
  assert.deepEqual([released.failures, cancelled.failures, cancelled.state()], [[], [], [false, ""]]);
});

test("a marker's limit of 300 ms fails then; 0 sets no timer", async (t) => {
  const clockOf = timers(t);
  const short = page(t, '["add",0,"",[],[],[],[],300]');
  await short.submit();
  assert.equal(clockOf.live(300), 1);
  await tick(299);
  assert.deepEqual(short.failures, []);
  await tick(1);
  assert.deepEqual(short.failures, [timedOut()]);
  const free = page(t, '["add",0,"",[],[],[],[],0]');
  await free.submit();
  assert.equal(clockOf.live(timeLimit) + clockOf.live(300) + clockOf.live(0), 0, "no timer without a limit, not an instant one");
  await tick(2 ** 31 - 1);
  assert.deepEqual([free.state(), free.failures], [[true, ""], []]);
});

test("files: upload progress keeps a submission going past 60 s; 60 s without progress ends it", async (t) => {
  timers(t);
  const p = page(t, '["upload",8388608]');
  await p.submit();
  const { init } = p.requests[0];
  for (let i = 1; i <= 4; i++) {
    await tick(directLimits.stallMs - 10_000);
    init.onProgress(i * 10, 100);
  }
  assert.deepEqual([p.state(), p.failures], [[true, ""], []], "200 s with progress");
  await tick(directLimits.stallMs - 1);
  assert.deepEqual(p.failures, []);
  await tick(1);
  assert.deepEqual([p.state(), p.failures], [[false, "timeout"], [timedOut("upload")]]);
  assert.equal(init.signal.aborted, true);
});

test("files: once the body is sent the answer has 30 s, the marker's limit", async (t) => {
  timers(t);
  const p = page(t, '["upload",8388608]');
  await p.submit();
  const { init } = p.requests[0];
  await tick(50_000);
  init.onProgress(100, 100);
  init.onSent();
  await tick(timeLimit - 1);
  assert.deepEqual(p.failures, [], "the stall rule ended with the body");
  await tick(1);
  assert.deepEqual(p.failures, [timedOut("upload")]);
  const long = page(t, '["upload",8388608,"",[],[],[],[],0]');
  await long.submit();
  long.requests[0].init.onSent();
  await tick(2 ** 31 - 1);
  assert.deepEqual(long.failures, [], "no limit for the answer");
});

test("no abort listener is left on the page after 50 submissions", async (t) => {
  timers(t);
  const spy = abortListeners(t);
  const p = page(t, '["add"]', async () => new Response('{"errors":{"Title":"taken"}}', { status: 422, headers: json }));
  await p.submit();
  const after = spy.total();
  for (let i = 0; i < 50; i++) await p.submit();
  assert.equal(spy.total(), after);
  assert.deepEqual(p.failures, []);
});

test("files: a body that never reports progress or its end is bounded by 60 s, also under a shorter answer limit", async (t) => {
  timers(t);
  const p = page(t, '["upload",8388608,"",[],[],[],[],300]');
  await p.submit();
  await tick(directLimits.stallMs - 1);
  assert.deepEqual([p.state(), p.failures], [[true, ""], []], "the answer's 300 ms start only once the body is sent");
  await tick(1);
  assert.deepEqual([p.state(), p.failures], [[false, "timeout"], [timedOut("upload")]]);
});

// CountingXhr is an XMLHttpRequest that never answers and counts its sends.
class CountingXhr {
  static sends = 0;
  static aborts = 0;
  listeners = {};
  upload = { addEventListener: () => {} };
  open() {}
  setRequestHeader() {}
  addEventListener(type, fn) {
    this.listeners[type] = fn;
  }
  send() {
    CountingXhr.sends++;
  }
  abort() {
    CountingXhr.aborts++;
    this.listeners.abort?.();
  }
}

test("files: a submission through XMLHttpRequest that times out is aborted and never sent again", async (t) => {
  timers(t);
  const original = globalThis.XMLHttpRequest;
  globalThis.XMLHttpRequest = CountingXhr;
  t.after(() => (globalThis.XMLHttpRequest = original));
  const p = page(t, '["upload",8388608]', uploadFetch);
  await p.submit();
  assert.equal(CountingXhr.sends, 1);
  await tick(directLimits.stallMs);
  assert.deepEqual([p.state(), p.failures, CountingXhr.aborts], [[false, "timeout"], [timedOut("upload")], 1]);
  await tick(10 * directLimits.stallMs);
  assert.equal(CountingXhr.sends, 1, "one POST");
});
