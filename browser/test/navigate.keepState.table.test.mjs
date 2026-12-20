// Member k of the signal table, each State of the page region with the
// keys its seed reads, as the server's reader takes it or refuses it; one
// of no wire type is never kept
// (internal/render/keepmember_test.go holds the same cases); and $.seed,
// a view's mark of the same.
import { test } from "node:test";
import assert from "node:assert/strict";
import { parseTable } from "../signalTable.js";
import { seed } from "../expr.js";
import { registryKey, seedKeys } from "../wire.js";
import { keptSignals } from "../regionState.js";

const tables = [
  [`{"k":[["0:0","i","a1b2c3d4:0",[]],["0:2","t","a1b2c3d4:1",["q"]],["0:3","b","",null]]}`, true],
  [`{"k":[]}`, true],
  [`{"k":[["0:0","i","",[]],["0:0","i","",[]]]}`, false],
  [`{"k":[[0,"i","",[]]]}`, false],
  [`{"k":[["1:0","i","",[]]]}`, false],
  [`{"k":[["0:0","","",[]]]}`, false],
  [`{"k":[["0:0","i",3,[]]]}`, false],
  [`{"k":[["0:0","i","",[1]]]}`, false],
  [`{"k":[["0:0","i",[]]]}`, false],
  [`{"k":{}}`, false],
];

test("member k is read whole, or the table refused", () => {
  for (const [text, ok] of tables) {
    let read = null;
    try {
      read = parseTable(text);
    } catch {
      // refused
    }
    assert.equal(read !== null, ok, text);
  }
  assert.deepEqual(parseTable(tables[0][0]).keep, [
    { id: "0:0", typeText: "i", site: "a1b2c3d4:0", keys: [] },
    { id: "0:2", typeText: "t", site: "a1b2c3d4:1", keys: ["q"] },
    { id: "0:3", typeText: "b", site: "", keys: null },
  ]);
  assert.equal(parseTable(`{"s":[]}`).keep, null);
});

test("$.seed marks a view's State with its seed's keys and its site and returns it", () => {
  const s = {};
  assert.equal(seed(s, ["q"], "a1b2c3d4:0"), s);
  assert.deepEqual(seedKeys.get(s), { keys: ["q"], site: "a1b2c3d4:0" });
  assert.deepEqual(seedKeys.get(seed({}, null)), { keys: null, site: "" });
});

test("a State listed with the type \"?\" (no wire type, or nil) is never kept; the others are", () => {
  const states = [
    { id: "0:0", typeText: "?", site: "a1b2c3d4:0", keys: [] },
    { id: "0:1", typeText: "i", site: "a1b2c3d4:1", keys: [] },
  ];
  const signals = new Map(states.map(({ id }) => [id, { id }]));
  const keep = { states, signals, changed: new Set(["page"]), known: ["page"], page: "/a", noted: new Set(), dev: false };
  assert.deepEqual([...keptSignals(keep, states).keys()], [registryKey("0:1")]);
});
