// A form inside a shard that renders again while the form is being sent
// (requirement "Form state per page"): the server renders the new content
// with the form at rest, and its bindings show the page's state from their
// first run, pending, progress, errors and failure alike.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, response } from "./formFake.mjs";

const exprs = {
  f: [
    [(f) => (f.pending() ? "yes" : "no"), ["F"]], // f.0
    [(f) => f.sent(), ["F"]], // f.1
    [(f) => f.error("Title"), ["F"]], // f.2
    [(f) => f.failed(), ["F"]], // f.3
    [(f) => f.error("Title") !== "", ["F"]], // f.4: aria-invalid
  ],
};

const shard = (payload, ...content) => [comment(`ts# box 1 ${JSON.stringify(payload)}`), ...content, comment("/ts#")];
const text = (ref, name, shown) => [comment(`ts$ ${ref} ${JSON.stringify([[name, {}]])}`), shown, comment("/ts$")];

// box renders the form name as the server does on a shard request: at
// rest, whatever the browser's state.
const box = (name, marker) =>
  h(
    "form",
    { method: "post", "data-ts-form": marker },
    h("input", { name: "Title", value: "Holiday" }),
    h("input", { name: "Avatar", type: "file", "data-ts-f.4": `b aria-invalid ${JSON.stringify([[name, {}]])}` }),
    h("span", { class: "p" }, text("f.0", name, "no")),
    h("span", { class: "s" }, text("f.1", name, "0")),
    h("span", { class: "e" }, text("f.2", name, "")),
    h("span", { class: "x" }, text("f.3", name, "")),
  );

// MultipartData stands for the FormData of a form with a file.
class MultipartData {
  *[Symbol.iterator]() {
    yield ["Title", "Holiday"];
    yield ["Avatar", new File([new Uint8Array(3)], "me.png")];
  }
}

// page places box in shard "box", whose argument is signal 0: setting it
// renders the shard again, answered at once with the server's content.
// Form posts wait for the test's answer.
const page = (t, marker) => {
  const original = globalThis.FormData;
  globalThis.FormData = marker.includes(",") ? MultipartData : FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const name = JSON.parse(marker)[0];
  const doc = makeDocument(h("html", {}, h("body", {}, shard([[0, "i", "0"]], box(name, marker)))));
  doc.fragments.set("<new>", () => [box(name, marker)]);
  withWindow(doc, "http://localhost/box");
  const shards = fakeFetch(() => [200, "text/html", "<new>"]);
  const posts = [];
  const fetch = (url, init) => {
    if (String(url).includes("/_templstack/shard/")) return shards.fetch(url, init);
    const { promise, resolve } = Promise.withResolvers();
    posts.push({ init, respond: (...args) => resolve(response(...args)) });
    return promise;
  };
  const { signals } = start(doc, exprs, { fetch });
  let renders = 0;
  const form = () => doc.querySelectorAll("form")[0];
  const shown = () => {
    const el = form();
    const read = (cls) => el.querySelectorAll(`span[class=${cls}]`)[0].textContent;
    return { pending: read("p"), sent: read("s"), error: read("e"), failed: read("x"), invalid: el.querySelectorAll("input")[1].getAttribute("aria-invalid") };
  };
  const rerender = async () => {
    signals.get("0").set(BigInt(++renders));
    await settle();
    await settle();
    assert.equal(shards.requests.length, renders, "the shard was rendered again");
  };
  const submit = async () => {
    form().dispatchEvent(new SubmitEvent());
    await settle();
  };
  const answer = async (...args) => {
    posts.at(-1).respond(...args);
    await settle();
  };
  return { doc, form, posts, shown, rerender, submit, answer };
};

const json = { "Content-Type": "application/json" };
const rest = { pending: "no", sent: "0", error: "", failed: "", invalid: null };

test("a form with a file in a shard rendered again during its upload shows the page's state", async (t) => {
  const p = page(t, '["upload",8388608]');
  await p.submit();
  p.posts[0].init.onProgress(40, 100);
  await settle();
  assert.deepEqual(p.shown(), { ...rest, pending: "yes", sent: "40" });
  await p.rerender();
  assert.deepEqual(p.shown(), { ...rest, pending: "yes", sent: "40" }, "the new content shows the upload under way");
  p.posts[0].init.onProgress(80, 100);
  await settle();
  assert.deepEqual(p.shown(), { ...rest, pending: "yes", sent: "80" }, "progress keeps counting");
  await p.answer(422, json, '{"errors":{"Title":"too short"}}');
  assert.deepEqual(p.shown(), { ...rest, error: "too short", invalid: "" });
  await p.rerender();
  assert.deepEqual(p.shown(), { ...rest, error: "too short", invalid: "" }, "the errors of the 422 stay in the new content");
  await p.submit();
  await p.answer(500, {}, "");
  await p.rerender();
  assert.deepEqual(p.shown(), { ...rest, failed: "status 500", error: "too short", invalid: "" }, "the failure stays in the new content");
});

test("a form without a file in a shard rendered again while it is sent shows the page's state", async (t) => {
  const p = page(t, '["signup"]');
  await p.submit();
  await p.rerender();
  assert.deepEqual(p.shown(), { ...rest, pending: "yes" }, "pending in the new content");
  await p.answer(422, json, '{"errors":{"Title":"taken"}}');
  assert.deepEqual(p.shown(), { ...rest, error: "taken", invalid: "" });
  await p.submit();
  await p.rerender();
  assert.deepEqual(p.shown(), { ...rest, pending: "yes", error: "taken", invalid: "" }, "pending with the earlier errors");
  await p.answer(502, {}, "");
  assert.deepEqual(p.shown(), { ...rest, failed: "status 502", error: "taken", invalid: "" });
});

// The flash and the failure are the page's: the form element that was sent
// is gone, its document still tells them.
test("a form in a shard rendered again while it is sent still dispatches its flash and failure", async (t) => {
  const p = page(t, '["signup"]');
  const log = [];
  p.doc.addEventListener("templstack:flash", (e) => log.push([e.type, e.detail]));
  p.doc.addEventListener("templstack:error", (e) => log.push([e.type, e.detail.reason]));
  await p.submit();
  await p.rerender();
  await p.answer(422, { ...json, "X-Templstack-Flash": "danger%3ACheck+the+form" }, '{"errors":{"Title":"taken"}}');
  await p.submit();
  await p.rerender();
  await p.answer(502, {}, "");
  assert.deepEqual(log, [
    ["templstack:flash", { kind: "danger", text: "Check the form" }],
    ["templstack:error", "status 502"],
  ]);
});

// The form's state was first read in the shard's content: releasing that
// content leaves it working for the rest of the page.
test("the release of the content that first read a form's state leaves it working elsewhere", async (t) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const marker = '["signup"]';
  const outside = h("p", {}, text("f.0", "signup", "no"));
  const doc = makeDocument(h("html", {}, h("body", {}, shard([[0, "i", "0"]], box("signup", marker)), outside)));
  doc.fragments.set("<new>", () => [box("signup", marker)]);
  withWindow(doc, "http://localhost/box");
  const shards = fakeFetch(() => [200, "text/html", "<new>"]);
  const posts = [];
  const fetch = (url, init) => {
    if (String(url).includes("/_templstack/shard/")) return shards.fetch(url, init);
    const { promise, resolve } = Promise.withResolvers();
    posts.push((...args) => resolve(response(...args)));
    return promise;
  };
  const { signals } = start(doc, exprs, { fetch });
  const form = doc.querySelectorAll("form")[0];
  form.dispatchEvent(new SubmitEvent());
  await settle();
  signals.get("0").set(1n);
  await settle();
  await settle();
  assert.equal(shards.requests.length, 1, "the shard's content was replaced, its owner released");
  assert.equal(outside.textContent, "yes");
  posts[0](422, json, '{"errors":{"Title":"taken"}}');
  await settle();
  assert.equal(outside.textContent, "no");
});
