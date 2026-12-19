// Zero handles (wire.js): a procedure, stream, shard, resource or form left
// at its Go zero value, an options field or a variable never assigned, is
// written null by the server (internal/render payload.go). Its state reads
// as the server reads it, nothing pending and nothing failed, with no
// error; acting on it throws, naming it, where the server panics. The
// server's twin is ui/zerohandles_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { resolve } from "../wire.js";
import { fakeFetch, comment, h, makeDocument } from "./fakeDom.mjs";

const json = (value) => [200, "application/json", JSON.stringify(value)];
const attribute = (kind, name, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${name} ${JSON.stringify(payload)}` });
const reactive = (ref, payload, text) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];

// The state reads of each kind, as translated code writes them, and what
// the server renders for each on a zero handle (ui/zerohandles_test.go).
const reads = [
  ["h", "pending", (x) => x.pending(), "false"],
  ["h", "failed", (x) => x.failed(), ""],
  ["p", "pending", (x) => x.pending(), "false"],
  ["p", "failed", (x) => x.failed(), ""],
  ["q", "pending", (x) => x.pending(), "false"],
  ["q", "failed", (x) => x.failed(), ""],
  ["F", "pending", (x) => x.pending(), "false"],
  ["F", "failed", (x) => x.failed(), ""],
  ["F", "error", (x) => x.error("Email"), ""],
  ["F", "form error", (x) => x.error(""), ""],
  ["F", "progress", (x) => x.progress(), "0"],
  ["F", "sent", (x) => x.sent(), "0"],
  ["F", "total", (x) => x.total(), "0"],
];

const table = {
  d: [
    [(p) => async () => { await p.call(); }, "p"], // d.0: call save
    // d.1: disabled?={ o.Rows.Pending() || o.Form.Pending() || o.Save.Pending() }
    [(rows, form, save) => rows.pending() || form.pending() || save.pending(), "hFp"],
    // d.2: the same through a procedure, a resource and a form left unset
    [(proc, res, form, save) => proc.pending() || res.pending() || form.pending() || save.pending(), "pqFp"],
  ],
  e: reads.map(([kind, , read]) => [(x) => String(read(x)), kind]),
};

test("a zero handle read for its state beside a set one binds, reads false, follows the set one and logs nothing", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const button = h("button", attribute("e", "click", "d.0", ["save"]));
  const one = h("button", attribute("b", "disabled", "d.1", [null, null, "save"]));
  const two = h("button", attribute("b", "disabled", "d.2", [null, null, null, "save"]));
  start(makeDocument(button, one, two), table, { fetch });
  assert.equal(one.getAttribute("disabled"), null);
  assert.equal(two.getAttribute("disabled"), null);
  button.dispatch("click");
  await settle();
  assert.equal(one.getAttribute("disabled"), "", "follows the set procedure");
  assert.equal(two.getAttribute("disabled"), "");
  requests[0].respond(...json(["b", true]));
  await settle();
  assert.equal(one.getAttribute("disabled"), null);
  assert.equal(two.getAttribute("disabled"), null);
  assert.deepEqual(errors, []);
});

test("each state read of each kind of zero handle reads what the server renders, without an error", (t) => {
  const errors = captureErrors(t);
  const texts = reads.map(([, , , shown], i) => h("p", {}, reactive(`e.${i}`, [null], shown)));
  const doc = makeDocument(...texts);
  start(doc, table);
  reads.forEach(([kind, method, , shown], i) => assert.equal(texts[i].textContent, shown, `${kind} ${method}`));
  assert.deepEqual(errors, []);
});

// The acting methods: each throws a message that names the method and the
// zero handle, where the server panics (a call, a refresh, a resource's
// value); a form's reset and cancel do nothing, as on the server.
const acts = {
  h: [["Refresh of a zero ui.Shard", (x) => x.refresh()]],
  p: [
    ["Call of a zero ui.Proc", (x) => x.call(1n)],
    ["Each of a zero ui.Stream", (x) => x.each(() => {})],
  ],
  q: [
    ["Get of a zero ui.Resource", (x) => x.get(1n)],
    ["Get of a zero ui.Resource", (x) => x.fetch(() => {}, 1n)],
    ["Refresh of a zero ui.Resource", (x) => x.refresh()],
  ],
};

const zeroOf = (kind) => {
  const [, [handle]] = resolve("a.0", [null], { table: { a: [[(x) => x, kind]] } });
  return handle;
};

test("acting on a zero handle throws, naming the method and the handle left unset", () => {
  for (const [kind, list] of Object.entries(acts)) {
    for (const [named, act] of list) {
      assert.throws(() => act(zeroOf(kind)), (error) => error.message.includes(named) && error.message.includes("left unset"), named);
    }
  }
});

test("a zero form's reset and cancel do nothing, and its instance is the zero form", () => {
  const form = zeroOf("F");
  assert.equal(form.reset(), undefined);
  assert.equal(form.cancel(), undefined);
  assert.equal(form.at("k").pending(), false);
  assert.deepEqual(form.errors(), {});
  assert.equal(form.outcome(), null);
});

test("a handle of no name is still refused: only null is the zero handle", () => {
  for (const kind of ["h", "p", "q", "F"]) assert.throws(() => resolve("a.0", [""], { table: { a: [[(x) => x, kind]] }, owner: null }), Error, kind);
});
