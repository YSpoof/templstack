// A shard's update inside a view transition (add-view-transitions): opted in
// around the shard, not by html; unchanged answers not animated; a first
// load animated; re-checks inside the update; focus restored inside.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock, settle } from "./taskEnd.mjs";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { withTransitions } from "./transitionFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const shard = (name, instance, words, payload, ...content) => [comment(`ts# ${[name, instance, ...words].join(" ")} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];
const html = (text) => [200, "text/html", text];
const opted = { "data-templstack-transition": "" };

// page binds a document with a shard "results" whose argument is signal 0,
// inside an element with attributes around; shard requests answer "<new>"
// unless answer says otherwise.
const page = ({ around = opted, root = {}, answer = () => html("<new>"), words = [], content = ["old"], hold = false, stall = null } = {}) => {
  const { fetch, requests } = fakeFetch(answer);
  const doc = makeDocument(h("html", root, h("section", around, shard("results", "1", words, [[0, "i", "0"]], ...content))));
  doc.fragments.set("<new>", () => [h("p", {}, "new")]);
  doc.fragments.set("<same>", () => [h("p", {}, "same")]);
  const calls = withTransitions(doc, { hold, stall });
  const owner = start(doc, {}, { fetch });
  return { doc, owner, calls, requests };
};

const flush = async () => {
  await settle();
  await settle();
  await settle();
};

// Scenario "Results that fade".
test("a shard that opted in updates inside a transition of type shard", async () => {
  const { doc, owner, calls } = page();
  owner.signals.get("0").set(1n);
  await flush();
  assert.equal(calls.length, 1);
  assert.deepEqual(calls[0].types, ["shard"]);
  assert.equal(doc.textContent, "new");
});

// Scenario "Page-wide setting only", and off.
test("html alone does not animate a shard; off around it wins", async () => {
  for (const options of [{ around: {}, root: opted }, { around: { "data-templstack-transition": "off" }, root: opted }]) {
    const { doc, owner, calls } = page(options);
    owner.signals.get("0").set(1n);
    await flush();
    assert.equal(calls.length, 0);
    assert.equal(doc.textContent, "new");
  }
});

// Scenario "Unchanged poll": the same content with another token.
test("an answer equal to the last one, the token aside, is not animated", async () => {
  let n = 0;
  const answer = () => [200, "text/html", "<same>", "", { "X-Templstack-Token": `TOKEN${n++}` }];
  const { owner, calls, doc } = page({ answer });
  doc.fragments.set("<same>", () => [h("p", {}, "same")]);
  owner.signals.get("0").set(1n);
  await flush();
  owner.signals.get("0").set(2n);
  await flush();
  assert.equal(calls.length, 1, "the first answer is a change, the second is not");
  assert.equal(doc.textContent, "same");
});

// fix-shard-state-travels: an answer whose markup is the last one's, its
// table aside (state no marker reads, as a count of renders, advances on
// every render), changes nothing shown and is not animated.
test("an answer equal to the last one but for its table is not animated", async () => {
  let n = 0;
  const text = (i) => `<same><!--ts= TOKEN${i} {"s":[["1:0","i","${i}"]]}-->`;
  const answer = () => [200, "text/html", text(n), "", { "X-Templstack-Token": `TOKEN${n++}` }];
  const { owner, calls, doc } = page({ answer });
  for (const i of [0, 1]) doc.fragments.set(text(i), () => [h("p", {}, "same"), comment(`ts= TOKEN${i} {"s":[["1:0","i","${i}"]]}`)]);
  owner.signals.get("0").set(1n);
  await flush();
  owner.signals.get("0").set(2n);
  await flush();
  assert.equal(calls.length, 1, "the first answer is a change, the second is not");
  assert.equal(doc.textContent, "same");
});

// Scenario "Deferred part arrives".
test("a deferred part's first load is animated", async () => {
  const { doc, calls } = page({ words: ["defer"], content: [h("p", {}, "loading")] });
  await flush();
  assert.equal(calls.length, 1);
  assert.equal(doc.textContent, "new");
});

// An answer superseded, or a shard released, before the update ran
// changes nothing.
test("an update that runs after a newer request, or after the release, changes nothing", async () => {
  const superseded = page({ hold: true, answer: () => null });
  superseded.owner.signals.get("0").set(1n);
  await flush();
  superseded.requests[0].respond(...html("<new>"));
  await flush();
  assert.equal(superseded.calls.length, 1, "the transition waits for its update");
  superseded.owner.signals.get("0").set(2n);
  await flush();
  superseded.calls[0].release();
  await flush();
  assert.equal(superseded.doc.textContent, "old", "the old answer was not put in place");
  const released = page({ hold: true });
  released.owner.signals.get("0").set(1n);
  await flush();
  released.owner.dispose();
  released.calls[0].release();
  await flush();
  assert.equal(released.doc.textContent, "old");
});

// Scenario "Typing in a search shard".
test("focus and caret are restored inside the update", async () => {
  const field = h("input", { id: "q" });
  const { doc, owner, calls } = page({ content: [field], answer: () => html("<field>"), hold: true });
  doc.fragments.set("<field>", () => [h("input", { id: "q" })]);
  field.focus();
  field.typeInto("go", 1, 2);
  owner.signals.get("0").set(1n);
  await flush();
  calls[0].release();
  assert.equal(doc.activeElement, field, "in place when the update returns, before any capture");
  assert.deepEqual([field.selectionStart, field.selectionEnd], [1, 2]);
});

// Without a transition the order is the one before view transitions: a
// replacement that queues a follow-up request (a value the visitor changed
// meanwhile) still records its own success first: the failure clears.
test("without a transition a success is recorded before the follow-up it queues", async () => {
  const { fetch, requests } = fakeFetch();
  const local = [comment('ts$ a.0 ["results"]'), "", comment("/ts$")];
  const doc = makeDocument(h("html", {}, local, h("section", {}, shard("results", "1", [], [[0, "i", "0"]], comment('ts$ a.1 [["1:0","i","0"]]'), "0", comment("/ts$")))));
  doc.fragments.set("<v5>", () => [comment('ts$ a.1 [["1:0","i","5"]]'), "5", comment("/ts$")]);
  const table = { a: [[(r) => r.failed(), "h"], [(n) => n.get(), "s"]] };
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set(1n);
  await flush();
  requests[0].respond(500, "text/plain", "");
  await flush();
  assert.match(doc.textContent, /^status 500/);
  owner.signals.get("0").set(2n);
  await flush();
  owner.signals.get('"1:0"').set(9n); // the visitor's value, kept over the answer's 5
  requests[1].respond(200, "text/html", "<v5>");
  await flush();
  assert.equal(requests.length, 3, "the follow-up for the kept value");
  assert.match(doc.textContent, /^9/, "the failure was cleared by the success");
});

// An update superseded before it ran did not change the screen: the next
// answer with the same content still changes it, and is animated.
test("the content of an update that never ran does not count as shown", async () => {
  const { doc, owner, calls, requests } = page({ hold: true, answer: () => null });
  owner.signals.get("0").set(1n);
  await flush();
  requests[0].respond(200, "text/html", "<new>");
  await flush();
  assert.equal(calls.length, 1);
  owner.signals.get("0").set(2n); // supersedes the first, held before its update
  await flush();
  calls[0].release();
  await flush();
  assert.equal(doc.textContent, "old");
  requests[1].respond(200, "text/html", "<new>");
  await flush();
  assert.equal(calls.length, 2, "animated: the screen changes");
  calls[1].release();
  await flush();
  assert.equal(doc.textContent, "new");
});

// A browser that renders no frame never calls the update: the shard's
// answer goes in without the transition after 500 ms, once.
test("a shard update whose transition the browser never runs goes in without it", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const { doc, owner, calls } = page({ stall: "never" });
  owner.signals.get("0").set(1n);
  await flush();
  assert.equal(calls.length, 1);
  assert.equal(doc.textContent, "old");
  mock.timers.tick(500);
  await flush();
  mock.timers.tick(100);
  await flush();
  assert.equal(doc.textContent, "new");
  calls[0].release(); // the browser's call, late: nothing more
  await flush();
  assert.equal(doc.textContent, "new");
});
