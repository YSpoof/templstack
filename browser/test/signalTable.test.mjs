// The signal table's reader (signalTable.js) against testdata/signaltable.json,
// which the Go writer and reader test too (internal/render/table_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { parseTable, takeTable, tableEntry, tableForm, releaseTable } from "../signalTable.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { captureErrors } from "./testStart.mjs";

const data = JSON.parse(readFileSync(new URL("../testdata/signaltable.json", import.meta.url), "utf8"));
const { token } = data;

test("accepted tables are read whole", () => {
  for (const c of data.accepted) {
    const { signals, forms, resources, descriptors, outcome, uploads } = parseTable(c.data);
    assert.deepEqual([...signals.values()], c.table.s ?? [], c.name);
    assert.deepEqual(
      [...uploads].flatMap(([form, texts]) => [...texts].map(([field, text]) => [form, field, text])),
      c.table.u ?? [],
      c.name,
    );
    assert.deepEqual([...descriptors.values()], c.table.d ?? [], c.name);
    const o = c.table.o?.[0];
    assert.deepEqual(outcome, o === undefined ? null : { name: o[0], key: o[1], texts: o[2], input: o[3] }, c.name);
    assert.deepEqual(resources, c.table.r ?? [], c.name);
    // An instance's entry [NAME, KEY, ERRORS] is keyed [NAME, KEY].
    const entries = (c.table.f ?? []).map((e) => [e.length === 3 ? JSON.stringify([e[0], e[1]]) : e[0], e.at(-1)]);
    assert.deepEqual([...forms.entries()], entries, c.name);
  }
});

test("accepted tables give the live resources' generations", () => {
  for (const c of data.accepted) assert.deepEqual([...parseTable(c.data).live], c.table.l ?? [], c.name);
});

test("refused tables throw", () => {
  for (const c of data.refused) assert.throws(() => parseTable(c.data), Error, c.name);
});

test("a comment counts as the table only with the render's token", (t) => {
  captureErrors(t);
  for (const c of data.comments) {
    const doc = makeDocument(h("body", {}, h("p", {}, "x"), comment(c.comment)));
    const [state] = takeTable([doc], token);
    assert.equal(state.problem === null, c.read, c.name);
    // The table that counts leaves the document; any other comment stays.
    assert.equal(doc.childNodes[0].childNodes.length, c.read ? 1 : 2, c.name);
  }
});

test("hostile strings come back unchanged", () => {
  for (const c of data.hostile) {
    assert.ok(!/[<>]|--/.test(c.data), `escaped: ${c.data}`);
    const { signals } = parseTable(c.data);
    assert.equal(signals.get("0")[2], c.value);
  }
});

test("hostile strings in a comment do not end it", () => {
  // The fake DOM keeps a comment's text as given: the check is on the text
  // the server writes, which must hold no "-->" or "--!>" and no "<!--".
  for (const c of data.hostile) {
    const text = `<!--ts= ${token} ${c.data}-->`;
    assert.equal(text.indexOf("-->"), text.length - 3);
    assert.ok(!text.slice(4).includes("<!--") && !text.includes("--!>") && !text.slice(0, -3).endsWith("-"));
  }
});

test("the last table with the token counts", () => {
  const doc = makeDocument(
    h("body", {}, comment(`ts= ${token} {"s":[[0,"i","1"]]}`), h("p", {}, comment(`ts= ${token} {"s":[[0,"i","2"]]}`)), comment(`ts= OTHERTOKENOTHERTOKENOTHER {"s":[[0,"i","3"]]}`)),
  );
  const [state] = takeTable([doc], token);
  assert.deepEqual(tableEntry({ signalTable: state }, 0), [0, "i", "2"]);
});

test("no token: no table, and references fail as missing, reported once", (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("body", {}, comment(`ts= ${token} {"s":[[0,"i","1"]]}`)));
  const [state] = takeTable([doc], null);
  const ctx = { signalTable: state };
  assert.throws(() => tableEntry(ctx, 0), /missing/);
  assert.throws(() => tableForm(ctx, "f"), /missing/);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /signal table is missing/);
});

test("a refused table is reported once at reading, and refers to nothing", (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("body", {}, comment(`ts= ${token} {"s":[[0,"i","1"],[0,"i","2"]]}`)));
  const [state] = takeTable([doc], token);
  assert.throws(() => tableEntry({ signalTable: state }, 0), /malformed/);
  assert.throws(() => tableEntry({ signalTable: state }, 0), /malformed/);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /malformed signal table/);
});

test("a released table refers to nothing", () => {
  const doc = makeDocument(h("body", {}, comment(`ts= ${token} {"s":[[0,"i","1"]]}`)));
  const [state] = takeTable([doc], token);
  releaseTable(state);
  assert.equal(state.signals, null);
  assert.throws(() => tableEntry({ signalTable: state }, 0), /released/);
});

test("a shard answer's nodes lose their table, also nested in an unclosed element", () => {
  const nodes = [h("p", {}, "a"), comment(`ts= ${token} {"s":[[0,"i","1"]]}`)];
  const [state, rest] = takeTable(nodes, token);
  assert.equal(rest.length, 1);
  assert.equal(state.problem, null);
  const div = h("div", {}, h("p", {}, "a"), comment(`ts= ${token} {"s":[[0,"i","1"]]}`));
  const [nested, kept] = takeTable([div], token);
  assert.equal(kept.length, 1);
  assert.equal(div.childNodes.length, 1);
  assert.equal(nested.problem, null);
});

test("a shard start's [id] resolves in the table (shards.json resolved)", async () => {
  const { shardArgument } = await import("../shardRequest.js");
  const { signalInfo } = await import("../wire.js");
  const { createOwner } = await import("../reactive.js");
  const { resolved } = JSON.parse(readFileSync(new URL("../testdata/shards.json", import.meta.url), "utf8"));
  for (const c of resolved) {
    // A page with its document, as start makes it: URL state binds there.
    const signals = new Map();
    const page = createOwner(signals);
    const ctx = { signals, page, root: makeDocument(), signalTable: { ...parseTable(c.table), problem: null, reported: false } };
    const want = JSON.parse(c.resolves);
    JSON.parse(c.payload).forEach((entry, i) => {
      if (Array.isArray(want[i]) && want[i].length === 1) {
        assert.throws(() => shardArgument(entry, ctx), /no entry/, c.name);
        return;
      }
      const arg = shardArgument(entry, ctx);
      if (!Array.isArray(want[i])) return assert.deepEqual(arg, { entry: want[i] }, c.name);
      const info = signalInfo.get(arg.signal);
      assert.deepEqual([info.id, info.typeText], want[i].slice(0, 2), c.name);
    });
  }
});

test("a render without a token reads no table, not even one written with an empty token", (t) => {
  captureErrors(t);
  const doc = makeDocument(h("body", {}, comment(`ts=  {"s":[[0,"i","1"]]}`), comment(`ts= {"s":[[0,"i","1"]]}`)));
  const [state] = takeTable([doc], null);
  assert.equal(state.problem, "missing");
  assert.equal(doc.childNodes[0].childNodes.length, 2);
});
