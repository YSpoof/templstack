// Effects run after the page is updated: within one update every binding is
// brought up to date first, then the functions of the effects whose value
// changed run, in document order.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { runLimit } from "../runtime.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, counters, fakeFetch, h, makeDocument } from "./fakeDom.mjs";

// effect writes <!--ts! COMPUTE APPLY [[...], [...]]-->.
const effect = (compute, apply, computeCaptures, applyCaptures = []) =>
  comment(`ts! ${compute} ${apply} ${JSON.stringify([computeCaptures, applyCaptures])}`);
const text = (ref, payload, shown) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), shown, comment("/ts$")];
const n = [0, "i", "0"];

test("an effect before a text in the document reads the text's new content", async () => {
  const seen = [];
  const table = {
    e: [
      [(n) => n.get(), "s"], // e.0: the effect's value
      [() => () => seen.push(span.textContent), ""], // e.1: reads the page
      [(n) => `n is ${n.get()}`, "s"], // e.2: the text
    ],
  };
  const span = h("span", {}, ...text("e.2", [n], "n is 0"));
  const doc = makeDocument(effect("e.0", "e.1", [n]), span);
  const { signals } = start(doc, table);
  signals.get("0").set(1n);
  await settle();
  assert.deepEqual(seen, ["n is 1"]);
});

test("effects run in document order, also when bound in another order", async () => {
  const order = [];
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [() => () => order.push("first"), ""],
      [() => () => order.push("second"), ""],
    ],
  };
  const doc = makeDocument(h("div", { id: "one" }), h("div", { id: "two" }, effect("e.0", "e.2", [n])));
  const { signals } = start(doc, table);
  // A part bound later, placed earlier in the document (a replaced shard).
  const later = h("div", {}, effect("e.0", "e.1", [n]));
  doc.childNodes[0].appendChild(later);
  start(later, table, { signals });
  signals.get("0").set(1n);
  await settle();
  assert.deepEqual(order, ["first", "second"]);
});

test("an effect that sets a signal an earlier text reads: the text shows it when the update ends", async () => {
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [(m, n) => () => m.set($.mul(n.get(), 10n)), "ss"],
      [(m) => m.get(), "s"],
    ],
  };
  const m = [1, "i", "0"];
  const doc = makeDocument(...text("e.2", [m], "0"), effect("e.0", "e.1", [n], [m, n]));
  const { signals } = start(doc, table);
  signals.get("0").set(4n);
  await settle();
  assert.equal(doc.childNodes[1].data, "40");
});

test("the run limit still stops a loop of effects", async (t) => {
  const errors = captureErrors(t);
  let calls = 0;
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [(n) => () => (calls++, n.set($.add(n.get(), 1n))), "s"],
    ],
  };
  const doc = makeDocument(effect("e.0", "e.1", [n], [n]));
  const { signals } = start(doc, table);
  signals.get("0").set(1n);
  await settle();
  assert.ok(calls <= runLimit + 1, String(calls));
  assert.ok(errors.some(([message]) => /ran 100 times in one update and was stopped/.test(message)));
});

test("a throwing effect is reported; the effects after it run and a text beside it is updated", async (t) => {
  const errors = captureErrors(t);
  const seen = [];
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [() => () => { throw new $.Panic("boom"); }, ""],
      [() => (v) => seen.push(v), ""],
      [(n) => n.get(), "s"],
    ],
  };
  const doc = makeDocument(effect("e.0", "e.1", [n]), ...text("e.3", [n], "0"), effect("e.0", "e.2", [n]));
  const { signals } = start(doc, table);
  signals.get("0").set(7n);
  await settle();
  assert.equal(doc.childNodes[2].data, "7");
  assert.deepEqual(seen, [7n]);
  assert.deepEqual(errors.map(([message]) => message), ["templstack: handler e.1 failed"]);
});

test("a later effect runs once, with the value an earlier effect's write gave it", async () => {
  const calls = [];
  const table = {
    e: [
      [(n) => n.get(), "s"], // e.0: A's value
      [(s, n) => () => s.set($.mul(n.get(), 10n)), "ss"], // e.1: A sets s
      [(n, s) => $.add(n.get(), s.get()), "ss"], // e.2: B's value reads s
      [() => (v) => calls.push([v, shown.textContent]), ""], // e.3: B
      [(s) => s.get(), "s"], // e.4: a text showing s
    ],
  };
  const s = [1, "i", "0"];
  const shown = h("span", {}, ...text("e.4", [s], "0"));
  const doc = makeDocument(effect("e.0", "e.1", [n], [s, n]), effect("e.2", "e.3", [n, s]), shown);
  const { signals } = start(doc, table);
  signals.get("0").set(2n);
  await settle();
  assert.deepEqual(calls, [[22n, "20"]], "once, with the latest value, the text already updated");
});

test("a function still under way after 30 seconds is reported once; settling clears it", async (t) => {
  const errors = captureErrors(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const pending = [];
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [() => () => {
        const step = Promise.withResolvers();
        pending.push(step);
        return step.promise;
      }, ""],
    ],
  };
  const { signals } = start(makeDocument(effect("e.0", "e.1", [n])), table);
  signals.get("0").set(1n);
  await settle();
  t.mock.timers.tick(29_999);
  assert.deepEqual(errors, []);
  t.mock.timers.tick(1);
  t.mock.timers.tick(60_000);
  assert.deepEqual(errors.map(([m]) => m), ["templstack: effect e.0: its function has not finished after 30 seconds; the effect stays blocked until it does"]);
  signals.get("0").set(2n);
  await settle();
  assert.equal(pending.length, 1, "still blocked");
  pending[0].resolve();
  await settle();
  assert.equal(pending.length, 2, "the change waiting meanwhile runs once it settled");
  pending[1].resolve();
  await settle();
  t.mock.timers.tick(30_000);
  assert.equal(errors.length, 1, "settled in time: nothing more");
});

// saving binds an effect on signal 0 whose function is make(n, p)(value),
// p the procedure "save".
const saving = (make, answer) => {
  const { fetch, requests } = fakeFetch(answer);
  const table = { e: [[(n) => n.get(), "s"], [(n, p) => make(n, p), "sp"]] };
  const owner = start(makeDocument(effect("e.0", "e.1", [n], [n, "save"])), table, { fetch });
  return { owner, requests, n: owner.signals.get("0") };
};
const json = (value) => [200, "application/json", JSON.stringify(value)];
const sent = (request) => request.body[0];
// later answers a call on a later turn of the event loop, as a server does:
// a loop of calls never starves the test.
const later = (request) => void setImmediate(() => request.respond(...json(["b", true])));

test("autosave: a slow call and continuous typing is never slowed, and the last value is saved", async (t) => {
  const errors = captureErrors(t);
  const { owner, requests, n } = saving((_, p) => async (v) => {
    await p.call(String(v));
  });
  t.after(() => owner.dispose());
  let answered = 0;
  for (let i = 1; i <= 330; i++) {
    n.set(BigInt(i)); // a keystroke
    await settle();
    // The call under way answers only every third keystroke: it is slow.
    if (i % 3 === 0 && answered < requests.length) requests[answered++].respond(...json(["b", true]));
    await settle();
  }
  while (answered < requests.length) {
    requests[answered++].respond(...json(["b", true]));
    await settle();
    await settle();
  }
  assert.deepEqual(errors, [], "never slowed");
  assert.ok(requests.length > runLimit, `${requests.length} calls`);
  assert.equal(sent(requests.at(-1)), "330", "the last value is saved");
});

// selfFeeding is a function that saves its value and then raises it: the
// write right after the awaited framework call is its own.
const selfFeeding = (n, p) => async (v) => {
  await p.call(String(v));
  n.set(v + 1n);
};

test("a self-feeding async effect is slowed to one call per second after 100, said once", async (t) => {
  const errors = captureErrors(t);
  t.mock.timers.enable({ apis: ["Date", "setTimeout"], now: 1_000_000 });
  const { owner, requests, n } = saving(selfFeeding, later);
  t.after(() => owner.dispose());
  n.set(1n);
  for (let i = 0; i < 1000; i++) await settle();
  assert.equal(requests.length, runLimit, "100 calls, then the next waits");
  assert.deepEqual(errors.map(([m]) => m), ["templstack: effect e.0 keeps changing the value it watches; slowed to one run per second"]);
  for (let second = 1; second <= 5; second++) {
    t.mock.timers.tick(999);
    for (let i = 0; i < 20; i++) await settle();
    assert.equal(requests.length, runLimit + second - 1, "not before the second is over");
    t.mock.timers.tick(1);
    for (let i = 0; i < 20; i++) await settle();
    assert.equal(requests.length, runLimit + second, "one call per second");
  }
  assert.equal(errors.length, 1, "said once");
});

test("an outside change does not lift the slowing: calls stay bounded by the rate", async (t) => {
  captureErrors(t);
  t.mock.timers.enable({ apis: ["Date", "setTimeout"], now: 1_000_000 });
  const { owner, requests, n } = saving(selfFeeding, later);
  t.after(() => owner.dispose());
  n.set(1n);
  for (let i = 0; i < 1000; i++) await settle();
  const before = requests.length;
  for (let tick = 0; tick < 20; tick++) {
    n.set(-1000n - BigInt(tick)); // a timer of the application, every half second
    for (let i = 0; i < 20; i++) await settle();
    t.mock.timers.tick(500);
    for (let i = 0; i < 20; i++) await settle();
  }
  assert.ok(requests.length - before <= 11, `${requests.length - before} calls in 10 seconds`);
});

test("a thousand effects are ordered with a sort per round, not a scan per effect", async (t) => {
  const order = [];
  const table = { e: [[(n) => n.get(), "s"], [() => (v) => order.push(v), ""]] };
  const effects = Array.from({ length: 1000 }, () => effect("e.0", "e.1", [n]));
  const doc = makeDocument(...effects);
  const { signals } = start(doc, table);
  const before = counters.compareDocumentPosition;
  signals.get("0").set(1n);
  await settle();
  assert.equal(order.length, 1000);
  // A sort takes about n log n = 10000; a scan per effect n * n / 2.
  const comparisons = counters.compareDocumentPosition - before;
  assert.ok(comparisons < 30_000, `${comparisons} comparisons`);
});

// answerTogether answers every call not answered yet in one task, in the
// order of the names given: their continuations run in the same task.
const answerTogether = (requests, answered, order) => {
  const open = requests.filter((r) => !answered.has(r));
  open.sort((a, b) => order.indexOf(a.body[0]) - order.indexOf(b.body[0]));
  for (const r of open) {
    answered.add(r);
    r.respond(...json(["b", true]));
  }
};

test("a handler's call settling with the effect's: the handler's write never counts for the effect", async (t) => {
  const errors = captureErrors(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const { fetch, requests } = fakeFetch();
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [(p) => async () => { await p.call("e"); }, "p"], // the effect: writes nothing
      [(n, p) => async () => { await p.call("h"); n.set(n.get() + 1n); }, "sp"], // the handler
    ],
  };
  const button = h("button", { "data-ts-e.2": `e click ${JSON.stringify([[0, "i", "0"], "save"])}` });
  const owner = start(makeDocument(effect("e.0", "e.1", [n], ["save"]), button), table, { fetch });
  t.after(() => owner.dispose());
  owner.signals.get("0").set(1n); // the effect's first call
  const answered = new Set();
  for (let i = 0; i < 150; i++) {
    await settle();
    button.dispatch("click");
    await settle();
    answerTogether(requests, answered, ["h", "e"]); // the effect's settles last
    for (let j = 0; j < 4; j++) await settle();
  }
  assert.ok(requests.filter((r) => r.body[0] === "e").length > runLimit, "the effect ran for each change");
  assert.deepEqual(errors, [], "never slowed: the writes were the handler's");
});

test("two effects' calls settling together: each one's writes count for itself", async (t) => {
  const errors = captureErrors(t);
  t.mock.timers.enable({ apis: ["Date", "setTimeout"], now: 1_000_000 });
  const { fetch, requests } = fakeFetch();
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [(n, p) => async (v) => { await p.call("a"); n.set(v + 1n); }, "sp"], // A feeds itself
      [(n) => n.get(), "s"],
      [(p) => async () => { await p.call("b"); }, "p"], // B watches the same value, writes nothing
    ],
  };
  const owner = start(makeDocument(effect("e.0", "e.1", [n], [n, "save"]), effect("e.2", "e.3", [n], ["save"])), table, { fetch });
  t.after(() => owner.dispose());
  owner.signals.get("0").set(1n);
  const answered = new Set();
  for (let i = 0; i < 300; i++) {
    await settle();
    answerTogether(requests, answered, ["a", "b"]); // B's settles last
    for (let j = 0; j < 4; j++) await settle();
  }
  assert.deepEqual(errors.map(([m]) => m), ["templstack: effect e.0 keeps changing the value it watches; slowed to one run per second"]);
});

test("an autosave that writes a status it does not watch is never slowed", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const table = {
    e: [
      [(draft) => draft.get(), "s"], // watches the draft only
      [(status, p) => async (v) => {
        status.set("saving");
        await p.call(String(v));
        status.set("saved");
      }, "sp"],
    ],
  };
  const owner = start(makeDocument(effect("e.0", "e.1", [n], [[1, "t", ""], "save"])), table, { fetch });
  t.after(() => owner.dispose());
  let answered = 0;
  for (let i = 1; i <= 330; i++) {
    owner.signals.get("0").set(BigInt(i)); // a keystroke
    await settle();
    if (i % 3 === 0 && answered < requests.length) requests[answered++].respond(...json(["b", true]));
    await settle();
  }
  while (answered < requests.length) {
    requests[answered++].respond(...json(["b", true]));
    await settle();
    await settle();
  }
  assert.ok(requests.length > runLimit);
  assert.deepEqual(errors, []);
  assert.equal(sent(requests.at(-1)), "330");
});

// typeAhead types 330 keystrokes into signal 0 while the effect's calls
// answer slowly, and checks it is never slowed and the last value is saved.
const typeAhead = async (t, table, applyCaptures) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const owner = start(makeDocument(effect("e.0", "e.1", ...applyCaptures)), table, { fetch });
  t.after(() => owner.dispose());
  let answered = 0;
  for (let i = 1; i <= 330; i++) {
    owner.signals.get("0").set(BigInt(i));
    await settle();
    if (i % 3 === 0 && answered < requests.length) requests[answered++].respond(...json(["b", true]));
    await settle();
  }
  while (answered < requests.length) {
    requests[answered++].respond(...json(["b", true]));
    await settle();
    await settle();
  }
  assert.ok(requests.length > runLimit);
  assert.deepEqual(errors, [], "never slowed");
  assert.equal(sent(requests.at(-1)), "330");
};

test("a write of the value a watched signal already holds is no own change", async (t) => {
  const table = {
    e: [
      [(draft, mode) => `${draft.get()} ${mode.get()}`, "ss"], // watches draft and mode
      [(mode, draft, p) => async () => {
        mode.set("auto"); // it holds "auto" already
        await p.call(String(draft.get()));
      }, "ssp"],
    ],
  };
  await typeAhead(t, table, [[n, [1, "t", "auto"]], [[1, "t", "auto"], n, "save"]]);
});

test("a write the watched value does not show (a list behind a derived count > 0) is no own change", async (t) => {
  const table = {
    e: [
      [(draft, any) => `${draft.get()} ${any.get()}`, ["si", "sb"]], // watches draft and a derived any
      [(list, draft, p) => async () => {
        list.set([...list.get(), 1n]);
        await p.call(String(draft.get()));
      }, ["s[i]", "si", "p"]],
      [(list) => list.get().length > 0, ["s[i]"]], // e.2: any, derived from list
    ],
  };
  const list = [2, "[i]", ["1"]];
  await typeAhead(t, table, [[n, [3, "=", "e.2", [list]]], [list, n, "save"]]);
});

test("a handler and an effect writing the same signal during the effect's pending call: the handler's write is not the effect's", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [(n, p) => async (v) => {
        n.set(v); // the value it holds: no change
        await p.call(String(v));
      }, "sp"],
      [(n) => () => n.set(n.get() + 1n), "s"], // the handler
    ],
  };
  const button = h("button", { "data-ts-e.2": `e click ${JSON.stringify([[0, "i", "0"]])}` });
  const owner = start(makeDocument(effect("e.0", "e.1", [n], [n, "save"]), button), table, { fetch });
  t.after(() => owner.dispose());
  let answered = 0;
  for (let i = 1; i <= 330; i++) {
    button.dispatch("click"); // while the effect's call is under way
    await settle();
    if (i % 3 === 0 && answered < requests.length) requests[answered++].respond(...json(["b", true]));
    await settle();
  }
  assert.ok(requests.length > runLimit);
  assert.deepEqual(errors, [], "never slowed");
});

test("two self-feeding effects whose continuations settle in the same task: each one's writes count for itself", async (t) => {
  const errors = captureErrors(t);
  t.mock.timers.enable({ apis: ["Date", "setTimeout"], now: 1_000_000 });
  const { fetch, requests } = fakeFetch();
  const table = {
    e: [
      [(a) => a.get(), "s"],
      [(a, p) => async (v) => { await p.call("a"); a.set(v + 1n); }, "sp"], // A feeds itself
      [(b) => b.get(), "s"],
      [(b, p) => async (v) => { await p.call("b"); b.set(v + 1n); }, "sp"], // B feeds itself
    ],
  };
  const m = [1, "i", "0"];
  const owner = start(makeDocument(effect("e.0", "e.1", [n], [n, "save"]), effect("e.2", "e.3", [m], [m, "save"])), table, { fetch });
  t.after(() => owner.dispose());
  owner.signals.get("0").set(1n);
  owner.signals.get("1").set(1n);
  const answered = new Set();
  for (let i = 0; i < 300; i++) {
    await settle();
    answerTogether(requests, answered, ["a", "b"]);
    for (let j = 0; j < 4; j++) await settle();
  }
  assert.deepEqual(errors.map(([m]) => m).sort(), [
    "templstack: effect e.0 keeps changing the value it watches; slowed to one run per second",
    "templstack: effect e.2 keeps changing the value it watches; slowed to one run per second",
  ]);
});
