// A keyed binding finds its row by key. Every binding of a list reads on
// each change of it, and a render writes one b.bindAt per row and field: a
// scan of the list per read is quadratic in the rows, which are the
// application's data (a list a visitor can grow). The rows are looked up
// in one index per list instead; the first row of a key wins, as before.
import { test } from "node:test";
import assert from "node:assert/strict";
import { keyedTarget } from "../keyedModel.js";
import { createOwner, signal } from "../reactive.js";
import { signalInfo } from "../wire.js";
import { parseValueType } from "../wireValues.js";
import { renderContext } from "../blockRender.js";
import "../blockMarkers.js";

const typeText = "[{Key:i,Note:t}]";

/** counted returns n rows whose Key counts its reads in reads.n. */
const counted = (n, reads) =>
  Object.freeze(
    Array.from({ length: n }, (_, i) =>
      Object.freeze(
        Object.defineProperty({ Note: `n${i}` }, "Key", {
          enumerable: true,
          get() {
            reads.n++;
            return BigInt(i);
          },
        }),
      ),
    ),
  );

const listSignal = (list) => {
  const s = signal(list);
  signalInfo.set(s, { id: null, type: parseValueType(typeText), typeText, initial: [] });
  return s;
};

test("n bindings of n rows read each row's key a bounded number of times", () => {
  const n = 2000;
  const reads = { n: 0 };
  const rows = listSignal(counted(n, reads));
  const ctx = { owner: createOwner(new Map()), dev: false };
  const views = Array.from({ length: n }, (_, i) => keyedTarget([rows, String(i), "Note"], ctx));
  for (const [i, { s, pick }] of views.entries()) {
    assert.equal(s.get(), `n${i}`);
    assert.equal(s.value(), `n${i}`);
    assert.equal(pick(rows.value()), `n${i}`);
  }
  assert.ok(reads.n <= 4 * n, `${reads.n} reads of Key for ${n} rows`);
  // A write replaces one row; the new list is indexed once.
  reads.n = 0;
  views[n - 1].s.set("changed");
  for (const [i, { s }] of views.entries()) assert.equal(s.get(), i === n - 1 ? "changed" : `n${i}`);
  assert.ok(reads.n <= 4 * n, `${reads.n} reads of Key after a write`);
  ctx.owner.dispose();
});

test("a render writes n rows' bindings with a bounded number of key reads", () => {
  const n = 2000;
  const reads = { n: 0 };
  const rows = listSignal(counted(n, reads));
  const b = renderContext({ table: {}, token: "T", signals: new Map() }, null);
  let o = "";
  for (let i = 0; i < n; i++) o += b.bindAt("field", rows, BigInt(i), "Note", "");
  assert.ok(o.includes(' value="n1999"'));
  assert.ok(reads.n <= 4 * n, `${reads.n} reads of Key for ${n} rows`);
});

test("the first row of a repeated key is the binding's, and a key no row has gives the zero value", () => {
  const list = Object.freeze([Object.freeze({ Key: 1n, Note: "first" }), Object.freeze({ Key: 1n, Note: "second" })]);
  const rows = listSignal(list);
  const ctx = { owner: createOwner(new Map()), dev: false };
  const { s } = keyedTarget([rows, "1", "Note"], ctx);
  assert.equal(s.get(), "first");
  s.set("edited");
  assert.deepEqual(rows.value(), [{ Key: 1n, Note: "edited" }, { Key: 1n, Note: "second" }]);
  assert.equal(keyedTarget([rows, "7", "Note"], ctx).s.get(), "");
  ctx.owner.dispose();
});
