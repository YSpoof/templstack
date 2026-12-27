// The write of a field bound with Lazy or Debounce while a pointer is held on
// another element (waitingWrites.js ripen): it waits for the first handler or the
// press's end, a second at most. That the click is not lost, and the order of
// a browser's events, is browser/e2e/pressWrite_e2e_test.go's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { mock } from "node:test";
import { setImmediate } from "node:timers/promises";
import { effect, flushNow, signal } from "../reactive.js";
import { start } from "./testStart.mjs";
import { clock } from "./taskEnd.mjs";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected

const text = [0, "t", "a"];
const other = [1, "t", ""];
const bound = (payload, options, attributes = {}) => ({ ...attributes, "data-ts-model": `${JSON.stringify(payload)}${options === "" ? "" : ` ${options}`}` });

// b0.0 copies the field's signal into a second one; b0.1 is a block whose
// button leaves with the signal's first value; b0.2 appends to the second;
// b0.3 is a block that holds the field and reads the second; b0.5 is one of two
// radio buttons that b0.4 checks.
const table = {
  b0: [
    [(s, out) => () => out.set(`${out.get()}[${s.get()}]`), "ss"],
    [(s, out) => (b) => (s.get() === "a" ? `<button${b.on("e", "click", "b0.0", [s, out])}${b.on("e", "click", "b0.2", [s, out])}></button>` : "<p></p>"), "ss"],
    [(s, out) => () => out.set(`${out.get()}(${s.get()})`), "ss"],
    [(s, out) => (b) => `<input${b.bind("value", s, "", "lazy")}><!--${out.get()}-->`, "ss"],
    [(pick, v) => pick.get() === v, ["st", "t"]],
    [(s, out, pick) => (b) => {
      const box = (v, more) => `<input type="radio"${b.attr("checked", false, "b0.4", [pick, v])}${more()}>`;
      return `<p>${box("x", () => b.on("e", "click", "b0.0", [s, out]))}${box("y", () => "")}${s.get()}</p>`;
    }, "sss"],
  ],
};
const handler = (event, ref = "b0.0") => ({ [`data-ts-${ref}`]: `e ${event} ${JSON.stringify([text, other])}` });

// opened is a page with a field bound with options, a button and more; send
// dispatches a pointer's event, value reads the field's signal.
const opened = (t, options, { attributes = {}, more = [], button = h("button", {}) } = {}) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const field = h("input", bound([text], options, attributes));
  const doc = makeDocument(h("html", {}, h("body", {}, field, button, ...more)));
  const view = withWindow(doc);
  const page = start(doc, table);
  const send = (type, target = button) => doc.dispatchEvent({ type, target, pointerId: 1, isPrimary: true, pointerType: "mouse", button: 0, ctrlKey: false });
  return { doc, view, page, field, button, send, value: () => page.signals.get("0").get(), copied: () => page.signals.get("1").get() };
};

const pass = async (ms) => {
  mock.timers.tick(ms);
  await setImmediate();
};
const released = async (p) => {
  p.send("pointerup");
  await pass(0);
  await pass(0);
};

// leave has the visitor type value and press the button: the field changes.
const leave = (p, value = "typed") => {
  p.field.typeInto(value, value.length);
  p.send("pointerdown");
  p.field.dispatch("change");
};

for (const options of ["lazy", "debounce:300"]) {
  test(`${options}: a change during a press on another element waits for its end`, async (t) => {
    const p = opened(t, options);
    leave(p);
    await pass(400);
    assert.equal(p.value(), "a", "held");
    await released(p);
    assert.equal(p.value(), "typed");
  });

  test(`${options}: a change during a press on the field itself, or after one, writes at once`, async (t) => {
    const p = opened(t, options);
    p.field.typeInto("own", 3);
    p.send("pointerdown", p.field);
    p.field.dispatch("change");
    assert.equal(p.value(), "own");
    await released(p);
    p.field.typeInto("after", 5);
    p.field.dispatch("change");
    assert.equal(p.value(), "after");
  });
}

test("the first handler that runs makes the write, and reads it", async (t) => {
  const p = opened(t, "lazy", { button: h("button", handler("click")) });
  leave(p);
  p.send("pointerup");
  p.button.dispatch("click");
  assert.deepEqual([p.value(), p.copied()], ["typed", "[typed]"]);
});

test("a press never let go holds a write for a second", async (t) => {
  const p = opened(t, "lazy");
  leave(p);
  await pass(999);
  assert.equal(p.value(), "a");
  await pass(1);
  assert.equal(p.value(), "typed");
});

test("a second press begun meanwhile holds the write on, within the same second", async (t) => {
  const p = opened(t, "lazy");
  leave(p);
  await pass(600);
  p.send("pointerdown");
  await pass(399);
  assert.equal(p.value(), "a");
  await pass(1);
  assert.equal(p.value(), "typed");
});

test("a debounce that ends during a press waits for the press, and typing on begins it anew", async (t) => {
  const p = opened(t, "debounce:300");
  p.field.typeInto("one", 3);
  p.send("pointerdown");
  await pass(300);
  assert.equal(p.value(), "a", "held");
  p.field.typeInto("two", 3);
  await released(p);
  assert.equal(p.value(), "a", "the delay after the last input");
  await pass(300);
  assert.equal(p.value(), "two");
});

test("a lazy field typed in again waits for its next change", async (t) => {
  const p = opened(t, "lazy");
  leave(p);
  p.field.typeInto("more", 4);
  await pass(2000);
  await released(p);
  assert.equal(p.value(), "a");
  p.field.dispatch("change");
  assert.equal(p.value(), "more");
});

test("two fields a press left are written at its end", async (t) => {
  const second = h("input", bound([other], "lazy"));
  const p = opened(t, "lazy", { more: [second] });
  second.typeInto("second", 6);
  leave(p);
  second.dispatch("change");
  assert.deepEqual([p.value(), p.copied()], ["a", ""]);
  await released(p);
  assert.deepEqual([p.value(), p.copied()], ["typed", "second"]);
});

test("of two fields of one signal the one left last has its text land", async (t) => {
  for (const end of [released, (p) => p.button.dispatch("click")]) {
    const second = h("input", bound([text], "lazy"));
    const p = opened(t, "lazy", { more: [second], button: h("button", handler("click")) });
    leave(p, "older");
    second.typeInto("newer", 5);
    second.dispatch("change");
    await end(p);
    assert.equal(p.value(), "newer");
    await pass(2000);
    assert.equal(p.value(), "newer");
    mock.timers.reset();
  }
});

test("a slider of the signal, itself delayed, whose change comes before the press's end has the last word", async (t) => {
  for (const options of ["lazy", "debounce:300"]) {
    const range = h("input", { type: "range", ...bound([text], options) });
    const p = opened(t, options, { more: [range] });
    p.field.typeInto("40", 2);
    p.send("pointerdown", range);
    p.field.dispatch("change");
    range.typeInto("70", 2);
    range.dispatch("change");
    assert.equal(p.value(), "70");
    p.send("pointerup", range);
    await pass(0);
    await pass(2000);
    assert.equal(p.value(), "70", options);
    mock.timers.reset();
  }
});

// A finger on a slider sends no mousedown, so the field keeps the focus and
// its typed text has had no change.
const typeFocused = (p, field, value) => {
  p.doc.activeElement = field;
  field.typeInto(value, value.length);
};

for (const options of ["lazy", "debounce:300"]) {
  for (const [what, delay, handlers] of [["slider", "", {}], ["slider as delayed", options, {}], ["slider with a handler", "", handler("input")]]) {
    test(`${options}: a ${what} moved while the field of its signal keeps the focus has the last word`, async (t) => {
      const range = h("input", { type: "range", ...bound([text], delay), ...handlers });
      const p = opened(t, options, { more: [range] });
      const seen = [];
      const stop = effect(() => seen.push(p.value()));
      typeFocused(p, p.field, "40");
      range.typeInto("70", 2);
      if (delay !== "") range.dispatch("change");
      await pass(0);
      assert.deepEqual([p.value(), p.field.value, range.value], ["70", "70", "70"]);
      if (what.endsWith("handler")) assert.equal(p.copied(), "[70]");
      p.field.dispatch("change");
      await pass(2000);
      assert.deepEqual([p.value(), p.field.value, range.value, seen], ["70", "70", "70", ["a", "70"]]);
      stop();
    });
  }

  test(`${options}: a control that gives the signal the value it has takes the focused field's text back`, async (t) => {
    const radio = h("input", { type: "radio", checked: "", ...bound([text, "a"], "") });
    const p = opened(t, options, { more: [radio] });
    typeFocused(p, p.field, "40");
    radio.dispatch("click");
    await pass(0);
    await pass(2000);
    assert.deepEqual([p.value(), p.field.value, radio.checked], ["a", "a", true]);
  });

  test(`${options}: the focused field's text waits on when a control of another signal, or row, writes`, async (t) => {
    const rows = [2, "[{Key:t,Name:t}]", [{ Key: "k", Name: "a" }, { Key: "m", Name: "b" }]];
    for (const [mine, others] of [[[text], [other]], [[rows, "k", "Name"], [rows, "m", "Name"]]]) {
      const field = h("input", bound(mine, options));
      const range = h("input", { type: "range", ...bound(others, "") });
      const p = opened(t, options, { more: [field, range] });
      const names = () => p.page.signals.get("2").value().map((row) => row.Name);
      const values = () => (mine[0] === rows ? names() : [p.value(), p.copied()]);
      const [before] = values();
      typeFocused(p, field, "40");
      range.typeInto("70", 2);
      await pass(0);
      assert.deepEqual([values(), field.value], [[before, "70"], "40"]);
      field.dispatch("change");
      assert.deepEqual(values(), ["40", "70"]);
      mock.timers.reset();
    }
  });
}

for (const options of ["lazy", "debounce:300"]) {
  test(`${options}: a slider of the same field of a row, or of a struct, has the last word over the focused field's text`, async (t) => {
    const row = [2, "[{Key:t,Name:t}]", [{ Key: "k", Name: "a" }]];
    const struct = [2, "{Name:t}", { Name: "a" }];
    for (const target of [[row, "k", "Name"], [struct, ["Name"]]]) {
      const field = h("input", bound(target, options));
      const range = h("input", { type: "range", ...bound(target, "") });
      const p = opened(t, options, { more: [field, range] });
      const name = () => [p.page.signals.get("2").value()].flat()[0].Name;
      typeFocused(p, field, "40");
      range.typeInto("70", 2);
      await pass(0);
      assert.deepEqual([name(), field.value], ["70", "70"]);
      field.dispatch("change");
      await pass(2000);
      assert.deepEqual([name(), field.value], ["70", "70"]);
      mock.timers.reset();
    }
  });
}

// A browser tells no change of a text that is, as the field is left, what it
// was at its focus.
const undone = (p, next) => {
  typeFocused(p, p.field, "b");
  p.field.typeInto("a", 1);
  p.doc.activeElement = next;
  p.field.dispatch("blur");
};

test("debounce:300: a text typed and undone is written as its field is left, not over what is typed next", async (t) => {
  const second = h("input", bound([text], "debounce:300"));
  const p = opened(t, "debounce:300", { more: [second] });
  undone(p, second);
  await pass(200);
  second.typeInto("z", 1);
  await pass(100);
  assert.deepEqual([p.value(), second.value], ["a", "z"], "the first field's delay is over");
  await pass(200);
  assert.deepEqual([p.value(), p.field.value, second.value], ["z", "z", "z"]);
});

test("lazy: a text typed and undone is not written over a later one by its form's submission", async (t) => {
  const field = h("input", bound([text], "lazy"));
  const form = h("form", {}, field);
  const second = h("input", bound([text], "lazy"));
  const p = opened(t, "lazy", { more: [form, second] });
  p.field = field;
  undone(p, second);
  second.typeInto("z", 1);
  second.dispatch("change");
  form.dispatch("submit");
  await pass(0);
  assert.deepEqual([p.value(), field.value, second.value], ["z", "z", "z"]);
});

test("a text typed and undone whose field a press leaves waits for the press, as a changed one does", async (t) => {
  for (const options of ["lazy", "debounce:300"]) {
    const p = opened(t, options);
    typeFocused(p, p.field, "b");
    p.field.typeInto("a", 1);
    p.page.signals.get("0").set("set");
    p.send("pointerdown");
    p.doc.activeElement = p.button;
    p.field.dispatch("blur");
    await pass(0);
    assert.equal(p.value(), "set", `${options}: held while the button is pressed`);
    await released(p);
    assert.equal(p.value(), "a", `${options}: written as the press ends`);
    mock.timers.reset();
  }
});

test("a window that loses the focus leaves the write of its focused field waiting", async (t) => {
  for (const options of ["lazy", "debounce:300"]) {
    const p = opened(t, options);
    typeFocused(p, p.field, "typed");
    p.field.dispatch("blur");
    await pass(200);
    assert.equal(p.value(), "a", options);
    mock.timers.reset();
  }
});

test("a form reset with a control of the signal gives the focused field outside it the default", async (t) => {
  const range = h("input", { type: "range", ...bound([text], "", { value: "a" }) });
  const form = h("form", {}, range);
  const p = opened(t, "lazy", { more: [form] });
  typeFocused(p, p.field, "40");
  form.reset();
  await pass(0);
  await pass(0);
  p.field.dispatch("change");
  assert.deepEqual([p.value(), p.field.value], ["a", "a"]);
});

test("a write that waited for a press leaves the newer text of the focused field", async (t) => {
  const second = h("input", bound([text], "lazy"));
  const p = opened(t, "lazy", { more: [second] });
  leave(p, "older");
  typeFocused(p, second, "newer");
  await released(p);
  assert.deepEqual([p.value(), second.value], ["older", "newer"]);
  second.dispatch("change");
  await pass(0);
  assert.deepEqual([p.value(), p.field.value], ["newer", "newer"]);
});

// The visitor's text wins over what a timer or an answer sets meanwhile.
test("a Set of the signal while the write waits, by a timer or after an await, is replaced by the text", async (t) => {
  for (const by of ["a timer", "a promise"]) {
    const p = opened(t, "lazy");
    const s = p.page.signals.get("0");
    leave(p);
    if (by === "a timer") setTimeout(() => s.set("set"), 10);
    else Promise.resolve().then(() => s.set("set"));
    await pass(10);
    assert.deepEqual([p.value(), p.field.value], ["set", "typed"], by);
    await released(p);
    assert.deepEqual([p.value(), p.field.value], ["typed", "typed"], by);
    mock.timers.reset();
  }
});

// The waiting write is into one field of the struct, or of the row, the box's
// into another: each is made into the value the other left.
for (const [what, value, model, box] of [
  ["a struct's", [2, "{Name:t,Done:b}", { Name: "a", Done: false }], [["Name"]], [["Done"]]],
  ["a row's", [2, "[{Key:t,Name:t,Done:b}]", [{ Key: "k", Name: "a", Done: false }]], ["k", "Name"], ["k", "Done"]],
]) {
  test(`a box bound to another of ${what} fields makes the waiting write first`, async (t) => {
    const name = h("input", bound([value, ...model], "lazy"));
    const done = h("input", { type: "checkbox", ...bound([value, ...box], "") });
    const p = opened(t, "lazy", { more: [name, done] });
    const seen = [];
    const row = () => [p.page.signals.get("2").value()].flat()[0];
    p.field = name;
    leave(p);
    assert.equal(row().Name, "a", "the write waits");
    done.checked = true;
    done.dispatch("click");
    seen.push([row().Name, row().Done]);
    await released(p);
    seen.push([row().Name, row().Done]);
    assert.deepEqual(seen, [["typed", true], ["typed", true]]);
  });
}

test("a render that binds the field anew during the press takes the write over: it lands once", async (t) => {
  const own = h("input", bound([text], "lazy"));
  const p = opened(t, "lazy", { more: [comment(`ts% b0.3 ${JSON.stringify([text, other])}`), own, comment("/ts%")] });
  // The block's markup holds the field and the second signal's value.
  p.doc.fragments.get = () => () => h("input", { "data-ts-model": "@0 lazy" });
  const seen = [];
  const stop = effect(() => seen.push(p.value()));
  p.field = own;
  leave(p);
  const before = own.listenerCount("change");
  p.page.signals.get("1").set("again");
  await setImmediate();
  assert.deepEqual([own.parentNode !== null, own.getAttribute("data-ts-model").endsWith("@0 lazy"), own.listenerCount("change"), own.value, p.value()], [true, true, before, "typed", "a"], "bound anew, still waiting");
  await released(p);
  await pass(2000);
  assert.deepEqual([seen, own.value], [["a", "typed"], "typed"]);
  stop();
});

// The render before the handlers leaves the clicked button's group as clicked;
// a radio button without a name is a group of its own.
test("a click on a radio button leaves its group as it is, and one without a name follows its signal", async (t) => {
  for (const [group, want] of [[{ name: "pick" }, [true, false]], [{}, [true, true]]]) {
    const pick = [3, "t", "y"];
    const radio = (attributes) => h("input", { type: "radio", ...group, ...attributes });
    const captures = (v) => `b checked ${JSON.stringify([pick, v])}`;
    const [x, y] = [radio({ "data-ts-b0.4": captures("x"), ...handler("click") }), radio({ checked: "", "data-ts-b0.4": captures("y") })];
    const p = opened(t, "lazy", { more: [comment(`ts% b0.5 ${JSON.stringify([text, other, pick])}`), h("p", {}, x, y), comment("/ts%")] });
    p.doc.fragments.get = () => () => h("p", {}, radio({ "data-ts-b0.4": "b checked @0", "data-ts-b0.0": "e click @1" }), radio({ checked: "", "data-ts-b0.4": "b checked @2" }));
    leave(p);
    // As the browser does before the click's listeners run.
    x.checked = true;
    y.checked = false;
    x.dispatch("click");
    assert.equal(x.getAttribute("data-ts-b0.4").endsWith("@0"), true, "rendered before the handler");
    await pass(0);
    assert.deepEqual([x.checked, y.checked, p.copied()], [...want, "[typed]"], JSON.stringify(group));
    mock.timers.reset();
  }
});

test("a form reset while the write waits leaves the default in the field and its signal", async (t) => {
  for (const options of ["lazy", "debounce:300"]) {
    const field = h("input", bound([text], options, { value: "a" }));
    const form = h("form", {}, field);
    const p = opened(t, options, { more: [form] });
    p.field = field;
    leave(p);
    p.send("pointerup");
    form.reset();
    await pass(0);
    await pass(2000);
    assert.deepEqual([field.value, p.value()], ["a", "a"], options);
    mock.timers.reset();
  }
});

test("a press inside an open shadow tree, whose host is the target, is one on another element", async (t) => {
  const p = opened(t, "lazy");
  const inner = h("button", {});
  p.button.appendChild(inner);
  p.field.typeInto("typed", 5);
  p.doc.dispatchEvent({ type: "pointerdown", target: p.button, composedPath: () => [inner, p.button, p.doc], pointerId: 1, isPrimary: true, pointerType: "mouse", button: 0 });
  p.field.dispatch("change");
  assert.equal(p.value(), "a");
  await released(p);
  assert.equal(p.value(), "typed");
});

test("what follows from the text is there before the handler's code: an effect's signal", (t) => {
  const seen = [];
  const p = opened(t, "lazy", { button: h("button", handler("click")) });
  const stop = effect(() => seen.push(p.page.signals.get("0").get()));
  leave(p);
  p.button.dispatch("click");
  assert.deepEqual([seen, p.copied()], [["a", "typed"], "[typed]"]);
  stop();
});

test("flushNow within an update leaves it to go on", async () => {
  const s = signal(1);
  const [out, seen] = [signal(0), []];
  const stops = [effect(() => {
    out.set(s.get());
    flushNow();
    seen.push("wrote");
  }), effect(() => seen.push(out.get()))];
  seen.length = 0;
  s.set(2);
  flushNow();
  assert.deepEqual(seen, ["wrote", 2]);
  await setImmediate();
  assert.deepEqual(seen, ["wrote", 2]);
  stops.forEach((stop) => stop());
});

// The end of the document: in the capture phase, before the listeners that
// write the address and the snapshots (the fake calls them in order).
test("the end of the document, a link's click and a form's submission make the write", (t) => {
  for (const act of [
    (p) => p.view.dispatch("pagehide"),
    (p) => p.doc.dispatchEvent({ type: "click", target: p.button, composedPath: () => [p.button, h("a", { href: "/b" }), p.doc] }),
    (p) => p.doc.dispatchEvent({ type: "click", target: p.button, composedPath: () => [h("area", { href: "/b" }), h("map", {}), p.doc] }),
    (p) => p.doc.dispatchEvent({ type: "submit", target: p.button }),
  ]) {
    const p = opened(t, "lazy");
    leave(p);
    for (const at of [p.button, h("a", { name: "here" }), h("area", {})]) p.doc.dispatchEvent({ type: "click", target: p.button, composedPath: () => [at, p.doc] });
    assert.equal(p.value(), "a", "a click elsewhere leaves it to the click's handlers");
    act(p);
    assert.equal(p.value(), "typed");
    mock.timers.reset();
  }
});

test("another control of the signal writes after the write that waits, and a click put back leaves it", async (t) => {
  for (const [prevented, want] of [[false, "10"], [true, "typed"]]) {
    const radio = h("input", { type: "radio", ...bound([text, "10"], "") });
    const p = opened(t, "lazy", { more: [radio] });
    leave(p);
    radio.checked = true;
    radio.dispatch("click", { defaultPrevented: prevented });
    if (prevented) radio.checked = false;
    await released(p);
    assert.equal(p.value(), want, `prevented ${prevented}`);
    mock.timers.reset();
  }
});

test("a write of a field that is gone, or bound no more, is made at once", async (t) => {
  const p = opened(t, "lazy");
  leave(p);
  p.field.parentNode.removeChild(p.field);
  p.page.dispose();
  await setImmediate();
  assert.equal(p.value(), "typed");
  await pass(2000);
  assert.equal(p.value(), "typed");
});

test("each handler of the click runs once, also when the write takes the button away between two", async (t) => {
  const button = h("button", { ...handler("click"), ...handler("click", "b0.2") });
  const block = [comment(`ts% b0.1 ${JSON.stringify([text, other])}`), button, comment("/ts%")];
  const p = opened(t, "lazy", { more: block });
  p.doc.fragments.set("<p></p>", () => h("p", {}));
  leave(p);
  p.send("pointerup");
  await button.dispatchAsUser("click");
  assert.deepEqual([p.copied(), button.parentNode], ["[typed](typed)", null]);
  await pass(0);
  assert.equal(button.listenerCount("click"), 0, "released once the click is over");
});
