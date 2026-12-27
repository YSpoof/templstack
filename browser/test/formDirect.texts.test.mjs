// The application's words for a file that could not be uploaded, which the
// page's table carries (member u, signalTable.js): the field error of a
// file whose begin got no answer, before begin's answer, which replaces
// them. Each test names a form of its own. The words depend on the request:
// a page's table, once its page is shown (runtime.js start,
// startPageRegion), replaces every form's words; another table (a shard's
// or a stay's answer) sets exactly its own for each form it carries words
// or a descriptor for, and leaves the other forms' alone.
import { test } from "node:test";
import assert from "node:assert/strict";
import { timeLimit } from "../policy.js";
import { uploadFailed } from "../formDirect.js";
import { pageTable, takeTable, uploadTexts } from "../signalTable.js";
import * as $ from "../expr.js";
import { SubmitEvent } from "./formFake.mjs";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { start, releaseEach } from "./testStart.mjs";
import { timers } from "./limitFake.mjs";
import { flush } from "./liveFake.mjs";
import { json, page, worded } from "./formDirectFake.mjs";
import { tick } from "./liveFake.mjs";

/** carry takes a table whose member u holds words, as the server writes it. */
const carry = (words) => {
  const [state] = takeTable([makeDocument(h("body", {}, comment(`ts= TOKEN ${JSON.stringify({ u: words })}`)))], "TOKEN");
  assert.equal(state.problem, null);
};

test("a begin without an answer shows the words the page's table carried", async (t) => {
  timers(t);
  carry([["post.worded", "Cover", "falhou"]]);
  const p = page(t, "begin", { name: "post.worded" });
  await p.send();
  await tick(timeLimit);
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "falhou", []]);
});

test("begin's answer replaces the table's words", async (t) => {
  timers(t);
  carry([["post.answered", "Cover", "falhou"]]);
  const p = page(t, "complete", { name: "post.answered" });
  await p.send();
  await tick(timeLimit);
  assert.equal(p.post.error("Cover"), worded);
});

test("another form's or field's words are not taken: the English default", async (t) => {
  timers(t);
  carry([
    ["post.other", "Cover", "falhou"],
    ["post.field", "Files", "falhou"],
  ]);
  const p = page(t, "begin", { name: "post.field" });
  await p.send();
  await tick(timeLimit);
  assert.equal(p.post.error("Cover"), uploadFailed);
});

/** words returns the words the page keeps for the form name, as pairs. */
const words = (name) => [...(uploadTexts(name) ?? [])];

/** descriptor is a direct form's descriptor, of the stored file fields Cover and Files. */
const descriptor = (name) => [name, false, 0, ["Cover", "Files"], null, null, null];

/** answer takes a table that is no page's, a shard answer's say, with members. */
const answer = (members) => {
  const [state] = takeTable([makeDocument(h("body", {}, comment(`ts= TOKEN ${JSON.stringify(members)}`)))], "TOKEN");
  assert.equal(state.problem, null);
};

/** show starts a page whose table holds members, as the document's start does. */
const show = (t, members) => {
  t.after(releaseEach);
  start(makeDocument(h("html", {}, h("body", {}, comment(`ts= TOKEN ${JSON.stringify(members)}`)))), {}, { token: "TOKEN" });
};

test("a page shown without words clears every form's: a begin without an answer shows English", async (t) => {
  timers(t);
  show(t, { u: [["post.page", "Cover", "falhou"]] });
  assert.deepEqual(words("post.page"), [["Cover", "falhou"]]);
  show(t, {});
  assert.deepEqual(words("post.page"), []);
  const p = page(t, "begin", { name: "post.page" });
  await p.send();
  await tick(timeLimit);
  assert.equal(p.post.error("Cover"), uploadFailed);
});

test("a page's table taken and not shown (a view navigation prepared, then dropped) leaves the words", () => {
  answer({ u: [["post.prepared", "Cover", "falhou"]] });
  pageTable(makeDocument(h("body", {}, comment(`ts= TOKEN ${JSON.stringify({ d: [descriptor("post.prepared")] })}`))), "TOKEN");
  assert.deepEqual(words("post.prepared"), [["Cover", "falhou"]]);
});

test("a shard answer's words for a form are exactly its words", () => {
  answer({ u: [["post.shard", "Cover", "falhou"]] });
  answer({ u: [["post.shard", "Files", "não enviado"]] });
  assert.deepEqual(words("post.shard"), [["Files", "não enviado"]]);
});

test("a shard answer that describes a form and words none clears its words", () => {
  answer({ u: [["post.cleared", "Cover", "falhou"]] });
  answer({ d: [descriptor("post.cleared")] });
  assert.deepEqual(words("post.cleared"), []);
});

test("a shard answer about another form leaves a form's words", () => {
  answer({ u: [["post.kept", "Cover", "falhou"]] });
  answer({ d: [descriptor("post.elsewhere")], u: [["post.elsewhere", "Cover", "x"]] });
  assert.deepEqual(words("post.kept"), [["Cover", "falhou"]]);
});

// The words of a file not uploaded by each answer of the hooks: begin's 400
// shows the table's words (a begin whose request no browser sends for a real
// file), sign's and complete's 400 begin's answered text, then the table's,
// then the English default.
const badRequest = () => new Response("400 bad request", { status: 400 });

/** begun is begin's answer to a.png, its failed text failed. */
const begun = (failed) => (b) => json({ token: `begun:${b.name}`, partSize: 4, parts: 1, urls: [], header: {}, collect: "", signs: true, failed });

test("a begin answered 400 shows the table's words, the English default without them", async (t) => {
  timers(t);
  carry([["post.begin400", "Cover", "falhou"]]);
  const p = page(t, null, { name: "post.begin400", over: { begin: badRequest } });
  await p.send();
  assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", "falhou", []]);
  const q = page(t, null, { name: "post.begin400none", over: { begin: badRequest } });
  await q.send();
  assert.deepEqual([q.post.pending(), q.post.failed(), q.post.error("Cover"), q.failures], [false, "", uploadFailed, []]);
});

for (const word of ["sign", "complete"]) {
  test(`a ${word} answered 400 shows begin's text, else the table's words, else the English default`, async (t) => {
    timers(t);
    carry([["post.words400", "Cover", "falhou"]]);
    for (const [name, failed, want] of [
      ["post.words400", worded, worded],
      ["post.words400", "", "falhou"],
      ["post.none400", "", uploadFailed],
    ]) {
      const p = page(t, null, { name, over: { begin: begun(failed), [word]: badRequest } });
      await p.send();
      assert.deepEqual([p.post.pending(), p.post.failed(), p.post.error("Cover"), p.failures], [false, "", want, []], `${name} begin's text ${JSON.stringify(failed)}`);
    }
  });
}

// The words are text: what the page gets from error() holds the characters
// as sent, and the runtime's text binding writes them to a text node.
const markup = "<b>x</b>&amp;";

/**
 * rendered starts a page whose <p> shows the field error of the direct form
 * name through the runtime's own binding, with the hooks over (word ->
 * answer) and the table's words, submits it and returns the <p>.
 */
const rendered = async (t, name, over, words = []) => {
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
  const shown = h("p", {}, comment(`ts$ f.0 ${JSON.stringify([[name, {}]])}`), "", comment("/ts$"));
  const el = h("form", { method: "post", action: `/post?_form=${name}`, "data-ts-form": JSON.stringify([name, 0, "", ["Cover"]]) }, h("input", { name: "Cover", type: "file" }), shown);
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  withWindow(doc, "http://localhost/post");
  const fetch = (url, init) => Promise.resolve((over[new URL(url).searchParams.get("_upload")] ?? (() => new Response(null, { status: 204 })))(JSON.parse(init.body ?? "{}")));
  const owner = start(doc, { f: [[(f) => f.error("Cover"), ["F"]]] }, { fetch });
  t.after(() => owner.dispose());
  carry(words); // after the start, which takes the page's own table
  el.dispatchEvent(new SubmitEvent());
  await flush();
  return shown;
};

test("the words are shown as text: the table's and begin's reach the field error and its node as written", async (t) => {
  timers(t);
  carry([
    ["post.textTable", "Cover", markup],
    ["post.textBegin", "Cover", "falhou"],
  ]);
  const p = page(t, null, { name: "post.textTable", over: { begin: badRequest } });
  await p.send();
  assert.equal(p.post.error("Cover"), markup, "the table's words");
  const q = page(t, null, { name: "post.textBegin", over: { begin: begun(markup), sign: badRequest } });
  await q.send();
  assert.equal(q.post.error("Cover"), markup, "begin's text");
  for (const [name, over, words] of [
    ["post.textTable", { begin: badRequest }, [["post.textTable", "Cover", markup]]],
    ["post.textBegin", { begin: begun(markup), sign: badRequest }, []],
  ]) {
    const node = await rendered(t, name, over, words);
    assert.equal(node.textContent, markup, name);
    assert.deepEqual(
      node.childNodes.filter((n) => n.nodeType === 1),
      [],
      `${name}: no element made of the words`,
    );
    assert.ok(
      node.childNodes.some((n) => n.nodeType === 3 && n.data === markup),
      `${name}: a text node holds them`,
    );
  }
});
