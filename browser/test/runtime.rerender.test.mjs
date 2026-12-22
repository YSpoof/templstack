// Shards rendered again, redeclarations, equality of structs and slices,
// and short references.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { computed, effect, signal } from "../runtime.js";
import { captureErrors, start } from "./testStart.mjs";
import { serverUrl } from "../procedure.js";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const reactive = (ref, payload, text = "") => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];
const runs = { text: 0, field: 0, derived: 0 };
const table = {
  a: [
    [(n) => (runs.text++, n.get()), "s"], // a.0
    [(n) => n.get() * 2n, ["si"]], // a.1: derived
    [(d) => d.get(), ["si"]], // a.2: shows a derived int
    [(p) => (runs.field++, p.get().Name), ["s{Name:t,Age:i}"]], // a.3
    [(p) => (runs.derived++, { Name: p.get().Name }), ["s{Name:t,Age:i}"]], // a.4: derived struct
    [(c) => c.get().Name, ["s{Name:t}"]], // a.5
  ],
};

// shardPage is a page with the shard "part" (instance 1, argument signal 5)
// around content, and a fake fetch whose answers the test gives.
const shardPage = (content, outside = []) => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(comment('ts# part 1 [[5,"t","a"]]'), ...content, comment("/ts#"), ...outside);
  const owner = start(doc, table, { fetch });
  return { doc, requests, owner, signals: owner.signals };
};
const answer = (request, doc, nodes) => {
  doc.fragments.set("again", nodes);
  request.respond(200, "text/html", "again");
};
const shown = (doc) => doc.childNodes.filter((n) => n.nodeType === 3).map((n) => n.data);

// ---------------------------------------------------------------------------
// Kept values (item 5)

test("a kept signal read through a derived value is shown with the browser's value", async () => {
  const derived = (v) => ["1:9", "=", "a.1", [["1:0", "i", v]]];
  const { doc, requests, signals } = shardPage(reactive("a.2", [derived("1")], "2"));
  signals.get("5").set("b"); // the argument changes: the shard renders again
  await settle();
  signals.get('"1:0"').set(5n); // the visitor changes 1:0 while the request is under way
  await settle();
  assert.deepEqual(shown(doc), ["10"]);
  // The server rendered 1:0 as it was sent (1), so the browser's 5 is kept.
  answer(requests[0], doc, () => reactive("a.2", [derived("1")], "2"));
  await settle();
  assert.equal(signals.get('"1:0"').get(), 5n);
  assert.deepEqual(shown(doc), ["10"], "the new content shows the browser's value, not the server's 2");
});

test("a nested shard whose argument is a kept signal sends nothing; the replaced shard asks once more", async () => {
  const { doc, requests, signals } = shardPage(reactive("a.0", [["1:0", "i", "1"]], "1"));
  signals.get("5").set("b");
  await settle();
  signals.get('"1:0"').set(5n);
  await settle();
  answer(requests[0], doc, () => [comment('ts# inner 1.1 [["1:0","i","1"]]'), ...reactive("a.0", [["1:0", "i", "1"]], "1"), comment("/ts#")]);
  await settle();
  assert.deepEqual(
    requests.map((r) => r.url),
    [serverUrl("/_templstack/shard/part"), serverUrl("/_templstack/shard/part")],
    "no request from the nested shard; one follow-up from the replaced one",
  );
  assert.deepEqual(requests[1].body.signals, { "1:0": ["i", "5"] });
  assert.deepEqual(shown(doc), ["5"]);
});

// built builds content the server would render from n: a static text no
// binding covers (a branch, the rows of a loop), and a declaration of 1:0.
const built = (n) => () => [h("em", {}, `static from ${n}`), ...reactive("a.0", [["1:0", "i", String(n)]], String(n))];
const staticText = (doc) => doc.childNodes.find((node) => node.nodeType === 1 && node.localName === "em")?.textContent;

test("static content built from a kept value converges after the follow-up", async () => {
  const { doc, requests, signals } = shardPage(built(1)());
  signals.get("5").set("b");
  await settle();
  signals.get('"1:0"').set(5n);
  await settle();
  answer(requests[0], doc, built(1)); // rendered from the value sent
  await settle();
  assert.equal(staticText(doc), "static from 1", "until the follow-up answers");
  assert.equal(requests.length, 2);
  answer(requests[1], doc, built(5));
  await settle();
  assert.equal(staticText(doc), "static from 5");
  assert.equal(requests.length, 2, "nothing was kept this time: no more requests");
});

test("no follow-up when nothing was kept", async () => {
  const { doc, requests, signals } = shardPage(built(1)());
  signals.get("5").set("b");
  await settle();
  answer(requests[0], doc, built(1));
  await settle();
  assert.equal(requests.length, 1);
});

test("a change during the follow-up is handled the same way, and it ends", async () => {
  const { doc, requests, signals } = shardPage(built(1)());
  signals.get("5").set("b");
  await settle();
  signals.get('"1:0"').set(5n);
  await settle();
  answer(requests[0], doc, built(1));
  await settle();
  signals.get('"1:0"').set(7n); // during the follow-up
  await settle();
  answer(requests[1], doc, built(5)); // the follow-up's answer, now outdated
  await settle();
  assert.equal(requests.length, 3);
  assert.deepEqual(requests[2].body.signals, { "1:0": ["i", "7"] });
  answer(requests[2], doc, built(7));
  await settle();
  assert.equal(staticText(doc), "static from 7");
  assert.equal(requests.length, 3);
});

test("an attribute binding that reads a kept signal writes on its first run", async () => {
  const title = () => h("p", { title: "1", "data-ts-a.0": `b title ${JSON.stringify([["1:0", "i", "1"]])}` });
  const { doc, requests, signals } = shardPage([title()]);
  signals.get("5").set("b");
  await settle();
  signals.get('"1:0"').set(5n);
  await settle();
  answer(requests[0], doc, () => [title()]);
  await settle();
  assert.equal(doc.childNodes.find((n) => n.nodeType === 1).getAttribute("title"), "5");
});

test("nothing outside the new content re-runs for a kept signal", async () => {
  const { doc, requests, signals } = shardPage(reactive("a.0", [["1:0", "i", "1"]], "1"), reactive("a.0", [["1:0", "i", "1"]], "1"));
  signals.get("5").set("b");
  await settle();
  signals.get('"1:0"').set(5n);
  await settle();
  const before = runs.text;
  answer(requests[0], doc, () => reactive("a.0", [["1:0", "i", "1"]], "1"));
  await settle();
  assert.equal(runs.text, before + 1, "only the new content's binding ran");
  assert.deepEqual(shown(doc), ["5", "5"]);
});

// ---------------------------------------------------------------------------
// Redeclarations (item 6)

test("a redeclaration with another type in the shard's scope makes a new signal", async () => {
  const { doc, requests, signals } = shardPage(reactive("a.0", [["1:0", "i", "1"]], "1"));
  const old = signals.get('"1:0"');
  signals.get("5").set("b");
  await settle();
  answer(requests[0], doc, () => reactive("a.0", [["1:0", "t", "x"]], "x"));
  await settle();
  const renewed = signals.get('"1:0"');
  assert.notEqual(renewed, old);
  assert.equal(renewed.get(), "x");
  assert.equal(old.get(), 1n, "the old signal kept its value and type");
  renewed.set("y");
  await settle();
  assert.deepEqual(shown(doc), ["y"]);
});

test("a redeclaration with another type elsewhere is refused", (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(...reactive("a.0", [[3, "i", "1"]], "1"), ...reactive("a.0", [[3, "t", "x"]], "x"));
  const { signals } = start(doc, table);
  assert.equal(signals.get("3").get(), 1n);
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: binding a.0 skipped");
  assert.match(errors[0][1].message, /declared with another type/);
});

test("a forged earlier declaration of an identity does not count on a page with a token", async () => {
  const token = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  const doc = makeDocument(
    comment('ts$ a.0 [[0,"i","999"]]'), // forged: no token
    "999",
    comment("/ts$"),
    comment(`ts$ ${token} a.0 [[0,"i","1"]]`),
    "1",
    comment(`/ts$ ${token}`),
  );
  const { signals } = start(doc, table, { token });
  assert.equal(signals.get("0").get(), 1n);
});

// ---------------------------------------------------------------------------
// Equality of structs and slices (item 7)

test("a signal set to an equal struct does not re-run its readers", async () => {
  const s = signal(Object.freeze({ Name: "a", Tags: Object.freeze(["x"]) }));
  let n = 0;
  effect(() => (n++, s.get()));
  s.set({ Tags: ["x"], Name: "a" }); // another object, other key order, equal
  await settle();
  assert.equal(n, 1);
  s.set({ Name: "a", Tags: ["y"] });
  await settle();
  assert.equal(n, 2);
  s.set({ Name: "a", Tags: ["y"], Extra: 1n }); // not equal: another shape
  await settle();
  assert.equal(n, 3);
});

test("a derived struct that stays equal does not re-run its readers", async () => {
  const doc = makeDocument(...reactive("a.5", [[2, "=", "a.4", [[0, "{Name:t,Age:i}", { Name: "a", Age: "1" }]]]], "a"));
  const { signals } = start(doc, table);
  let readers = 0;
  const c = signals.get("2");
  effect(() => (readers++, c.get()));
  signals.get("0").set({ Name: "a", Age: 2n });
  await settle();
  assert.equal(readers, 1, "the derived value changed nothing");
  signals.get("0").set({ Name: "b", Age: 2n });
  await settle();
  assert.equal(readers, 2);
  assert.deepEqual(shown(doc), ["b"]);
});

test("an effect whose computed struct stays equal does not call its function again", async () => {
  const applied = [];
  const t = {
    e: [
      [(p) => ({ Name: p.get().Name }), ["s{Name:t,Age:i}"]],
      [() => (v) => applied.push(v.Name), []],
    ],
  };
  const doc = makeDocument(comment(`ts! e.0 e.1 ${JSON.stringify([[[0, "{Name:t,Age:i}", { Name: "a", Age: "1" }]], []])}`));
  const { signals } = start(doc, t);
  signals.get("0").set({ Name: "a", Age: 2n });
  await settle();
  assert.deepEqual(applied, []);
  signals.get("0").set({ Name: "b", Age: 2n });
  await settle();
  assert.deepEqual(applied, ["b"]);
});

test("a shard rendered again with an unchanged struct signal re-runs no reader", async () => {
  const person = ["1:0", "{Name:t,Age:i}", { Name: "a", Age: "1" }];
  const { doc, requests, signals } = shardPage(reactive("a.3", [person], "a"), reactive("a.3", [person], "a"));
  signals.get("5").set("b");
  await settle();
  const before = runs.field;
  answer(requests[0], doc, () => reactive("a.3", [person], "a"));
  await settle();
  assert.equal(runs.field, before + 1, "only the new content's binding ran; the one outside did not");
});

test("a struct built anew equals a decoded one", () => {
  const s = signal(null);
  assert.ok(computed(() => 1).get() === 1);
  s.set(Object.freeze({ A: 1n }));
  let n = 0;
  effect(() => (n++, s.get()));
  s.set({ A: 1n });
  s.set({ A: 1 }); // a float, not an int
  assert.equal(n, 1);
});

// ---------------------------------------------------------------------------
// Short references (item 8)

test("a short reference names only a derived value of the same payload", (t) => {
  const errors = captureErrors(t);
  const declared = [1, "=", "a.1", [[0, "i", "1"]]];
  const doc = makeDocument(...reactive("a.2", [declared], "2"), ...reactive("a.2", [[1, "="]], "2"));
  start(doc, table);
  assert.equal(errors.length, 1);
  assert.match(errors[0][1].message, /not declared before in this payload/);
});

test("an effect's two capture arrays are one payload for short references", async () => {
  const applied = [];
  const t = {
    e: [
      [(d) => d.get(), ["si"]],
      [(d) => (v) => applied.push([v, d.get()]), ["si"]],
      [(n) => n.get() * 2n, ["si"]],
    ],
  };
  const doc = makeDocument(comment(`ts! e.0 e.1 ${JSON.stringify([[[1, "=", "e.2", [[0, "i", "1"]]]], [[1, "="]]])}`));
  const { signals } = start(doc, t);
  signals.get("0").set(3n);
  await settle();
  assert.deepEqual(applied, [[6n, 6n]]);
});

test("a short reference into a derived value an earlier marker registered resolves", async (t) => {
  const errors = captureErrors(t);
  const t2 = {
    ab: [
      [(a) => a.get() * 2n, ["si"]], // ab.0: b from a
      [(b) => b.get() + 1n, ["si"]], // ab.1: c from b
      [(c) => c.get(), ["si"]], // ab.2: shows c
      [(c, b) => c.get() + b.get(), ["si", "si"]], // ab.3: shows c + b
    ],
  };
  const c = () => [2, "=", "ab.1", [[1, "=", "ab.0", [[0, "i", "1"]]]]];
  // Each marker's payload on its own: the second writes c in full, then b
  // by a short reference to the entry nested in c.
  const doc = makeDocument(...reactive("ab.2", [c()], "3"), "|", ...reactive("ab.3", [c(), [1, "="]], "5"));
  const { signals } = start(doc, t2);
  assert.deepEqual(errors, []);
  signals.get("0").set(2n);
  await settle();
  assert.deepEqual(shown(doc), ["5", "|", "9"], "both texts update");
});

// deep has a signal a (0), b = 2a (1), c = b + 1 (2) and d = 10c (3); d's
// full entry nests c, which nests b: b is three levels deep in it.
const deep = {
  ab: [
    [(a) => a.get() * 2n, ["si"]], // ab.0: b from a
    [(b) => b.get() + 1n, ["si"]], // ab.1: c from b
    [(v) => v.get(), ["si"]], // ab.2: shows a value
    [(d, b) => d.get() + b.get(), ["si", "si"]], // ab.3: shows d + b
    [(c) => c.get() * 10n, ["si"]], // ab.4: d from c
  ],
};
const d = () => [3, "=", "ab.4", [[2, "=", "ab.1", [[1, "=", "ab.0", [[0, "i", "1"]]]]]]];

test("a short reference three levels deep into a derived value an earlier marker registered resolves", async (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(...reactive("ab.2", [d()], "30"), "|", ...reactive("ab.3", [d(), [1, "="]], "32"));
  const { signals } = start(doc, deep);
  assert.deepEqual(errors, []);
  signals.get("0").set(2n);
  await settle();
  assert.deepEqual(shown(doc), ["50", "|", "54"]);
});

test("the same inside a shard that is rendered again", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const inner = () => reactive("ab.3", [d(), [1, "="]], "32");
  const doc = makeDocument(...reactive("ab.2", [d()], "30"), "|", comment('ts# part 1 [[5,"t","a"]]'), ...inner(), comment("/ts#"));
  const { signals } = start(doc, deep, { fetch });
  signals.get("5").set("b");
  await settle();
  answer(requests[0], doc, inner);
  await settle();
  assert.deepEqual(errors, []);
  assert.deepEqual(shown(doc), ["30", "|", "32"]);
  signals.get("0").set(2n);
  await settle();
  assert.deepEqual(shown(doc), ["50", "|", "54"], "both texts update after the replace");
  assert.equal(requests.length, 1);
});

test("a short reference still needs its full entry earlier in the same payload", (t) => {
  const errors = captureErrors(t);
  const t2 = { ab: [[(a) => a.get() * 2n, ["si"]], [(b) => b.get(), ["si"]]] };
  const doc = makeDocument(...reactive("ab.1", [[1, "=", "ab.0", [[0, "i", "1"]]]], "2"), ...reactive("ab.1", [[1, "="]], "2"));
  start(doc, t2);
  assert.equal(errors.length, 1);
  assert.match(errors[0][1].message, /not declared before in this payload/);
});
