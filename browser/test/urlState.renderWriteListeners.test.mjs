// What a render after a write of a render key waited for leaves no listener
// behind (renderHold.js). removeEventListener takes a listener of the capture
// phase away only when it is told so: the fake DOM, which does not ask, is
// made strict here, before anything listens, so this has a file of its own.
// They are on the window, or on the document where the fake window has none
// (dom.js watch): counted are the listeners of both.
import { test } from "node:test";
import assert from "node:assert/strict";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { Node } from "./fakeNode.mjs";
import { shown } from "./keepStatePages.mjs";
import { open } from "./renderWriteFake.mjs";

const captures = (options) => options === true || options?.capture === true;
const listened = new WeakMap(); // listener -> whether of the capture phase
const counted = new Map(); // type -> how many listeners the document and the window have
const count = (node, type, more) => [0, 9].includes(node.nodeType) && counted.set(type, (counted.get(type) ?? 0) + more);
const { addEventListener, removeEventListener } = Node.prototype;
Node.prototype.addEventListener = function (type, listener, options) {
  listened.set(listener, captures(options));
  count(this, type, 1);
  return addEventListener.call(this, type, listener, options);
};
Node.prototype.removeEventListener = function (type, listener, options) {
  if (listened.get(listener) !== captures(options)) return;
  const before = this.listenerCount(type);
  removeEventListener.call(this, type, listener, options);
  count(this, type, this.listenerCount(type) - before);
};

for (const driver of ["history", "api"]) {
  test(`${driver}: what a render waited for leaves no listener behind`, async (t) => {
    const s = await open(t, driver, { box: "id" });
    const counts = () => ["compositionend", "pointerup", "pointercancel", "click", "change", "input"].map((type) => [type, counted.get(type) ?? 0]);
    const before = counts();
    const send = (type, more = {}) => s.doc.dispatchEvent({ type, target: s.box(), ...more });
    s.type("a");
    send("compositionstart");
    await s.wait(queryWriteDelay);
    assert.equal(shown(s.doc), "0 false  1", "waits for the composition");
    send("compositionend");
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false a 1");
    send("pointerdown", { button: 0 });
    s.signal("q").set("ab");
    await s.wait(queryWriteGap);
    assert.equal(shown(s.doc), "0 false a 1", "waits for the pointer");
    send("pointerup");
    await s.wait(0);
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false ab 1");
    assert.deepEqual(counts(), before);
  });
}
