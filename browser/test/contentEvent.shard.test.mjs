// templstack:content of cause shard and block, with a block inside a shard's
// content: the shard's answer renders the block, which makes the one event of
// cause shard and none of cause block for the same render; a later change of
// the block's own state makes a block event. Also what a listener does: it
// removes elements, sets state or throws, and the next update still reports
// (docs/scripts.md, "Running a script when content appears or changes").
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, testToken } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";
import { shard } from "./liveFake.mjs";

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

const rowType = "{ID:t,Text:t}";

/**
 * rowsOf writes keyed rows <li data-templstack-key=ID>TEXT</li>.
 */
const rowsOf = (b, rows) => {
  let o = b.list();
  for (const row of rows) {
    b.row(o.length, row.ID);
    o += `<li data-templstack-key="${b.esc(row.ID)}">${b.esc(row.Text)}</li>`;
    b.rowEnd(o.length);
  }
  return o + b.listEnd();
};

const table = {
  c: [
    // c.0: the rows of the shard's local state (identity "1:0").
    [(rows) => (b) => rowsOf(b, rows.get()), [`s[${rowType}]`]],
    // c.1: a handler of the answer that sets the shard's local rows.
    [(rows) => () => rows.set([...rows.get(), { ID: "added", Text: "added" }]), [`s[${rowType}]`]],
    // c.2: a button of the page that sets a state of the page.
    [(n) => () => n.set(n.get() + 1n), ["si"]],
    // c.3: a text of the page's counter, and c.4 a block over it.
    [(n) => n.get(), ["si"]],
    [(n) => (b) => `<p>${b.esc(String(n.get()))}</p>`, ["si"]],
  ],
};

const row = (ID, Text = `row ${ID}`) => ({ ID, Text });
const stateId = '"1:0"';

/**
 * answerNodes is what the shard's answer shows: a list block over the
 * shard's local rows (identity "1:0") and a button that adds a row.
 */
const answerNodes = (rows) => [
  h("ul", { id: "hits" }, comment(`ts% c.0 [["1:0","[${rowType}]",${JSON.stringify(rows)}]]`), comment(`ts%r ${testToken} `), ...rows.map((r) => h("li", { "data-templstack-key": r.ID }, r.Text)), comment(`/ts%r ${testToken}`), comment("/ts%")),
  h("button", { id: "add", ...on("click", "c.1", [["1:0", `[${rowType}]`, rows]]) }),
];

/**
 * page binds a section with the shard "search" (instance 1, signal 0 as its
 * argument), a counter n (signal 5, written by the button #bump) and a block
 * over it after the section. Answer "<hits>" shows the list block. heard
 * records each templstack:shard and templstack:content as [type, cause,
 * texts].
 */
const page = (t, { rows = [row("r0"), row("r1")] } = {}) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const doc = makeDocument(
    h(
      "section",
      { id: "root" },
      shard("search", "1", [], [[0, "t", ""]], h("p", {}, "old")),
      h("button", { id: "bump", ...on("click", "c.2", [[5, "i", "0"]]) }),
      comment('ts% c.4 [[5,"i","0"]]'),
      h("p", {}, "0"),
      comment("/ts%"),
    ),
  );
  const fragments = new Map([["<hits>", () => answerNodes(rows)]]);
  doc.fragments = { get: (html) => fragments.get(html) ?? ((context) => parseFake(html, context)), set: (html, build) => fragments.set(html, build) };
  const heard = [];
  const raw = [];
  for (const type of ["templstack:shard", "templstack:content"]) {
    doc.addEventListener(type, (e) => {
      raw.push(e);
      heard.push([e.type, e.detail.cause ?? null, e.detail.elements.map((el) => `${el.localName}:${el.textContent}`)]);
    });
  }
  const owner = start(doc, table, { fetch });
  const answer = async (html = "<hits>") => {
    owner.signals.get("0").set(`q${requests.length}`);
    await flush();
    requests.at(-1).respond(200, "text/html; charset=utf-8", html);
    await flush();
  };
  const lis = () => doc.getElementById("hits").childNodes.filter((n) => n.nodeType === 1);
  return { doc, owner, errors, requests, heard, raw, answer, lis, section: doc.getElementById("root") };
};

test("A4: a block inside a shard's answer: one event of cause shard, none of cause block for that render", async (t) => {
  const p = page(t);
  await p.answer();
  assert.deepEqual(p.heard, [
    ["templstack:shard", null, ["ul:row r0row r1", "button:"]],
    ["templstack:content", "shard", ["ul:row r0row r1", "button:"]],
  ]);
  assert.deepEqual(p.lis().map((li) => li.textContent), ["row r0", "row r1"]);
  assert.deepEqual(p.errors, []);
});

test("A4: then a change of the block's state in the shard's content is an event of cause block, of the changed rows", async (t) => {
  const p = page(t);
  await p.answer();
  p.heard.length = 0;
  const [r0] = p.lis();
  p.owner.signals.get(stateId).set([row("r0"), row("r1", "one"), row("r2")]);
  await flush();
  assert.deepEqual(p.heard, [["templstack:content", "block", ["li:one", "li:row r2"]]]);
  assert.equal(p.lis()[0], r0, "the untouched row stays");
  assert.deepEqual(p.errors, []);
});

test("A4: a change of the block's state made by a handler of the answer's content: the same, one block event", async (t) => {
  const p = page(t);
  await p.answer();
  p.heard.length = 0;
  p.doc.getElementById("add").dispatch("click");
  await flush();
  assert.deepEqual(p.heard, [["templstack:content", "block", ["li:added"]]]);
});

test("A4: a second answer that renders the block again is one shard event again, no block event", async (t) => {
  const p = page(t);
  await p.answer();
  p.heard.length = 0;
  await p.answer();
  assert.deepEqual(p.heard.map(([type, cause]) => [type, cause]), [
    ["templstack:shard", null],
    ["templstack:content", "shard"],
  ]);
  assert.deepEqual(p.errors, []);
});

test("A5: a state set, an awaited flush and a state set again make two events; several sets before the flush make one", async (t) => {
  const p = page(t);
  const n = p.owner.signals.get("5");
  n.set(1n);
  n.set(2n);
  n.set(3n);
  await Promise.resolve();
  await Promise.resolve();
  assert.deepEqual(p.heard, [["templstack:content", "block", ["p:3"]]], "the flush ran in the microtasks after the writes");
  n.set(4n);
  await flush();
  assert.deepEqual(p.heard.slice(1), [["templstack:content", "block", ["p:4"]]]);
  assert.equal(p.heard.length, 2);
});

test("A5: a click and a write after it in one task make one event", async (t) => {
  const p = page(t);
  p.doc.getElementById("bump").dispatch("click");
  p.owner.signals.get("5").set(10n);
  await flush();
  assert.deepEqual(p.heard, [["templstack:content", "block", ["p:10"]]]);
});

// A listener of templstack:shard may remove elements of the answer: the
// content event that follows lists only those still in the page, as the
// block and navigate events do (appEvents.js announceContent).
test("A6: elements the listener of templstack:shard removed from the page are not listed in templstack:content", async (t) => {
  const p = page(t);
  p.doc.addEventListener("templstack:shard", (e) => {
    for (const el of e.detail.elements) if (el.localName === "button") el.parentNode.removeChild(el);
  });
  await p.answer();
  const content = p.raw.find((e) => e.type === "templstack:content");
  assert.deepEqual(
    content.detail.elements.map((el) => el.localName),
    ["ul"],
    "only elements still in the page",
  );
  assert.deepEqual(p.errors, []);
});

test("A7: a listener of templstack:content that clicks a button which sets state: the render is its own later event, nothing recurses", async (t) => {
  const p = page(t);
  let dispatching = 0;
  let depth = 0;
  let deepest = 0;
  p.doc.addEventListener("templstack:content", (e) => {
    depth++;
    deepest = Math.max(deepest, depth);
    dispatching++;
    if (dispatching === 1) p.doc.getElementById("bump").dispatch("click");
    depth--;
  });
  p.owner.signals.get("5").set(1n);
  await flush();
  assert.equal(deepest, 1, "no event inside another's dispatch");
  assert.deepEqual(p.heard, [
    ["templstack:content", "block", ["p:1"]],
    ["templstack:content", "block", ["p:2"]],
  ]);
  assert.equal(p.doc.querySelector("p") !== null, true);
  assert.deepEqual(p.errors, []);
});

test("A7: a listener that sets state through a handler on every event is stopped by nothing but its own condition: each render is one later event", async (t) => {
  const p = page(t);
  p.doc.addEventListener("templstack:content", (e) => {
    if (e.detail.elements.some((el) => el.textContent === "p:3" || el.textContent === "3")) return;
    p.doc.getElementById("bump").dispatch("click");
  });
  p.owner.signals.get("5").set(1n);
  await flush();
  assert.deepEqual(
    p.heard.map(([, , texts]) => texts),
    [["p:1"], ["p:2"], ["p:3"]],
  );
  assert.deepEqual(p.errors, []);
});

test("A7: a listener of the shard's content event that sets state: its render is a block event after the shard's", async (t) => {
  const p = page(t);
  p.doc.addEventListener("templstack:content", (e) => {
    if (e.detail.cause === "shard") p.owner.signals.get("5").set(7n);
  });
  await p.answer();
  assert.deepEqual(
    p.heard.map(([type, cause]) => [type, cause]),
    [
      ["templstack:shard", null],
      ["templstack:content", "shard"],
      ["templstack:content", "block"],
    ],
  );
  assert.deepEqual(p.heard.at(-1)[2], ["p:7"]);
});

test("A8: a listener of the shard's content event that throws: the shard's later events and block updates still report", async (t) => {
  const p = page(t);
  p.doc.addEventListener("templstack:content", () => {
    throw new Error("listener");
  });
  await p.answer();
  p.owner.signals.get(stateId).set([row("r0", "zero")]);
  await flush();
  p.owner.signals.get("5").set(8n);
  await flush();
  assert.deepEqual(
    p.heard.map(([type, cause]) => [type, cause]),
    [
      ["templstack:shard", null],
      ["templstack:content", "shard"],
      ["templstack:content", "block"],
      ["templstack:content", "block"],
    ],
  );
  assert.deepEqual(
    p.errors.map((e) => e[0]),
    ["fake DOM: a listener threw", "fake DOM: a listener threw", "fake DOM: a listener threw"],
  );
  assert.equal(p.lis()[0].textContent, "zero");
});
