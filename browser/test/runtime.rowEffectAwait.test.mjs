// An Effect in a row of a block's list whose function awaits while its row
// is bound anew, or goes (effectMarker.js lifeOf): it runs to its end for as
// long as a row with a key stays, with what it awaits and starts, and stops
// at its next wait once the row is gone; anywhere else in a block, once the
// block's render binds the Effect anew.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { kinds, page, panels, row } from "./rowEffectFake.mjs";
import { signal } from "../reactive.js";
import { after, afterKeyed, copyText } from "../expr.js";

for (const [when, rendered] of kinds) {
  // The function awaits a call while its row is bound anew, or goes.
  /** searching awaits app.search, then shows the answer and adds the row to ended. */
  const searching = (ended) => async (p, picks, { shown, search, v }) => {
    shown.set(await search.call(v));
    ended.push(`${p.ID}${p.Base}`);
  };

  for (const whole of [false, true]) {
    test(`${when}: a function awaiting a call as its row is bound anew${whole ? ", its block rendered whole," : ""} runs to its end, and nothing is called again`, async (t) => {
      const ended = [];
      const { rows, picks, calls, errors, shown, requests, answer } = await page(t, rendered, { then: searching(ended), whole });
      picks.set(1n);
      await settle();
      assert.equal(requests.length, 2);
      rows.set([row("a", 3n), row("b", 2n)]);
      await settle();
      await answer(0, "4");
      assert.equal(shown()[0], "4/4");
      assert.deepEqual(ended, ["a2"], "with the row it started with");
      assert.deepEqual([requests.length, calls.length], [2, 2]);
      assert.deepEqual(errors, []);
    });
  }

  for (const [how, go] of [
    ["is removed", ({ rows }) => rows.set([row("b", 2n)])],
    ["leaves with its page", ({ owner }) => owner.dispose()],
  ]) {
    for (const rebound of [false, true]) {
      test(`${when}: a function awaiting a call stops there when its row ${how}${rebound ? ", bound anew before" : ""}`, async (t) => {
        const ended = [];
        const p = await page(t, rendered, { then: searching(ended) });
        p.picks.set(1n);
        await settle();
        if (rebound) {
          p.rows.set([row("a", 3n), row("b", 2n)]);
          await settle();
        }
        go(p);
        await settle();
        await p.answer(0, "4");
        assert.deepEqual(ended, []);
        assert.equal(p.requests.length, 2);
        assert.deepEqual(p.errors, []);
      });
    }
  }

  test(`${when}: a signal changed after the row was bound anew calls once, after the call under way, and its result stays`, async (t) => {
    const ended = [];
    const { rows, picks, calls, errors, shown, requests, answer } = await page(t, rendered, { then: searching(ended) });
    picks.set(1n);
    await settle();
    rows.set([row("a", 3n), row("b", 2n)]);
    await settle();
    picks.set(2n);
    await settle();
    assert.equal(requests.length, 2, "the first call is still under way");
    await answer(0, "1");
    assert.deepEqual(ended, ["a2"]);
    assert.deepEqual(calls.slice(2), ["a3:5"]);
    assert.equal(requests.length, 3);
    await answer(2, "4");
    assert.deepEqual(ended, ["a2", "a3"]);
    assert.equal(shown()[0], "4/4");
    assert.equal(requests.length, 3);
    assert.deepEqual(errors, []);
  });

  test(`${when}: a function whose row is bound anew twice during one call, and once during its next, ends once`, async (t) => {
    const ended = [];
    const then = async (p, picks, { shown, search, v }) => {
      const first = await search.call(v);
      shown.set(await search.call(v));
      ended.push(`${p.ID}${p.Base}:${first}`);
    };
    const { rows, picks, calls, errors, shown, requests, answer } = await page(t, rendered, { then });
    picks.set(1n);
    await settle();
    for (const base of [3n, 4n]) {
      rows.set([row("a", base), row("b", 2n)]);
      await settle();
    }
    await answer(0, "1");
    assert.equal(requests.length, 3, "its second call");
    rows.set([row("a", 5n), row("b", 2n)]);
    await settle();
    await answer(2, "4");
    assert.deepEqual(ended, ["a2:1"]);
    assert.equal(shown()[0], "4/4");
    assert.deepEqual([requests.length, calls.length], [3, 2]);
    assert.deepEqual(errors, []);
  });

  // A browser call the function awaits (device.js awaitRun), as a
  // resource's read.
  for (const [how, next, want] of [["goes on as its row is bound anew", [row("a", 3n), row("b", 2n)], ["a2", "b2"]], ["stops as its row is removed", [row("b", 2n)], ["b2"]]]) {
    test(`${when}: a function awaiting ui.CopyText ${how}`, async (t) => {
      const navigator = Object.getOwnPropertyDescriptor(globalThis, "navigator");
      const { promise, resolve } = Promise.withResolvers();
      Object.defineProperty(globalThis, "navigator", { value: { clipboard: { writeText: () => promise } }, configurable: true, writable: true });
      t.after(() => (navigator ? Object.defineProperty(globalThis, "navigator", navigator) : delete globalThis.navigator));
      const ended = [];
      const then = async (p, picks, { run }) => {
        await copyText(run, "x");
        ended.push(`${p.ID}${p.Base}`);
      };
      const { rows, picks, errors } = await page(t, rendered, { then });
      picks.set(1n);
      await settle();
      rows.set(next);
      await settle();
      resolve();
      await settle();
      assert.deepEqual(ended, want);
      assert.deepEqual(errors, []);
    });
  }

  test(`${when}: an Effect that changes its signal after a call, its row bound anew during each, is slowed`, async (t) => {
    const then = async (p, picks, { search, v }) => {
      if (p.ID !== "a") return;
      await search.call(v);
      picks.set(picks.get() + 1n);
    };
    const { rows, picks, owner, errors, requests, answer } = await page(t, rendered, { then });
    picks.set(1n);
    await settle();
    let count = 0;
    while (count < requests.length && count < 300) {
      rows.set([row("a", BigInt(3 + (count % 2))), row("b", 2n)]);
      await settle();
      await answer(count++, "x");
    }
    assert.ok(count > 2 && count < 300, `${count} calls`);
    assert.ok(errors.some(([message]) => message.includes("slowed to one run per second")));
    owner.dispose();
  });

  // Its timers (ui.After, ui.AfterKeyed) and stream reads follow the row too.
  for (const [name, start] of [["ui.After", (run, fn) => after(run, 1, 2000, fn)], ["ui.AfterKeyed", (run, fn) => afterKeyed(run, "clear", 2000, fn)]]) {
    test(`${when}: ${name} reached after the call runs in a row bound anew during it`, async (t) => {
      const then = async (p, picks, { shown, search, v, run }) => {
        shown.set(await search.call(v));
        start(run, () => shown.set("1"));
      };
      const { rows, picks, errors, shown, answer } = await page(t, rendered, { then });
      t.mock.timers.enable({ apis: ["setTimeout"] });
      picks.set(1n);
      await settle();
      rows.set([row("a", 3n), row("b", 2n)]);
      await settle();
      await answer(0, "4");
      await answer(1, "4");
      assert.deepEqual(shown(), ["4/4", "4/4"]);
      t.mock.timers.tick(2000);
      await settle();
      assert.deepEqual(shown(), ["1/1", "1/1"]);
      assert.deepEqual(errors, []);
    });

    test(`${when}: a pending ${name} runs once though its row is bound anew twice, and not once the row is gone`, async (t) => {
      const ran = [];
      const then = (p, picks, { run }) => start(run, () => ran.push(`${p.ID}${p.Base}`));
      const { rows, picks, errors } = await page(t, rendered, { then });
      t.mock.timers.enable({ apis: ["setTimeout"] });
      picks.set(1n);
      await settle();
      for (const base of [3n, 4n]) {
        rows.set([row("a", base), row("b", 2n)]);
        await settle();
        t.mock.timers.tick(500);
      }
      rows.set([row("a", 4n)]);
      await settle();
      t.mock.timers.tick(5000);
      assert.deepEqual(ran, ["a2"]);
      assert.deepEqual(errors, []);
    });

    test(`${when}: a call of the row bound anew restarts a pending ${name} of the one before`, async (t) => {
      const ran = [];
      const then = (p, picks, { run }) => start(run, () => ran.push(`${p.ID}${p.Base}`));
      const { rows, picks } = await page(t, rendered, { then });
      t.mock.timers.enable({ apis: ["setTimeout"] });
      picks.set(1n);
      await settle();
      t.mock.timers.tick(1000);
      rows.set([row("a", 3n)]);
      await settle();
      picks.set(2n);
      await settle();
      t.mock.timers.tick(1999);
      assert.deepEqual(ran, []);
      t.mock.timers.tick(1);
      assert.deepEqual(ran, ["a3"]);
    });
  }

  test(`${when}: two Effects of a row share the key of ui.AfterKeyed, also after the row was bound anew`, async (t) => {
    const ran = [];
    const other = signal(0n);
    const { rows, picks } = await page(t, rendered, {
      then: (p, picks, { run }) => afterKeyed(run, "hold", 2000, () => ran.push("first")),
      beside: () => other.get(),
      besideThen: (p, { run }) => afterKeyed(run, "hold", 2000, () => ran.push("second")),
    });
    t.mock.timers.enable({ apis: ["setTimeout"] });
    rows.set([row("a", 2n)]);
    picks.set(1n);
    await settle();
    t.mock.timers.tick(1000);
    rows.set([row("a", 3n)]);
    await settle();
    other.set(1n);
    await settle();
    t.mock.timers.tick(5000);
    assert.deepEqual(ran, ["second"]);
  });

  /** reading reads app.search as a stream, showing its values, after a call with called. */
  const reading = (ended, called) => async (p, picks, { shown, search, v }) => {
    if (called) await search.call(v);
    await search.each(v, (text) => shown.set(text));
    ended.push(`${p.ID}${p.Base}`);
  };
  const value = (v) => `${JSON.stringify(["value", "t", v])}\n`;

  for (const called of [true, false]) {
    test(`${when}: a stream read ${called ? "reached after a call" : "under way"} as the row is bound anew goes on, with one request`, async (t) => {
      const ended = [];
      const { rows, picks, errors, shown, answer, streams } = await page(t, rendered, { then: reading(ended, called) });
      picks.set(1n);
      await settle();
      if (!called) streams[0].respond(200);
      await settle();
      rows.set([row("a", 3n), row("b", 2n)]);
      await settle();
      if (called) {
        await answer(0, "x");
        assert.equal(streams.length, 1);
        streams[0].respond(200);
      }
      streams[0].send(value("4"));
      await settle();
      assert.equal(shown()[0], "4/4");
      streams[0].send('["end"]\n');
      streams[0].close();
      await settle();
      assert.deepEqual(ended, ["a2"]);
      assert.equal(streams.length, called ? 1 : 2, "b's own beside it");
      assert.equal(streams[0].aborted, false);
      assert.deepEqual(errors, []);
    });
  }

  for (const [how, go] of [["removed", ({ rows }) => rows.set([row("b", 2n)])], ["released with its page", ({ owner }) => owner.dispose()]]) {
    test(`${when}: a stream read of a row ${how}, bound anew before, is aborted and stops the function`, async (t) => {
      const ended = [];
      const p = await page(t, rendered, { then: reading(ended, false) });
      p.picks.set(1n);
      await settle();
      p.streams[0].respond(200);
      p.rows.set([row("a", 3n), row("b", 2n)]);
      await settle();
      go(p);
      await settle();
      assert.equal(p.streams[0].aborted, true);
      assert.deepEqual(ended, []);
      assert.deepEqual(p.errors, []);
    });
  }

  test(`${when}: a function awaiting a call stops there when the shard around its list is rendered again`, async (t) => {
    const ended = [];
    const { picks, errors, requests, answer, replace } = await page(t, rendered, { then: searching(ended), sharded: true });
    picks.set(1n);
    await settle();
    assert.equal(requests.length, 2);
    await replace();
    await answer(0, "4");
    await answer(1, "4");
    assert.deepEqual(ended, []);
    assert.equal(requests.length, 2);
    assert.deepEqual(errors, []);
  });

  // Without keys, or with one that repeats, rows match by place: which row
  // an element shows now is not known, so every function stops.
  for (const [how, options, next] of [
    ["a row without a key", { keyed: false }, [row("b", 2n)]],
    ["a row without a key that stays in its place", { keyed: false }, [row("a", 3n), row("b", 1n)]],
    ["a row without a key, in a block rendered whole,", { keyed: false, whole: true }, [row("a", 3n), row("b", 1n)]],
    ["a row whose list repeats a key", {}, [row("b", 2n), row("b", 2n)]],
  ]) {
    test(`${when}: a function awaiting a call stops there when ${how} is bound anew`, async (t) => {
      const ended = [];
      const { rows, picks, errors, requests, answer } = await page(t, rendered, { then: searching(ended), ...options });
      picks.set(1n);
      await settle();
      rows.set(next);
      await settle();
      await answer(0, "4");
      await answer(1, "4");
      assert.deepEqual(ended, []);
      assert.equal(requests.length, 2);
      assert.deepEqual(errors, []);
    });
  }

  test(`${when}: a signal changed while a stream is open calls once, after its end, with the row bound anew`, async (t) => {
    const ended = [];
    const { rows, picks, calls, errors, streams } = await page(t, rendered, { then: reading(ended, false) });
    picks.set(1n);
    await settle();
    streams[0].respond(200);
    rows.set([row("a", 3n), row("b", 2n)]);
    await settle();
    picks.set(2n);
    await settle();
    streams[0].send(value("4"));
    await settle();
    assert.equal(streams.length, 2, "a's and b's");
    streams[0].send('["end"]\n');
    streams[0].close();
    await settle();
    assert.deepEqual(ended, ["a2"]);
    assert.equal(streams.length, 3);
    assert.deepEqual(calls.slice(2), ["a3:5"]);
    assert.deepEqual(errors, []);
  });

  // Outside rows a render that keeps the Effect's comment may show another
  // component there: the function goes with what it was rendered for.
  test(`${when}: a pending timer of a panel's Effect does not fire once another panel shows`, async (t) => {
    for (const start of [(run, fn) => after(run, 1, 2000, fn), (run, fn) => afterKeyed(run, "clear", 2000, fn)]) {
      const ran = [];
      const { tab, n, errors, section } = await panels(t, rendered, (name, { run }) => start(run, () => ran.push(name)));
      t.mock.timers.enable({ apis: ["setTimeout"] });
      n.set(1n);
      await settle();
      tab.set(2n);
      await settle();
      assert.equal(section.textContent, "b");
      t.mock.timers.tick(5000);
      assert.deepEqual(ran, []);
      n.set(2n);
      await settle();
      t.mock.timers.tick(2000);
      assert.deepEqual(ran, ["b"]);
      assert.deepEqual(errors, []);
      t.mock.timers.reset();
    }
  });

  test(`${when}: a panel's Effect stops at its await once another panel shows, whose own is not held back by its stream`, async (t) => {
    const ended = [];
    const called = await panels(t, rendered, async (name, { search, v }) => {
      await search.call(v);
      ended.push(name);
    });
    called.n.set(1n);
    await settle();
    called.tab.set(2n);
    await settle();
    called.requests[0].respond(200, "application/json", '["t","x"]');
    await settle();
    assert.deepEqual(ended, []);
    const read = await panels(t, rendered, async (name, { search, v }) => {
      await search.each(v, () => {});
      ended.push(name);
    });
    read.n.set(1n);
    await settle();
    read.streams[0].respond(200);
    await settle();
    read.tab.set(2n);
    await settle();
    assert.equal(read.streams[0].aborted, true);
    read.n.set(2n);
    await settle();
    assert.equal(read.streams.length, 2);
    assert.deepEqual(ended, []);
    assert.deepEqual([called.errors, read.errors], [[], []]);
  });

  // The panels' block names no branch, as one of an older generator: in one
  // keyed row the two Effects are one call to it.
  test(`${when}: in one keyed row, of calls the scopes do not tell apart, one goes on for the one that replaces it`, async (t) => {
    const ran = [];
    const timed = await panels(t, rendered, (name, { run }) => after(run, 1, 2000, () => ran.push(name)), { inRow: true });
    const read = await panels(t, rendered, (name, { search, v }) => search.each(v, () => {}), { inRow: true });
    t.mock.timers.enable({ apis: ["setTimeout"] });
    for (const { tab, n, section } of [timed, read]) {
      n.set(1n);
      await settle();
      tab.set(2n);
      await settle();
      assert.equal(section.textContent, "b");
    }
    t.mock.timers.tick(2000);
    assert.deepEqual(ran, ["a"], "the closed branch's timer fires");
    read.n.set(2n);
    await settle();
    assert.deepEqual([read.streams.length, read.streams[0].aborted], [1, false], "its stream holds back the other's call");
    read.streams[0].respond(200);
    read.streams[0].send('["end"]\n');
    read.streams[0].close();
    await settle();
    assert.equal(read.streams.length, 2);
    assert.deepEqual([timed.errors, read.errors], [[], []]);
  });
}
