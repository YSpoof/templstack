// Which Effect of a keyed row goes on for which when the row is bound anew
// (blockRows.js bindRow): the one the same call of the template made in the
// row's last binding, by the scopes around the call, whatever stands before
// it in the document. Where they are not known, or shared, the kept comment
// tells.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { drawn, kinds } from "./rowEffectFake.mjs";
import { after } from "../expr.js";

const [x, y] = [{ note: "x" }, { note: "y" }];
const other = { note: "o", refs: "d.4 d.5" };
/** el is an element, keyed when key is given. */
const el = (name, holds = [], key = undefined) => ({ el: name, holds, key });
const b = (...holds) => el("b", holds);

/** turns gives draw: the content at 0, at 1, … */
const turns = (...contents) => (at) => contents[at];

/**
 * goes draws before, then next, and asserts, for each Effect of next, by its
 * note, whether it goes on. on are those that do: called once, with the new
 * value, when n changes in the update that draws next; running to the end of
 * the call they await as it is drawn; their timer fires; their stream goes
 * on and holds back the next call. The others of before stop, and the others
 * of next start anew: called for the next change alone. from names, for one
 * that goes on, the Effect of before whose run it is, when another's.
 */
const goes = async (t, rendered, before, next, on, { from = {}, ...options } = {}) => {
  const runs = on.map((note) => from[note] ?? note);
  const notes = (items) => items.flatMap((item) => (item.note !== undefined ? [item.note] : notes(item.holds ?? [])));
  const all = (v) => notes(next).map((note) => `${note}${v}`);
  const open = (then) => drawn(t, rendered, turns(before, next), { ...options, then });

  const changed = await open();
  changed.at.set(1n);
  changed.n.set(1n);
  await settle();
  assert.deepEqual(changed.calls, notes(next).filter((note) => on.includes(note)).map((note) => `${note}1`), "the change is handed over");
  changed.calls.length = 0;
  changed.n.set(2n);
  await settle();
  assert.deepEqual(changed.calls, all(2), "each goes on as any other");

  const ended = [];
  const awaiting = await open(async (note, { search, v }) => {
    await search.call(v);
    ended.push(note);
  });
  awaiting.n.set(1n);
  await settle();
  const { length } = awaiting.calls;
  awaiting.at.set(1n);
  await settle();
  await awaiting.answer();
  assert.deepEqual([ended, awaiting.calls.length], [runs, length], "the awaited call ends, and nothing is called again");

  const ran = [];
  const timed = await open((note, { run }) => after(run, 1, 2000, () => ran.push(note)));
  t.mock.timers.enable({ apis: ["setTimeout"] });
  timed.n.set(1n);
  await settle();
  timed.at.set(1n);
  await settle();
  t.mock.timers.tick(5000);
  t.mock.timers.reset();
  assert.deepEqual(ran, runs, "the timer fires");

  const reading = await open((note, { search, v }) => search.each(v, () => {}));
  reading.n.set(1n);
  await settle();
  for (const stream of reading.streams) stream.respond(200);
  await settle();
  reading.at.set(1n);
  await settle();
  assert.deepEqual(reading.streams.map(({ aborted }) => aborted), notes(before).map((note) => !runs.includes(note)), "the stream goes on");
  reading.calls.length = 0;
  reading.n.set(2n);
  await settle();
  assert.deepEqual(reading.calls, notes(next).filter((note) => !on.includes(note)).map((note) => `${note}2`), "an open stream holds back its own Effect alone");
  assert.deepEqual([changed, awaiting, timed, reading].flatMap(({ errors }) => errors), []);
};

// The Effects of the calls in the branches of an if and an else.
const a = { note: "a", at: ["i0b0", "c0"] };
const c = { note: "c", at: ["i0b1", "c1"] };
const span = el("span");

for (const [when, rendered] of kinds) {
  for (const [how, before, next, on] of [
    ["A1 a text comes before an Effect", [x], ["$", x], ["x"]],
    ["A1 a text before an Effect goes", ["$", x], [x], ["x"]],
    ["A1 a text comes before an element with an Effect", [b(x)], ["$", b(x)], ["x"]],
    ["A3 a text comes before two calls", [x, y], ["$", x, y], ["x", "y"]],
    ["A3 a text before two calls goes", ["$", x, y], [x, y], ["x", "y"]],
    ["A3 a text comes before two components", [x, other], ["$", x, other], ["x", "o"]],
    ["A4 a branch gives way to one with the same component", [a], [c], []],
    ["A5 a branch with a text gives way to one with the same component", ["$", a], [c], []],
    ["A5 a branch gives way to one with a text and the same component", [c], ["$", a], []],
    ["A6 a call comes before another of its component", [y], [x, y], ["y"]],
    ["A6 a call before another of its component goes", [x, y], [y], ["y"]],
    ["A7 a call goes as another comes behind an element", [x, span, "text"], [span, "text", y], []],
    ["A7 a call in an element goes as another comes behind one", [b(x), span, "text"], [span, "text", b(y)], []],
    ["A7 a call goes as another comes behind a text", [x, "$"], ["$", y], []],
    ["A7 a call goes as another comes with only text between", [x, "text"], ["text", y], []],
    ["A8 wrapped calls change order", [b(x), "$", b(y)], ["$", b(y), b(x)], ["x", "y"]],
    ["A8 bare calls change order", [x, y], [y, x], ["x", "y"]],
    ["two elements come before two calls", [x, y], [el("i"), b(), x, y], ["x", "y"]],
    ["an Effect moves into another element", [b(x)], [el("i", [x])], ["x"]],
    ["B nothing comes or goes", [x, "text"], [x, "more"], ["x"]],
    ["B calls in keyed elements change order", [el("p", [x], "x"), el("p", [y], "y")], [el("p", [y], "y"), el("p", [x], "x")], ["x", "y"]],
  ]) {
    test(`${when}: ${how}: ${on.length === 0 ? "none goes on" : `${on.join(" and ")} on for itself`}`, (t) => goes(t, rendered, before, next, on));
  }

  for (const [how, before, next] of [
    ["A3 a text comes before them", [x, y], ["$", x, y]],
    ["A3 a text before them goes", ["$", x, y], [x, y]],
    ["A8 they change order", [x, y], [y, x]],
    ["A8 they change order in their elements", [b(x), "$", b(y)], ["$", b(y), b(x)]],
  ]) {
    test(`${when}: two calls of a component, one reading a stream: ${how}: the stream holds back that one alone`, async (t) => {
      for (const { note } of [x, y]) {
        const p = await drawn(t, rendered, turns(before, next), { then: (name, { search, v }) => (name === note ? search.each(v, () => {}) : undefined) });
        p.n.set(1n);
        await settle();
        p.calls.length = 0;
        p.at.set(1n);
        p.n.set(2n);
        await settle();
        assert.deepEqual([p.calls, p.streams.map(({ aborted }) => aborted), p.errors], [[note === "x" ? "y2" : "x2"], [false], []]);
      }
    });
  }

  test(`${when}: a branch gives way to one with the same markup and captures: its Effect stops, the other's starts anew`, async (t) => {
    const [open, closed] = ["i0b0", "i0b1"].map((branch) => ({ note: "a", at: [branch, "c0"] }));
    await goes(t, rendered, [open], [closed], [], { still: true });
  });

  test(`${when}: Effects that share their scopes and references are told apart by the kept comments`, async (t) => {
    const [first, second] = ["x", "y"].map((note) => ({ note, at: ["c0"] }));
    await goes(t, rendered, [first, second], [el("i"), first, second], ["x", "y"]);
    await goes(t, rendered, [first, second], ["$", first, second], []);
    await goes(t, rendered, [first, second], [second], ["y"], { from: { y: "x" } });
    await goes(t, rendered, [second], [first, second], ["x"], { from: { x: "y" } });
  });

  test(`${when}: an Effect that shares its scopes takes nothing from another call, whose comment it has now`, async (t) => {
    const [first, second] = ["x", "y"].map((note) => ({ note, at: ["c0"] }));
    await goes(t, rendered, [a], [first, second, a], ["a"]);
  });

  test(`${when}: a render of the whole block tells the calls by their scopes too`, async (t) => {
    await goes(t, rendered, [y], ["$", x, y], ["y"], { whole: (at) => at === 1 });
  });

  test(`${when}: B an Effect that was away for a render starts anew`, async (t) => {
    const p = await drawn(t, rendered, turns([x], ["$"]));
    p.at.set(1n);
    await settle();
    p.at.set(0n);
    p.n.set(1n);
    await settle();
    assert.deepEqual(p.calls, []);
    p.n.set(2n);
    await settle();
    assert.deepEqual([p.calls, p.errors], [["x2"], []]);
  });

  for (const old of [false, true]) {
    test(`${when}: B an Effect whose signal changed as it left starts anew when it comes back${old ? ", also without a path" : ""}`, async (t) => {
      const p = await drawn(t, rendered, turns([x], ["$"]), { old });
      p.at.set(1n);
      p.n.set(1n);
      await settle();
      p.at.set(0n);
      await settle();
      assert.deepEqual(p.calls, []);
      p.n.set(2n);
      await settle();
      assert.deepEqual([p.calls, p.errors], [["x2"], []]);
    });
  }

  test(`${when}: B an Effect that left during its awaited call is not held back by it when it comes back`, async (t) => {
    const ended = [];
    const then = async (note, { search, v }) => {
      await search.call(v);
      ended.push(v);
    };
    const p = await drawn(t, rendered, turns([x], ["$"]), { then });
    p.n.set(1n);
    await settle();
    for (const at of [1n, 0n]) {
      p.at.set(at);
      await settle();
    }
    p.n.set(2n);
    await settle();
    assert.deepEqual(p.calls, ["x1", "x2"]);
    await p.answer();
    assert.deepEqual([ended, p.errors], [["x2"], []]);
  });

  test(`${when}: an Effect that left goes on for none once the row's key repeats`, async (t) => {
    const p = await drawn(t, rendered, turns([x], ["$"], [x]), { twice: (at) => at === 2 });
    p.at.set(1n);
    p.n.set(1n);
    await settle();
    p.at.set(2n);
    await settle();
    assert.deepEqual([p.calls, p.errors], [[], []]);
  });

  // The loop's own key is not one the generator finds (for … { if … { <li
  // key> } }), so its scope is the row's index: "#0" (blockRender.js enter).
  /** inner is an element of a loop named by its index, keyed when key is given. */
  const inner = (note, i, key) => el("i", [{ note, at: ["l1", `#${i}`, "i0b0", "c2"] }], key);

  const [k1, k2] = [(i) => inner("x", i, "k1"), (i) => inner("y", i, "k2")];
  for (const [how, before, next, on] of [
    ["the first goes", [k1(0), k2(1)], [k2(0)], ["y"]],
    ["one gives way to another", [k1(0)], [k2(0)], []],
    ["one comes first", [k2(0)], [k1(0), k2(1)], ["y"]],
  ]) {
    test(`${when}: keyed elements in a loop whose rows are named by their index: ${how}: an Effect goes with its element`, (t) => goes(t, rendered, before, next, on));
  }

  test(`${when}: a branch in a row named by its index gives way to another: none goes on`, async (t) => {
    const branch = (note, i) => el("i", [{ note, at: ["l1", "#0", `i0b${i}`, "c2"] }]);
    await goes(t, rendered, [branch("x", 0)], [branch("y", 1)], []);
  });

  test(`${when}: an Effect with a path and one without never go on from one`, async (t) => {
    await goes(t, rendered, [x], [{ ...y, old: true }, x], ["y"], { from: { y: "x" } });
  });

  test(`${when}: an Effect without a path leaves those beside it theirs`, async (t) => {
    const without = { ...other, old: true };
    await goes(t, rendered, [without, x, y], [without, "$", y], ["o", "y"]);
  });

  test(`${when}: outside rows a branch gives way to one with the same markup and captures: it stops, and a change is handed over once`, async (t) => {
    const [open, closed] = ["i0b0", "i0b1"].map((branch) => ({ note: "a", at: [branch, "c0"] }));
    const flip = async (then) => {
      const p = await drawn(t, rendered, turns([open], [closed]), { bare: true, still: true, then });
      p.n.set(1n);
      await settle();
      for (const stream of p.streams) stream.respond(200);
      await settle();
      return p;
    };
    const ran = [];
    const timed = await flip((_, { run, v }) => after(run, 1, 2000, () => ran.push(v)));
    t.mock.timers.enable({ apis: ["setTimeout"] });
    timed.n.set(2n);
    await settle();
    timed.at.set(1n);
    await settle();
    t.mock.timers.tick(5000);
    t.mock.timers.reset();
    assert.deepEqual([ran, timed.errors], [[], []]);
    const read = await flip((_, { search, v }) => search.each(v, () => {}));
    read.at.set(1n);
    await settle();
    assert.equal(read.streams[0].aborted, true);
    read.n.set(2n);
    await settle();
    assert.deepEqual([read.calls, read.errors], [["a1", "a2"], []]);
    const owed = await flip();
    owed.at.set(1n);
    owed.n.set(2n);
    await settle();
    assert.deepEqual([owed.calls, owed.errors], [["a1", "a2"], []]);
  });

  // Known limits, as they are.
  test(`${when}: C a component value that becomes another one of its component, at one @v: the first one's Effect goes on`, async (t) => {
    const value = (note) => ({ note, at: ["c0"] });
    await goes(t, rendered, [value("x")], [value("y")], ["y"], { from: { y: "x" } });
  });

  test(`${when}: C a loop without keys inside the row: the kept comment tells`, async (t) => {
    // The second of two inner rows goes on for the first, which was removed.
    await goes(t, rendered, [inner("x", 0), inner("y", 1)], [inner("y", 0)], ["y"], { from: { y: "x" } });
    await goes(t, rendered, [inner("x", 0)], ["$", inner("x", 0)], []);
    const bare = (note, i) => ({ note, at: ["l1", `#${i}`, "c2"] });
    await goes(t, rendered, [bare("x", 0)], ["$", bare("x", 0)], []);
    // With keys each goes on for itself.
    const keyed = (note) => el("i", [{ note, at: ["l1", `r${note}`, "c2"] }], note);
    await goes(t, rendered, [keyed("x"), keyed("y")], [keyed("y")], ["y"]);
  });

  test(`${when}: C a row whose element is replaced starts its Effects anew`, async (t) => {
    await goes(t, rendered, [x], [x], [], { tag: (at) => ["li", "dd"][at] });
  });

  test(`${when}: C a block generated before Effects had paths: the kept comment tells`, async (t) => {
    await goes(t, rendered, [x, "text"], [x, "more"], ["x"], { old: true });
    await goes(t, rendered, [x], ["$", x], [], { old: true });
    await goes(t, rendered, [a], [c], ["c"], { old: true, from: { c: "a" } });
  });
}

test("C a server's row that no render was paired with: the kept comment tells, once", async (t) => {
  await goes(t, false, [x, "text"], [x, "more"], ["x"], { unattached: true });
  await goes(t, false, [x], ["$", x], [], { unattached: true });
  await goes(t, false, [a], [c], ["c"], { unattached: true, from: { c: "a" } });
  // The browser rendered it since: the next binding goes by the scopes.
  await goes(t, true, [x], ["$", x], ["x"], { unattached: true });
});
