// A choice is a move once it is made (docs/urlstatewrites.md, "Writing a render
// key"; navigateMove.js, picker.js): a number typed, at its change, since its
// first digits name another record; a date typed part by part, when it is
// left or with Enter, since the browser says change at the first digit of
// the year; a range, as it is let go. Until then no key, no address and no
// effect knows of it, and a script's write is judged alone. Under both
// drivers (renderWriteRecord.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { h, on } from "./fakeDom.mjs";
import { showUnread } from "./fakeDomExtra.mjs";
import { log, table } from "./navigateRegionFake.mjs";
import { enter, openRecord, visit } from "./renderWriteRecord.mjs";

// e2.21: a date's handler, which notes what it was given.
table.e2[21] = [(q) => (e) => (log.push(`day ${e.value()}`), q.set(e.value())), "s"];

const one = ["/a", "1", "1"];

for (const driver of ["history", "api"]) {
  const number = (attributes) => ({ nodes: (params) => [h("input", { id: "id", type: "number", value: params.get("page") ?? "1", ...attributes })] });
  const boxes = {
    "bound": { "data-ts-model": '[["0:4"]]' },
    "bound with Debounce": { "data-ts-model": '[["0:4"]] debounce:100' },
    "whose on.Input handler sets the key": on("input", "e2.18", [["0:4"]]),
    "whose debounced on.Input handler sets the key": on("input/debounce:100", "e2.18", [["0:4"]]),
    "whose throttled on.Input handler sets the key": on("input/throttle:100", "e2.18", [["0:4"]]),
  };
  for (const [what, attributes] of Object.entries(boxes)) {
    const type = async (s, ...texts) => {
      s.at("id").focus();
      visit(s.at("id"), "focusin");
      for (const text of texts) {
        visit(s.at("id"), "keydown", { key: text.at(-1) ?? "Backspace" });
        enter(s.at("id"), text);
        await s.wait(200);
      }
    };

    test(`${driver}: a number box ${what} beside a draft writes nothing while it is typed in: Save and the autosave keep their record`, async (t) => {
      const s = await openRecord(t, driver, { page: number(attributes) });
      await type(s, "7", "72");
      await s.wait(5000);
      assert.deepEqual([s.now(), s.asked, s.paths(), s.at("id").value, s.autosaved()], [one, [], [], "72", []]);
      assert.equal(await s.saved(), "1 body 1 typed");
    });

    test(`${driver}: a number box ${what} moves once, at its change, as the visitor's`, async (t) => {
      const s = await openRecord(t, driver, { page: number(attributes) });
      await type(s, "7", "72");
      visit(s.at("id"), "change");
      await s.wait(0);
      assert.deepEqual([s.asked, s.now(), s.paths(), s.at("id").value, await s.saved()], [["Leave?"], ["/a?page=72", "72", "72"], ["/a?page=72"], "72", "72 body 72 "]);
    });

    test(`${driver}: declined, a number box ${what} shows the page's number again`, async (t) => {
      const s = await openRecord(t, driver, { page: number(attributes), answer: false });
      await type(s, "7", "72");
      visit(s.at("id"), "change");
      await s.wait(0);
      assert.deepEqual([s.asked, s.now(), s.at("id").value, await s.saved()], [["Leave?"], one, "1", "1 body 1 typed"]);
    });

    test(`${driver}: a number box ${what}, emptied again, moves nowhere`, async (t) => {
      const s = await openRecord(t, driver, { page: number(attributes) });
      await type(s, "7", "");
      visit(s.at("id"), "change");
      await s.wait(0);
      assert.deepEqual([s.asked, s.now(), s.paths()], [[], one, []]);
    });
  }

  // Left before the handler ran: it runs at the change, so the move is made
  // then, still the visitor's, and discards nothing entered after it.
  for (const delay of ["debounce", "throttle"]) {
    test(`${driver}: a number box left before its ${delay}d handler ran moves once, at its change, with the last number; what is typed next stays`, async (t) => {
      const s = await openRecord(t, driver, { page: number(on(`input/${delay}:2000`, "e2.18", [["0:4"]])) });
      for (const text of ["7", "72"]) enter(s.at("id"), text);
      visit(s.at("id"), "change");
      await s.wait(0);
      const moved = [["Leave?"], ["/a?page=72", "72", "72"], ["/a?page=72"]];
      assert.deepEqual([s.asked, s.now(), s.paths()], moved);
      s.at("draft").typeInto("next", 4);
      await s.wait(5000);
      assert.deepEqual([s.asked, s.now(), s.paths(), s.at("draft").value], [...moved, "next"]);
    });
  }

  // A delayed handler of the change itself runs once the event is over, not
  // after its delay: the move is made then.
  test(`${driver}: a number box whose debounced on.Change handler sets the key moves as it is left; what is typed next stays`, async (t) => {
    const s = await openRecord(t, driver, { page: number(on("change/debounce:2000", "e2.18", [["0:4"]])) });
    enter(s.at("id"), "72");
    visit(s.at("id"), "change");
    await s.wait(0);
    await s.wait(0);
    const moved = [["Leave?"], ["/a?page=72", "72", "72"], ["/a?page=72"]];
    assert.deepEqual([s.asked, s.now(), s.paths()], moved);
    s.at("draft").typeInto("next", 4);
    await s.wait(5000);
    assert.deepEqual([s.asked, s.now(), s.paths(), s.at("draft").value], [...moved, "next"]);
  });

  // The browser says change at each digit of the year: the handler still
  // waits, until the date is left.
  test(`${driver}: a date typed with keys runs its debounced handler once, as it is left`, async (t) => {
    const s = await openRecord(t, driver, { page: { nodes: () => [h("input", { id: "day", type: "date", value: "", ...on("input/debounce:2000", "e2.21", [["0:5"]]) })] } });
    s.at("day").focus();
    visit(s.at("day"), "focusin");
    for (const value of ["0002-11-25", "2026-11-25"]) {
      visit(s.at("day"), "keydown", { key: "2" });
      enter(s.at("day"), value);
      visit(s.at("day"), "change");
    }
    assert.deepEqual(log.filter((line) => line.startsWith("day")), []);
    s.at("draft").focus();
    visit(s.at("day"), "focusout");
    await s.wait(0);
    await s.wait(5000);
    assert.deepEqual([log.filter((line) => line.startsWith("day")), s.asked, s.paths()], [["day 2026-11-25"], ["Leave?"], ["/a?q=2026-11-25"]]);
  });

  // Only a render key's box waits.
  test(`${driver}: a number box bound to a key the browser follows writes at each digit`, async (t) => {
    const s = await openRecord(t, driver, { page: { nodes: () => [h("input", { id: "id", type: "number", value: "0", "data-ts-model": '[["0:46"]]' })], entries: () => [["0:46", "i", "0", ["q", "n", "0"]]] } });
    enter(s.at("id"), "7");
    assert.equal(s.signal("n").value(), 7n);
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.paths(), s.asked], ["/a?n=7", [], []]);
  });

  // The search box's text is rendered with the number, once it is whole:
  // a render before would take the digits away.
  test(`${driver}: a render of typed text waits for the number being typed`, async (t) => {
    const s = await openRecord(t, driver, { draft: "", guarded: false, page: number(boxes.bound) });
    s.type("a");
    s.at("id").focus();
    enter(s.at("id"), "7");
    await s.wait(queryWriteGap);
    assert.deepEqual([s.address(), s.paths(), s.at("id").value], ["/a?q=a", [], "7"]);
    visit(s.at("id"), "change");
    await s.wait(0);
    assert.deepEqual([s.now(), s.paths()], [["/a?q=a&page=7", "7", "7"], ["/a?q=a&page=7"]]);
  });

  // -------------------------------------------------------------------------
  // A date

  const date = (attributes) => ({ nodes: (params) => [h("input", { id: "day", type: "date", value: params.get("q") ?? "", ...attributes })] });
  for (const [what, attributes] of [
    ["bound", { "data-ts-model": '[["0:5"]]' }],
    ["with a handler", on("change", "e2.15", [["0:5"]])],
  ]) {
    const years = ["0002-11-25", "0020-11-25", "0202-11-25", "2026-11-25"];
    const type = async (s) => {
      s.at("day").focus();
      visit(s.at("day"), "focusin");
      for (const value of years) {
        visit(s.at("day"), "keydown", { key: value.at(3) });
        enter(s.at("day"), value);
        visit(s.at("day"), "change");
        await s.wait(300);
        assert.deepEqual([s.now(), s.asked, s.paths(), s.at("day").value], [one, [], [], value]);
      }
    };
    const leave = (s) => {
      s.at("draft").focus();
      visit(s.at("day"), "focusout");
    };
    const chosen = "/a?q=2026-11-25";

    for (const [how, end] of [["when it is left", leave], ["with Enter", (s) => visit(s.at("day"), "keydown", { key: "Enter" })]]) {
      test(`${driver}: a date ${what} typed with keys moves once, ${how}`, async (t) => {
        const s = await openRecord(t, driver, { page: date(attributes) });
        await type(s);
        end(s);
        await s.wait(0);
        assert.deepEqual([s.asked, s.now(), s.paths()], [["Leave?"], [chosen, "1", "1"], [chosen]]);
      });
    }

    test(`${driver}: a date ${what} typed with keys, declined, shows the page's date again`, async (t) => {
      const s = await openRecord(t, driver, { page: date(attributes), answer: false });
      await type(s);
      leave(s);
      await s.wait(5000);
      assert.deepEqual([s.asked, s.now(), s.paths(), s.at("day").value], [["Leave?"], one, [], ""]);
    });

    // The window lost the focus (Alt+Tab): the date is still being typed.
    test(`${driver}: a date ${what} half typed as the window loses the focus moves nowhere until it is left`, async (t) => {
      const s = await openRecord(t, driver, { page: date(attributes) });
      s.at("day").focus();
      visit(s.at("day"), "focusin");
      visit(s.at("day"), "keydown", { key: "2" });
      enter(s.at("day"), "0002-11-25");
      visit(s.at("day"), "change");
      visit(s.at("day"), "focusout");
      await s.wait(5000);
      assert.deepEqual([s.asked, s.now(), s.paths(), s.at("day").value], [[], one, [], "0002-11-25"]);
      visit(s.at("day"), "focusin");
      await type(s);
      leave(s);
      await s.wait(0);
      assert.deepEqual([s.asked, s.paths()], [["Leave?"], [chosen]]);
    });

    test(`${driver}: a date ${what} with a part deleted moves nowhere: it is no date`, async (t) => {
      const at = "/a?q=2026-11-25";
      const s = await openRecord(t, driver, { page: date(attributes), first: at, at });
      s.at("day").focus();
      visit(s.at("day"), "focusin");
      visit(s.at("day"), "keydown", { key: "Backspace" });
      showUnread(s.at("day"));
      enter(s.at("day"), "");
      visit(s.at("day"), "change");
      leave(s);
      await s.wait(5000);
      assert.deepEqual([s.asked, s.now(), s.paths(), s.at("day").validity.badInput], [[], [at, "1", "1"], [], true]);
    });

    test(`${driver}: a date ${what} picked from the popup moves at once`, async (t) => {
      const s = await openRecord(t, driver, { page: date(attributes) });
      visit(s.at("day"), "focusin");
      enter(s.at("day"), "2026-11-25");
      visit(s.at("day"), "change");
      await s.wait(0);
      assert.deepEqual([s.asked, s.address(), s.paths()], [["Leave?"], chosen, [chosen]]);
    });
  }

  // -------------------------------------------------------------------------
  // A script's write during a choice

  const range = { nodes: () => [h("input", { id: "size", type: "range", value: "50", "data-ts-model": '[["0:5"]]' })] };

  test(`${driver}: a timer's write while a range is dragged neither ends the drag nor asks`, async (t) => {
    const s = await openRecord(t, driver, { draft: "", page: range });
    enter(s.at("size"), "51");
    await s.wait(0);
    s.signal("page").set(2n);
    await s.wait(1000);
    assert.deepEqual([s.asked, s.now(), s.paths(), s.at("size").value], [[], one, [], "51"]);
    enter(s.at("size"), "52");
    visit(s.at("size"), "change");
    await s.wait(0);
    assert.deepEqual([s.asked, s.paths(), s.now()], [["Leave?"], ["/a?q=52"], ["/a?q=52", "1", "1"]]);
  });

  test(`${driver}: after a drag that returned to its start a timer's write is a script's`, async (t) => {
    const s = await openRecord(t, driver, { page: { nodes: () => [h("input", { id: "size", type: "range", value: "1", "data-ts-model": '[["0:4"]]' })] } });
    for (const value of ["2", "1"]) enter(s.at("size"), value);
    await s.wait(0);
    s.signal("page").set(2n);
    await s.wait(1000);
    assert.deepEqual([s.asked, s.now(), s.paths()], [[], one, []]);
  });

  // A select closed, with ArrowDown pressed twice before the page of the
  // first is shown: each press starts from the page's choice, which the
  // select shows again, so both name the same page, asked for once.
  test(`${driver}: two quick steps of a closed select are one`, async (t) => {
    const s = await openRecord(t, driver, { draft: "", guarded: false, page: { nodes: () => [h("select", { id: "pick", "data-ts-model": '[["0:5"]]' }, h("option", { value: "" }), h("option", { value: "a" }), h("option", { value: "b" }))] } });
    const steps = ["", "a", "b"];
    s.state.hold = true;
    for (let i = 0; i < 2; i++) {
      const el = s.at("pick");
      visit(el, "keydown", { key: "ArrowDown" });
      enter(el, steps[steps.indexOf(el.value) + 1]);
      visit(el, "change");
      await s.wait(30);
    }
    assert.deepEqual([s.paths(), s.at("pick").value], [["/a?q=a"], ""]);
  });
}
