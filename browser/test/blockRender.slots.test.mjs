// The State calls of a block's body keep their signals across renders by
// slot: the path of the call (the key of each row, the index of each
// branch) and its ordinal there (blockRender.js blockState). A row's key is
// data: whatever it holds, two calls at different paths are different
// slots, so one row never takes another's state.
import { test } from "node:test";
import assert from "node:assert/strict";
import { blockState } from "../blockRender.js";

test("a key that holds the path's separator does not share another row's state", () => {
  const slots = blockState({ signals: new Map() });
  slots.begin(null);
  // Row "a", whose branch b0 holds a State.
  slots.enter("ra");
  slots.enter("b0");
  const nested = slots.state("t", "nested");
  slots.leave();
  slots.leave();
  // A row whose key is "a", the separator, "b0": its own State.
  slots.enter("ra\u0000b0");
  const own = slots.state("t", "own");
  slots.leave();
  slots.end();
  assert.notEqual(nested, own);
  assert.equal(own.value(), "own");
  // The next render finds each again.
  slots.begin(null);
  slots.enter("ra\u0000b0");
  assert.equal(slots.state("t", "x"), own);
  slots.leave();
  slots.enter("ra");
  slots.enter("b0");
  assert.equal(slots.state("t", "x"), nested);
  slots.end();
});

test("a key that looks like an ordinal is no other slot", () => {
  const slots = blockState({ signals: new Map() });
  slots.begin(null);
  slots.enter("ra");
  slots.state("t", "0");
  const second = slots.state("t", "1");
  slots.leave();
  slots.enter("ra#1");
  const other = slots.state("t", "other");
  slots.leave();
  slots.end();
  assert.notEqual(second, other);
});
