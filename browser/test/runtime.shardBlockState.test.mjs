// A State in a block of a shard: the server numbers a shard's state in the
// order it renders it, and starts each from the value sent under its number
// (internal/render/scope.go, rx/signal.go); a block keeps its state by branch
// and row (blockSlots.js). The two agree only while the block shows what the
// server last rendered. So the generator refuses a State in a block of a
// shard's template (docs/structure.md); it does not see one in a block of a
// component the shard merely calls (TestHiddenStateUnderShardUnseen), and the cases
// titled known show what that one does.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { captureErrors, releaseEach, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { parseFake, parsing } from "./blockFake.mjs";

releaseEach();

// The block functions as the generator writes them for
//
//	if open.Get() {
//		<li id="a">@wrap()</li>
//	}
//	for _, r := range rows.Get() {
//		<li id={ r }>@wrap()</li>
//	}
//
// with wrap calling @ui.NotFound(counter()), counter declaring the State.
const table = {
  c: [
    [(n) => n.get(), ["si"]],
    [(n) => () => n.set(n.get() + 1n), ["si"]],
    // c.2, c.3: counter and wrap.
    [() => (b) => {
      const n = b.state("i", 0n);
      return `<button${b.on("e", "click", "c.1", [n])}>${b.text("c.0", [n])}</button>`;
    }, []],
    [() => (b) => {
      b.vary(1);
      b.enter("c0");
      const o = b.component("c.2");
      b.leave();
      b.vary(-1);
      return o;
    }, []],
    // c.4: the branch.
    [(open) => (b) => {
      let o = "";
      if (open.get()) {
        b.enter("i0b0");
        o += '<li id="a">';
        b.enter("c1");
        o += b.component("c.3");
        b.leave();
        o += "</li>";
        b.leave();
      }
      return o;
    }, ["sb"]],
    // c.5: the list, each row keyed by its element's id.
    [(rows) => (b) => {
      let o = "";
      b.enter("l0");
      o += b.list();
      for (const r of rows.get()) {
        b.row(o.length, r);
        o += `<li id="${b.esc(r)}">`;
        b.vary(1);
        b.enter("c1");
        o += b.component("c.3");
        b.leave();
        b.vary(-1);
        o += "</li>";
        b.rowEnd(o.length);
      }
      o += b.listEnd();
      b.leave();
      return o;
    }, ["s[t]"]],
  ],
};

/**
 * board returns the server's markup of the shard's content for the signals a
 * request sent: the shard's own State "1:0", which the block ref reads, then
 * an element with a counter for each id that shown gives for its value,
 * between the comments of a list with list. Each State takes the next number
 * and the value sent under it, else its initial one.
 */
const board = (ref, type, initial, shown, list = false) => (sent) => {
  let next = 0;
  const state = (typ, first) => {
    const id = `1:${next++}`;
    return [id, typ, sent[id]?.[0] === typ ? sent[id][1] : first];
  };
  const own = state(type, initial);
  const ids = [];
  const items = shown(own[2]).map((id) => {
    const n = state("i", "0");
    ids.push(n[0]);
    const payload = JSON.stringify([n]);
    return `<li id="${id}"><button data-ts-c.1="e click ${payload.replaceAll('"', "&#34;")}"><!--ts$ c.0 ${payload}-->${n[2]}<!--/ts$--></button></li>`;
  });
  const content = list ? `<!--ts%r -->${items.join("")}<!--/ts%r-->` : items.join("");
  const end = ids.length === 0 ? "" : ` ${JSON.stringify(ids)}`;
  return `<!--ts% ${ref} ${JSON.stringify([own])}-->${content}<!--/ts%${end}-->`;
};

const branch = (open) => board("c.4", "b", open, (value) => (value ? ["a"] : []));
const rows = board("c.5", "[t]", ["a", "b"], (value) => value, true);

/** shardPage binds a page with the shard of the signal 0, whose content and answers render makes. */
const shardPage = (t, render) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch((r) => [200, "text/html; charset=utf-8", render(r.body.signals)]);
  const main = h("main", {}, ...parseFake(`<!--ts# board 1 [[0,"t",""]]-->${render({})}<!--/ts#-->`));
  const doc = makeDocument(main);
  parsing(doc);
  const owner = start(doc, table, { fetch });
  const items = () => main.childNodes.filter((n) => n.nodeType === 1);
  const button = (id) => items().find((n) => n.getAttribute("id") === id).childNodes[0];
  return {
    errors,
    /** shown returns each counter as ID=VALUE. */
    shown: () => items().map((n) => `${n.getAttribute("id")}=${n.textContent}`),
    async click(id, times) {
      for (let i = 0; i < times; i++) button(id).dispatch("click");
      await settle();
    },
    /** set sets the shard's own State, which the block follows with no request. */
    async set(value) {
      owner.signals.get('"1:0"').set(value);
      await settle();
    },
    /** answer changes the shard's argument and returns the state its request carried. */
    async answer() {
      const before = requests.length;
      owner.signals.get("0").set("go");
      await settle();
      assert.equal(requests.length, before + 1);
      return requests.at(-1).body.signals;
    },
  };
};

test("a State in a shard's block keeps its value over an answer while the block shows what the server rendered", async (t) => {
  const p = shardPage(t, branch(true));
  await p.click("a", 5);
  assert.deepEqual(await p.answer(), { "1:0": ["b", true], "1:1": ["i", "5"] });
  assert.deepEqual(p.shown(), ["a=5"]);
  assert.deepEqual(p.errors, []);
});

// The slot of the counter is dropped with its branch and made again with no
// identity, so it is never sent; the registry still holds the signal the
// server declared, at 5, which is sent for it. The visitor's 7 is lost.
test("known: a State the generator does not see in a shard's block shows an old value after its branch closed and opened", async (t) => {
  const p = shardPage(t, branch(true));
  await p.click("a", 5);
  await p.set(false);
  await p.set(true);
  assert.deepEqual(p.shown(), ["a=0"]);
  await p.click("a", 7);
  assert.deepEqual(p.shown(), ["a=7"]);
  assert.deepEqual(await p.answer(), { "1:0": ["b", true], "1:1": ["i", "5"] });
  assert.deepEqual(p.shown(), ["a=5"], "7 is right");
  assert.deepEqual(p.errors, []);
});

// A counter the browser made has no identity: nothing is sent for it.
test("known: a State the generator does not see in a shard's block starts again when the server never rendered its branch", async (t) => {
  const p = shardPage(t, branch(false));
  await p.set(true);
  await p.click("a", 7);
  assert.deepEqual(p.shown(), ["a=7"]);
  assert.deepEqual(await p.answer(), { "1:0": ["b", true] });
  assert.deepEqual(p.shown(), ["a=0"], "7 is right");
  assert.deepEqual(p.errors, []);
});

// Both values are sent under the numbers of the last answer; the server now
// renders b first and gives it the number a had.
test("known: a State the generator does not see in a shard's block takes the value of a removed row before it", async (t) => {
  const p = shardPage(t, rows);
  await p.click("a", 5);
  await p.click("b", 7);
  await p.set(["b"]);
  assert.deepEqual(p.shown(), ["b=7"]);
  assert.deepEqual(await p.answer(), { "1:0": ["[t]", ["b"]], "1:1": ["i", "5"], "1:2": ["i", "7"] });
  assert.deepEqual(p.shown(), ["b=5"], "7 is right");
  assert.deepEqual(p.errors, []);
});
