// Details bindings (add-details-binding): data-ts-model on a details element
// with a bool signal binds its open state in both directions.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock, settle } from "./taskEnd.mjs";
import { setTimeout as waitFor } from "node:timers/promises";
import { effect } from "../reactive.js";
import { captureErrors, start } from "./testStart.mjs";
import { Element, comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { append } from "./fakeBuild.mjs";
import "./fakeDomExtra.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

/**
 * Details stands for a details element as browsers have it: open reflects
 * the open attribute; each change of it, by any means, queues one toggle
 * event a task later (one for several changes in a task); opening one of a
 * named group closes the others of the document.
 */
class Details extends Element {
  #queued = false;
  #held = null;
  toggles = 0; // the toggle events dispatched
  hold = false; // when set, a queued toggle waits for release(), not a task

  constructor() {
    super("details");
  }

  get open() {
    return this.getAttribute("open") !== null;
  }

  set open(on) {
    if (on) this.setAttribute("open", "");
    else this.removeAttribute("open");
  }

  setAttribute(name, value) {
    const was = this.open;
    super.setAttribute(name, value);
    this.#changed(was);
  }

  removeAttribute(name) {
    const was = this.open;
    super.removeAttribute(name);
    this.#changed(was);
  }

  #changed(was) {
    if (was === this.open) return;
    const group = this.getAttribute("name");
    if (this.open && group !== null) {
      for (const other of this.ownerDocument?.querySelectorAll(`details[name=${group}]`) ?? []) if (other !== this) other.open = false;
    }
    if (this.#queued) return;
    this.#queued = true;
    const fire = () => {
      this.#queued = false;
      this.toggles++;
      this.dispatch("toggle");
    };
    if (this.hold) this.#held = fire;
    else setTimeout(fire, 0);
  }

  /** release dispatches the toggle held back by hold. */
  release() {
    const fire = this.#held;
    this.#held = null;
    fire?.();
  }
}

/** details builds a Details as h builds an element. */
const details = (attributes = {}, ...children) => {
  const el = new Details();
  for (const [name, value] of Object.entries(attributes)) el.setAttribute(name, value);
  return append(el, children);
};

const model = (payload) => ({ "data-ts-model": JSON.stringify(payload) });

/** tasks lets the queued toggle events fire. */
const tasks = () => waitFor(5);

/** counted counts the runs of a reader of s. */
const counted = (s) => {
  const reads = { runs: 0 };
  effect(() => {
    s.get();
    reads.runs++;
  });
  return reads;
};

// Scenarios "Visitor opens" and "Handler closes".
test("a details element and a bool signal follow each other", async () => {
  const el = details(model([[0, "b", false]]), h("summary", {}, "more"));
  const s = start(makeDocument(el), {}).signals.get("0");
  await tasks();
  el.open = true; // the visitor clicks the summary
  await tasks();
  assert.equal(s.get(), true);
  s.set(false);
  await settle();
  assert.equal(el.open, false);
  s.set(true);
  await settle();
  assert.equal(el.open, true);
});

test("the server's open stands for a true signal; a false one closes the element", async () => {
  const shown = details({ open: "", ...model([[0, "b", true]]) });
  const closed = details({ open: "", ...model([[1, "b", false]]) });
  const { signals } = start(makeDocument(shown, closed), {});
  await tasks();
  assert.deepEqual([shown.open, closed.open], [true, false]);
  assert.deepEqual([signals.get("0").get(), signals.get("1").get()], [true, false]);
});

// A signal the page's code cannot write (rx.Leader, tabState.js readOnly).
test("a details element whose write is refused is put back, open or closed", async (t) => {
  const errors = captureErrors(t);
  for (const leads of [false, true]) {
    const el = details({ ...(leads ? { open: "" } : {}), ...model([[0, "b", leads]]) });
    const s = start(makeDocument(el), {}).signals.get("0");
    const { set } = s;
    let refused = 0;
    s.set = () => refused++;
    await tasks();
    el.open = !leads; // the visitor clicks the summary
    await tasks();
    assert.deepEqual([el.open, s.get(), refused], [leads, leads, 1]);
    set(!leads);
    await settle();
    await tasks();
    assert.deepEqual([el.open, refused], [!leads, 1], "it still follows the signal");
  }
  assert.deepEqual(errors, []);
});

// The toggle the runtime's own write causes writes nothing, also when
// several writes come before it.
test("the runtime's own write sets nothing new: no loop", async () => {
  const el = details(model([[0, "b", false]]));
  const s = start(makeDocument(el), {}).signals.get("0");
  await tasks();
  const reads = counted(s);
  s.set(true);
  await settle();
  await tasks();
  assert.deepEqual([el.toggles, reads.runs, s.get()], [1, 2, true]);
  s.set(false);
  await settle();
  s.set(true);
  await settle();
  s.set(false);
  await settle();
  await tasks();
  // The toggles of those writes, one or several by the timing of the tasks,
  // each read the state when they fire.
  assert.deepEqual([reads.runs, s.get(), el.open], [5, false, false], "no write of a stale state");
});

// Scenario "Two elements on one signal".
test("two details on one signal open and close together", async () => {
  const a = details(model([[0, "b", false]]));
  const b = details(model([[0, "b", false]]));
  const s = start(makeDocument(a, b), {}).signals.get("0");
  await tasks();
  const reads = counted(s);
  a.open = true;
  await tasks();
  await tasks();
  assert.deepEqual([a.open, b.open, s.get(), reads.runs], [true, true, true, 2]);
  b.open = false;
  await tasks();
  await tasks();
  assert.deepEqual([a.open, b.open, s.get(), reads.runs], [false, false, false, 3]);
});

// Scenario "Named group".
test("each signal of a named group follows when the browser closes the others", async () => {
  const group = [true, false, false].map((open, i) => details({ name: "faq", ...model([[i, "b", open]]) }));
  const { signals } = start(makeDocument(...group), {});
  const values = () => ["0", "1", "2"].map((id) => signals.get(id).get());
  await tasks();
  assert.deepEqual(group.map((el) => el.open), [true, false, false]);
  group[1].open = true; // the visitor opens the second; the browser closes the first
  await tasks();
  assert.deepEqual(values(), [false, true, false]);
  signals.get("2").set(true); // a handler opens the third
  await settle();
  await tasks();
  assert.deepEqual(group.map((el) => el.open), [false, false, true]);
  assert.deepEqual(values(), [false, false, true]);
});

// One signal shared by the details of a named group can never hold true:
// opening one opens the others, the browser closes all but the last opened,
// and the toggle of a closed one writes false (docs/bindings.md).
test("one signal on a named group ends closed", async () => {
  const group = [0, 1].map(() => details({ name: "faq", ...model([[0, "b", false]]) }));
  const s = start(makeDocument(...group), {}).signals.get("0");
  await tasks();
  group[0].open = true; // the visitor opens the first
  for (let i = 0; i < 4; i++) await tasks();
  assert.deepEqual([group.map((el) => el.open), s.get()], [[false, false], false]);
});

// A guess shown in the element (add-optimistic) is not taken for the
// visitor's toggle: its layer stays.
test("a guess shown in the element is not ended by its toggle", async () => {
  const never = Promise.withResolvers().promise;
  const open = [0, "b", false];
  const table = { c: [[(d) => async (e$, run$) => { d.optimistic(true, run$); await never; }, "s"]] };
  const button = h("button", on("click", "c.0", [open]));
  const el = details(model([open]));
  const s = start(makeDocument(button, el), table).signals.get("0");
  button.dispatch("click");
  await settle();
  await tasks();
  assert.deepEqual([el.open, s.get(), s.value()], [true, true, false]);
});

// Requirement "A bound details works as a bound checkbox": a field of a
// struct and a field of a row.
test("BindField and BindAt bind a details to a bool field", async () => {
  const panel = details(model([[0, "{Title:t,Open:b}", { Title: "a", Open: false }], ["Open"]]));
  const row = details(model([[1, "[{Key:i,Open:b}]", [{ Key: "1", Open: false }, { Key: "2", Open: true }]], "2", "Open"]));
  const { signals } = start(makeDocument(panel, row), {});
  await tasks();
  assert.deepEqual([panel.open, row.open], [false, true]);
  panel.open = true;
  row.open = false;
  await tasks();
  assert.deepEqual(signals.get("0").value(), { Title: "a", Open: true });
  assert.deepEqual(signals.get("1").value().map((r) => r.Open), [false, false]);
});

test("a details with a signal that is no bool, or with options, is reported and skipped", async (t) => {
  const errors = captureErrors(t);
  const text = details(model([[0, "t", "a"]]));
  const lazy = details({ "data-ts-model": `${JSON.stringify([[1, "b", false]])} lazy` });
  start(makeDocument(text, lazy), {});
  assert.deepEqual(errors.map(([message]) => message), ["templstack: binding data-ts-model skipped", "templstack: binding data-ts-model skipped"]);
  lazy.open = true;
  await tasks();
});

// A shard rendered again keeps the element and its live open (morph.js);
// the new binding shows the signal, as for a bound checkbox: the visitor's
// state, which the request carries, unless the server renders another value
// for a signal the visitor left alone since the request.
test("a shard rendered again keeps the visitor's open; another server value is shown", async () => {
  const { fetch, requests } = fakeFetch();
  const answer = (open) => () => [h("details", model([["1:0", "b", open]]), h("summary", {}, "more"))];
  const el = details(model([["1:0", "b", false]]), h("summary", {}, "more"));
  const main = h("main", {}, comment('ts# panel 1 [[0,"t",""]]'), el, comment("/ts#"));
  const doc = makeDocument(main);
  const { signals } = start(doc, {}, { fetch });
  const render = async (round, build) => {
    signals.get("0").set(`round ${round}`);
    await settle();
    doc.fragments.set("again", build);
    requests.at(-1).respond(200, "text/html", "again", "");
    await settle();
    await tasks();
  };
  await tasks();
  el.open = true; // the visitor opens it
  await tasks();
  const state = signals.get('"1:0"');
  assert.equal(state.get(), true);
  for (const round of [1, 2, 3]) {
    await render(round, answer(true));
    assert.equal(main.childNodes[1], el, `round ${round}: the same element`);
    assert.deepEqual([el.open, state.get()], [true, true], `round ${round}`);
  }
  await render(4, answer(false));
  assert.equal(main.childNodes[1], el);
  assert.deepEqual([el.open, state.get()], [false, false], "the server's value for a signal the visitor left alone");
});

// A shard answer handled between the visitor's click and its toggle task
// disposes the binding that would have read the toggle: the visitor's state
// is read then, so the new binding does not put the old one back, and the
// shard asks again with it (wire.js, kept).
test("a toggle not yet dispatched when its shard is rendered again is kept", async () => {
  const { fetch, requests } = fakeFetch();
  const el = details({ open: "", ...model([["1:0", "b", true]]) }, h("summary", {}, "more"));
  const main = h("main", {}, comment('ts# panel 1 [[0,"t",""]]'), el, comment("/ts#"));
  const doc = makeDocument(main);
  const { signals } = start(doc, {}, { fetch });
  await tasks();
  const state = signals.get('"1:0"');
  signals.get("0").set("round 1"); // a request leaves with the element open
  await settle();
  const sent = requests.length;
  el.hold = true;
  el.open = false; // the visitor closes it; its toggle waits
  doc.fragments.set("again", () => [h("details", model([["1:0", "b", true]]), h("summary", {}, "more"))]);
  requests.at(-1).respond(200, "text/html", "again", "");
  await settle();
  await tasks(); // the answer is handled; the toggle still waits
  assert.equal(main.childNodes[1], el);
  el.hold = false;
  el.release();
  await tasks();
  assert.deepEqual([el.open, state.get()], [false, false]);
  assert.equal(requests.length, sent + 1, "the shard asks again with the visitor's state");
});

// click plays a click on a checkbox as a browser does: the state changes
// first, then click and change fire (runtime.model.test.mjs).
const click = (el, checked) => {
  el.checked = checked;
  el.dispatch("click", { defaultPrevented: false });
  el.dispatch("change");
};

// A click on a checkbox of the signal leaves the details alone until the
// click's task (model.js, clicking): a shard answer handled before that task
// finds the details behind the signal, which is no change of the visitor's.
test("a click on a checkbox of the signal is kept when its shard is rendered again before the click's task", async (t) => {
  const { fetch, requests } = fakeFetch();
  const bound = (open) => [details(model([["1:0", "b", open]])), h("input", { type: "checkbox", ...model([["1:0", "b", open]]) })];
  const [el, box] = bound(false);
  const main = h("main", {}, comment('ts# panel 1 [[0,"t",""]]'), el, box, comment("/ts#"));
  const doc = makeDocument(main);
  const { signals } = start(doc, {}, { fetch });
  await tasks();
  const state = signals.get('"1:0"');
  // The clock first: the request's time limit is set and cleared on it.
  clock(t, { apis: ["setTimeout"] });
  signals.get("0").set("round 1"); // a request leaves with the details closed
  await settle();
  click(box, true); // the click's task waits for the tick
  assert.equal(state.get(), true);
  doc.fragments.set("again", () => bound(false));
  requests.at(-1).respond(200, "text/html", "again", "");
  await settle();
  await settle();
  assert.equal(main.childNodes[1], el);
  assert.equal(state.get(), true, "the click stays");
  mock.timers.tick(5);
  mock.timers.reset();
  await settle();
  await tasks();
  assert.deepEqual([state.get(), el.open, box.checked], [true, true, true]);
});
