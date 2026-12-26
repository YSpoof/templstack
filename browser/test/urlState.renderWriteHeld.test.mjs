// The render after a write of a render key loses nothing of the visitor's
// (docs/urlstatewrites.md, "Writing a render key"; renderHold.js): the focused
// field is found again without an id and shows what it showed, a number as
// typed; where the part to replace holds something no render puts back, the
// write of a field, here the layout's search box, changes the address
// alone, also when it was entered while the page was asked for, and is
// rendered once the reason is gone; and the render waits for a call, a
// composition, a pointer or a number under way. Under both drivers
// (renderWriteFake.mjs). What other writes do: urlState.renderWriteLeave.
import { test } from "node:test";
import assert from "node:assert/strict";
import { refreshPage } from "../expr.js";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { h, on } from "./fakeDom.mjs";
import { chooseFiles, showUnread } from "./fakeDomExtra.mjs";
import { shown } from "./keepStatePages.mjs";
import { EmptyFormData, SubmitEvent } from "./formFake.mjs";
import { settle, table } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";

const composeIdle = 2000; // renderHold.js
const pressLimit = 10_000; // press.js

// e2.26: a mount handler that moves the page's scroll, as a browser may during a swap.
let scrolls = () => {};
table.e2[26] = [(name) => () => scrolls(name), "t"];

const answerPage = (request, path) => request.respond(200, "text/html", path, "", { "X-Templstack-Page": "build1" });
const search = (request) => new URL(request.url).pathname + new URL(request.url).search;

// field is an input bound to a State of the page's, of the identity 0:N,
// with value as the server writes it; keys as member k names its seed's.
const field = (n, type, value, attributes = {}, keys = [], tag = "input") => ({
  nodes: [h(tag, { ...attributes, ...(tag === "textarea" ? {} : { value: String(value) }), "data-ts-model": JSON.stringify([[`0:${n}`]]) })],
  entries: [[`0:${n}`, type, value]],
  states: [[`0:${n}`, type, `ffff0000:${n}`, keys]],
});
const all = (...fields) => ({ nodes: fields.flatMap((f) => f.nodes ?? []), entries: fields.flatMap((f) => f.entries ?? []), states: fields.flatMap((f) => f.states ?? []) });

for (const driver of ["history", "api"]) {
  const at = (s, selector) => s.doc.querySelector(selector);
  // during opens the page with more's nodes, asks for the render of q=a,
  // runs act while the answer is on its way, answers and returns the page.
  const save = () => ({ nodes: [h("button", { id: "mine", ...on("click", "e2.5", ["app.mine"]) })] });
  const calls = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  const pages = (s) => s.requests.filter((r) => !String(r.url).includes("/_templstack/"));
  const write = (s, text) => s.box().typeInto(text, text.length);
  const during = async (t, more, act, options = {}) => {
    const s = await open(t, driver, { more, box: "layout", ...options });
    s.state.hold = true;
    write(s, "a");
    await s.wait(queryWriteDelay);
    assert.equal(s.requests.length, 1);
    await act(s);
    await settle();
    s.state.hold = false;
    answerPage(s.requests[0], "/a?q=a");
    await settle();
    return s;
  };
  const type = (s, selector, text) => {
    at(s, selector).focus();
    at(s, selector).typeInto(text, text.length);
  };
  const warnings = (t) => {
    const { mock } = t.mock.method(console, "warn", () => {});
    return () => mock.calls.map((c) => c.arguments[0]).filter((text) => text.includes("changed the address of"));
  };

  // -------------------------------------------------------------------------
  // What a field shows

  for (const [what, make, texts] of [
    ["an int", () => field(40, "i", "12", { type: "number", name: "n" }), ["", "007"]],
    ["a float", () => field(40, "f", "1", { type: "number", name: "n" }), ["1.0", "1.00", ""]],
  ]) {
    for (const text of texts) {
      test(`${driver}: ${what} typed as ${JSON.stringify(text)} during a render shows that text after it`, async (t) => {
        const s = await during(t, make, (s) => type(s, "input[name=n]", text));
        const n = at(s, "input[name=n]");
        assert.deepEqual([shown(s.doc), n.value, n.selectionStart, s.doc.activeElement === n], ["0 false a 1", text, text.length, true]);
        type(s, "input[name=n]", `${n.value}5`);
        await settle();
        assert.equal(n.value, `${text}5`);
      });
    }
  }

  // -------------------------------------------------------------------------
  // The focus

  for (const [what, make] of [
    ["what it is bound to", () => field(40, "t", "", { class: "mine" })],
    ["its name in its form", () => ({ nodes: [h("form", { id: "one" }, h("input", { name: "title" })), h("form", { id: "two" }, h("input", { name: "title" }))], entries: [], states: [] })],
  ]) {
    test(`${driver}: a field without an id gets the focus back by ${what}`, async (t) => {
      const find = (s) => (what.startsWith("its") ? s.doc.getElementById("one").querySelector("input") : s.doc.querySelectorAll("input").find((el) => el.getAttribute("class") === "mine"));
      const old = {};
      const s = await during(t, make, (s) => {
        old.el = find(s);
        old.el.focus();
      });
      assert.deepEqual([shown(s.doc), find(s) !== old.el, s.doc.activeElement === find(s)], ["0 false a 1", true, true]);
    });
  }

  test(`${driver}: a typed field nothing tells from another holds the render back`, async (t) => {
    const s = await open(t, driver, { box: "twins", dev: true });
    const said = warnings(t);
    s.type("abc");
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.paths(), s.box().value, s.doc.activeElement === s.box()], ["/a?q=abc", [], "abc", true]);
    assert.match(said()[0], /"q" changed the address of \/a alone.*give it an id/);
  });

  // -------------------------------------------------------------------------
  // The values

  // keys null: a State no rule keeps, as one seeded from data. An id carries
  // nothing: the field of the next record has it too.
  const lossy = {
    "a changed field of a State that is not kept": { more: () => field(40, "t", "", { id: "draft" }, null), act: (s) => at(s, "[id=draft]").typeInto("typed", 5) },
    "a changed field whose id repeats": { more: () => all(field(40, "t", "", { id: "note" }, null), field(41, "t", "", { id: "note" }, null)), act: (s) => at(s, "[id=note]").typeInto("typed", 5) },
    "edited text without the focus": { more: () => ({ nodes: [h("div", { id: "free", contenteditable: "" }, "text")] }), act: (s) => s.doc.dispatchEvent({ type: "input", target: at(s, "[id=free]"), isTrusted: true }) },
    "a range": { more: () => ({ nodes: [h("input", { id: "free", type: "range" })] }), act: (s) => (at(s, "[id=free]").value = "70") },
    "a changed field the server renders with another value": { more: (params) => field(40, "t", params.get("q") ?? "", { id: "draft" }, null), act: (s) => at(s, "[id=draft]").typeInto("typed", 5) },
    "a changed field of a State its seed starts again": { more: () => field(40, "t", "", { id: "draft" }, ["q"]), act: (s) => at(s, "[id=draft]").typeInto("typed", 5) },
    "text in a field without a binding": { more: () => ({ nodes: [h("textarea", { id: "free" })] }), act: (s) => at(s, "[id=free]").typeInto("typed", 5) },
    "a checkbox without a binding": { more: () => ({ nodes: [h("input", { id: "free", type: "checkbox" })] }), act: (s) => (at(s, "[id=free]").checked = true) },
    "a select without a binding": { more: () => ({ nodes: [h("select", { id: "free" }, h("option", { value: "1", selected: "" }), h("option", { value: "2" }))] }), act: (s) => (at(s, "[id=free]").value = "2") },
    "a chosen file": { more: () => ({ nodes: [h("input", { id: "free", type: "file" })] }), act: (s) => chooseFiles(at(s, "[id=free]"), [{ name: "a.png" }]) },
    "a true leave guard": { more: () => ({ nodes: [h("form", { "data-ts-e2.4": `g leave ${JSON.stringify([["0:40", "b", false], "Leave?"])}` })], entries: [], states: [] }), act: (s) => s.signals().get('"0:40"').set(true) },
  };
  for (const [what, { more, act }] of Object.entries(lossy)) {
    test(`${driver}: ${what} holds the render of a field's write back: the address alone changes, nothing is asked`, async (t) => {
      const s = await open(t, driver, { more, dev: true, box: "layout" });
      const said = warnings(t);
      let asked = 0;
      s.window.confirm = () => (asked++, false);
      const guard = what.includes("guard");
      act(s);
      await settle();
      const before = s.doc.querySelector("h1");
      for (const text of ["a", "ab"]) {
        write(s, text);
        await s.wait(5000);
      }
      assert.deepEqual([s.address(), s.doc.querySelector("h1") === before, asked, s.window.loads], ["/a?q=ab", true, 0, []]);
      assert.equal(said().length, 1, "said once per page");
      if (guard) assert.deepEqual([s.paths(), said()[0].includes("a leave guard is true")], [[], true]);
      assert.equal(s.doc.documentElement.getAttribute("data-templstack-pending"), null);
    });

    test(`${driver}: ${what}, entered while the page was asked for, drops the answer`, async (t) => {
      const s = await during(t, more, act);
      assert.equal(shown(s.doc), "0 false  1");
      assert.deepEqual([s.address(), s.window.loads], ["/a?q=a", []]);
    });
  }

  // What was entered is gone: the next write renders, and so do the events
  // that may take it away, without one.
  for (const [what, gone] of [
    ["the next write", (s) => write(s, "ab")],
    ["the field loses the focus", (s) => s.doc.dispatchEvent({ type: "focusout", target: at(s, "[id=free]") })],
    ["its form is reset", (s) => s.doc.dispatchEvent({ type: "reset", target: at(s, "[id=form]") })],
    ["a call ends", async (s) => {
      at(s, "[id=mine]").dispatch("click");
      await settle();
      calls(s)[0].respond(200, "application/json", '["i","1"]');
    }],
    ["the page is clicked", (s) => s.doc.dispatchEvent({ type: "click", target: s.doc.body, isTrusted: true })],
    ["the page is updated", (s) => s.signal("tab").set("y")],
  ]) {
    test(`${driver}: once nothing would be lost ${what === "the next write" ? what : `and ${what}`} the page is rendered`, async (t) => {
      const more = () => ({ nodes: [h("form", { id: "form" }, h("input", { id: "free", type: "file" })), ...save().nodes] });
      const s = await open(t, driver, { more, box: "layout" });
      chooseFiles(at(s, "[id=free]"), [{ name: "a.png" }]);
      write(s, "a");
      await s.wait(5000);
      assert.deepEqual(pages(s), []);
      chooseFiles(at(s, "[id=free]"), []);
      await gone(s);
      await s.wait(5000);
      await s.wait(0);
      // The visitor typing on is looked at first, at the text written.
      const texts = what === "the next write" ? ["a", "ab"] : ["a"];
      assert.deepEqual([pages(s).map(search), shown(s.doc)], [texts.map((text) => `/a?q=${text}`), `0 false ${texts.at(-1)} 1`]);
    });
  }

  // A Discard that sets dirty to false and calls nothing.
  test(`${driver}: once the leave guard is false the page is rendered`, async (t) => {
    const s = await open(t, driver, { more: lossy["a true leave guard"].more, box: "layout" });
    const dirty = s.signals().get('"0:40"');
    dirty.set(true);
    write(s, "a");
    await s.wait(5000);
    assert.deepEqual(pages(s), []);
    dirty.set(false);
    await s.wait(0);
    assert.deepEqual([pages(s).map(search), shown(s.doc)], [["/a?q=a"], "0 false a 1"]);
  });

  // The answer said what would be lost: each look asks the same of it, not
  // the server.
  test(`${driver}: a render held back by its answer is not asked for again while the reason stands`, async (t) => {
    const s = await during(t, () => field(40, "t", "", { id: "draft" }, ["q"]), (s) => at(s, "[id=draft]").typeInto("typed", 5));
    for (let i = 0; i < 5; i++) {
      s.signals().get('"0:1"').set(BigInt(i + 1));
      await s.wait(100);
    }
    assert.deepEqual([pages(s).length, at(s, "[id=draft]").value], [1, "typed"]);
    at(s, "[id=draft]").typeInto("", 0);
    await s.wait(0);
    assert.deepEqual([pages(s).length, shown(s.doc)], [2, "5 false a 1"]);
  });

  test(`${driver}: fields nobody touched hold nothing back`, async (t) => {
    const s = await during(
      t,
      () => ({ nodes: [h("input", { type: "range" }), h("input", { type: "color" }), h("select", { size: "4" }, h("option", { value: "1" }), h("option", { value: "2" })), h("select", {}), h("input", { type: "checkbox", checked: "" }), h("input", { type: "hidden", value: "x" })] }),
      () => {},
    );
    assert.equal(shown(s.doc), "0 false a 1");
  });

  // A search box without a binding, an id or a name, whose handler sets the
  // key: its text is in the address, and stays in the box.
  test(`${driver}: a search box whose on.Input handler sets the key renders the page and keeps its text`, async (t) => {
    const s = await open(t, driver, { more: () => all(field(40, "t", "", { id: "draft" }), { nodes: [h("input", { type: "search", ...on("input", "e2.12", [["0:5"], ["0:4"]]) })] }) });
    const box = () => at(s, "input[type=search]");
    const enter = (text) => {
      box().focus();
      box().typeInto(text, text.length, text.length, { isTrusted: true });
    };
    at(s, "[id=draft]").typeInto("typed", 5);
    s.state.hold = true;
    enter("a");
    await s.wait(queryWriteDelay);
    assert.deepEqual(s.paths(), ["/a?q=a"]);
    enter("ab");
    await settle();
    const old = box();
    answerPage(s.requests[0], "/a?q=a");
    await settle();
    s.state.hold = false;
    assert.deepEqual([shown(s.doc), box() !== old, box().value, box().selectionStart, s.doc.activeElement === box(), at(s, "[id=draft]").value], ["0 false a 1", true, "ab", 2, true, "typed"]);
    await s.wait(queryWriteGap);
    assert.deepEqual([shown(s.doc), box().value], ["0 false ab 1", "ab"]);
  });

  test(`${driver}: a kept State's field without an id keeps its value and holds nothing back`, async (t) => {
    const s = await during(t, () => field(40, "t", "", { name: "draft" }), (s) => at(s, "input[name=draft]").typeInto("typed", 5));
    assert.deepEqual([shown(s.doc), at(s, "input[name=draft]").value], ["0 false a 1", "typed"]);
  });

  // What the render does not replace, or gives back, holds nothing back.
  for (const [what, id, more] of [
    ["an element kept with Keep", "free", () => ({ nodes: [h("div", { id: "kept", "data-templstack-keep": "" }, h("input", { id: "free" }))] })],
    ["a field of a stored value", "stored", () => ({ nodes: [h("input", { id: "stored", "data-ts-model": '[["0:42"]]' })], entries: [["0:42", "t", "", ["m", "draft"]]] })],
    ["a field of the layout's State", "ofLayout", () => ({ nodes: [h("input", { id: "ofLayout", type: "number", value: "0", "data-ts-model": '[[0,"i","0"]]' })] })],
  ]) {
    test(`${driver}: ${what} keeps what was entered and holds nothing back`, async (t) => {
      const s = await open(t, driver, { more, box: "layout" });
      const before = s.doc.querySelector("h1");
      s.doc.getElementById(id).typeInto("7", 1);
      await settle();
      write(s, "a");
      await s.wait(queryWriteDelay);
      await s.wait(0);
      assert.deepEqual([shown(s.doc), s.doc.querySelector("h1") === before, s.doc.getElementById(id).value], ["0 false a 1", false, "7"]);
    });
  }

  // The page still shows the render of the address before the text: a State
  // seeded from the text's key is compared with that one, not the address.
  for (const [href, kept] of [["/a?page=2", "typed"], ["/a?page=2&q=a", ""]]) {
    test(`${driver}: after a render held back a link to ${href} ${kept === "" ? "starts a State of the text again" : "keeps a State of the text"}`, async (t) => {
      const more = () => all(field(40, "t", "", { id: "draft" }, ["q"]), { nodes: [h("a", { id: "to", href })] });
      const s = await open(t, driver, { more, box: "layout" });
      at(s, "[id=draft]").typeInto("typed", 5);
      write(s, "a");
      await s.wait(5000);
      assert.deepEqual([s.address(), shown(s.doc)], ["/a?q=a", "0 false  1"]);
      await s.go("to");
      await s.wait(0);
      assert.deepEqual([s.address(), s.doc.getElementById("stPage").textContent, at(s, "[id=draft]").value], [href, "2", kept]);
    });
  }

  for (const [what, act, page] of [
    ["typed text", (s) => write(s, "a"), "0 false a 1"],
    ["a move", (s) => s.act(() => s.signal("page").set(2n)), "0 false  2"],
  ]) {
    test(`${driver}: an open dialog, a shown popover and the scroll are kept over the render of ${what}`, async (t) => {
      const more = () => ({ nodes: [h("dialog", { id: "dialog" }), h("div", { id: "popover", popover: "" }), h("p", { "data-ts-e2.26": `t mount ${JSON.stringify(["bound"])}` })] });
      const s = await open(t, driver, { more, box: "layout" });
      const old = s.doc.getElementById("dialog");
      old.showModal();
      s.doc.getElementById("popover").showPopover();
      const root = s.doc.documentElement;
      root.scrollTop = 300;
      let moved = 0;
      scrolls = () => (moved++, (root.scrollTop = 900));
      t.after(() => (scrolls = () => {}));
      act(s);
      await s.wait(queryWriteDelay);
      await s.wait(0);
      const dialog = s.doc.getElementById("dialog");
      assert.deepEqual([shown(s.doc), moved, dialog === old, dialog.matches(":modal"), s.doc.getElementById("popover").matches(":popover-open"), root.scrollTop], [page, 1, false, true, true, 300]);
    });
  }

  test(`${driver}: a render that fails keeps a page that holds something entered`, async (t) => {
    const s = await open(t, driver, { more: () => field(40, "t", "", { id: "draft" }), box: "layout" });
    t.mock.method(console, "warn", () => {});
    at(s, "[id=draft]").typeInto("typed", 5);
    s.state.fail = true;
    write(s, "a");
    await s.wait(5000);
    assert.deepEqual([s.address(), s.window.loads, s.paths().length, at(s, "[id=draft]").value], ["/a?q=a", [], 1, "typed"]);
  });

  // -------------------------------------------------------------------------
  // What is under way

  test(`${driver}: a call made while the page is asked for is not aborted: the answer is kept and shown after it`, async (t) => {
    const s = await during(t, save, (s) => at(s, "[id=mine]").dispatch("click"));
    assert.deepEqual([shown(s.doc), calls(s)[0].aborted, pages(s).length], ["0 false  1", false, 1]);
    calls(s)[0].respond(200, "application/json", '["i","1"]');
    await s.wait(0);
    assert.deepEqual([pages(s).length, shown(s.doc)], [1, "0 false a 1"]);
  });

  test(`${driver}: a newer write drops an answer that waits for a call, and is asked for once after it`, async (t) => {
    const s = await during(t, save, (s) => at(s, "[id=mine]").dispatch("click"));
    write(s, "ab");
    await s.wait(queryWriteGap);
    assert.deepEqual([s.address(), pages(s).length], ["/a?q=ab", 1]);
    calls(s)[0].respond(200, "application/json", '["i","1"]');
    await s.wait(0);
    assert.deepEqual([pages(s).map(search), shown(s.doc)], [["/a?q=a", "/a?q=ab"], "0 false ab 1"]);
  });

  // A call each second that takes 300 ms, and renders that take 800: every
  // answer meets a call.
  test(`${driver}: a page that polls is rendered, once per write, and trips no brake`, async (t) => {
    const s = await open(t, driver, { more: save, box: "layout" });
    const errors = t.mock.method(console, "error", () => {});
    let clock = 0;
    s.state.hold = true;
    const until = async (ms) => {
      for (; clock < ms; clock += 100) {
        if (clock % 1000 === 700) at(s, "[id=mine]").dispatch("click");
        if (clock % 1000 === 0 && clock > 0) calls(s).at(-1).respond(200, "application/json", '["i","1"]');
        for (const r of pages(s)) {
          r.at ??= clock;
          if (!r.aborted && clock === r.at + 800) answerPage(r, search(r));
        }
        await s.wait(100);
      }
    };
    for (let i = 1; i <= 7; i++) {
      write(s, "x".repeat(i));
      await until(i * 3000);
      assert.equal(shown(s.doc), `0 false ${"x".repeat(i)} 1`);
    }
    assert.deepEqual([pages(s).length, errors.mock.calls.length], [7, 0]);
  });

  test(`${driver}: development mode names a call the render waits for long`, async (t) => {
    const s = await open(t, driver, { more: save, box: "layout", dev: true });
    const warned = t.mock.method(console, "warn", () => {});
    at(s, "[id=mine]").dispatch("click");
    write(s, "a");
    await s.wait(queryWriteDelay);
    await s.wait(0);
    assert.equal(warned.mock.callCount(), 0);
    await s.wait(2000);
    assert.match(String(warned.mock.calls[0]?.arguments[0]), /of \/a waits to render the page until procedure app\.mine ends/);
  });

  test(`${driver}: a call of the layout holds back no render of the page`, async (t) => {
    const s = await during(t, undefined, (s) => at(s, "[id=save]").dispatch("click"));
    assert.deepEqual([shown(s.doc), calls(s)[0].aborted], ["0 false a 1", false]);
  });

  test(`${driver}: a composition in the page is waited for, for two seconds without an event; one in the layout is not`, async (t) => {
    const s = await open(t, driver, { box: "id" });
    s.state.hold = true;
    const composition = (kind, target) => s.doc.dispatchEvent({ type: `composition${kind}`, target });
    s.type("a");
    await s.wait(queryWriteDelay);
    composition("start", s.box());
    answerPage(s.requests[0], "/a?q=a");
    await settle();
    assert.equal(shown(s.doc), "0 false  1");
    s.state.hold = false;
    composition("end", s.box());
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false a 1");
    composition("start", s.box());
    s.signal("q").set("ab");
    await s.wait(queryWriteGap);
    assert.equal(shown(s.doc), "0 false a 1");
    await s.wait(composeIdle);
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false ab 1");
    composition("start", s.doc.getElementById("setTab"));
    s.signal("q").set("abc");
    await s.wait(queryWriteGap);
    assert.equal(shown(s.doc), "0 false abc 1");
  });

  test(`${driver}: a refresh waits for no composition and finds the focus by id alone`, async (t) => {
    const s = await open(t, driver, { box: "bare" });
    s.box().focus();
    s.doc.dispatchEvent({ type: "compositionstart", target: s.box() });
    const before = s.box();
    refreshPage();
    await s.wait(0);
    assert.deepEqual([s.box() !== before, s.doc.activeElement === s.box()], [true, false]);
  });

  test(`${driver}: a pointer held on the page is waited for, so its click is not lost`, async (t) => {
    const s = await during(t, save, (s) => s.doc.dispatchEvent({ type: "pointerdown", target: at(s, "[id=mine]"), button: 0 }));
    assert.equal(shown(s.doc), "0 false  1");
    s.doc.dispatchEvent({ type: "pointerup", target: at(s, "[id=mine]") });
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false a 1");
  });

  // The field that lost the focus to the press tells its change.
  test(`${driver}: another field's change does not end the wait for a pointer`, async (t) => {
    const s = await during(t, save, (s) => s.doc.dispatchEvent({ type: "pointerdown", target: at(s, "[id=mine]"), button: 0 }));
    s.doc.dispatchEvent({ type: "change", target: at(s, "input[name=note]") });
    await s.wait(100);
    assert.equal(shown(s.doc), "0 false  1");
    s.doc.dispatchEvent({ type: "pointerup", target: at(s, "[id=mine]") });
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false a 1");
  });

  // A mouse's click comes in the task of its pointerup, after its microtasks.
  test(`${driver}: the answer comes after the click of the release, not in a microtask of it`, async (t) => {
    const s = await during(t, save, (s) => s.doc.dispatchEvent({ type: "pointerdown", target: at(s, "[id=mine]"), button: 0 }));
    s.doc.dispatchEvent({ type: "pointerup", target: at(s, "[id=mine]") });
    for (let i = 0; i < 50; i++) await null;
    assert.equal(shown(s.doc), "0 false  1");
    at(s, "[id=mine]").dispatch("click");
    await s.wait(0);
    assert.deepEqual([shown(s.doc), calls(s).length, calls(s)[0].aborted], ["0 false  1", 1, false], "the click's call is waited for in its turn");
    calls(s)[0].respond(200, "application/json", '["i","1"]');
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false a 1");
  });

  // Its end may never be told (a drag that left the window).
  test(`${driver}: a pointer never let go is waited for ten seconds`, async (t) => {
    const s = await during(t, save, (s) => s.doc.dispatchEvent({ type: "pointerdown", target: at(s, "[id=mine]"), button: 0 }));
    await s.wait(pressLimit - 1);
    await s.wait(0);
    assert.equal(shown(s.doc), "0 false  1");
    await s.wait(1);
    await s.wait(0);
    assert.deepEqual([shown(s.doc), pages(s).length], ["0 false a 1", 1]);
  });

  const submitted = (t) => {
    const was = globalThis.FormData;
    globalThis.FormData = EmptyFormData;
    t.after(() => (globalThis.FormData = was));
    t.mock.method(console, "error", () => {});
    const sent = (s) => s.requests.filter((r) => r.init.method === "POST");
    return {
      more: () => ({ nodes: [h("form", { id: "form", method: "post", "data-ts-form": '["signup"]' })] }),
      submit: (s) => at(s, "[id=form]").dispatchEvent(new SubmitEvent()),
      sent,
      asked: (s) => pages(s).filter((r) => !sent(s).includes(r)).map(search),
    };
  };

  test(`${driver}: a render waits for a form's submission, then asks for the page`, async (t) => {
    const { more, submit, sent, asked } = submitted(t);
    const s = await open(t, driver, { more, box: "layout" });
    s.state.hold = true;
    submit(s);
    await settle();
    s.state.hold = false;
    write(s, "a");
    await s.wait(5000);
    assert.deepEqual([s.address(), sent(s).length, sent(s)[0].aborted, asked(s)], ["/a?q=a", 1, false, []]);
    sent(s)[0].respond(500, "text/plain", "failed");
    await s.wait(0);
    await s.wait(0);
    assert.deepEqual([asked(s), shown(s.doc)], [["/a?q=a"], "0 false a 1"]);
  });

  test(`${driver}: a form submitted while the page is asked for is not aborted: the answer is shown after it`, async (t) => {
    const { more, submit, sent, asked } = submitted(t);
    const s = await during(t, more, submit);
    assert.deepEqual([shown(s.doc), sent(s).length, sent(s)[0].aborted], ["0 false  1", 1, false]);
    sent(s)[0].respond(500, "text/plain", "failed");
    await s.wait(0);
    assert.deepEqual([asked(s), shown(s.doc)], [["/a?q=a"], "0 false a 1"]);
  });

  // What a date half filled shows no script can read or put back.
  test(`${driver}: a date in the making holds the render back until it is whole`, async (t) => {
    const day = (s) => at(s, "input[name=day]");
    const s = await during(t, () => field(40, "t", "", { type: "date", name: "day" }), (s) => {
      day(s).focus();
      showUnread(day(s));
    });
    await s.wait(5000);
    assert.equal(shown(s.doc), "0 false  1");
    showUnread(day(s), false);
    day(s).typeInto("2026-12-25", 0);
    await s.wait(0);
    assert.deepEqual([shown(s.doc), day(s).value, s.doc.activeElement === day(s)], ["0 false a 1", "2026-12-25", true]);
  });

  // A browser says that a field with "1." holds 1, and nothing of the point.
  for (const [what, act] of [
    ["typed", (s, n) => {
      type(s, "input[name=n]", "1");
      s.doc.dispatchEvent({ type: "input", target: n, data: ".", inputType: "insertText" });
    }],
    ["uncovered by a deletion", (s, n) => {
      type(s, "input[name=n]", "1.0");
      s.doc.dispatchEvent({ type: "input", target: n, data: "0", inputType: "insertText" });
      type(s, "input[name=n]", "1");
      s.doc.dispatchEvent({ type: "input", target: n, data: null, inputType: "deleteContentBackward" });
    }],
  ]) {
    test(`${driver}: a decimal point ${what} is waited for until the next input`, async (t) => {
      const s = await during(t, () => field(40, "f", "1", { name: "n", type: "number" }), (s) => act(s, at(s, "input[name=n]")));
      assert.equal(shown(s.doc), "0 false  1");
      type(s, "input[name=n]", "1.5");
      s.doc.dispatchEvent({ type: "input", target: at(s, "input[name=n]"), data: "5", inputType: "insertText" });
      await s.wait(0);
      assert.deepEqual([shown(s.doc), at(s, "input[name=n]").value], ["0 false a 1", "1.5"]);
    });
  }

  test(`${driver}: text a number field does not take yet is waited for until the next input`, async (t) => {
    const s = await during(t, () => field(40, "f", "1", { name: "n", type: "number" }), (s) => {
      type(s, "input[name=n]", "");
      showUnread(at(s, "input[name=n]"));
      s.doc.dispatchEvent({ type: "keydown", target: at(s, "input[name=n]") });
    });
    assert.equal(shown(s.doc), "0 false  1");
    showUnread(at(s, "input[name=n]"), false);
    type(s, "input[name=n]", "1e2");
    s.doc.dispatchEvent({ type: "input", target: at(s, "input[name=n]") });
    await s.wait(0);
    assert.deepEqual([shown(s.doc), at(s, "input[name=n]").value], ["0 false a 1", "1e2"]);
  });
}
