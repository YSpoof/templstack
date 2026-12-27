// What a direct-upload hook's answer, or its lack, does (formDirect.js): a
// redirect is an answer, which fails the submission as an answered status
// does, with the reason "redirect refused" and the event; a 200 whose body
// the network cuts is no answer, which fails the file; what arrives after a
// cancel or the page hidden stays silent; one file's failure aborts the
// other's parts and one abort carries every upload begun; a form a render in
// the browser writes waits its declared hook limit.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { timeLimit } from "../policy.js";
import { uploadFailed } from "../formDirect.js";
import { bindForm, form } from "../form.js";
import { esc } from "../blockRender.js";
import { formMethods } from "../formRender.js";
import { takeTable } from "../signalTable.js";
import { createOwner, signal } from "../reactive.js";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { resourceCache } from "../resource.js";
import { flush } from "./liveFake.mjs";
import { timers } from "./limitFake.mjs";
import { cutBody, json, opaqueRedirect, page, worded } from "./formDirectFake.mjs";
import { tick } from "./liveFake.mjs";

/** fieldError is the field error of a file whose hook word failed. */
const fieldError = (word) => (word === "begin" ? uploadFailed : worded);

/** after lists the hooks sent after the first word. */
const after = (p, word) => p.words().slice(p.words().indexOf(word) + 1);

for (const word of ["begin", "sign", "complete"]) {
  test(`a ${word} answered with a redirect fails the submission: redirect refused, with the event`, async (t) => {
    timers(t);
    const p = page(t, null, { over: { [word]: opaqueRedirect } });
    await p.send();
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover")], [false, "redirect refused", ""]);
    assert.deepEqual(p.failures, [{ kind: "form", name: "post", status: 0, reason: "redirect refused" }]);
    assert.deepEqual(after(p, word), word === "begin" ? [] : ["abort"], "the uploads begun are aborted");
    assert.ok(
      p.hooks.filter((r) => r.word !== "abort").every((r) => r.init.redirect === "manual"),
      "the hooks see a redirect",
    );
    assert.ok(p.hooks.filter((r) => r.word === "abort").every((r) => r.init.redirect === "error"));
  });

  test(`a ${word} whose 200 body the network cuts fails its file`, async (t) => {
    timers(t);
    const p = page(t, null, { over: { [word]: cutBody } });
    await p.send();
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", fieldError(word), []]);
    assert.deepEqual(after(p, word), word === "begin" ? [] : ["abort"]);
  });
}

test("a 200 whose body is no JSON, or no object, stays malformed", async (t) => {
  timers(t);
  const text = () => new Response("{", { status: 200, headers: { "Content-Type": "application/json" } });
  const p = page(t, null, { over: { complete: text } });
  await p.send();
  assert.deepEqual([p.post.failed(), p.post.error("Cover")], ["malformed response", ""]);
  const q = page(t, null, { over: { complete: () => json(5) } });
  await q.send();
  assert.deepEqual([q.post.failed(), q.post.error("Cover")], ["malformed response", ""]);
});

test("a network failure that arrives after a cancel stays silent", async (t) => {
  timers(t);
  const p = page(t, "complete", { ignoreAbort: true });
  await p.send();
  p.post.cancel();
  await flush();
  p.reject("complete", new TypeError("Failed to fetch"));
  await flush();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "", []]);
  assert.deepEqual(after(p, "complete"), ["abort"]);
});

test("a network failure that arrives after the page is hidden stays silent", async (t) => {
  timers(t);
  const p = page(t, "complete", { ignoreAbort: true });
  await p.send();
  p.view.dispatchEvent(new Event("pagehide"));
  await flush();
  p.reject("complete", new TypeError("Failed to fetch"));
  await flush();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "", []]);
  assert.deepEqual(after(p, "complete"), ["abort"]);
});

test("one file's hook without an answer aborts the other's parts; one abort carries both uploads", async (t) => {
  timers(t);
  const p = page(t, "complete", {
    mark: '["post",0,"",["Cover","Files"]]',
    files: [
      ["Cover", "a.png"],
      ["Files", "b.png"],
    ],
    stalls: (url) => url.includes("begun:b.png"),
  });
  await p.send();
  assert.equal(p.stalled.length, 1, "b.png's part in flight");
  assert.deepEqual(p.words(), ["begin", "begin", "sign", "sign", "complete"]);
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.post.error("Files"), p.failures], [false, "", worded, "", []]);
  assert.ok(p.stalled[0].signal.aborted, "the other file's part is aborted");
  assert.deepEqual(
    p.hooks.filter((r) => r.word === "abort").map((r) => r.body),
    [{ tokens: ["begun:a.png", "begun:b.png"] }],
  );
});

// A form a render in the browser writes (formRender.js formAttrs) from the
// descriptor its table carried: its marker holds the hook limit, which the
// submission's hooks wait, and the table the application's words for a
// file not uploaded (member u), which its field shows, as a form the server
// placed does.
test("a direct form rendered in the browser waits its declared hook limit and shows the table's words", async (t) => {
  const clockOf = timers(t);
  const token = "TOKEN";
  const data = JSON.stringify({ d: [["post.rendered", false, 0, ["Cover"], null, null, null, null, null, 120000]], u: [["post.rendered", "Cover", "não pôde ser enviado"]] });
  const [state] = takeTable([makeDocument(h("body", {}, comment(`ts= ${token} ${data}`)))], token);
  assert.equal(state.problem, null);
  const shown = signal({});
  const attrs = formMethods({ token, view: { location: { pathname: "/post", search: "" } } }, esc).formAttrs({ name: "post.rendered", key: "", errors: () => shown.get(), outcome: () => null, shown });
  const value = /data-ts-form="TOKEN ([^"]*)"/.exec(attrs)[1].replaceAll("&#34;", '"');
  assert.equal(value, '["post.rendered",0,"",["Cover"],[],[],[],null,null,120000]');
  const original = globalThis.FormData;
  globalThis.FormData = class {
    [Symbol.iterator]() {
      return [["Cover", new File([new Uint8Array(4)], "a.png", { type: "image/png" })]][Symbol.iterator]();
    }
  };
  t.after(() => {
    globalThis.FormData = original;
    $.navigateWith(null);
  });
  $.navigateWith({ go: () => Promise.withResolvers().promise, back: () => {} });
  const el = h("form", { method: "post", "data-ts-form": value }, h("input", { name: "Cover", type: "file" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/post");
  const fetch = (url, init) => {
    if (new URL(url).searchParams.get("_upload") !== "begin") return Promise.resolve(new Response(null, { status: 204 }));
    const { promise, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason));
    return promise;
  };
  const owner = createOwner(new Map());
  t.after(() => owner.dispose());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, null), view, fetch, loadFetch: fetch };
  const post = form(["post.rendered", {}], ctx);
  bindForm(el, value, ctx);
  el.dispatchEvent(new SubmitEvent());
  await flush();
  assert.deepEqual([clockOf.live(120000), clockOf.live(timeLimit)], [1, 0]);
  await tick(120000 - 1);
  assert.equal(post.pending(), true);
  await tick(1);
  assert.deepEqual([post.pending(), post.failed(), post.error("Cover")], [false, "", "não pôde ser enviado"]);
});

// A second submission while a hook waits: the form takes one at a time
// (form.js), so it is dropped and the first goes on, its hook neither
// aborted nor sent again. What ends a waiting hook silently is a cancel (or
// the release, the page hidden), after which a new submission runs on its
// own: the first hook's abort sets no field error, no failure and no event
// on it.
for (const word of ["begin", "sign", "complete"]) {
  test(`a second submission while a ${word} waits is dropped: the first hook goes on, unaborted`, async (t) => {
    timers(t);
    const p = page(t, word);
    await p.send();
    const first = p.hooks.at(-1);
    const sent = p.words();
    await p.send();
    assert.deepEqual(p.words(), sent, "nothing is sent for the second");
    assert.equal(first.init.signal.aborted, false);
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [true, "", "", []]);
    p.answer(word);
    await flush();
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "", []]);
    assert.deepEqual(p.words().filter((w) => w === word), [word], "the hook was sent once");
  });

  test(`a new submission after a cancel while a ${word} waits: the first hook is aborted silently, the second runs on its own`, async (t) => {
    timers(t);
    const p = page(t, word);
    await p.send();
    const first = p.hooks.at(-1);
    p.post.cancel();
    await flush();
    assert.equal(first.init.signal.aborted, true, "the first hook's request is aborted");
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "", []]);
    await p.send();
    const second = p.hooks.at(-1);
    assert.deepEqual([second === first, second.word, second.init.signal.aborted], [false, word, false]);
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [true, "", "", []], "the first one's end touches nothing of the second");
    p.answer(word);
    await flush();
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "", []]);
  });
}

// An answered hook (answerOf): another build's 412 fails the submission
// with the event, a 400 of sign or complete fails the file's field with
// begin's words (the default without them: texts, formDirect.texts.test).
const stale = () => new Response("412 precondition failed", { status: 412, headers: { "X-Templstack-Page": "b2" } });
const badRequest = () => new Response("400 bad request", { status: 400 });

for (const word of ["begin", "sign", "complete"]) {
  test(`a ${word} answered 412 fails the submission: stale page, with the event; the uploads begun are aborted`, async (t) => {
    timers(t);
    const p = page(t, null, { over: { [word]: stale } });
    await p.send();
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover")], [false, "stale page", ""]);
    assert.deepEqual(p.failures, [{ kind: "form", name: "post", status: 412, reason: "stale page" }]);
    assert.deepEqual(after(p, word), word === "begin" ? [] : ["abort"]);
  });
}

for (const word of ["sign", "complete"]) {
  test(`a ${word} answered 400 is the file's field error, begin's words: no event, Failed() empty`, async (t) => {
    timers(t);
    const p = page(t, null, { over: { [word]: badRequest } });
    await p.send();
    assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", worded, []]);
    assert.deepEqual(after(p, word), ["abort"], "the uploads begun are aborted");
  });
}
