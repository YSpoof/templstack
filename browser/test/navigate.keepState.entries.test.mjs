// A value moves only from a State to itself (regionState.js keptSignals):
// the old and the new list of the region's States are walked together up
// to the first position where they disagree in identity, site, type or
// keepable-ness (or the old list ends); before it each keepable State
// whose keys did not change is kept; at and after it nothing is. An
// unknown State never gives its value to a keepable one, nor takes one.
import { test } from "node:test";
import assert from "node:assert/strict";
import { keptSignals } from "../regionState.js";

/** keepOf is what noteKeep returns for the old list states. */
const keepOf = (states, dev = false) => ({ states, signals: new Map(states.map(({ id }) => [id, { id }])), changed: new Set(["id"]), known: ["id", "q"], page: "/doc", noted: new Set(), dev });

/** kept returns the registry keys keptSignals keeps, as identities. */
const kept = (keep, states) => [...keptSignals(keep, states).keys()].map((key) => JSON.parse(key));

test("a note under a condition before a search does not give its value to the search after a render key's change", () => {
  // ?id=1, a note: [note (under an if), search (top level)]
  const note = [
    { id: "0:1", typeText: "t", site: "a1b2c3d4:0", keys: null },
    { id: "0:2", typeText: "t", site: "a1b2c3d4:1", keys: [] },
  ];
  // ?id=2, a list: [search (top level), sel (under an if)]
  const list = [
    { id: "0:1", typeText: "t", site: "a1b2c3d4:1", keys: [] },
    { id: "0:2", typeText: "t", site: "a1b2c3d4:2", keys: null },
  ];
  assert.deepEqual(kept(keepOf(note), list), [], "the search starts again; the note's text lands nowhere");
  assert.deepEqual(kept(keepOf(list), note), [], "the search's text does not land in the note");
});

test("two instances of one component after a condition: nothing after the first difference is kept", () => {
  const pinned = [
    { id: "0:1", typeText: "b", site: "c0111ab1:0", keys: null },
    { id: "0:2", typeText: "b", site: "c0111ab1:0", keys: [] },
    { id: "0:3", typeText: "b", site: "c0111ab1:0", keys: [] },
  ];
  const plain = [
    { id: "0:1", typeText: "b", site: "c0111ab1:0", keys: [] },
    { id: "0:2", typeText: "b", site: "c0111ab1:0", keys: [] },
  ];
  assert.deepEqual(kept(keepOf(pinned), plain), [], "History does not take Details' value");
  assert.deepEqual(kept(keepOf(plain), pinned), []);
  assert.deepEqual(kept(keepOf(plain), plain), ["0:1", "0:2"], "the same list: both kept");
});

test("before the first difference each keepable State is judged by its keys; at and after it nothing is kept", () => {
  const old = [
    { id: "0:0", typeText: "i", site: "a1b2c3d4:0", keys: [] },
    { id: "0:1", typeText: "b", site: "a1b2c3d4:3", keys: null },
    { id: "0:2", typeText: "t", site: "a1b2c3d4:1", keys: ["q"] },
    { id: "0:3", typeText: "t", site: "a1b2c3d4:5", keys: [] },
    { id: "0:4", typeText: "i", site: "a1b2c3d4:7", keys: [] },
  ];
  const now = old.map((s, i) => (i === 3 ? { ...s, site: "a1b2c3d4:6" } : s)); // another State at 0:3
  assert.deepEqual(kept(keepOf(old), now), ["0:0", "0:2"], "the unknown one on both sides starts again and the walk goes on");
  assert.deepEqual(kept(keepOf(old), now.map((s, i) => (i === 2 ? { ...s, keys: ["id"] } : s))), ["0:0"], "a seed that reads a changed key starts again");
  assert.deepEqual(kept(keepOf(old), now.map((s, i) => (i === 0 ? { ...s, typeText: "t" } : s))), [], "another type at the first position: nothing kept");
  assert.deepEqual(kept(keepOf(old), old.slice(0, 3)), ["0:0", "0:2"], "a shorter list that agrees: its States kept");
  assert.deepEqual(kept(keepOf(old.slice(0, 3)), old), ["0:0", "0:2"], "a longer one: those after the old list's end start again");
});

test("development says once per page which State was the first to differ", () => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  try {
    const old = [
      { id: "0:1", typeText: "t", site: "a1b2c3d4:0", keys: null },
      { id: "0:2", typeText: "t", site: "a1b2c3d4:1", keys: [] },
    ];
    const now = [
      { id: "0:1", typeText: "t", site: "a1b2c3d4:1", keys: [] },
      { id: "0:2", typeText: "t", site: "a1b2c3d4:2", keys: null },
    ];
    const keep = keepOf(old, true);
    keptSignals(keep, now);
    keptSignals(keep, now);
    keptSignals(keepOf(now, true), now);
    assert.equal(errors.length, 1, errors.join("\n"));
    assert.match(errors[0], /the State 0:1 of the page \/doc is the first that differs/);
  } finally {
    console.error = original;
  }
});
