// More controls whose write of a render key is a move or typed text
// (docs/urlstatewrites.md, "Writing a render key"; navigateMove.js, picker.js):
// the other fields of a date or a time, which wait as a date does
// (urlState.renderWriteChoice), a number box's arrows, a checkbox and a
// radio button bound to a key, editable content, whose text is typed, and
// the Lazy field a render takes away. Under both drivers
// (renderWriteRecord.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { leaveByPress } from "./fakePress.mjs";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { h, on } from "./fakeDom.mjs";
import { settle } from "./navigateRegionFake.mjs";
import { enter, openRecord, visit } from "./renderWriteRecord.mjs";

const one = ["/a", "1", "1"];

for (const driver of ["history", "api"]) {
  // -------------------------------------------------------------------------
  // Dates and times

  for (const [type, first, last] of [
    ["datetime-local", "0002-11-25T10:30", "2026-11-25T10:30"],
    ["month", "0002-11", "2026-11"],
    ["week", "0002-W48", "2026-W48"],
    ["time", "01:30", "12:30"],
  ]) {
    const field = { nodes: (params) => [h("input", { id: "when", type, value: params.get("q") ?? "", "data-ts-model": '[["0:5"]]' })] };
    const chosen = `/a?${new URLSearchParams({ q: last })}`;
    const moved = [["Leave?"], [chosen], last];
    const state = (s) => [s.asked, s.paths(), s.signal("q").value()];
    const type_ = async (s) => {
      s.at("when").focus();
      visit(s.at("when"), "focusin");
      for (const value of [first, last]) {
        visit(s.at("when"), "keydown", { key: "2" });
        enter(s.at("when"), value);
        visit(s.at("when"), "change");
        await s.wait(300);
      }
      assert.deepEqual([...state(s), s.now(), s.at("when").value], [[], [], "", one, last]);
    };

    test(`${driver}: a ${type} typed with keys moves once, when the focus leaves it within the page`, async (t) => {
      const s = await openRecord(t, driver, { page: field });
      await type_(s);
      visit(s.at("when"), "focusout"); // the window's: the field still has the focus
      await s.wait(1000);
      assert.deepEqual(state(s), [[], [], ""]);
      s.at("draft").focus();
      visit(s.at("when"), "focusout");
      await s.wait(0);
      assert.deepEqual(state(s), moved);
    });

    test(`${driver}: a ${type} typed with keys moves once, with Enter`, async (t) => {
      const s = await openRecord(t, driver, { page: field });
      await type_(s);
      visit(s.at("when"), "keydown", { key: "Enter" });
      await s.wait(0);
      assert.deepEqual(state(s), moved);
    });

    test(`${driver}: a ${type} picked from the popup moves at once`, async (t) => {
      const s = await openRecord(t, driver, { page: field });
      visit(s.at("when"), "focusin");
      enter(s.at("when"), last);
      visit(s.at("when"), "change");
      await s.wait(0);
      assert.deepEqual(state(s), moved);
    });
  }

  test(`${driver}: each step of a number box's arrows is one move`, async (t) => {
    const s = await openRecord(t, driver, { page: { nodes: (params) => [h("input", { id: "id", type: "number", value: params.get("page") ?? "1", "data-ts-model": '[["0:4"]]' })] } });
    for (const value of ["2", "3"]) {
      enter(s.at("id"), value);
      visit(s.at("id"), "change");
      await s.wait(0);
      assert.deepEqual([s.now(), s.at("id").value], [[`/a?page=${value}`, value, value], value]);
    }
    assert.deepEqual([s.asked, s.paths()], [["Leave?", "Leave?"], ["/a?page=2", "/a?page=3"]]);
  });

  // -------------------------------------------------------------------------
  // A checkbox and a radio button bound to a key

  const flag = (params) => params.get("on") === "true";
  const radio = (params, value) => h("input", { id: value, type: "radio", name: "pick", value, ...(params.get("q") === value ? { checked: "" } : {}), "data-ts-model": `[["0:5"],"${value}"]` });
  for (const [what, id, page, key, value, chosen] of [
    ["a checkbox", "box", { nodes: (params) => [h("input", { id: "box", type: "checkbox", ...(flag(params) ? { checked: "" } : {}), "data-ts-model": '[["0:46"]]' })], entries: (params) => [["0:46", "b", flag(params), ["q", "on", false, "render"]]] }, "on", true, "/a?on=true"],
    ["a radio button", "b", { nodes: (params) => [radio(params, "a"), radio(params, "b")] }, "q", "b", "/a?q=b"],
  ]) {
    // As a browser tells it, the microtasks run between the events.
    const press = async (s) => {
      s.at(id).checked = true;
      for (const type of ["click", "input", "change"]) {
        visit(s.at(id), type);
        await settle();
      }
      await s.wait(0);
    };

    test(`${driver}: ${what} bound to a render key moves once, at its change`, async (t) => {
      const s = await openRecord(t, driver, { page });
      await press(s);
      assert.deepEqual([s.asked, s.paths(), s.address(), s.signal(key).value(), s.at(id).checked, s.at("draft").value], [["Leave?"], [chosen], chosen, value, true, ""]);
    });

    test(`${driver}: declined, ${what} bound to a render key shows the page's choice again`, async (t) => {
      const s = await openRecord(t, driver, { page, answer: false });
      const was = s.signal(key).value();
      for (let i = 1; i <= 2; i++) {
        await press(s);
        assert.deepEqual([s.asked.length, s.paths(), s.now(), s.signal(key).value(), s.at(id).checked, s.at("draft").value], [i, [], one, was, false, "typed"]);
      }
    });
  }

  // -------------------------------------------------------------------------
  // Typed text

  test(`${driver}: what the input handler of editable content sets is typed text: held beside a draft, never asked`, async (t) => {
    const s = await openRecord(t, driver, { dev: true, page: { nodes: () => [h("div", { id: "free", contenteditable: "", ...on("input", "e2.19", [["0:5"]]) }, "text")] } });
    const warned = t.mock.method(console, "warn", () => {});
    visit(s.at("free"), "input");
    await s.wait(5000);
    assert.deepEqual([s.asked, s.address(), s.signal("q").value(), s.paths(), s.at("draft").value, s.left], [[], "/a?q=abc", "abc", [], "typed", []]);
    assert.match(warned.mock.calls.map((c) => String(c.arguments[0])).join("\n"), /a write of "q" changed the address of \/a alone/);
  });

  test(`${driver}: a focused Lazy field makes its write before another key's render takes it away`, async (t) => {
    const lazy = { nodes: (params) => [h("input", { id: "own", value: params.get("q") ?? "", "data-ts-model": '[["0:5"]] lazy' })] };
    const s = await openRecord(t, driver, { draft: "", guarded: false, page: lazy });
    const old = s.at("own");
    old.focus();
    old.typeInto("abc", 3);
    await settle();
    s.typed("page", 2n);
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.now(), s.signal("q").value(), s.at("own") === old, s.at("own").value, s.doc.activeElement === s.at("own")], [["/a?page=2", "2", "2"], "abc", false, "abc", true]);
    await s.wait(queryWriteGap);
    assert.deepEqual([s.address(), s.paths(), s.at("own").value], ["/a?page=2&q=abc", ["/a?page=2", "/a?page=2&q=abc"], "abc"]);
  });

  test(`${driver}: a Lazy field a press left makes its write before another key's render takes it away`, async (t) => {
    const lazy = { nodes: (params) => [h("input", { id: "own", value: params.get("q") ?? "", "data-ts-model": '[["0:5"]] lazy' })] };
    const s = await openRecord(t, driver, { draft: "", guarded: false, page: lazy });
    s.at("own").focus();
    leaveByPress(s.doc, s.at("own"), "abc", s.doc.querySelector("h1"));
    s.typed("page", 2n);
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.signal("q").value(), s.at("own").value], ["", "abc"], "both wait for the press");
    s.doc.dispatchEvent({ type: "pointerup", target: s.doc.querySelector("h1"), pointerId: 1, pointerType: "mouse" });
    await s.wait(queryWriteDelay);
    await s.wait(queryWriteGap);
    assert.deepEqual([s.signal("q").value(), s.at("own").value, s.address()], ["abc", "abc", "/a?page=2&q=abc"]);
  });
}
