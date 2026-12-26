// An Effect in a row of a block's list (blockRows.js): a row whose captures
// changed is bound anew, its Effect too. A change of a signal the Effect
// reads, made in the same update, still reaches its function once, with the
// new captures (effectMarker.js); a change of the row's data alone does not.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { computed, liveEffects, signal } from "../reactive.js";
import { peek } from "../expr.js";

const rowType = "{Base:i,ID:t}";
const row = (ID, Base) => ({ Base, ID });
/** data is the row p as a marker carries it. */
const data = (p) => ({ Base: String(p.Base), ID: p.ID });

/** sum is the value the rows' Effects watch, unless a test gives another. */
const sum = (p, picks) => p.Base + picks.get();

/**
 * table is the page's table; its Effects add ROW:VALUE to calls, then give
 * then(p, picks). With beside, each row has a second Effect, which watches
 * beside(p) and adds ROW+:VALUE.
 */
const table = (calls, watched, then, beside) => ({
  a: [
    // a.0: keyed rows, each with a State shown, an Effect that sets it to
    // Base + picks, and radio buttons bound to it.
    [
      (rows, picks) => (b) => {
        let o = b.list();
        for (const p of rows.get()) {
          b.row(o.length, p.ID);
          const shown = b.state("t", "2");
          o += `<li data-templstack-key="${b.esc(p.ID)}">${b.effect("a.1", "a.2", [p, picks], [p, picks, shown])}${beside === null ? "" : b.effect("a.4", "a.5", [p], [p])}`;
          for (const v of ["1", "2", "3", "4"]) o += `<input type="radio" name="${b.esc(p.ID)}"${b.bind("group", shown, v, "")}>`;
          o += `${b.text("a.3", [shown])}</li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      [`s[${rowType}]`, "si"],
    ],
    [watched, [rowType, "si"]],
    [
      (p, picks, shown) => (v) => {
        calls.push(`${p.ID}${p.Base}:${v}`);
        shown.set(String(v));
        return then(p, picks);
      },
      [rowType, "si", "st"],
    ],
    [(shown) => shown.get(), ["st"]],
    [beside, [rowType]],
    [(p) => (v) => calls.push(`${p.ID}${p.Base}+:${v}`), [rowType]],
  ],
});

/**
 * page is a page with the rows a and b, both of Base 2, and picks 0, whose
 * State starts at 2. With rendered, the block has rendered every row once in
 * the browser, so that the rows' Effects are younger than the block's.
 */
const page = async (t, rendered, { watched = sum, then = () => {}, beside = null } = {}) => {
  const errors = captureErrors(t);
  const calls = [];
  const rows = [row("a", 2n), row("b", 2n)];
  const json = [1, `[${rowType}]`, rows.map(data)];
  const picks = [2, "i", "0"];
  const nodes = rows.map((p, i) => {
    const shown = [3 + i, "t", "2"];
    const radios = ["1", "2", "3", "4"].map((v) => h("input", { type: "radio", name: p.ID, value: v, ...(v === "2" ? { checked: "" } : {}), "data-ts-model": JSON.stringify([shown, v]) }));
    return h("li", { "data-templstack-key": p.ID }, comment(`ts! a.1 a.2 ${JSON.stringify([[data(p), picks], [data(p), picks, shown]])}`), ...(beside === null ? [] : [comment(`ts! a.4 a.5 ${JSON.stringify([[data(p)], [data(p)]])}`)]), ...radios, comment(`ts$ a.3 ${JSON.stringify([shown])}`), "2", comment("/ts$"));
  });
  const list = h("ul", {}, comment(`ts% a.0 ${JSON.stringify([json, picks])}`), comment(`ts%r ${testToken} `), ...nodes, comment(`/ts%r ${testToken}`), comment("/ts% [3,4]"));
  const doc = makeDocument(h("html", {}, h("body", {}, list)));
  parsing(doc);
  const owner = start(doc, table(calls, watched, then, beside));
  const signals = { rows: owner.signals.get("1"), picks: owner.signals.get("2") };
  if (rendered) {
    signals.rows.set([row("a", 1n), row("b", 1n)]);
    await settle();
    signals.rows.set(rows);
    await settle();
  }
  assert.deepEqual(errors, []);
  assert.deepEqual(calls, []);
  /** shown is what each row shows: its text, and the value of its checked button. */
  const shown = () => list.querySelectorAll("li").map((li) => `${li.textContent}/${li.querySelectorAll("input").filter((el) => el.checked).map((el) => el.value)}`);
  assert.deepEqual(shown(), ["2/2", "2/2"]);
  return { ...signals, owner, calls, errors, shown };
};

for (const [when, rendered] of [["bound from the server's markup", false], ["bound from the block's render", true]]) {
  test(`${when}: a change of the row's data alone calls nothing, and its State stays`, async (t) => {
    const { rows, calls, errors, shown } = await page(t, rendered);
    rows.set([row("a", 1n), row("b", 2n)]);
    await settle();
    assert.deepEqual(calls, []);
    assert.deepEqual(shown(), ["2/2", "2/2"]);
    assert.deepEqual(errors, []);
  });

  test(`${when}: a signal the Effect reads, changed with the row's data, calls it once with the new row`, async (t) => {
    const { rows, picks, calls, errors, shown } = await page(t, rendered);
    rows.set([row("a", 3n), row("b", 2n)]);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls.toSorted(), ["a3:4", "b2:3"]);
    assert.deepEqual(shown(), ["4/4", "3/3"]);
    // Handled: the row's data alone calls nothing again.
    rows.set([row("a", 1n), row("b", 2n)]);
    await settle();
    assert.equal(calls.length, 2);
    // And the Effect goes on as any other.
    picks.set(2n);
    await settle();
    assert.deepEqual(calls.slice(2).toSorted(), ["a1:3", "b2:4"]);
    assert.deepEqual(shown(), ["3/3", "4/4"]);
    assert.deepEqual(errors, []);
  });

  test(`${when}: a change the old row's value does not show reaches the new row`, async (t) => {
    const { rows, picks, calls } = await page(t, rendered, { watched: (p, picks) => (picks.get() === 1n && p.Base === 3n ? 4n : 2n) });
    rows.set([row("a", 3n), row("b", 2n)]);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls, ["a3:4"]);
  });

  // What a handler's save.Call() changes: a source the Effect reads through
  // an object without a get, as save.Pending() and f.Error() are.
  for (const [source, read] of [["a state", (n) => n], ["a derived state", (n) => computed(() => n.get())]]) {
    test(`${when}: ${source} read through an object, changed with the row's data, calls it once with the new row`, async (t) => {
      const under = signal(false);
      const state = read(under);
      const save = { pending: () => state.get() };
      const { rows, calls, errors } = await page(t, rendered, { watched: (p) => p.Base + (save.pending() ? 1n : 0n) });
      under.set(true);
      rows.set([row("a", 3n), row("b", 2n)]);
      await settle();
      assert.deepEqual(calls.toSorted(), ["a3:4", "b2:3"]);
      rows.set([row("a", 1n), row("b", 2n)]);
      await settle();
      assert.equal(calls.length, 2);
      assert.deepEqual(errors, []);
    });
  }

  test(`${when}: a signal only peeked at, changed with the row's data, calls nothing`, async (t) => {
    const m = signal(0n);
    const { rows, picks, calls } = await page(t, rendered, { watched: (p, picks) => p.Base + picks.get() + peek(m) });
    m.set(1n);
    rows.set([row("a", 3n), row("b", 2n)]);
    await settle();
    assert.deepEqual(calls, []);
    // Nor a captured one.
    const own = await page(t, rendered, { watched: (p, picks) => p.Base + peek(picks) });
    own.picks.set(1n);
    own.rows.set([row("a", 3n), row("b", 2n)]);
    await settle();
    assert.deepEqual(own.calls, []);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls, ["a3:5", "b2:4"]);
  });

  test(`${when}: a value that stays nil calls nothing`, async (t) => {
    const { rows, picks, calls } = await page(t, rendered, { watched: (p, picks) => (picks.get() > 5n ? p.Base : null) });
    rows.set([row("a", 3n), row("b", 2n)]);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls, []);
  });

  test(`${when}: two Effects in a row are told apart`, async (t) => {
    const other = signal(0n);
    const { rows, picks, calls } = await page(t, rendered, { beside: (p) => p.Base + other.get() });
    rows.set([row("a", 3n), row("b", 2n)]);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls.toSorted(), ["a3:4", "b2:3"]);
    rows.set([row("a", 1n), row("b", 2n)]);
    other.set(7n);
    await settle();
    assert.deepEqual(calls.slice(2).toSorted(), ["a1+:8", "b2+:9"]);
  });

  for (const [together, apart] of [["with", false], ["before", true]]) {
    test(`${when}: a row changed ${together} its signal during an awaited call waits for that call`, async (t) => {
      const gates = [];
      const active = new Map();
      let most = 0;
      const then = async (p) => {
        active.set(p.ID, (active.get(p.ID) ?? 0) + 1);
        most = Math.max(most, active.get(p.ID));
        const { promise, resolve } = Promise.withResolvers();
        gates.push(resolve);
        await promise;
        active.set(p.ID, active.get(p.ID) - 1);
      };
      const release = async () => {
        for (const open of gates.splice(0)) open();
        await settle();
      };
      const { rows, picks, calls, errors } = await page(t, rendered, { then });
      picks.set(1n);
      await settle();
      assert.deepEqual(calls, ["a2:3", "b2:3"]);
      rows.set([row("a", 3n), row("b", 2n)]);
      if (apart) await settle();
      picks.set(2n);
      await settle();
      // Bound anew once more, still during the first call.
      rows.set([row("a", 4n), row("b", 2n)]);
      await settle();
      assert.equal(calls.length, 2, "the first call is still under way");
      await release();
      assert.deepEqual(calls.slice(2).toSorted(), ["a4:6", "b2:4"]);
      await release();
      assert.equal(calls.length, 4);
      assert.equal(most, 1);
      assert.deepEqual(errors, []);
    });
  }

  test(`${when}: an Effect that keeps changing its signal and its row is slowed`, async (t) => {
    let list = null;
    const again = (p, picks) => {
      if (p.ID !== "a") return;
      picks.set(picks.get() + 1n);
      list.set([row("a", p.Base + 1n), row("b", 2n)]);
    };
    const { rows, picks, owner, calls, errors } = await page(t, rendered, { then: again });
    list = rows;
    picks.set(1n);
    await settle();
    const count = calls.length;
    assert.ok(count > 2 && count < 300, `${count} calls`);
    await settle();
    assert.equal(calls.length, count, "the next call waits");
    assert.ok(errors.some(([message]) => message.includes("slowed to one run per second")));
    owner.dispose();
  });

  test(`${when}: a change that the new row's value does not show calls nothing`, async (t) => {
    const { rows, picks, calls } = await page(t, rendered);
    rows.set([row("a", 1n), row("b", 2n)]);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls, ["b2:3"]);
  });

  test(`${when}: a signal the Effect reads, changed alone, calls it once`, async (t) => {
    const { picks, calls, shown } = await page(t, rendered);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls, ["a2:3", "b2:3"]);
    assert.deepEqual(shown(), ["3/3", "3/3"]);
  });

  test(`${when}: a row removed as the signal changes calls nothing and leaves nothing`, async (t) => {
    const { rows, picks, owner, calls, errors, shown } = await page(t, rendered);
    const before = liveEffects();
    rows.set([row("b", 2n)]);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls, ["b2:3"]);
    assert.deepEqual(shown(), ["3/3"]);
    const one = before - liveEffects(); // the bindings of the row removed
    assert.ok(one > 0);
    // The row back under its key is a new one: nothing is owed to it.
    rows.set([row("a", 2n), row("b", 2n)]);
    await settle();
    assert.deepEqual(calls, ["b2:3"]);
    assert.equal(liveEffects(), before);
    owner.dispose();
    assert.deepEqual(errors, []);
  });

  test(`${when}: a kept row's Effect runs once as another row changes`, async (t) => {
    const { rows, picks, calls } = await page(t, rendered);
    rows.set([row("a", 3n), row("b", 2n)]);
    picks.set(1n);
    await settle();
    assert.deepEqual(calls.filter((call) => call.startsWith("b")), ["b2:3"]);
  });
}
