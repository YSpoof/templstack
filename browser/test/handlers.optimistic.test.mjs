// Runs of handlers and triggers (add-optimistic): requirements "Runs" and
// "How long an optimistic value shows" for calls that answer, fail, are
// dropped or replaced by their policy, and for streams. The functions are
// the translator's output for the Go given above each.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { IntersectionObserver, install, intersect, observing, resize } from "./fakeObservers.mjs";
import { streamFetch } from "./fakeStream.mjs";

const json = (value) => [200, "application/json", JSON.stringify(value)];
const reactive = (ref, payload, text) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];
const trigger = (field, ref, payload) => ({ [`data-ts-${ref}`]: `t ${field} ${JSON.stringify(payload)}` });

const table = {
  c: [
    // func() { done.SetOptimistic(!done.Get()); done.Set(toggle.Call(1)) }
    [(done, toggle) => async (e$, run$) => { done.optimistic((!done.get()), run$); done.set((await toggle.call(1n))); }, "sp"],
    [(done) => done.get(), "s"],
    // func() { n.SetOptimistic(n.Get() + 1); n.Set(p.Call()) }
    [(n, p) => async (e$, run$) => { n.optimistic($.add(n.get(), 1n), run$); n.set((await p.call())); }, "sp"],
    [(n) => n.get(), "s"],
    // func() { status.SetOptimistic("loading"); feed.Each(func(r string) { status.Set(r) }) }
    [(status, feed) => async (e$, run$) => { status.optimistic("loading", run$); (await feed.each((r) => { status.set(r); })); }, "sp"],
    // on.Visible(func() { n.SetOptimistic(5) }), on.SizeChange(func(w, h int) { n.SetOptimistic(w) })
    [(n) => (e$, run$) => { n.optimistic(5n, run$); }, "s"],
    [(n) => (w, h, run$) => { n.optimistic(w, run$); }, "s"],
    // on.Interval(time.Second, func() { status.SetOptimistic("saving"); status.Set(save.Call()) })
    [(status, save) => async (e$, run$) => { status.optimistic("saving", run$); status.set((await save.call())); }, "sp"],
  ],
};

// togglePage binds a button that guesses done and calls toggle, and a text
// of done, signal 0.
const togglePage = (fetch, entry = "toggle") => {
  const button = h("button", { ...on("click", "c.0", [[0, "b", false], entry]) });
  const text = h("span", {}, reactive("c.1", [[0, "b", false]], "false"));
  start(makeDocument(button, text), table, { fetch });
  return { click: () => button.dispatch("click"), text };
};

// Scenarios "Shown at once" and "Result written by the handler".
test("the guess shows at once and the answer follows without a flash", async () => {
  const { fetch, requests } = fakeFetch(null);
  const { click, text } = togglePage(fetch);
  click();
  await settle();
  assert.equal(text.textContent, "true");
  requests[0].respond(...json(["b", true]));
  const seen = [];
  for (let i = 0; i < 5; i++) {
    await settle();
    seen.push(text.textContent);
  }
  assert.deepEqual(seen, ["true", "true", "true", "true", "true"]);
});

// Scenario "Failed call".
test("a failed call shows the old value again", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const { click, text } = togglePage(fetch);
  click();
  await settle();
  assert.equal(text.textContent, "true");
  requests[0].respond(500, "text/plain", "");
  await settle();
  assert.equal(text.textContent, "false");
  assert.equal(errors.length, 1);
});

// counterPage binds a button that guesses n + 1 and calls the procedure of
// entry, and a text of n, signal 0 holding 10.
const counterPage = (t, entry) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const button = h("button", { ...on("click", "c.2", [[0, "i", "10"], entry]) });
  const text = h("span", {}, reactive("c.3", [[0, "i", "10"]], "10"));
  start(makeDocument(button, text), table, { fetch });
  return { click: () => button.dispatch("click"), text, requests };
};

// Scenario "First call fails".
test("overlapping runs: the first call fails, the second run's guess stays", async (t) => {
  const { click, text, requests } = counterPage(t, "p");
  click();
  click();
  await settle();
  assert.equal(text.textContent, "12");
  requests[0].respond(500, "text/plain", "");
  await settle();
  assert.equal(text.textContent, "12");
  requests[1].respond(...json(["i", "12"]));
  await settle();
  assert.equal(text.textContent, "12");
});

// Scenario "Dropped call".
test("a call its policy drops ends its run; the other run's guess shows again", async (t) => {
  const { click, text, requests } = counterPage(t, ["p", "drop"]);
  click();
  await settle();
  assert.equal(text.textContent, "11");
  click(); // guesses 12, then its call is dropped
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(text.textContent, "11");
  requests[0].respond(...json(["i", "11"]));
  await settle();
  assert.equal(text.textContent, "11");
});

// Scenario "Replaced call".
test("a call its policy replaces ends its run; the newer run's guess keeps showing", async (t) => {
  const { click, text, requests } = counterPage(t, ["p", "latest"]);
  click();
  click();
  await settle();
  assert.equal(requests.length, 2);
  assert.equal(requests[0].aborted, true);
  assert.equal(text.textContent, "12");
  requests[1].respond(...json(["i", "12"]));
  await settle();
  assert.equal(text.textContent, "12");
});

// Scenario "Stream": the values go under the layer; the end shows the last.
test("a run that reads a stream keeps its layer until the stream has ended", async (t) => {
  captureErrors(t);
  const { fetch, requests } = streamFetch();
  const button = h("button", { ...on("click", "c.4", [[0, "t", "idle"], "feed"]) });
  const text = h("span", {}, reactive("c.1", [[0, "t", "idle"]], "idle"));
  start(makeDocument(button, text), table, { fetch });
  button.dispatch("click");
  await settle();
  assert.equal(text.textContent, "loading");
  requests[0].respond(200);
  requests[0].send(`${JSON.stringify(["value", "t", "first"])}\n`);
  await settle();
  assert.equal(text.textContent, "loading");
  requests[0].send(`${JSON.stringify(["value", "t", "last"])}\n["end"]\n`);
  requests[0].close();
  await settle();
  await settle();
  assert.equal(text.textContent, "last");
});

// Requirement "Runs": a trigger gets its run after its arguments.
test("a visible trigger and a size trigger each get a run", async (t) => {
  install(t);
  const el = h("div", { ...trigger("visible", "c.5", [[0, "i", "0"]]), ...trigger("size", "c.6", [[0, "i", "0"]]) });
  const { signals } = start(makeDocument(el), table);
  const n = signals.get("0");
  assert.equal(observing(IntersectionObserver, el), 1);
  intersect(el, true);
  assert.equal(n.get(), 5n);
  await settle();
  assert.equal(n.get(), 0n);
  resize(el, 30, 40);
  assert.equal(n.get(), 30n);
  await settle();
  assert.deepEqual([n.get(), n.value()], [0n, 0n]);
});

// Scenario "A trigger's run".
test("an interval's guess shows while its call is under way and goes after a failure", async (t) => {
  captureErrors(t);
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const { fetch, requests } = fakeFetch(null);
  const status = [0, "t", "idle"];
  const el = h("p", trigger("interval/every:1000", "c.7", [status, "save"]));
  const text = h("span", {}, reactive("c.1", [status], "idle"));
  const owner = start(makeDocument(el, text), table, { fetch });
  t.after(() => owner.dispose());
  t.mock.timers.tick(1000);
  await settle();
  assert.equal(text.textContent, "saving");
  requests[0].respond(500, "text/plain", "");
  await settle();
  assert.equal(text.textContent, "idle");
});

// Scenario "Redirected call": the guess stays until the destination is shown.
test("a redirected call's guess shows until the destination is shown", async (t) => {
  captureErrors(t);
  const gone = [];
  $.navigateWith({
    go: (to) => {
      const shown = Promise.withResolvers();
      gone.push({ to, shown });
      return shown.promise;
    },
    back: () => {},
  });
  t.after(() => $.navigateWith(null));
  const { fetch, requests } = fakeFetch(null);
  const { click, text } = togglePage(fetch);
  click();
  await settle();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/signed-in" });
  await settle();
  assert.equal(gone.length, 1);
  assert.equal(text.textContent, "true", "the destination is not shown yet");
  gone[0].shown.resolve(false); // refused: the page stays, the run ends
  await settle();
  assert.equal(text.textContent, "false");
});

// Two toggles whose server handles A, then B: A's answer is true, B's
// false. Under Overlap both requests are under way at once, and when B's
// answer arrives first, A's is written last: the page ends on A's state,
// not the server's. Under Queue, B is sent after A has ended, so the
// answers come in order and the page ends on the server's state.
test("two toggles: Overlap may end on the wrong state when answers cross, Queue ends on the server's", async () => {
  for (const [entry, order, want] of [
    ["toggle", [0, 1], "false"],
    ["toggle", [1, 0], "true"], // the stale answer written last
    [["toggle", "queue"], [0, 1], "false"],
  ]) {
    const { fetch, requests } = fakeFetch(null);
    const { click, text } = togglePage(fetch, entry);
    click();
    click();
    await settle();
    assert.equal(text.textContent, "false", "two guesses: true, then false");
    const answers = [json(["b", true]), json(["b", false])];
    if (entry === "toggle") {
      assert.equal(requests.length, 2);
      for (const i of order) {
        requests[i].respond(...answers[i]);
        await settle();
      }
    } else {
      assert.equal(requests.length, 1, "queued: B waits for A");
      requests[0].respond(...answers[0]);
      await settle();
      await settle();
      assert.equal(requests.length, 2);
      requests[1].respond(...answers[1]);
      await settle();
    }
    await settle();
    assert.equal(text.textContent, want, `${JSON.stringify(entry)} ${order}`);
  }
});

// rx.Dispatch in an on.Visible or on.Interval handler dispatches from the
// trigger's element, as a handler's does from its element.
test("a trigger without arguments dispatches from its element", async (t) => {
  install(t);
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const errors = captureErrors(t);
  const fn = [() => (e$) => { $.dispatch(e$, "app:seen"); }, ""];
  const dispatching = { c: [fn, fn] };
  const el = h("div", { ...trigger("visible", "c.0", []), ...trigger("interval/every:1000", "c.1", []) });
  const heard = [];
  // The fake DOM does not bubble: the element's own listeners hear it.
  el.addEventListener("app:seen", (event) => heard.push([event.type, event.bubbles]));
  start(makeDocument(h("section", {}, el)), dispatching);
  intersect(el, true);
  t.mock.timers.tick(1000);
  await settle();
  assert.deepEqual(errors, []);
  assert.deepEqual(heard, [["app:seen", true], ["app:seen", true]]);
});
