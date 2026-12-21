// The shards and resources a procedure or form declares with ui.Refreshes, as the
// payload entry and the form marker carry them (add-single-flight). The
// server's side is ui/refreshes_test.go and rx/ref/formrefreshes_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { procedureEntry, timeLimit } from "../policy.js";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument } from "./fakeDom.mjs";

const shared = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));

// Scenarios "Procedure entry" and "Malformed entries in the browser".
test("a procedure entry with declared shards is the shared table's", () => {
  assert.ok(shared.singleFlight.entries.length >= 8);
  for (const { value, valid } of shared.singleFlight.entries) {
    if (valid) assert.deepEqual(procedureEntry(value), { name: value[0], policy: value[1], restart: false, shards: value[2], resources: value[3] ?? [], limit: timeLimit }, JSON.stringify(value));
    else assert.throws(() => procedureEntry(value), /procedure expected/, JSON.stringify(value));
  }
  assert.deepEqual(procedureEntry("todos.add"), { name: "todos.add", policy: "overlap", restart: false, shards: [], resources: [], limit: timeLimit });
  assert.deepEqual(procedureEntry(["todos.add", "drop"]), { name: "todos.add", policy: "drop", restart: false, shards: [], resources: [], limit: timeLimit });
  assert.deepEqual(procedureEntry(["feed", "latest", "restart"]), { name: "feed", policy: "latest", restart: true, shards: [], resources: [], limit: timeLimit });
});

// Scenario "Form marker": the six-element marker binds; a malformed one is
// skipped.
test("a form marker with declared shards is checked", (t) => {
  const errors = captureErrors(t);
  const bind = (marker) => start(makeDocument(h("html", {}, h("body", {}, h("form", { method: "post", "data-ts-form": marker })))), {});
  const good = [
    '["items.add",0,"",[],[],["items.list"]]',
    '["items.add",0,"k",[],["Password"],["items.list","items.count"]]',
    '["items.add",9,"",[],[],["items.list"]]',
    '["items.add",0,"",[],[],[],["items.posts"]]',
    '["items.add",0,"k",[],[],["items.list"],["items.posts","items.count"]]',
  ];
  for (const marker of good) bind(marker);
  assert.deepEqual(errors, []);
  const malformed = [
    '["items.add",0,"",[],[],[]]',
    '["items.add",0,"",[],[],["items.list","items.list"]]',
    '["items.add",0,"",[],[],[""]]',
    '["items.add",0,"",[],[],"items.list"]',
    '["items.add",0,"",[],null,["items.list"]]',
    '["items.add",0,"",[],[],["../x"]]',
    '["items.add",0,"",[],[],[],[]]',
    '["items.add",0,"",[],[],["items.list"],[]]',
    '["items.add",0,"",[],[],[],["items.posts","items.posts"]]',
    '["items.add",0,"",[],[],[],"items.posts"]',
    '["items.add",0,"",[],[],[],["items.posts"],[]]',
  ];
  for (const marker of malformed) bind(marker);
  assert.equal(errors.length, malformed.length);
  assert.ok(errors.every(([text]) => text === "templstack: binding data-ts-form skipped"));
});
