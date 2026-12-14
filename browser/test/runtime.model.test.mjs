import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as waitFor } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, on } from "./fakeDom.mjs";

// model binds a field built by h(tag, attributes) to the payload's signal and
// returns the field, the signal and the document.
const model = (tag, attributes, payload) => {
  const el = h(tag, { ...attributes, "data-ts-model": JSON.stringify(payload) });
  const doc = makeDocument(el);
  const { signals } = start(doc, {});
  return { el, s: signals.get("0"), doc };
};

test("a text field and its signal follow each other", async () => {
  for (const [tag, attributes] of [
    ["input", {}],
    ["input", { type: "search" }],
    ["input", { type: "EMAIL" }],
    ["textarea", {}],
    ["select", {}],
  ]) {
    const { el, s } = model(tag, attributes, [[0, "t", "a"]]);
    assert.equal(el.value, "a", `${tag} is synced on the first run`);
    el.typeInto("ab", 2);
    assert.equal(s.get(), "ab");
    el.value = "abc";
    el.dispatch("change");
    assert.equal(s.get(), "abc");
    const writes = el.valueWrites;
    s.set("abc"); // what it shows already
    await settle();
    assert.equal(el.valueWrites, writes, "not rewritten when equal, so the cursor stays");
    s.set("x");
    await settle();
    assert.equal(el.value, "x");
  }
});

test("a text field shows the signal, not the state the browser restored", () => {
  const el = h("input", { value: "server", "data-ts-model": JSON.stringify([[0, "t", "signal"]]) });
  el.typeInto("restored", 3);
  start(makeDocument(el), {});
  assert.equal(el.value, "signal");
});

test("a checkbox and a bool signal follow each other on change", async () => {
  const { el, s } = model("input", { type: "checkbox" }, [[0, "b", true]]);
  assert.equal(el.checked, true);
  el.checked = false;
  el.dispatch("input");
  assert.equal(s.get(), true, "only change counts");
  el.dispatch("change");
  assert.equal(s.get(), false);
  s.set(true);
  await settle();
  assert.equal(el.checked, true);
});

test("an int number field parses what is typed", async () => {
  const { el, s } = model("input", { type: "number" }, [[0, "i", "5"]]);
  assert.equal(el.value, "5");
  for (const [typed, want] of [
    ["12", 12n],
    ["-3", -3n],
    ["", -3n],
    ["1.5", -3n],
    ["1e3", -3n],
    [" 4", -3n],
    ["9223372036854775807", 9223372036854775807n],
    ["9223372036854775808", 9223372036854775807n],
  ]) {
    el.typeInto(typed, typed.length);
    assert.equal(s.get(), want, JSON.stringify(typed));
  }
});

test("a float number or range field parses what is typed", async () => {
  for (const type of ["number", "range"]) {
    const { el, s } = model("input", { type }, [[0, "f", "0.5"]]);
    assert.equal(el.value, "0.5");
    for (const [typed, want] of [
      ["1.25", 1.25],
      ["", 1.25],
      ["abc", 1.25],
      ["Infinity", 1.25],
      ["NaN", 1.25],
      ["1e3", 1000],
      ["-0", -0],
    ]) {
      el.typeInto(typed, typed.length);
      assert.ok(Object.is(s.get(), want), `${type} ${JSON.stringify(typed)}`);
    }
  }
});

// Scenario "Number text in a string signal".
test("a string signal on a number or range field holds the text as reported", async () => {
  for (const type of ["number", "range"]) {
    const { el, s } = model("input", { type }, [[0, "t", "5"]]);
    assert.equal(el.value, "5");
    el.typeInto("1e3", 3);
    assert.equal(s.get(), "1e3", `${type}: the text as typed`);
    el.typeInto("", 0); // a number input reports "" for text that is no number
    assert.equal(s.get(), "", `${type}: empty for no number`);
    s.set("2.5");
    await settle();
    assert.equal(el.value, "2.5", `${type}: the signal's text`);
  }
});

/**
 * sanitizing makes the fake field correct what is written to its value, as a
 * range input does: the empty text becomes the default, a number is moved
 * into min and max.
 */
const sanitizing = (el, min, max, fallback) => {
  let proto = Object.getPrototypeOf(el);
  let own = Object.getOwnPropertyDescriptor(proto, "value");
  while (own === undefined) {
    proto = Object.getPrototypeOf(proto);
    own = Object.getOwnPropertyDescriptor(proto, "value");
  }
  const correct = (v) => (Number.isNaN(Number(v)) || v === "" ? fallback : String(Math.min(max, Math.max(min, Number(v)))));
  Object.defineProperty(el, "value", { get: () => own.get.call(el), set: (v) => own.set.call(el, correct(v)) });
  return el;
};

// A control that corrects what is written to it: the signal follows what it
// shows and submits, as a number field's does.
test("a string signal follows the correction of a range field", async () => {
  const el = sanitizing(h("input", { type: "range", min: "0", max: "100", "data-ts-model": JSON.stringify([[0, "t", "40"]]) }), 0, 100, "50");
  const s = start(makeDocument(el), {}).signals.get("0");
  assert.equal(el.value, "40");
  s.set("");
  await settle();
  assert.deepEqual([el.value, s.get()], ["50", "50"], "empty becomes the default");
  s.set("150");
  await settle();
  assert.deepEqual([el.value, s.get()], ["100", "100"], "moved to max");
  s.set("25");
  await settle();
  assert.deepEqual([el.value, s.get()], ["25", "25"]);
});

test("a correction does not end a guess shown over a string signal", async () => {
  const never = new Promise(() => {});
  const guess = { c: [[(t) => async (e$, run$) => { t.optimistic("150", run$); await never; }, "s"]] };
  const title = [0, "t", "40"];
  const button = h("button", on("click", "c.0", [title]));
  const el = sanitizing(h("input", { type: "range", min: "0", max: "100", "data-ts-model": JSON.stringify([title]) }), 0, 100, "50");
  const s = start(makeDocument(button, el), guess).signals.get("0");
  button.dispatch("click");
  await settle();
  assert.deepEqual([el.value, s.value()], ["100", "40"], "the signal's value is not corrected into the guess");
});

test("a focused number field is not rewritten while its text means the value", async () => {
  const { el, s, doc } = model("input", { type: "number" }, [[0, "f", "1"]]);
  doc.activeElement = el;
  el.typeInto("1.50", 4);
  assert.equal(s.get(), 1.5);
  await settle();
  assert.equal(el.value, "1.50", "the visitor's text stays");
  s.set(2);
  await settle();
  assert.equal(el.value, "2", "another value is shown even while focused");
  doc.activeElement = null;
  el.typeInto("2.0", 3);
  s.set(2.5);
  s.set(2);
  await settle();
  assert.equal(el.value, "2", "without focus the text form is shown");
});

test("a number field that corrects its value to its step sets the signal to what it shows", async () => {
  const el = h("input", { type: "range", step: "1", "data-ts-model": JSON.stringify([[0, "f", "1.5"]]) });
  // A control that rounds every value written to it to its step.
  let shown = "";
  let writes = 0;
  Object.defineProperty(el, "value", {
    get: () => shown,
    set: (v) => {
      writes++;
      shown = String(Math.round(Number(v)));
    },
  });
  const { signals } = start(makeDocument(el), {});
  const s = signals.get("0");
  assert.equal(s.get(), 2, "the start value did not fit; the signal follows the control");
  await settle();
  assert.equal(writes, 1, "no second write: the text already matches");
  s.set(3.4);
  await settle();
  assert.equal(s.get(), 3);
  assert.equal(shown, "3");
  assert.equal(writes, 2);
});

test("a radio group follows a string signal", async () => {
  const signal = [0, "t", "b"];
  const radios = ["a", "b", "c"].map((v) => h("input", { type: "radio", name: "r", value: v, "data-ts-model": JSON.stringify([signal, v]) }));
  const { signals } = start(makeDocument(...radios), {});
  const s = signals.get("0");
  assert.deepEqual(radios.map((r) => r.checked), [false, true, false]);
  radios[2].checked = true;
  radios[2].dispatch("change");
  assert.equal(s.get(), "c");
  await settle();
  assert.deepEqual(radios.map((r) => r.checked), [false, false, true]);
  radios[0].checked = false;
  radios[0].dispatch("change");
  assert.equal(s.get(), "c", "an unchecked radio does not write");
  s.set("a");
  await settle();
  assert.deepEqual(radios.map((r) => r.checked), [true, false, false]);
});

test("other combinations are reported and skipped", (t) => {
  const errors = captureErrors(t);
  const cases = [
    ["input", {}, [[0, "b", true]]], // text field with a bool
    ["input", { type: "checkbox" }, [[0, "t", "x"]]],
    ["input", { type: "radio" }, [[0, "t", "a"]]], // no value
    ["input", { type: "text" }, [[0, "t", "a"], "a"]], // a value on a text field
    ["input", { type: "radio" }, [[0, "i", "1"], "1"]],
    ["input", { type: "file" }, [[0, "t", ""]]],
    ["div", {}, [[0, "t", ""]]],
    ["select", { multiple: "" }, [[0, "t", ""]]],
    ["input", {}, [[0, "=", "a.0", []]]], // a computed cannot be written
    ["input", {}, []],
    ["input", {}, [[0, "t", "a"], 1]],
  ];
  for (const [tag, attributes, payload] of cases) model(tag, attributes, payload);
  start(makeDocument(h("input", { "data-ts-model": "[[0," })), {});
  assert.equal(errors.length, cases.length + 1);
  for (const [message] of errors) assert.equal(message, "templstack: binding data-ts-model skipped");
});

test("a disposed model neither listens nor follows", async () => {
  const el = h("input", { "data-ts-model": JSON.stringify([[0, "t", "a"]]) });
  const owner = start(makeDocument(el), {});
  owner.dispose();
  el.typeInto("b", 1);
  assert.equal(owner.signals.get("0").get(), "a");
  owner.signals.get("0").set("c");
  await settle();
  assert.equal(el.value, "b");
});

// A handler on the same element as a two-way binding sees the signal
// already updated, whichever attribute comes first: the binding's listeners
// are added before every handler's.
test("a handler on a bound element sees the updated signal, in either attribute order", () => {
  const table = { a: [[(log, value) => () => log.set(value.get()), "ss"]] };
  const cases = [
    ["input", {}, "input", [0, "t", "a"], [1, "t", ""], (el) => el.typeInto("ab", 2), "ab"],
    ["input", { type: "checkbox" }, "change", [0, "b", false], [1, "b", false], (el) => ((el.checked = true), el.dispatch("change")), true],
  ];
  for (const [tag, attributes, event, bound, log, act, want] of cases) {
    const handler = { "data-ts-a.0": `e ${event} ${JSON.stringify([log, bound])}` };
    const model = { "data-ts-model": JSON.stringify([bound]) };
    for (const [order, attrs] of [
      ["handler first", { ...attributes, ...handler, ...model }],
      ["binding first", { ...attributes, ...model, ...handler }],
    ]) {
      const el = h(tag, attrs);
      const { signals } = start(makeDocument(el), table);
      act(el);
      assert.equal(signals.get("1").get(), want, `${tag} ${attributes.type ?? "text"}, ${order}`);
    }
  }
});

test("a click handler on a bound checkbox or radio sees the signal updated; readers run once", async () => {
  for (const [attributes, bound, want, model] of [
    [{ type: "checkbox" }, [0, "b", false], true, [[0, "b", false]]],
    [{ type: "radio", value: "b" }, [0, "t", "a"], "b", [[0, "t", "a"], "b"]],
  ]) {
    let reads = 0;
    const table = {
      a: [
        [(log, value) => () => log.set(value.get()), "ss"],
        [(value) => (reads++, String(value.get())), "s"],
      ],
    };
    const log = [1, "t", ""];
    const el = h("input", { ...attributes, "data-ts-a.0": `e click ${JSON.stringify([log, bound])}`, "data-ts-model": JSON.stringify(model) });
    const doc = makeDocument(el, comment(`ts$ a.1 ${JSON.stringify([bound])}`), "", comment("/ts$"));
    const { signals } = start(doc, table);
    // A click: the state is new, click fires, then change.
    el.checked = true;
    el.dispatch("click");
    el.dispatch("change");
    await settle();
    assert.equal(signals.get("1").get(), want, attributes.type);
    assert.equal(reads, 2, `${attributes.type}: the reader ran once for the interaction`);
  }
});

// click plays a click on a checkbox or radio as a browser does: the state
// changes first, the click listeners run, and when one prevented the
// default the browser puts the state back after the dispatch; change fires
// only for a click that sticks. states lists [element, checked] to set
// before the click; prevent makes a listener cancel it.
const click = (el, states, prevent = false) => {
  const before = states.map(([radio]) => [radio, radio.checked]);
  for (const [radio, on] of states) radio.checked = on;
  const event = el.dispatch("click", { defaultPrevented: false });
  if (prevent) event.defaultPrevented = true;
  if (event.defaultPrevented) for (const [radio, on] of before) radio.checked = on;
  else el.dispatch("change");
};
const afterTask = () => waitFor(5); // past the runtime's task after a click

test("a cancelled click on a bound checkbox leaves signal and box agreeing; readers run once more only then", async () => {
  let reads = 0;
  const table = { a: [[(v) => (reads++, String(v.get())), "s"]] };
  const el = h("input", { type: "checkbox", "data-ts-model": JSON.stringify([[0, "b", false]]) });
  const doc = makeDocument(el, comment('ts$ a.0 [[0,"b",false]]'), "false", comment("/ts$"));
  const { signals } = start(doc, table);
  click(el, [[el, true]]); // a click that sticks
  await afterTask();
  assert.equal(signals.get("0").get(), true);
  assert.equal(reads, 2, "one run for the click");
  click(el, [[el, false]], true); // cancelled by a listener
  await afterTask();
  assert.equal(el.checked, true);
  assert.equal(signals.get("0").get(), true, "the signal follows the box back");
  assert.equal(reads, 4, "set on click, put back after the dispatch");
});

test("a click whose part of the page is released before the runtime's task writes nothing into the signal", async () => {
  const cases = [
    ["checkbox", [[0, "b", false]], false, true],
    ["radio", [[0, "t", ""], "on"], "", "on"],
  ];
  for (const [type, payload, unset, set] of cases) {
    const field = () => h("input", { type, "data-ts-model": JSON.stringify(payload) });
    const shown = field();
    const page = start(makeDocument(shown), {});
    const released = field();
    const part = start(makeDocument(released), {}, { signals: page.signals });
    click(released, [[released, true]], true);
    part.dispose();
    await afterTask();
    assert.equal(page.signals.get("0").get(), set, `${type}: not put back after the release`);
    assert.equal(shown.checked, true, `${type}: the other field shows the signal`);
    page.signals.get("0").set(unset);
    await settle();
    assert.equal(shown.checked, false, `${type}: the other field follows again`);
  }
});

test("a cancelled click in a radio group gives the signal back to the radio checked again", async () => {
  const radios = ["a", "b"].map((v) => h("input", { type: "radio", name: "r", value: v, "data-ts-model": JSON.stringify([[0, "t", "a"], v]) }));
  const { signals } = start(makeDocument(...radios), {});
  assert.deepEqual(radios.map((r) => r.checked), [true, false]);
  click(radios[1], [[radios[0], false], [radios[1], true]], true);
  await afterTask();
  assert.equal(signals.get("0").get(), "a");
  click(radios[1], [[radios[0], false], [radios[1], true]]);
  await afterTask();
  assert.equal(signals.get("0").get(), "b");
});

test("clicking the radio already checked runs no reader", async () => {
  let reads = 0;
  const table = { a: [[(v) => (reads++, v.get()), "s"]] };
  const radios = ["a", "b"].map((v) => h("input", { type: "radio", name: "r", value: v, "data-ts-model": JSON.stringify([[0, "t", "a"], v]) }));
  const doc = makeDocument(...radios, comment('ts$ a.0 [[0,"t","a"]]'), "a", comment("/ts$"));
  start(doc, table);
  click(radios[0], [[radios[0], true]]);
  await afterTask();
  assert.equal(reads, 1, "only the first run");
});

test("a cancelled click on a radio of a group where none was checked leaves the signal empty", async () => {
  const radios = ["a", "b"].map((v) => h("input", { type: "radio", name: "r", value: v, "data-ts-model": JSON.stringify([[0, "t", ""], v]) }));
  const { signals } = start(makeDocument(...radios), {});
  assert.deepEqual(radios.map((r) => r.checked), [false, false]);
  click(radios[1], [[radios[1], true]], true);
  await afterTask();
  assert.equal(signals.get("0").get(), "");
  assert.deepEqual(radios.map((r) => r.checked), [false, false], "the followers leave it unchecked");
});
