import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, makeDocument } from "./fakeDom.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const reactive = (ref, payload) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), "x", comment("/ts$")];
const table = { c: [[(a) => a.get(), "s"]], ab12: [[(a) => a.get(), "s"]] };

test("the text marker accepts only references of the form key.index", (t) => {
  const errors = captureErrors(t);
  const bad = ["C.0", "c.0x", "c", ".0", "c.", "c.-1", "c.0.1", "g.0", "c .0"];
  for (const ref of bad) start(makeDocument(reactive(ref, [[0, "t", "x"]])), table);
  start(makeDocument(reactive("ab12.0", [[0, "t", "x"]]), reactive("c.0", [[0, "t", "x"]])), table);
  assert.equal(errors.length, bad.length);
  for (const [, error] of errors) assert.match(error.message, /is not key\.index|no payload/);
});

test("the number 2 and the string \"2:0\" are two identities; a string of another form is refused", (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(reactive("c.0", [[2, "i", "1"]]), reactive("c.0", [["2:0", "t", "a"]]), reactive("c.0", [["2", "t", "b"]]));
  const { signals } = start(doc, table);
  assert.equal(signals.get("2").get(), 1n);
  assert.equal(signals.get('"2:0"').get(), "a");
  assert.equal(signals.has('"2"'), false, "\"2\" is not of the form INSTANCE:n, as on the server");
  assert.equal(errors.length, 1);
});

test("a shard sends the signals of its scope and of the shards nested in it", async () => {
  const { fetch, requests } = fakeFetch();
  const ids = ["1:0", "1.2:0", "1.2.3:4", "10:0", "1", "12:1", "2.1:0", "1.20:0"];
  const doc = makeDocument(
    ...ids.map((id) => reactive("c.0", [[id, "t", id]])),
    reactive("c.0", [[1, "t", "a number identity"]]),
    reactive("c.0", [["1:9", "=", "c.0", [["1:0", "t", "ignored"]]]]), // a computed is never sent
    comment('ts# s 1 [["1:0","t","1:0"]]'),
    comment("/ts#"),
  );
  const { signals } = start(doc, table, { fetch });
  signals.get('"1:0"').set("changed");
  await settle();
  assert.deepEqual(Object.keys(requests[0].body.signals).sort(), ["1.2.3:4", "1.20:0", "1.2:0", "1:0"]);
  assert.deepEqual(requests[0].body.signals["1:0"], ["t", "changed"]);
});

test("a nested shard sends only its own scope", async () => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(
    reactive("c.0", [["1:0", "t", "outer"]]),
    reactive("c.0", [["1.2:0", "t", "inner"]]),
    comment('ts# outer 1 [["1:0","t","outer"]]'),
    comment('ts# inner 1.2 [["1.2:0","t","inner"]]'),
    comment("/ts#"),
    comment("/ts#"),
  );
  const { signals } = start(doc, table, { fetch });
  signals.get('"1.2:0"').set("typed");
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body, { instance: "1.2", args: [["1.2:0", "t", "typed"]], signals: { "1.2:0": ["t", "typed"] } });
});
