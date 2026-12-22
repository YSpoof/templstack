// Direct uploads (direct-uploads): the marker, the uploads at submit
// through the hooks and the URLs they give, retries, progress, reuse,
// cancelling; the limits of browser/testdata/direct.json (the server's
// side: ui/formdirect_test.go, ui/formdirecthooks_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle, setTimeout as sleep } from "node:timers/promises";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { directLimits, uploadFailed } from "../formDirect.js";
import { createOwner } from "../reactive.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { resourceCache } from "../resource.js";

const table = JSON.parse(readFileSync(new URL("../testdata/direct.json", import.meta.url), "utf8"));

const marker = '["post",0,"",["Cover","Files"]]';

// entries is what FormData gives for the next submissions.
let entries = [];
class FakeFormData {
  #entries = entries;
  [Symbol.iterator]() {
    return this.#entries[Symbol.iterator]();
  }
}

const file = (name, size, type = "image/png") => new File([new Uint8Array(size).map((_, i) => i % 256)], name, { type });

const json = (status, body) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

/**
 * flush lets the uploads run: promises, and the timers of the waits, which
 * the tests make 0 ms.
 */
const flush = async () => {
  for (let i = 0; i < 20; i++) {
    await settle();
    await sleep(0);
  }
};

/**
 * page binds the form "post" with the marker (mark) and fetch's fake server:
 * hooks answered by begin, sign, complete (each (body) => Response, or
 * undefined for the default), PUTs by put(url, init, n) (the nth PUT of
 * that URL, from 1), the submission by submit. Every request is recorded.
 */
const page = (t, { mark = marker, files = [["Cover", file("a.png", 10)]], partSize = 4, signs = false, urls = null, failed, begin, sign, complete, put, submit } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  entries = [["Title", "Hello"], ...files];
  const saved = { ...directLimits, waits: directLimits.waits };
  directLimits.waits = [0, 0, 0];
  t.after(() => {
    globalThis.FormData = original;
    Object.assign(directLimits, saved);
    $.navigateWith(null);
  });
  $.navigateWith({ go: () => Promise.withResolvers().promise, back: () => {} });
  const el = h("form", { method: "post", "data-ts-form": mark }, h("input", { name: "Title" }), h("input", { name: "Cover", type: "file" }), h("input", { name: "Files", type: "file" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/post");
  const requests = [];
  const tries = new Map();
  const errors = [];
  const originalError = console.error;
  console.error = (...args) => errors.push(args.join(" "));
  t.after(() => {
    console.error = originalError;
  });
  const hooks = {
    begin: (b) =>
      begin?.(b) ??
      json(200, {
        token: `begun:${b.name}`,
        partSize,
        parts: partSize > 0 ? Math.max(1, Math.ceil(b.size / partSize)) : 1,
        urls: (urls ?? ((n) => Array.from({ length: n }, (_, i) => `https://store.test/${b.name}/${i + 1}`)))(partSize > 0 ? Math.max(1, Math.ceil(b.size / partSize)) : 1),
        header: { "Content-Type": "image/png" },
        collect: "ETag",
        signs,
        failed,
      }),
    sign: (b) => sign?.(b) ?? json(200, { urls: b.parts.map((n) => `https://store.test/signed/${b.token.slice(6)}/${n}`) }),
    complete: (b) => complete?.(b) ?? json(200, { stored: `stored:${b.token.slice(6)}`, expires: Math.floor(Date.now() / 1000) + 86400 }),
    abort: () => new Response(null, { status: 204 }),
  };
  const serve = (via) => (url, init) => {
    const request = { url, init, via };
    requests.push(request);
    const word = new URL(url).searchParams.get("_upload");
    if (word !== null) return Promise.resolve(hooks[word](JSON.parse(init.body)));
    if (init.method === "PUT") {
      const n = (tries.get(url) ?? 0) + 1;
      tries.set(url, n);
      const { promise, resolve, reject } = Promise.withResolvers();
      init.signal.addEventListener("abort", () => reject(init.signal.reason), { once: true });
      const answer = put?.(url, init, n, { resolve, reject });
      if (answer === undefined) {
        init.onProgress(init.body.size, init.body.size);
        resolve(new Response(null, { status: 200, headers: { ETag: `"${url.split("/").at(-1)}"` } }));
      } else if (answer !== null) resolve(answer);
      return promise;
    }
    const answer = submit?.(init) ?? new Response(null, { status: 204, headers: { "X-Templstack-Stay": "1" } });
    return Promise.resolve(answer);
  };
  const owner = createOwner(new Map());
  // ctx.fetch forgets navigation's fetched pages, ctx.loadFetch does not.
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, null), view, fetch: serve("fetch"), loadFetch: serve("loadFetch") };
  const post = form(["post", {}], ctx);
  bindForm(el, mark, ctx);
  const send = async () => {
    el.dispatchEvent(new SubmitEvent());
    await flush();
  };
  const hookBodies = (word) => requests.filter((r) => new URL(r.url).searchParams.get("_upload") === word).map((r) => JSON.parse(r.init.body));
  const puts = () => requests.filter((r) => r.init.method === "PUT");
  const submissions = () => requests.filter((r) => r.init.method === "POST" && !new URL(r.url).searchParams.has("_upload"));
  return { post, el, view, requests, errors, send, hookBodies, puts, submissions };
};

// The browser's limits are the table's.
test("the limits and the message are the shared table's", () => {
  const b = table.browser;
  assert.deepEqual(
    [directLimits.inFlight, directLimits.waits.length, directLimits.waits[0], directLimits.stallMs, directLimits.signBatch, directLimits.signBelow, directLimits.reuseMarginMs, directLimits.keepaliveBytes],
    [b.inFlight, b.retries, b.firstWaitMs, b.stallMs, b.signBatch, b.signBelow, b.reuseMarginMs, b.keepaliveBytes],
  );
  assert.deepEqual(directLimits.waits, [1000, 2000, 4000]);
  assert.equal(uploadFailed, table.messages.failed);
});

// The marker [NAME, 0, KEY, FIELDS].
test("a direct marker binds; a malformed one is skipped", () => {
  const skipped = [];
  const original = console.error;
  console.error = (...args) => skipped.push(args[0]);
  try {
    for (const [value, ok] of [
      ['["f",0,"",["Cover"]]', true],
      ['["f",0,"k",["Cover","Files"]]', true],
      ['["f",0,"",["Album.Back"]]', true],
      ['["f",1,"",["Cover"]]', false],
      ['["f",0,"",[]]', false],
      ['["f",0,"",["Cover","Cover"]]', false],
      ['["f",0,"",[""]]', false],
      ['["f",0,"",["cover"]]', false],
      ['["f",0,5,["Cover"]]', false],
      ['["f",0,"",["Cover"],1]', false],
      // A hook limit (ui.DirectUpload's HookLimit), tenth: whole ms, 0 for
      // none, after a time limit and an action or null for each.
      ['["f",0,"",["Cover"],[],[],[],null,null,5]', true],
      ['["f",0,"",["Cover"],[],[],[],300,"/a",0]', true],
      ['["f",0,"",["Cover"],[],[],[],null,null,2147483647]', true],
      ['["f",0,"",["Cover"],[],[],[],null,null,-1]', false],
      ['["f",0,"",["Cover"],[],[],[],null,null,2147483648]', false],
      ['["f",0,"",["Cover"],[],[],[],null,null,1.5]', false],
      ['["f",0,"",["Cover"],[],[],[],null,null,"5"]', false],
      ['["f",0,"",["Cover"],[],[],[],null,null,null]', false],
      ['["f",0,"",["Cover"],[],[],[],-1,null,5]', false],
      ['["f",0,"",["Cover"],[],[],[],null,"a",5]', false],
      ['["f",0,"",["Cover"],[],[],[],null,null,5,1]', false],
    ]) {
      const before = skipped.length;
      const owner = createOwner(new Map());
      bindForm(h("form", { method: "post" }), value, { forms: new Map(), owner, page: owner });
      assert.equal(skipped.length === before, ok, value);
    }
  } finally {
    console.error = original;
  }
});

// Requirement "Uploads at submit", scenario "Upload of several parts".
test("a file goes in parts to the store, then the form with its stored token", async (t) => {
  const p = page(t);
  await p.send();
  assert.deepEqual(p.hookBodies("begin"), [{ field: "Cover", name: "a.png", type: "image/png", size: 10 }]);
  const begin = p.requests[0];
  assert.equal(begin.url, "http://localhost/post?_form=post&_upload=begin");
  assert.deepEqual(begin.init.headers, { "Content-Type": "application/json", "X-Templstack-Request": "1" });
  assert.equal(begin.init.mode, "same-origin");
  assert.equal(begin.init.redirect, "manual", "a redirect is an answer the hook reads");
  const puts = p.puts();
  assert.deepEqual(
    puts.map((r) => r.url),
    ["https://store.test/a.png/1", "https://store.test/a.png/2", "https://store.test/a.png/3"],
  );
  const bytes = await Promise.all(puts.map(async (r) => [...new Uint8Array(await r.init.body.arrayBuffer())]));
  assert.deepEqual(bytes, [
    [0, 1, 2, 3],
    [4, 5, 6, 7],
    [8, 9],
  ]);
  for (const r of puts) {
    assert.deepEqual(r.init.headers, { "Content-Type": "image/png" });
    assert.equal(typeof r.init.onProgress, "function");
    assert.equal(r.init.credentials, undefined, "no cookies to the store");
  }
  assert.deepEqual(p.hookBodies("complete"), [{ token: "begun:a.png", tags: ['"1"', '"2"', '"3"'] }]);
  const [submission] = p.submissions();
  assert.equal(submission.url, "http://localhost/post?_form=post");
  assert.equal(submission.init.body, "Title=Hello&Cover=stored%3Aa.png");
  assert.deepEqual(submission.init.headers, { "Content-Type": "application/x-www-form-urlencoded", "X-Templstack-Request": "1" });
  assert.equal(submission.init.onProgress, undefined);
  assert.equal(p.post.pending(), false);
  assert.deepEqual(p.hookBodies("abort"), []);
});

// The parts go around the forgetting of navigation's fetched pages: a
// prefetched page outlives an upload but for the hooks and the submission.
test("the parts go through loadFetch, the hooks and the submission through fetch", async (t) => {
  const p = page(t);
  await p.send();
  assert.deepEqual([...new Set(p.puts().map((r) => r.via))], ["loadFetch"]);
  assert.deepEqual([...new Set(p.requests.filter((r) => r.init.method === "POST").map((r) => r.via))], ["fetch"]);
});

// Empty inputs send "", one part of size 0 sends the whole file, without
// a collected header Complete gets no tags.
test("an empty input sends nothing to the store; a single part is the whole file", async (t) => {
  const p = page(t, {
    files: [
      ["Cover", new File([], "")],
      ["Files", file("b.bin", 6)],
    ],
    partSize: 0,
    begin: (b) => json(200, { token: `begun:${b.name}`, partSize: 0, parts: 1, urls: ["https://store.test/one"], header: {}, collect: "", signs: false }),
  });
  await p.send();
  assert.deepEqual(p.hookBodies("begin").map((b) => b.name), ["b.bin"]);
  assert.equal(p.puts().length, 1);
  assert.equal(p.puts()[0].init.body.size, 6);
  assert.deepEqual(p.hookBodies("complete"), [{ token: "begun:b.bin" }]);
  assert.equal(p.submissions()[0].init.body, "Title=Hello&Cover=&Files=stored%3Ab.bin");
});

// Requirement "Progress of direct uploads", scenario "Progress reaches 1".
test("progress counts finished parts and the bytes of parts in flight", async (t) => {
  const held = [];
  let answer = null;
  const p = page(t, {
    put: (url, init, n, ctl) => {
      held.push({ init, ...ctl });
      return null;
    },
    submit: () => {
      answer = Promise.withResolvers();
      return answer.promise;
    },
  });
  await p.send();
  assert.equal(held.length, 3);
  assert.deepEqual([p.post.sent(), p.post.total()], [0n, 10n]);
  held[0].init.onProgress(2, 4);
  held[1].init.onProgress(1, 4);
  assert.deepEqual([p.post.sent(), p.post.progress()], [3n, 0.3]);
  held[0].resolve(new Response(null, { headers: { ETag: "a" } }));
  await flush();
  assert.equal(p.post.sent(), 5n, "4 finished, 1 in flight");
  // A retried part starts its count again.
  held[1].resolve(new Response(null, { status: 503 }));
  await flush();
  assert.equal(p.post.sent(), 4n);
  for (const h of held.slice(2)) h.resolve(new Response(null, { headers: { ETag: "x" } }));
  await flush();
  assert.deepEqual([p.post.progress(), p.post.pending()], [1, true], "full while the answer loads");
  answer.resolve(new Response(null, { status: 204, headers: { "X-Templstack-Stay": "1" } }));
  await flush();
  assert.deepEqual([p.post.progress(), p.post.pending()], [0, false]);
});

// At most 4 parts in flight, across files.
test("four parts upload at once, across the files", async (t) => {
  const held = [];
  const p = page(t, {
    files: [
      ["Cover", file("a.png", 12)],
      ["Files", file("b.png", 12)],
    ],
    put: (url, init, n, ctl) => {
      held.push({ url, ...ctl });
      return null;
    },
  });
  await p.send();
  assert.deepEqual(p.hookBodies("begin").map((b) => b.name), ["a.png", "b.png"], "begin one at a time, in form order");
  assert.deepEqual(
    held.map((x) => x.url),
    ["https://store.test/a.png/1", "https://store.test/a.png/2", "https://store.test/a.png/3", "https://store.test/b.png/1"],
  );
  held[0].resolve(new Response(null, { headers: { ETag: "1" } }));
  await flush();
  assert.equal(held.length, 5);
  for (let i = 1; i < 6; i++) {
    held[i].resolve(new Response(null, { headers: { ETag: String(i) } }));
    await flush();
  }
  assert.equal(p.hookBodies("complete").length, 2);
  assert.equal(p.submissions()[0].init.body, "Title=Hello&Cover=stored%3Aa.png&Files=stored%3Ab.png");
});

// Requirement "Retries of a part", scenario "Part fails once".
test("a part is tried again after 5xx, 408, 429 and a network error", async (t) => {
  const answers = [500, 429, 408];
  const p = page(t, {
    files: [["Cover", file("a.png", 4)]],
    put: (url, init, n, { reject }) => {
      if (n <= answers.length) return new Response(null, { status: answers[n - 1] });
      if (n === 4) {
        reject(new TypeError("network error"));
        return null;
      }
      return undefined;
    },
  });
  directLimits.waits = [0, 0, 0, 0];
  await p.send();
  assert.equal(p.puts().length, 5);
  assert.equal(p.submissions().length, 1);
  assert.equal(p.post.error("Cover"), "");
});

// Requirement "Failed uploads", scenario "Part fails for good".
test("a part that fails four times ends as the field's error and aborts", async (t) => {
  const p = page(t, { files: [["Cover", file("a.png", 4)]], put: () => new Response(null, { status: 500 }) });
  await p.send();
  assert.equal(p.puts().length, 4);
  assert.deepEqual([p.post.error("Cover"), p.post.failed(), p.post.pending()], [uploadFailed, "", false]);
  assert.equal(p.submissions().length, 0);
  assert.deepEqual(p.hookBodies("abort"), [{ tokens: ["begun:a.png"] }]);
  const abort = p.requests.find((r) => r.url.endsWith("_upload=abort"));
  assert.equal(abort.init.keepalive, true);
  assert.equal(abort.init.signal, undefined);
});

// The field error of a file that could not be uploaded is the text its
// begin answered, worded by the application (ui.ProblemText); without one,
// as from an older server, uploadFailed.
test("a failed file shows the text its begin answered", async (t) => {
  const failed = "não pôde ser enviado";
  const p = page(t, { files: [["Cover", file("a.png", 4)]], failed, put: () => new Response(null, { status: 500 }) });
  await p.send();
  assert.deepEqual([p.post.error("Cover"), p.post.failed()], [failed, ""]);
  const q = page(t, { files: [["Cover", file("a.png", 4)]], failed, signs: true, urls: () => [], sign: () => json(422, { errors: { Cover: "no" } }) });
  await q.send();
  assert.equal(q.post.error("Cover"), failed, "sign's 422");
});

test("any other status fails a part at once", async (t) => {
  const p = page(t, { files: [["Cover", file("a.png", 4)]], put: () => new Response(null, { status: 400 }) });
  await p.send();
  assert.equal(p.puts().length, 1);
  assert.equal(p.post.error("Cover"), uploadFailed);
});

// A part's answer reached through a redirect fails the part at once: its
// URL is not the store's.
test("a redirected part fails at once", async (t) => {
  const p = page(t, {
    files: [["Cover", file("a.png", 4)]],
    put: (url, init, n, { reject }) => {
      reject(Object.assign(new TypeError("the answer came from a redirect"), { redirected: true }));
      return null;
    },
  });
  await p.send();
  assert.equal(p.puts().length, 1);
  assert.deepEqual([p.post.error("Cover"), p.post.failed()], [uploadFailed, ""]);
  assert.deepEqual(p.hookBodies("abort"), [{ tokens: ["begun:a.png"] }]);
});

// Scenario "Expired URL".
test("a 403 asks sign for one fresh URL, once", async (t) => {
  const p = page(t, { files: [["Cover", file("a.png", 4)]], signs: true, put: (url, init, n) => (url.includes("signed") ? undefined : new Response(null, { status: 403 })) });
  await p.send();
  assert.deepEqual(p.hookBodies("sign"), [{ token: "begun:a.png", parts: [1] }]);
  assert.deepEqual(p.puts().map((r) => r.url), ["https://store.test/a.png/1", "https://store.test/signed/a.png/1"]);
  assert.equal(p.submissions().length, 1);
  const again = page(t, { files: [["Cover", file("a.png", 4)]], signs: true, put: () => new Response(null, { status: 403 }) });
  await again.send();
  assert.equal(again.puts().length, 2);
  assert.equal(again.post.error("Cover"), uploadFailed);
  const unsigned = page(t, { files: [["Cover", file("a.png", 4)]], put: () => new Response(null, { status: 403 }) });
  await unsigned.send();
  assert.equal(unsigned.puts().length, 1);
  assert.equal(unsigned.hookBodies("sign").length, 0);
  assert.equal(unsigned.post.error("Cover"), uploadFailed);
});

// URLs Begin did not give come from sign, 32 at a time.
test("the parts without a URL are signed in batches", async (t) => {
  const p = page(t, { files: [["Cover", file("a.png", 160)]], signs: true, urls: () => ["https://store.test/a.png/1", "https://store.test/a.png/2"] });
  await p.send();
  const signed = p.hookBodies("sign").map((b) => b.parts);
  assert.deepEqual(signed[0], Array.from({ length: 32 }, (_, i) => i + 3));
  assert.deepEqual(signed[1], [35, 36, 37, 38, 39, 40]);
  assert.equal(signed.length, 2);
  assert.equal(p.puts().length, 40);
  assert.equal(p.submissions().length, 1);
});

// Scenario "Header not exposed".
test("an answer without the collected header fails the part and names the CORS fix", async (t) => {
  const p = page(t, { files: [["Cover", file("a.png", 4)]], put: () => new Response(null, { status: 200 }) });
  await p.send();
  assert.equal(p.post.error("Cover"), uploadFailed);
  assert.equal(p.errors.length, 1);
  assert.match(p.errors[0], /ETag/);
  assert.match(p.errors[0], /CORS/);
});

// A try without progress for stallMs is aborted and counts as a try.
test("a stalled part is tried again, and fails after its tries", async (t) => {
  const p = page(t, { files: [["Cover", file("a.png", 4)]], put: () => null });
  directLimits.stallMs = 5;
  await p.send();
  for (let i = 0; i < 20 && p.post.pending(); i++) await sleep(10);
  assert.equal(p.puts().length, 4);
  assert.ok(p.puts().every((r) => r.init.signal.aborted));
  assert.equal(p.post.error("Cover"), uploadFailed);
});

// Begin refuses: errors as a 422, begun tokens aborted, no byte sent.
test("a begin 422 shows its errors and aborts the uploads begun", async (t) => {
  const p = page(t, {
    files: [
      ["Cover", file("a.png", 4)],
      ["Files", file("b.exe", 4)],
    ],
    begin: (b) => (b.name === "b.exe" ? json(422, { errors: { Files: "must be an image" } }) : undefined),
  });
  await p.send();
  assert.deepEqual([p.post.error("Files"), p.post.failed(), p.post.pending()], ["must be an image", "", false]);
  assert.equal(p.puts().length, 0);
  assert.deepEqual(p.hookBodies("abort"), [{ tokens: ["begun:a.png"] }]);
});

// A complete 422 shows its errors.
test("a complete 422 shows its errors", async (t) => {
  const p = page(t, { complete: () => json(422, { errors: { Cover: "is larger than 5 GiB" } }) });
  await p.send();
  assert.equal(p.post.error("Cover"), "is larger than 5 GiB");
  assert.equal(p.submissions().length, 0);
  assert.deepEqual(p.hookBodies("abort"), [{ tokens: ["begun:a.png"] }]);
});

// A begin refused with 400, such as for a file name the server does not
// take, is the field's error.
test("a begin 400 is the field's error", async (t) => {
  const p = page(t, { begin: () => new Response(null, { status: 400 }) });
  await p.send();
  assert.deepEqual([p.post.error("Cover"), p.post.failed()], [uploadFailed, ""]);
});

// A hook answered with another status is failed(), as a submission's
// failure; one without an answer fails its file (formDirect.limit.test.mjs).
test("a hook's 500 is failed()", async (t) => {
  const p = page(t, { begin: () => new Response("500", { status: 500 }) });
  await p.send();
  assert.deepEqual([p.post.failed(), p.post.error("Cover")], ["status 500", ""]);
  const q = page(t, { complete: () => new Response(null, { status: 400 }) });
  await q.send();
  assert.equal(q.post.error("Cover"), uploadFailed, "a 400 of complete is the field's error");
});

// Requirement "Reuse after a failed submission".
test("uploads are reused after a 422 and not after a success", async (t) => {
  let status = 422;
  const p = page(t, {
    submit: () => (status === 422 ? json(422, { errors: { Title: "is taken" } }) : new Response(null, { status: 204, headers: { "X-Templstack-Stay": "1" } })),
  });
  await p.send();
  assert.equal(p.post.error("Title"), "is taken");
  status = 204;
  await p.send();
  assert.equal(p.hookBodies("begin").length, 1, "no begin again");
  assert.equal(p.puts().length, 3, "no PUT again");
  assert.deepEqual(
    p.submissions().map((r) => r.init.body),
    ["Title=Hello&Cover=stored%3Aa.png", "Title=Hello&Cover=stored%3Aa.png"],
  );
  await p.send();
  assert.equal(p.hookBodies("begin").length, 2, "uploaded again after a success");
});

test("a stored token about to expire is not reused", async (t) => {
  let status = 422;
  const p = page(t, {
    complete: (b) => json(200, { stored: `stored:${b.token.slice(6)}`, expires: Math.floor(Date.now() / 1000) + 60 }),
    submit: () => (status === 422 ? json(422, { errors: { Title: "is taken" } }) : undefined),
  });
  await p.send();
  status = 204;
  await p.send();
  assert.equal(p.hookBodies("begin").length, 2);
});

// Requirement "Cancel and leaving during uploads", scenario "Cancel".
test("cancel stops the parts and sends one abort with keepalive", async (t) => {
  const p = page(t, { put: () => null });
  await p.send();
  assert.equal(p.puts().length, 3);
  p.post.cancel();
  await flush();
  assert.ok(p.puts().every((r) => r.init.signal.aborted));
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover")], [false, "", ""]);
  const aborts = p.requests.filter((r) => r.url.endsWith("_upload=abort"));
  assert.equal(aborts.length, 1);
  assert.deepEqual(JSON.parse(aborts[0].init.body), { tokens: ["begun:a.png"] });
  assert.equal(aborts[0].init.keepalive, true);
  assert.equal(p.submissions().length, 0);
});

// A file whose complete was answered is not aborted: the server's Abort
// may still get one whose complete crossed the cancel.
test("cancel aborts only the uploads whose complete was not answered", async (t) => {
  const p = page(t, {
    files: [
      ["Cover", file("a.png", 4)],
      ["Files", file("b.png", 4)],
    ],
    put: (url) => (url.includes("b.png") ? null : undefined),
  });
  await p.send();
  assert.equal(p.hookBodies("complete").length, 1);
  p.post.cancel();
  await flush();
  assert.deepEqual(p.hookBodies("abort"), [{ tokens: ["begun:b.png"] }]);
});

test("an abort over the keepalive budget goes without keepalive", async (t) => {
  const p = page(t, { put: () => null });
  directLimits.keepaliveBytes = 10;
  await p.send();
  p.post.cancel();
  await flush();
  const aborts = p.requests.filter((r) => r.url.endsWith("_upload=abort"));
  assert.equal(aborts.length, 1);
  assert.deepEqual([aborts[0].init.keepalive, aborts[0].init.signal], [false, undefined]);
});

test("the page hidden during the uploads aborts them", async (t) => {
  const p = page(t, { put: () => null });
  await p.send();
  p.view.dispatchEvent(new Event("pagehide"));
  await flush();
  assert.equal(p.hookBodies("abort").length, 1);
  assert.equal(p.post.pending(), false);
  p.view.dispatchEvent(new Event("pagehide"));
  await flush();
  assert.equal(p.hookBodies("abort").length, 1, "no listener left");
});

// A file name over 255 bytes is refused before anything is sent.
test("a file name too long is too large, nothing sent", async (t) => {
  const p = page(t, { files: [["Cover", file("é".repeat(128), 4)]] });
  await p.send();
  assert.deepEqual([p.post.failed(), p.requests.length], ["too large", 0]);
});

// A form declared with ui.Action sends its hooks and its submission to its
// action, not to the document's URL.
test("the hooks and the submission of a form with an action go to the action", async (t) => {
  const p = page(t, { mark: '["post",0,"",["Cover","Files"],[],[],[],null,"/"]' });
  await p.send();
  const words = (word) => p.requests.filter((r) => new URL(r.url).searchParams.get("_upload") === word).map((r) => r.url);
  assert.deepEqual(words("begin"), ["http://localhost/?_form=post&_upload=begin"]);
  assert.deepEqual(words("complete"), ["http://localhost/?_form=post&_upload=complete"]);
  assert.deepEqual(p.submissions().map((r) => r.url), ["http://localhost/?_form=post"]);
});
