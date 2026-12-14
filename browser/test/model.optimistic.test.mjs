// Bound fields end optimistic layers (add-optimistic): requirement "Bound
// fields end optimistic values".
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { h, makeDocument, on } from "./fakeDom.mjs";

// func() { title.SetOptimistic("Draft"); wait.Call() }: a guess whose run
// waits for an answer that never comes.
const never = new Promise(() => {});
const table = { c: [[(title) => async (e$, run$) => { title.optimistic("Draft", run$); await never; }, "s"]] };

const title = [0, "t", "a"];

const page = (options = "") => {
  const button = h("button", on("click", "c.0", [title]));
  const field = h("input", { "data-ts-model": options === "" ? JSON.stringify([title]) : `${JSON.stringify([title])} ${options}` });
  const { signals } = start(makeDocument(button, field), table);
  return { button, field, s: signals.get("0") };
};

// Scenario "Typing during a layer".
test("typing into a bound field ends the signal's layers", async () => {
  const { button, field, s } = page();
  button.dispatch("click");
  await settle();
  assert.equal(field.value, "Draft");
  field.typeInto("Notes", 5);
  await settle();
  assert.deepEqual([s.get(), s.value(), field.value], ["Notes", "Notes", "Notes"]);
});

// Scenario "Debounced field".
test("a debounced field ends the layers when its waiting write is made", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const { button, field, s } = page("debounce:300");
  button.dispatch("click");
  await settle();
  field.typeInto("Notes", 5);
  await settle();
  assert.deepEqual([s.get(), field.value], ["Draft", "Notes"]);
  t.mock.timers.tick(300);
  await settle();
  assert.deepEqual([s.get(), s.value(), field.value], ["Notes", "Notes", "Notes"]);
});

test("a click on a bound checkbox ends the layers", async () => {
  const done = [0, "b", false];
  const guess = { c: [[(d) => async (e$, run$) => { d.optimistic(true, run$); await never; }, "s"]] };
  const button = h("button", on("click", "c.0", [done]));
  const box = h("input", { type: "checkbox", "data-ts-model": JSON.stringify([done]) });
  const { signals } = start(makeDocument(button, box), guess);
  const s = signals.get("0");
  button.dispatch("click");
  await settle();
  assert.equal(box.checked, true);
  // The visitor unchecks it: the state changes, then click and change fire.
  box.checked = false;
  box.dispatch("click", { defaultPrevented: false });
  box.dispatch("change");
  await new Promise((resolve) => setTimeout(resolve, 5)); // past the runtime's task after a click
  assert.deepEqual([s.get(), s.value(), box.checked], [false, false, false]);
});

// A click the page cancels while a guess shows: the browser puts the box or
// radio back to the guess, and the guess must not become the value.
const later = () => Promise.withResolvers();
const task = () => new Promise((resolve) => setTimeout(resolve, 5)); // past the runtime's task after a click

test("a cancelled click on a bound checkbox or radio leaves the value, and the guess goes when its run fails", async () => {
  for (const kind of ["checkbox", "radio"]) {
    const answer = later();
    const guessTable = {
      c: [
        // func() { done.SetOptimistic(on); done.Set(save.Call()) }, as a handler that awaits answer
        [(d) => async (e$, run$) => { d.optimistic(kind === "checkbox" ? true : "b", run$); d.set(await answer.promise); }, "s"],
      ],
    };
    const entry = kind === "checkbox" ? [0, "b", false] : [0, "t", "a"];
    const button = h("button", on("click", "c.0", [entry]));
    const field = h("input", { type: kind, "data-ts-model": JSON.stringify(kind === "checkbox" ? [entry] : [entry, "b"]) });
    const other = kind === "radio" ? h("input", { type: "radio", "data-ts-model": JSON.stringify([entry, "a"]) }) : null;
    const { signals } = start(makeDocument(button, field, ...(other ? [other] : [])), guessTable);
    const s = signals.get("0");
    const start0 = s.value();
    button.dispatch("click");
    await settle();
    assert.equal(field.checked, true, `${kind}: the guess shows`);
    // The visitor clicks; a listener cancels it; the browser puts the state back.
    if (kind === "checkbox") field.checked = false;
    else {
      other.checked = true;
      field.checked = false;
    }
    const event = field.dispatch("click", { defaultPrevented: false });
    event.defaultPrevented = true; // a listener cancelled it
    if (kind === "radio") other.checked = false;
    field.checked = true;
    await task();
    assert.deepEqual([s.value(), s.get()], [start0, kind === "checkbox" ? true : "b"], `${kind}: the value stays, the guess shows`);
    answer.reject(new Error("status 500"));
    await settle();
    await settle();
    assert.deepEqual([s.value(), s.get(), field.checked], [start0, start0, false], `${kind}: the old value after the failure`);
  }
});

// A guess that does not fit a range field's step: the control shows it
// rounded, and the rounded guess must not become the value.
test("a number field's correction of a guess leaves the value", async () => {
  const answer = later();
  const guessTable = { c: [[(n) => async (e$, run$) => { n.optimistic(2.6, run$); n.set(await answer.promise); }, "s"]] };
  const entry = [0, "f", "1"];
  const button = h("button", on("click", "c.0", [entry]));
  const el = h("input", { type: "range", step: "1", "data-ts-model": JSON.stringify([entry]) });
  let shown = "1";
  Object.defineProperty(el, "value", { get: () => shown, set: (v) => (shown = String(Math.round(Number(v)))) });
  const { signals } = start(makeDocument(button, el), guessTable);
  const s = signals.get("0");
  button.dispatch("click");
  await settle();
  assert.equal(shown, "3", "the control shows the guess rounded");
  assert.deepEqual([s.value(), s.get()], [1, 2.6]);
  answer.reject(new Error("status 500"));
  await settle();
  await settle();
  assert.deepEqual([s.value(), s.get(), shown], [1, 1, "1"]);
});

// Scenario "Debounced field", with the run ending inside the delay: the
// field keeps what was typed and its write lands after the delay.
test("a layer that ends while a debounced write waits leaves the typed text", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  for (const [type, entry, typed, want] of [
    ["text", [0, "t", "a"], "Notes", "Notes"],
    ["number", [0, "i", "1"], "7", 7n],
  ]) {
    const answer = later();
    const guess = type === "text" ? "Draft" : 5n;
    const guessTable = { c: [[(v) => async (e$, run$) => { v.optimistic(guess, run$); await answer.promise; }, "s"]] };
    const button = h("button", on("click", "c.0", [entry]));
    const field = h("input", { type, "data-ts-model": `${JSON.stringify([entry])} debounce:300` });
    const { signals } = start(makeDocument(button, field), guessTable);
    const s = signals.get("0");
    button.dispatch("click");
    await settle();
    field.typeInto(typed, typed.length);
    answer.resolve();
    await settle();
    await settle();
    assert.equal(field.value, typed, `${type}: the typed text stays`);
    t.mock.timers.tick(300);
    await settle();
    assert.deepEqual([s.get(), s.value(), field.value], [want, want, typed], type);
  }
});
