// The work of morph.js pairing old children with new ones. The lists are the
// application's data (a list a visitor can grow): a new child that fits no
// old one looks ahead among the old ones for a removal, over blank text and
// over the children that have a key (an id is one). Where a list of keyed
// rows with a space between them gives way to elements without a key, every
// new child looked over every old one: quadratic in the rows. The look-ahead
// remembers where it ended instead, so the work is linear; what is kept and
// what is replaced is the same: the last tests compare it with the pairing
// from before (morphReference.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { morph } from "../morph.js";
import { Text, comment, h, makeDocument, serialize } from "./fakeDom.mjs";
import { referencePair } from "./morphReference.mjs";

// Every read of an attribute counts: a key is read as an attribute, and the
// runtime takes getAttribute from the prototype at its first use (dom.js).
let reads = 0;
let counting = false;
for (let p = Object.getPrototypeOf(h("li", {})); p !== null && !counting; p = Object.getPrototypeOf(p)) {
  if (!Object.hasOwn(p, "getAttribute")) continue;
  const original = p.getAttribute;
  p.getAttribute = function (name) {
    reads++;
    return original.call(this, name);
  };
  counting = true;
}
assert.ok(counting, "the fake element's getAttribute is counted");

// page puts old between two comments and returns update(nodes), which
// morphs them into nodes and returns the attribute reads it took, and
// content(), what is between the comments.
const page = (old) => {
  const start = comment("start");
  const end = comment("end");
  const root = h("main", {}, start, ...old, end);
  makeDocument(root);
  const update = (nodes) => {
    reads = 0;
    morph(root, start, end, nodes, {});
    return reads;
  };
  return { update, content: () => root.childNodes.slice(1, -1) };
};

const rows = 400;
const keyed = () => Array.from({ length: rows }, (_, i) => [h("li", { id: `k${i}` }, "x"), new Text(" ")]).flat();
const plain = () => Array.from({ length: rows }, () => h("p", {}, "y"));
// What a pairing that looks at each child a few times reads, far below the
// rows squared (160000).
const linear = 60 * rows;

test("keyed rows with a space between them give way to elements without a key in linear work", () => {
  const { update, content } = page(keyed());
  const took = update(plain());
  assert.equal(content().map(serialize).join(""), "<p>y</p>".repeat(rows));
  assert.ok(took <= linear, `${took} attribute reads for ${rows} rows`);
});

test("so do they before an element without a key that no new child fits", () => {
  const last = h("div", {}, "tail");
  const { update, content } = page([new Text(" "), ...keyed(), last]);
  const took = update(plain());
  assert.equal(content().map(serialize).join(""), "<p>y</p>".repeat(rows));
  assert.ok(took <= linear, `${took} attribute reads for ${rows} rows`);
});

test("an element the look-ahead found once is still kept by the child it fits", () => {
  const last = h("section", {}, "tail");
  const old = [new Text(" "), ...keyed(), last];
  const { update, content } = page(old);
  const took = update([...plain(), h("section", {}, "new tail")]);
  assert.equal(content().at(-1), last, "the section is kept");
  assert.equal(last.textContent, "new tail");
  assert.equal(content().length, rows + 1);
  assert.ok(took <= linear, `${took} attribute reads for ${rows} rows`);
});

test("a child the look-ahead passed over is not kept", () => {
  const { update, content } = page([h("i", {}), h("b", {}), h("s", {}), h("t", {})]);
  const nodes = [h("p", {}), h("q", {}), h("r", {}), h("b", {})];
  update(nodes);
  assert.equal(content().length, nodes.length);
  content().forEach((node, i) => assert.equal(node, nodes[i], `node ${i} is the new one`));
});

test("an element past where the look-ahead ended is kept among keyed rows", () => {
  const section = h("section", {});
  const row = (id) => h("li", { id });
  const { update, content } = page([new Text(" "), row("k0"), new Text(" "), row("k1"), new Text(" "), section]);
  update([h("p", {}), h("section", {})]);
  assert.equal(content().length, 2);
  assert.equal(content()[1], section, "the section is kept");
});

// mulberry32 returns a generator of numbers in [0, 1) that seed decides.
const mulberry32 = (seed) => () => {
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};

// randomList returns up to 9 children: elements with and without a key,
// blank and other text, comments. The keys differ from each other, but in one
// list of five they may repeat.
const randomList = (random) => {
  const pick = (of) => of[Math.floor(random() * of.length)];
  const tag = () => pick(["b", "i", "p"]);
  const free = ["k0", "k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8"];
  const repeats = random() < 0.2;
  const key = () => (repeats ? pick(free.slice(0, 3)) : free.splice(Math.floor(random() * free.length), 1)[0]);
  const kinds = [
    () => h(tag(), { id: key() }, "x"),
    () => h(tag(), {}, pick(["x", "y"])),
    () => h(tag(), {}),
    () => new Text(pick([" ", "\n  "])),
    () => new Text(pick(["x", "y"])),
    () => comment(pick(["c", "d"])),
  ];
  return Array.from({ length: Math.floor(random() * 10) }, () => pick(kinds)());
};

test("random lists keep the old children that the pairing from before kept", () => {
  const seed = 0x0eef0587;
  const random = mulberry32(seed);
  for (let index = 0; index < 5000; index++) {
    const olds = randomList(random);
    const nodes = randomList(random);
    const lists = `seed ${seed}, list ${index}: old ${JSON.stringify(olds.map(serialize))}, new ${JSON.stringify(nodes.map(serialize))}`;
    const markup = nodes.map(serialize).join("");
    const expected = referencePair(olds, nodes).map((old, i) => old ?? nodes[i]);
    const { update, content } = page(olds);
    update(nodes);
    const actual = content();
    assert.equal(actual.length, expected.length, lists);
    // Not assert.equal per node: it would describe two whole trees.
    assert.ok(actual.every((node, i) => node === expected[i]), `other nodes are kept; ${lists}`);
    assert.equal(actual.map(serialize).join(""), markup, lists);
  }
});
