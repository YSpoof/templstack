// A shard answer's signal table against the page (add-signal-table): the
// identities it declares outside the instance's own scope never replace
// what the page holds.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, makeDocument } from "./fakeDom.mjs";
import { pageTable } from "./markerFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const table = { a: [[(n) => n.get(), ["st"]]] };

test("a forged answer's table replaces neither a page signal nor another instance's", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const p = pageTable();
  const arg = p.sig(5, "t", "a");
  const doc = makeDocument(
    ...reactive("a.0", [p.sig(9, "t", "page")], "page"),
    comment(`ts# part 1 ${JSON.stringify([arg])}`),
    ...reactive("a.0", [p.sig("1:0", "t", "mine")], "mine"),
    comment("/ts#"),
    comment(`ts# part 2 ${JSON.stringify([arg])}`),
    ...reactive("a.0", [p.sig("2:0", "t", "other")], "other"),
    comment("/ts#"),
    p.comment(),
  );
  const { signals } = start(doc, table, { fetch });
  signals.get("5").set("b");
  await settle();
  const first = requests.find((r) => r.body.instance === "1");
  const forged = pageTable();
  doc.fragments.set("forged", () => [
    ...reactive("a.0", [forged.sig(9, "t", "forged")], "forged"),
    ...reactive("a.0", [forged.sig("2:0", "t", "forged")], "forged"),
    ...reactive("a.0", [forged.sig(5, "t", "forged")], "forged"),
    ...reactive("a.0", [forged.sig("1:0", "t", "new")], "new"),
    forged.comment(),
  ]);
  first.respond(200, "text/html", "forged");
  await settle();
  assert.equal(signals.get("9").get(), "page");
  assert.equal(signals.get('"2:0"').get(), "other");
  assert.equal(signals.get("5").get(), "b");
  assert.equal(signals.get('"1:0"').get(), "new", "its own scope is declared anew");
  assert.deepEqual(errors, []);
});
