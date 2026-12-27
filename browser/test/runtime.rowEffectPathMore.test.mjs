// Further rules of an Effect of a keyed row bound anew (blockRows.js
// bindRow and nameEffects, effectMarker.js): the call found by its scopes
// against one without them, rows paired by their comments after a repeated
// key or a first render that disagrees with the server's, one hand-over per
// Effect, and what ends with a row or a call that is gone.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { drawn, kinds, page, row } from "./rowEffectFake.mjs";
import { after, afterKeyed } from "../expr.js";

// Effects of one component; u and other are told apart from x: u has no
// scopes, other is of another component. a and c are one call in two
// branches.
const [x, y] = [{ note: "x" }, { note: "y" }];
const u = { note: "u", old: true };
const other = { note: "o", refs: "d.4 d.5" };
const a = { note: "a", at: ["i0b0", "c0"] };
const c = { note: "c", at: ["i0b1", "c1"] };

/** turns gives draw: the content at 0, at 1, … */
const turns = (...contents) => (at) => contents[at];

/** show draws the content at and changes n to v in one update. */
const show = async ({ at: shown, n, calls }, at, v) => {
  calls.length = 0;
  shown.set(at);
  n.set(v);
  await settle();
  return [...calls];
};

/** streaming reads app.search as a stream, so that it stays in its call. */
const streaming = (note, { search, v }) => search.each(v, () => {});

/** open answers the streams read so far, and returns which were aborted. */
const open = async (p) => {
  for (const stream of p.streams) stream.respond(200);
  await settle();
  return () => p.streams.map(({ aborted }) => aborted);
};

for (const [when, rendered] of kinds) {
  test(`${when}: a call found by its scopes wins over the Effect without them at its comment, which the one without does not get either`, async (t) => {
    const draw = turns([u, x], [x, u]);
    const p = await drawn(t, rendered, draw);
    assert.deepEqual(await show(p, 1n, 1n), ["x1"]);

    // Whose run it is: the one of x goes on, the one of u stops.
    const ended = [];
    const awaiting = await drawn(t, rendered, draw, {
      then: async (note, { search, v }) => {
        await search.call(v);
        ended.push(note);
      },
    });
    awaiting.n.set(1n);
    await settle();
    awaiting.at.set(1n);
    await settle();
    await awaiting.answer();
    assert.deepEqual([ended, p.errors, awaiting.errors], [["x"], [], []]);
  });

  test(`${when}: an Effect found by its call hands over once: the one at its old comment gets nothing`, async (t) => {
    const p = await drawn(t, rendered, turns([other, x], [x, u]));
    assert.deepEqual(await show(p, 1n, 1n), ["x1"]);
    assert.deepEqual(await show(p, 1n, 2n), ["x2", "u2"]);
    assert.deepEqual(p.errors, []);
  });

  test(`${when}: an Effect taken over by its comment is not taken over again by its call`, async (t) => {
    const p = await drawn(t, rendered, turns([x], [u, x]));
    assert.deepEqual(await show(p, 1n, 1n), ["u1"]);
    assert.deepEqual(await show(p, 1n, 2n), ["u2", "x2"]);
    assert.deepEqual(p.errors, []);
  });

  test(`${when}: once the row's key is unique again, the kept comment tells for that render`, async (t) => {
    const twice = { twice: (at) => at === 1 };
    const stays = await drawn(t, rendered, turns([x], [x], [x]), twice);
    await show(stays, 1n, 0n);
    assert.deepEqual(await show(stays, 2n, 1n), ["x1"], "the same call at its comment goes on");

    const moved = await drawn(t, rendered, turns([x, y], [x, y], [y, x], [x, y]), twice);
    await show(moved, 1n, 0n);
    assert.deepEqual(await show(moved, 2n, 1n), [], "another call at its comment does not");
    assert.deepEqual(await show(moved, 2n, 2n), ["y2", "x2"]);
    assert.deepEqual(await show(moved, 3n, 3n), ["x3", "y3"], "the next binding goes by the calls");
    assert.deepEqual([stays.errors, moved.errors], [[], []]);
  });

  test(`${when}: the stream of a call that a kept row no longer makes is aborted, whoever has its comment now`, async (t) => {
    const p = await drawn(t, rendered, turns([y, x], [x]), { then: streaming });
    p.n.set(1n);
    await settle();
    const aborted = await open(p);
    assert.deepEqual(aborted(), [false, false]);
    p.at.set(1n);
    await settle();
    assert.deepEqual([aborted(), p.errors], [[true, false], []]);
  });
}

// The server's row and the block's first render disagree: nameEffects leaves
// the paths of the row unknown, so that its next binding goes by the kept
// comments, and the one after it by the calls.
for (const [how, server, first, next, then] of [
  ["the render has one Effect more", [a], [a, x], [c], ["$", c]],
  ["the server's row has one Effect more", [a, x], [a], [c], ["$", c]],
  ["the same number of Effects stand in another order", [a, other], [other, a], [c, other], ["$", c, other]],
]) {
  test(`a server's row whose Effects are not the render's, ${how}: the kept comments tell until the row is bound anew`, async (t) => {
    const p = await drawn(t, false, turns(first, next, then), { server });
    const kept = next.map(({ note }) => `${note}1`);
    assert.deepEqual(await show(p, 1n, 1n), kept, "by place");
    assert.deepEqual(await show(p, 2n, 2n), kept.map((call) => call.replace("1", "2")), "by call, though a text comes before them");
    assert.deepEqual(p.errors, []);
  });
}

for (const [when, rendered] of kinds) {
  for (const [name, start] of [
    ["ui.After", (run, fn) => after(run, 1, 2000, fn)],
    ["ui.AfterKeyed", (run, fn) => afterKeyed(run, "clear", 2000, fn)],
  ]) {
    test(`${when}: a pending ${name} carried to the row bound anew is cancelled when that row is removed`, async (t) => {
      const ran = [];
      const then = (p, picks, { run }) => start(run, () => ran.push(`${p.ID}${p.Base}`));
      const { rows, picks, errors } = await page(t, rendered, { then });
      t.mock.timers.enable({ apis: ["setTimeout"] });
      picks.set(1n);
      await settle();
      rows.set([row("a", 3n), row("b", 2n)]);
      await settle();
      rows.set([row("b", 2n)]);
      await settle();
      t.mock.timers.tick(5000);
      assert.deepEqual([ran, errors], [["b2"], []]);
    });
  }

  for (const [how, next, want] of [
    ["runs to its end as its row is bound anew", [row("a", 3n), row("b", 2n)], ["a2", "b2"]],
    ["stops there once its row is gone, bound anew before", [row("b", 2n)], ["b2"]],
  ]) {
    test(`${when}: a function awaiting a resource's read ${how}`, async (t) => {
      const ended = [];
      const then = async (p, picks, { search, run }) => {
        await search.fetch(run, p.ID);
        ended.push(`${p.ID}${p.Base}`);
      };
      const { rows, picks, errors, requests } = await page(t, rendered, { then, resource: true });
      picks.set(1n);
      await settle();
      rows.set([row("a", 3n), row("b", 2n)]);
      await settle();
      rows.set(next);
      await settle();
      assert.deepEqual(requests.map(({ url, body }) => [String(url).includes("/_templstack/resource/"), body]), [[true, [["a"], ["b"]]]]);
      requests[0].respond(200, "application/json", '[["t","x"],["t","x"]]');
      await settle();
      assert.deepEqual([ended, errors], [want, []]);
    });
  }
}
