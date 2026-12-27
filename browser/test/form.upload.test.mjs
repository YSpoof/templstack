// Multipart forms in place (form-uploads): the request, the check before it
// is sent, the upload's progress, cancelling and the page's release, and
// the runtime's reaction to the multipart cases of
// browser/testdata/forms.json (the server side: ui/formupload_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { formLimits } from "../formMarker.js";
import { partFraming } from "../formExchange.js";
import { createOwner } from "../reactive.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { SubmitEvent, json } from "./formFake.mjs";
import { resourceCache } from "../resource.js";

// The platform's FormData, before the tests replace it.
const RealFormData = globalThis.FormData;

const table = JSON.parse(readFileSync(new URL("../testdata/forms.json", import.meta.url), "utf8"));

// entries is what FormData gives for the next submissions: [name, string
// or File] pairs.
let entries = [];
class FakeFormData {
  #entries = entries;
  [Symbol.iterator]() {
    return this.#entries[Symbol.iterator]();
  }
}

const file = (name, size) => new File([new Uint8Array(size)], name);

// page binds the form "upload" with marker, Title and Avatar inputs, a
// fetch whose requests wait for an answer and reject when aborted, and
// records navigations, templstack:error and templstack:flash.
const page = (t, { marker = '["upload",8388608]', errors = {} } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  entries = [
    ["Title", "Holiday"],
    ["Avatar", file("me.png", 3)],
  ];
  t.after(() => {
    globalThis.FormData = original;
  });
  const gone = [];
  $.navigateWith({
    go: (to) => {
      const done = Promise.withResolvers();
      gone.push({ to, done });
      return done.promise;
    },
    back: () => {},
  });
  t.after(() => $.navigateWith(null));
  const inputs = { Title: h("input", { name: "Title", value: "Holiday" }), Avatar: h("input", { name: "Avatar", type: "file" }) };
  const el = h("form", { method: "post", "data-ts-form": marker }, ...Object.values(inputs));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/upload");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    requests.push({ url, init, respond: (status, headers = {}, body = null) => resolve(new Response(body, { status, headers })), resolveWith: resolve, fail: reject });
    return promise;
  };
  const owner = createOwner(new Map());
  t.after(() => owner.dispose()); // the page released: a submission left waiting ends with it
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const upload = form([JSON.parse(marker)[0], errors], ctx);
  bindForm(el, marker, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const submit = async () => {
    el.dispatchEvent(new SubmitEvent());
    await settle();
  };
  const answer = async (...args) => {
    requests.at(-1).respond(...args);
    await settle();
  };
  const bytes = () => [upload.progress(), upload.sent(), upload.total()];
  const state = () => ({ Avatar: upload.error("Avatar"), failed: upload.failed(), pending: upload.pending(), bytes: bytes() });
  return { upload, ctx, doc, el, inputs, owner, requests, failures, gone, view, submit, answer, state, bytes };
};

const rest = [0, 0n, 0n];

// Requirement "Multipart submission in place", scenario "Upload in place"
// (the request): FormData of the form, files included, no Content-Type.
test("a multipart form sends its FormData with the runtime's header and follows the upload", async (t) => {
  const p = page(t);
  await p.submit();
  assert.equal(p.requests.length, 1);
  const [{ url, init }] = p.requests;
  assert.equal(url, "http://localhost/upload?_form=upload");
  assert.equal(init.method, "POST");
  assert.deepEqual(init.headers, { "X-Templstack-Request": "1" }, "the browser writes the Content-Type with the boundary");
  assert.ok(init.body instanceof FakeFormData);
  assert.deepEqual([...init.body].map(([name, value]) => [name, typeof value === "string" ? value : value.name]), [
    ["Title", "Holiday"],
    ["Avatar", "me.png"],
  ]);
  assert.equal(init.redirect, "error");
  assert.ok(init.signal instanceof AbortSignal);
  assert.equal(typeof init.onProgress, "function");
});

// The request of a URL-encoded form is as before but for its signal.
test("a URL-encoded form's request gains a signal and nothing else", async (t) => {
  const p = page(t, { marker: '["add"]' });
  await p.submit();
  const { init } = p.requests[0];
  assert.deepEqual(Object.keys(init).sort(), ["body", "credentials", "headers", "method", "mode", "redirect", "signal"]);
  assert.deepEqual(init.headers, { "Content-Type": "application/x-www-form-urlencoded", "X-Templstack-Request": "1" });
  assert.equal(init.body, "Title=Holiday&Avatar=me.png");
});

// Requirement "Upload progress": scenarios "Bar that follows an upload",
// "Bytes", "After the answer".
test("progress follows the upload, stays until pending ends, then is 0", async (t) => {
  const p = page(t);
  await p.submit();
  assert.deepEqual(p.state(), { Avatar: "", failed: "", pending: true, bytes: rest }, "0 when it starts");
  const { onProgress } = p.requests[0].init;
  onProgress(0, 0);
  assert.deepEqual(p.bytes(), [0, 0n, 0n], "0 while the total is unknown");
  const steps = [];
  for (const sent of [1048576, 2097152, 3145728, 4194604]) {
    onProgress(sent, 4194604);
    steps.push(p.upload.progress());
  }
  assert.ok(steps.every((v, i) => v > (steps[i - 1] ?? 0)), "several steps up");
  assert.equal(steps.at(-1), 1);
  onProgress(2097302, 4194604);
  assert.deepEqual(p.bytes(), [2097302 / 4194604, 2097302n, 4194604n], "about half: Sent about 2 MiB, Total the body");
  onProgress(4194604, 4194604);
  await p.answer(422, json, '{"errors":{"Avatar":"larger than 2 MB"}}');
  assert.deepEqual(p.state(), { Avatar: "larger than 2 MB", failed: "", pending: false, bytes: rest });
});

test("a redirect keeps the bar full until the destination is shown", async (t) => {
  const p = page(t);
  await p.submit();
  p.requests[0].init.onProgress(100, 100);
  await p.answer(204, { "X-Templstack-Redirect": "/done" });
  assert.deepEqual(p.state().bytes, [1, 100n, 100n]);
  assert.equal(p.state().pending, true);
  p.gone[0].done.resolve(true);
  await settle();
  assert.deepEqual(p.state(), { Avatar: "", failed: "", pending: false, bytes: rest });
});

// Scenario "Form without a file field"; the state per page and name.
test("a form without a file field has no progress; the state is the page's per name", async (t) => {
  const p = page(t, { marker: '["add"]' });
  await p.submit();
  assert.equal(p.requests[0].init.onProgress, undefined);
  assert.deepEqual(p.bytes(), rest);
  const again = form(["upload", {}], p.ctx);
  const other = form(["upload", {}], { forms: new Map() });
  const q = page(t);
  await q.submit();
  q.requests[0].init.onProgress(1, 2);
  assert.deepEqual(form(["upload", {}], q.ctx).sent(), 1n, "a later capture reads the same state");
  assert.deepEqual([again.sent(), other.sent()], [0n, 0n], "another page's form of that name is apart");
});

// Requirement "Errors in place" for a file field: focus moves to it, its
// file stays (the runtime does not reset a form on a 422).
test("errors of a file field show in place and focus moves to its input", async (t) => {
  const p = page(t);
  await p.submit();
  await p.answer(422, json, '{"errors":{"Avatar":"larger than 2 MB"}}');
  assert.equal(p.upload.error("Avatar"), "larger than 2 MB");
  assert.equal(p.doc.activeElement, p.inputs.Avatar);
  assert.equal(p.el.resets, undefined, "the file input keeps its file");
});

// Scenario "Redirected answer": the transport refuses it as a network
// error (upload.test.mjs); the form shows network.
test("a refused answer of the transport is network", async (t) => {
  const p = page(t);
  await p.submit();
  p.requests[0].fail(new TypeError("the answer came from a redirect"));
  await settle();
  assert.deepEqual(p.state(), { Avatar: "", failed: "network", pending: false, bytes: rest });
  assert.deepEqual(p.failures, [{ kind: "form", name: "upload", status: 0, reason: "network" }]);
});

// A failed upload dispatches templstack:error with kind form.
test("a failed upload dispatches templstack:error", async (t) => {
  const p = page(t);
  await p.submit();
  p.requests[0].init.onProgress(10, 100);
  await p.answer(500, {}, "500 internal server error\n");
  assert.deepEqual(p.state(), { Avatar: "", failed: "status 500", pending: false, bytes: rest });
  assert.deepEqual(p.failures, [{ kind: "form", name: "upload", status: 500, reason: "status 500" }]);
});

// Requirement "Uploads checked before they are sent".
test("an upload over the limits sends nothing and fails too large", async (t) => {
  const over = [
    ["file over the limit", '["upload",8388608]', [["Avatar", file("big.bin", 9 << 20)]]],
    // The estimate: 2 entries of framing, the names, the file's name, the
    // text and the file: 2 * partFraming + 5 + 6 + 1 + 5 + 5.
    ["files, text and framing just over the limit", `["upload",${2 * partFraming + 21}]`, [["Title", "12345"], ["Avatar", file("a", 5)]]],
    ["too much text", '["upload",8388608]', [["Title", "x".repeat(2 << 20)]]],
    ["text over the body limit counted with CRLF", '["upload",8388608]', [["Title", "\n".repeat(formLimits.bodyBytes / 2 + 1)]]],
    ["too many entries", '["upload",8388608]', Array.from({ length: formLimits.pairs + 1 }, () => ["Tags", "x"])],
    ["name too long", '["upload",8388608]', [["N".repeat(formLimits.nameBytes + 1), "x"]]],
    ["file name too long", '["upload",8388608]', [["Avatar", file("n".repeat(formLimits.fileNameBytes + 1), 3)]]],
    ["file name too long in bytes", '["upload",8388608]', [["Avatar", file("é".repeat(128), 3)]]],
  ];
  for (const [what, marker, list] of over) {
    const p = page(t, { marker });
    entries = list;
    await p.submit();
    assert.equal(p.requests.length, 0, what);
    assert.deepEqual(p.state(), { Avatar: "", failed: "too large", pending: false, bytes: rest }, what);
    assert.deepEqual(p.failures, [{ kind: "form", name: "upload", status: 0, reason: "too large" }], what);
  }
  // Scenario "Raised limit known to the page"; at the limit exactly.
  for (const [marker, list] of [
    ['["upload",67108864]', [["Avatar", file("big.bin", 9 << 20)]]],
    [`["upload",${2 * partFraming + 22}]`, [["Title", "12345"], ["Avatar", file("a", 5)]]],
    ['["upload",8388608]', [["Avatar", file("n".repeat(formLimits.fileNameBytes), 3)]]],
  ]) {
    const p = page(t, { marker });
    entries = list;
    await p.submit();
    assert.equal(p.requests.length, 1, marker);
  }
});

test("a marker that is no [NAME] or [NAME, LIMIT] binds nothing", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args[0]);
  t.after(() => (console.error = original));
  for (const marker of ['["upload",0]', '["upload",-1]', '["upload",1.5]', '["upload","8"]', '["upload",1,2]', "[1]"]) {
    const p = page(t, { marker: '["x"]' });
    bindForm(h("form", { method: "post" }), marker, p.ctx);
  }
  assert.equal(errors.length, 6);
});

// flashes records the templstack:flash events of p.
const flashes = (p) => {
  const seen = [];
  p.doc.addEventListener("templstack:flash", (e) => seen.push(e.detail));
  return seen;
};

// Requirement "Cancelling a submission".
test("cancel stops the upload: not pending, no failure, errors kept, progress 0", async (t) => {
  const p = page(t, { errors: { Avatar: "shown before" } });
  const flashed = flashes(p);
  await p.submit();
  const { init } = p.requests[0];
  init.onProgress(50, 100);
  p.upload.cancel();
  await settle();
  assert.equal(init.signal.aborted, true);
  assert.deepEqual(p.state(), { Avatar: "shown before", failed: "", pending: false, bytes: rest });
  assert.deepEqual(p.failures, [], "a cancel is no failure");
  assert.deepEqual(flashed, [], "nor a flash");
  // Scenario "Submit again after a cancel".
  await p.submit();
  assert.equal(p.requests.length, 2);
  assert.equal(p.requests[1].init.signal.aborted, false);
});

test("cancel stops a URL-encoded submission too", async (t) => {
  const p = page(t, { marker: '["add"]' });
  await p.submit();
  p.upload.cancel();
  await settle();
  assert.equal(p.requests[0].init.signal.aborted, true);
  assert.deepEqual(p.state(), { Avatar: "", failed: "", pending: false, bytes: rest });
  assert.deepEqual(p.failures, []);
});

// Scenario "Nothing under way", before any submission and after one.
test("cancel with nothing under way changes nothing", async (t) => {
  const p = page(t, { errors: { Avatar: "x" } });
  p.upload.cancel();
  assert.deepEqual(p.state(), { Avatar: "x", failed: "", pending: false, bytes: rest });
  await p.submit();
  await p.answer(422, json, '{"errors":{"Avatar":"y"}}');
  p.upload.cancel();
  assert.deepEqual(p.state(), { Avatar: "y", failed: "", pending: false, bytes: rest });
});

// Scenario "Page left during an upload".
test("releasing the page aborts the upload under way, without failing", async (t) => {
  const p = page(t);
  const flashed = flashes(p);
  await p.submit();
  p.owner.dispose();
  await settle();
  assert.equal(p.requests[0].init.signal.aborted, true);
  assert.deepEqual(p.failures, []);
  assert.deepEqual(flashed, []);
});

// A form inside a shard: its binding's owner is the shard's content, not
// the page. A render again of the shard during an upload leaves the upload
// going; the new form element shows its answer (the state is the page's).
// The page's release aborts it.
test("a shard rendered again during an upload does not abort it; the page's release does", async (t) => {
  const p = page(t);
  const content = createOwner(new Map(), p.owner);
  const old = h("form", { method: "post", "data-ts-form": '["upload",8388608]' }, h("input", { name: "Avatar", type: "file" }));
  p.doc.body.appendChild(old);
  bindForm(old, '["upload",8388608]', { ...p.ctx, owner: content });
  old.dispatchEvent(new SubmitEvent());
  await settle();
  const { init } = p.requests[0];
  init.onProgress(40, 100);
  // The shard renders again: its content owner goes, a new element comes.
  // The old element stays in the fake document: a detached node of the
  // fake DOM has no document, where a browser's keeps it.
  content.dispose();
  const avatar = h("input", { name: "Avatar", type: "file" });
  const fresh = h("form", { method: "post", "data-ts-form": '["upload",8388608]' }, avatar);
  p.doc.body.appendChild(fresh);
  const shown = form(["upload", {}], p.ctx);
  bindForm(fresh, '["upload",8388608]', { ...p.ctx, owner: createOwner(new Map(), p.owner) });
  assert.equal(init.signal.aborted, false, "not aborted by the shard's render");
  init.onProgress(80, 100);
  assert.deepEqual([shown.progress(), shown.pending()], [0.8, true], "the new element's reads follow the upload");
  await p.answer(422, json, '{"errors":{"Avatar":"larger than 2 MB"}}');
  assert.deepEqual([shown.error("Avatar"), shown.pending(), shown.progress()], ["larger than 2 MB", false, 0]);
  assert.deepEqual(p.failures, []);
  // Another upload; the page's release aborts it.
  fresh.dispatchEvent(new SubmitEvent());
  await settle();
  p.owner.dispose();
  await settle();
  assert.equal(p.requests[1].init.signal.aborted, true);
  assert.deepEqual(p.failures, []);
});

// The answer's headers arrived, its body is being read when the page is
// released: the read is aborted, and the submission ends as released, with
// nothing shown or dispatched. Once the answer was read, the controller is
// dropped and only the page's own released check applies.
test("a page released while the answer's body is read shows and dispatches nothing", async (t) => {
  const p = page(t);
  const flashed = flashes(p);
  await p.submit();
  const { init } = p.requests[0];
  const body = Promise.withResolvers();
  init.signal.addEventListener("abort", () => body.reject(init.signal.reason), { once: true });
  p.requests[0].resolveWith({
    status: 422,
    ok: false,
    headers: new Headers({ "Content-Type": "application/json", "X-Templstack-Flash": "error%3AFailed" }),
    json: () => body.promise,
  });
  await settle();
  p.owner.dispose();
  await settle();
  assert.equal(init.signal.aborted, true);
  assert.deepEqual([p.upload.error("Avatar"), p.upload.pending(), p.failures, flashed], ["", false, [], []]);
});

// Scenarios "Page released after the answer", "Cancel while the destination
// loads".
test("after the answer was read, cancel and the release do nothing: the destination shows and the events follow", async (t) => {
  const p = page(t);
  const seen = [];
  p.view.addEventListener("app:saved", (e) => seen.push(e.detail));
  await p.submit();
  await p.answer(204, { "X-Templstack-Redirect": "/done", "X-Templstack-Emit": '[["app:saved","x"]]' });
  assert.equal(p.gone.length, 1);
  p.upload.cancel();
  p.owner.dispose();
  assert.equal(p.requests[0].init.signal.aborted, false);
  assert.equal(p.state().pending, true, "pending while the destination loads");
  p.gone[0].done.resolve(true);
  await settle();
  assert.deepEqual(seen, ["x"]);
  assert.deepEqual(p.failures, []);
});

// An upload answered by a stay: the controls reset unless kept, and the
// upload's bytes are 0 once pending ends, as after any answer. The order:
// the bytes return to 0 as pending ends, then templstack:flash, once.
test("an upload answered by a stay resets the form unless kept; the bytes return to 0", async (t) => {
  for (const [stay, resets] of [
    ["1", 1],
    ["keep", undefined],
  ]) {
    const p = page(t);
    const flashes = [];
    p.doc.addEventListener("templstack:flash", (e) => flashes.push([e.detail, p.state().bytes]));
    await p.submit();
    p.requests[0].init.onProgress(100, 100);
    await p.answer(204, { "X-Templstack-Stay": stay, "X-Templstack-Flash": "success%3AUploaded" });
    assert.equal(p.el.resets, resets, stay);
    assert.deepEqual(p.state(), { Avatar: "", failed: "", pending: false, bytes: rest }, stay);
    assert.deepEqual(flashes, [[{ kind: "success", text: "Uploaded" }, rest]], stay);
    assert.deepEqual(p.gone, [], stay);
  }
});

// Requirement "Multipart answers in the shared table": the runtime's
// reaction to each case, refused before it is sent or answered as the
// server answers it.
test("the runtime reacts to the multipart cases of the shared table", async (t) => {
  for (const c of table.multipart) {
    const p = page(t, { marker: `["upload",${table.limits.uploadBytes}]` });
    entries = c.parts.flatMap((part) => {
      const value = part.file !== undefined ? file(part.file, part.size) : (part.value ?? "x".repeat(part.size));
      return Array.from({ length: part.count ?? 1 }, () => [part.name, value]);
    });
    await p.submit();
    if (c.reaction.failed === "too large") {
      assert.equal(p.requests.length, 0, c.case);
      assert.equal(p.upload.failed(), "too large", c.case);
      continue;
    }
    assert.equal(p.requests.length, 1, c.case);
    switch (c.status) {
      case 204:
        await p.answer(204, { "X-Templstack-Redirect": c.reaction.go });
        assert.equal(p.gone[0]?.to, c.reaction.go, c.case);
        break;
      case 422:
        await p.answer(422, json, JSON.stringify({ errors: c.reaction.errors }));
        assert.deepEqual(Object.fromEntries(Object.keys(c.reaction.errors).map((k) => [k, p.upload.error(k)])), c.reaction.errors, c.case);
        break;
      default:
        await p.answer(c.status, {}, `${c.status} bad request\n`);
        assert.equal(p.upload.failed(), c.reaction.failed, c.case);
    }
  }
});

// The estimate of the framing is not below what a FormData body takes: the
// bytes node writes for some sets of entries, at most the estimate.
test("the framing estimate covers a real multipart body", async () => {
  for (const list of [
    [["Title", "Holiday"]],
    [
      ["Title", "x"],
      ["Avatar", file("me.png", 3)],
    ],
    [
      ["Name.With.Dots", "line\nbreak"],
      ["Photos", file("a photo with a long name and é.jpg", 1000)],
      ["Photos", file("", 0)],
    ],
  ]) {
    const data = new RealFormData();
    for (const [name, value] of list) data.append(name, value);
    const real = (await new Response(data).arrayBuffer()).byteLength;
    const bytes = (text) => new TextEncoder().encode(text.replace(/\r\n|\r|\n/g, "\r\n")).length;
    const estimate = list.reduce((sum, [name, value]) => sum + partFraming + bytes(name) + (typeof value === "string" ? bytes(value) : bytes(value.name) + value.size), 0);
    assert.ok(real <= estimate, `${real} > ${estimate}`);
  }
});
