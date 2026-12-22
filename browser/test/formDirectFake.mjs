// The fake page of the tests of direct uploads' hooks (formDirect.js): the
// form "post" with direct uploads, bound through a fake server, under the
// mock timers of limitFake.mjs.
import { mock } from "node:test";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { createOwner } from "../reactive.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { resourceCache } from "../resource.js";
import { flush } from "./liveFake.mjs";

export const marker = '["post",0,"",["Cover"]]';

export const json = (body) => new Response(JSON.stringify(body), { status: 200, headers: { "Content-Type": "application/json" } });

// worded is the field error begin answers for its file (ui.ProblemText).
export const worded = "não pôde ser enviado";

/** opaqueRedirect is the answer of a request sent with redirect "manual" that the server redirected. */
export const opaqueRedirect = () => ({ type: "opaqueredirect", status: 0, ok: false, url: "", headers: new Headers() });

/** cutBody is a 200 whose body the network cuts while it is read. */
export const cutBody = () => ({ type: "basic", status: 200, ok: true, url: "", headers: new Headers({ "Content-Type": "application/json" }), json: () => Promise.reject(new TypeError("network error")) });

const answers = {
  begin: (b) => json({ token: `begun:${b.name}`, partSize: 4, parts: 1, urls: [], header: {}, collect: "", signs: true, failed: worded }),
  sign: (b) => json({ urls: [`https://store.test/${b.token}/1`] }),
  complete: (b) => json({ stored: `stored:${b.token}`, expires: Math.floor(Date.now() / 1000) + 86400 }),
  abort: () => new Response(null, { status: 204 }),
};

/** formData is the FormData of files, [field, name] each, of size bytes. */
const formData = (size, files) =>
  class {
    [Symbol.iterator]() {
      return [["Title", "Hello"], ...files.map(([field, name]) => [field, new File([new Uint8Array(size)], name, { type: "image/png" })])][Symbol.iterator]();
    }
  };

/**
 * page binds the form "post" with direct uploads through a fake server
 * whose hook hangs never answers (until the request aborts, unless
 * ignoreAbort) until answered(); answer(word) answers a hanging one,
 * reject(word, error) fails it. Every hook request is recorded. With parts,
 * the file has that many 1-byte parts and begin signs the first four; with
 * holdPuts, every part waits for puts.release(); a part whose URL stalls(url)
 * waits for its abort. The first request of the hook failFirst fails with a
 * network error. name is the form's name, mark its marker, files its files
 * ([field, name]), over the answers of hooks in place of the default
 * ((body) => answer).
 */
export const page = (t, hangs, { ignoreAbort = false, parts = 0, holdPuts = false, failFirst = null, name = "post", mark = marker.replace("post", name), files = [["Cover", "a.png"]], over = {}, stalls = () => false } = {}) => {
  let hanging = hangs;
  const original = globalThis.FormData;
  globalThis.FormData = formData(parts === 0 ? 4 : parts, files);
  const own = { ...answers };
  if (parts > 0) {
    own.begin = (b) => json({ token: `begun:${b.name}`, partSize: 1, parts, urls: [1, 2, 3, 4].map((n) => `https://store.test/a/${n}`), header: {}, collect: "", signs: true, failed: worded });
    own.sign = () => json({ urls: [`https://store.test/a/5`] });
  }
  Object.assign(own, over);
  const puts = Promise.withResolvers();
  if (!holdPuts) puts.resolve();
  t.after(() => {
    globalThis.FormData = original;
    $.navigateWith(null);
  });
  $.navigateWith({ go: () => Promise.withResolvers().promise, back: () => {} });
  const el = h("form", { method: "post", "data-ts-form": mark }, h("input", { name: "Title" }), h("input", { name: "Cover", type: "file" }), h("input", { name: "Files", type: "file" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/post");
  const hooks = [];
  const stalled = [];
  const held = new Map();
  const fetch = (url, init) => {
    const word = new URL(url).searchParams.get("_upload");
    if (word === null && init.method === "PUT") {
      if (stalls(url)) {
        const { promise, reject } = Promise.withResolvers();
        init.signal.addEventListener("abort", () => reject(init.signal.reason), { once: true });
        stalled.push(init);
        return promise;
      }
      return puts.promise.then(() => {
        init.onProgress(1, 1);
        return new Response(null, { status: 200 });
      });
    }
    if (word === null) return Promise.resolve(new Response(null, { status: 204, headers: { "X-Templstack-Stay": "1" } }));
    const body = JSON.parse(init.body);
    hooks.push({ word, init, body });
    if (word === failFirst && hooks.filter((r) => r.word === word).length === 1) return Promise.reject(new TypeError("Failed to fetch"));
    if (word !== hanging) return Promise.resolve(own[word](body));
    const { promise, resolve, reject } = Promise.withResolvers();
    if (!ignoreAbort) init.signal?.addEventListener("abort", () => reject(init.signal.reason));
    held.set(word, { resolve: () => resolve(own[word](body)), reject });
    return promise;
  };
  const owner = createOwner(new Map());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, null), view, fetch, loadFetch: fetch };
  const post = form([name, {}], ctx);
  bindForm(el, mark, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const send = async () => {
    el.dispatchEvent(new SubmitEvent());
    await flush();
  };
  const answered = () => (hanging = null);
  return {
    post,
    owner,
    view,
    hooks,
    stalled,
    failures,
    send,
    puts,
    answered,
    answer: (word) => held.get(word).resolve(),
    reject: (word, error) => held.get(word).reject(error),
    words: () => hooks.map((r) => r.word),
  };
};

export const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};
