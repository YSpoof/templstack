// Who wrote a render key decides what its write is (docs/urlstatewrites.md,
// "Writing a render key"; navigateMove.js). A write no one typed, a click's
// Set here, is a move: a navigation to the written address, as a link's: the
// leave guard is asked, and until the next page is shown the page on screen
// goes on with its own value, so a declined or failed one leaves nothing to
// undo. A script's never asks and never discards. A field's write lags
// behind instead (urlState.renderWriteHeld.test.mjs). And what both do with
// a redirect, a network that fails, the brake, a flash and a link after
// them. Under both drivers (renderWriteFake.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow, refreshPage } from "../expr.js";
import { effect } from "../reactive.js";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { h, on } from "./fakeDom.mjs";
import { chooseFiles } from "./fakeDomExtra.mjs";
import { shown } from "./keepStatePages.mjs";
import { log, settle } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";

const answerPage = (request, path) => request.respond(200, "text/html", path, "", { "X-Templstack-Page": "build1" });
const offline = () => new TypeError("Failed to fetch");

// record is a page of a record: its title, a draft of a State no rule keeps,
// under an id every record's has, a leave guard on 0:41, and a button whose
// handler sets both keys; keys as member k names the seed's.
const record = (keys = null) => () => ({
  nodes: [
    h("input", { id: "note", value: "", "data-ts-model": '[["0:40"]]' }),
    h("form", { "data-ts-e2.4": `g leave ${JSON.stringify([["0:41"], "Leave?"])}` }),
    h("a", { id: "tabz", href: "/a?tab=z" }),
    h("a", { id: "both", href: "/a?page=2&tab=z" }),
    h("p", { id: "leaves", "data-ts-e2.13": `t leave ${JSON.stringify([["0:4"], "leave"])}` }),
    h("button", { id: "store", ...on("click", "e2.13", [["0:4"], "save"]) }),
    h("button", { id: "nextBoth", ...on("click", "e2.14", [["0:5"], ["0:4"]]) }),
  ],
  entries: [["0:40", "t", ""], ["0:41", "b", false]],
  states: [["0:40", "t", "ffff0000:0", keys], ["0:41", "b", "ffff0000:1", []]],
});

for (const driver of ["history", "api"]) {
  const setup = async (t, { answer, dirty = true, ...options } = {}) => {
    const s = await open(t, driver, { more: record(), box: "layout", ...options });
    const asked = [];
    s.window.confirm = (message) => (asked.push(message), answer);
    const note = () => s.doc.getElementById("note");
    if (dirty) s.signals().get('"0:41"').set(true);
    note().typeInto("typed", 5);
    await settle();
    // Next: a click whose handler sets page to 2.
    const next = async () => {
      s.doc.getElementById("stSetPage").dispatch("click", { isTrusted: true });
      await s.wait(0);
    };
    const now = () => ({ address: s.address(), page: s.signal("page").value(), shown: s.doc.getElementById("stPage").textContent, note: note().value });
    const enter = (text) => s.box().typeInto(text, text.length);
    return { ...s, asked, note, next, now, enter };
  };
  const first = { address: "/a", page: 1n, shown: "1", note: "typed" };
  const second = { address: "/a?page=2", page: 2n, shown: "2", note: "" };

  // Save, whose handler reads the key and the draft, writes the record on
  // screen in every case.
  test(`${driver}: a click's write asks the leave guard; accepted, the next record is shown without the draft`, async (t) => {
    const s = await setup(t, { answer: true });
    const left = [];
    s.doc.addEventListener("templstack:leave", (event) => left.push(new URL(event.detail.url).search));
    await s.next();
    assert.deepEqual([s.asked, s.now(), s.paths(), s.entries(), left], [["Leave?"], second, ["/a?page=2"], 1, ["?page=2"]]);
  });

  test(`${driver}: declined, a click's write leaves the key, the address and the page as they are`, async (t) => {
    const s = await setup(t, { answer: false });
    await s.next();
    assert.deepEqual([s.asked, s.now(), s.paths(), s.entries()], [["Leave?"], first, [], 1]);
    await s.wait(5000);
    assert.deepEqual([s.asked.length, s.now()], [1, first], "asked once");
    await s.next();
    assert.equal(s.asked.length, 2, "and again for the next");
  });

  test(`${driver}: without a guard a click's write renders as a link does: the draft goes, no other record shows it`, async (t) => {
    const s = await setup(t, { dirty: false });
    await s.next();
    assert.deepEqual([s.asked, s.now()], [[], second]);
  });

  test(`${driver}: a click's write no answer comes for leaves the page as it is, said once, and works again`, async (t) => {
    const s = await setup(t, { dirty: false });
    const warned = t.mock.method(console, "warn", () => {});
    s.state.hold = true;
    for (let i = 0; i < 2; i++) {
      await s.next();
      await s.wait(queryWriteGap);
      s.requests.at(-1).fail(offline());
      await s.wait(0);
      assert.deepEqual([s.now(), s.window.loads], [first, []]);
    }
    assert.equal(warned.mock.callCount(), 1);
    s.state.hold = false;
    await s.next();
    await s.wait(queryWriteGap);
    assert.deepEqual(s.now(), second);
  });

  test(`${driver}: a click's write whose answer is no page of this build loads the document`, async (t) => {
    const s = await setup(t, { dirty: false });
    t.mock.method(console, "warn", () => {});
    s.state.fail = true;
    await s.next();
    assert.deepEqual(s.window.loads, [["replace", "https://site.test/a?page=2"]]);
  });

  test(`${driver}: the layouts' guard is asked once the answer replaces them; declined, the page stays`, async (t) => {
    const s = await setup(t, { answer: false, dirty: false, box: "frame" });
    s.signals().get("1").set(true); // the layout's guard
    s.act(() => s.signal("q").set("a")); // the frame differs with q
    await s.wait(0);
    assert.deepEqual([s.asked, s.address(), s.signal("q").value(), shown(s.doc)], [["Leave the layout?"], "/a", "", "0 false  1"]);
  });

  test(`${driver}: a write of a field and one of a click at once: declined, the field's stays`, async (t) => {
    const s = await setup(t, { answer: false });
    s.enter("a");
    await s.next();
    assert.deepEqual([s.asked, s.now(), s.signal("q").value()], [["Leave?"], { ...first, address: "/a?q=a" }, "a"]);
  });

  test(`${driver}: a field's write asks nothing, fires no leave and keeps its value`, async (t) => {
    const s = await setup(t, { answer: true });
    const left = [];
    s.doc.addEventListener("templstack:leave", () => left.push(1));
    s.enter("a");
    await s.wait(5000);
    assert.deepEqual([s.asked, s.now(), s.signal("q").value(), left], [[], { ...first, address: "/a?q=a" }, "a", []]);
  });

  // Whose a write is: the handler of a visitor's input, at once or delayed,
  // and the effects it causes; a script's input event is no field's: its
  // write is dropped, with the draft there.
  for (const [what, event, fields, held] of [
    ["a visitor's input", "input", { isTrusted: true }, true],
    ["a visitor's input, delayed", "input/debounce:300", { isTrusted: true }, true],
    ["a script's input event", "input", {}, false],
  ]) {
    test(`${driver}: what the handler of ${what} sets is ${held ? "a field's" : "no field's"} write`, async (t) => {
      const more = () => {
        const { nodes, ...rest } = record()();
        return { ...rest, nodes: [...nodes, h("input", { type: "search", ...on(event, "e2.12", [["0:5"], ["0:4"]]) })] };
      };
      const s = await setup(t, { answer: true, more });
      s.doc.querySelector("input[type=search]").typeInto("a", 1, 1, fields);
      await s.wait(300);
      await s.wait(queryWriteDelay);
      assert.deepEqual([s.address(), s.asked.length, s.note().value], [held ? "/a?q=a" : "/a", 0, "typed"]);
    });
  }

  // -------------------------------------------------------------------------
  // While a move is under way the page on screen keeps its own value

  test(`${driver}: until the next page is shown the leave handlers, a Save and the page read the old value`, async (t) => {
    const s = await setup(t, { answer: true });
    const seen = [];
    t.after(effect(() => void seen.push(s.signal("page").get())));
    log.length = 0;
    s.state.hold = true;
    await s.next();
    s.doc.getElementById("store").dispatch("click", { isTrusted: true });
    await settle();
    assert.deepEqual([log.filter((line) => /^(leave|save) \d/.test(line)), s.now(), seen], [["leave 1", "save 1"], first, [1n]]);
    answerPage(s.requests[0], "/a?page=2");
    await settle();
    assert.deepEqual([s.now(), seen], [second, [1n]], "the next page has a signal of its own");
  });

  test(`${driver}: a handler reads what it set, and the keys it sets make one move`, async (t) => {
    const s = await setup(t, { dirty: false });
    log.length = 0;
    s.state.hold = true;
    s.doc.getElementById("nextBoth").dispatch("click", { isTrusted: true });
    assert.equal(s.signal("page").value(), 2n, "until the update");
    await settle();
    assert.deepEqual([log.filter((line) => line.startsWith("next")), s.signal("page").value(), s.signal("q").value()], [["next 2 a"], 1n, ""]);
    assert.deepEqual(s.paths(), ["/a?q=a&page=2"]);
    answerPage(s.requests[0], "/a?q=a&page=2");
    await settle();
    assert.equal(shown(s.doc), "0 false a 2");
  });

  test(`${driver}: a move takes the place of the one under way: one question, one leave`, async (t) => {
    const s = await setup(t, { answer: true });
    const left = [];
    s.doc.addEventListener("templstack:leave", (event) => left.push(new URL(event.detail.url).search));
    log.length = 0;
    s.state.hold = true;
    await s.next();
    await s.next(); // the same: under way already
    assert.equal(s.paths().length, 1);
    s.act(() => s.signal("page").set(3n));
    await s.wait(0);
    assert.deepEqual([s.requests[0].aborted, s.paths()], [true, ["/a?page=2", "/a?page=3"]]);
    answerPage(s.requests[1], "/a?page=3");
    await settle();
    assert.deepEqual([s.now().shown, s.asked, left, log.filter((line) => /^leave \d/.test(line))], ["3", ["Leave?"], ["?page=2"], ["leave 1"]]);
  });

  test(`${driver}: a move back to the page on screen ends the one under way`, async (t) => {
    const s = await setup(t, { answer: true });
    s.state.hold = true;
    await s.next();
    s.act(() => s.signal("page").set(1n));
    await s.wait(0);
    assert.deepEqual([s.requests[0].aborted, s.now(), s.doc.documentElement.getAttribute("data-templstack-pending")], [true, first, null]);
  });

  test(`${driver}: a refresh asked for meanwhile is the move's: its page is fresh`, async (t) => {
    const s = await setup(t, { dirty: false });
    s.state.hold = true;
    await s.next();
    refreshPage();
    await s.wait(0);
    assert.deepEqual(s.paths(), ["/a?page=2"]);
    answerPage(s.requests[0], "/a?page=2");
    await settle();
    assert.deepEqual(s.now(), second);
  });

  test(`${driver}: what is typed while a move is under way stays, and is rendered next`, async (t) => {
    const s = await setup(t, { dirty: false });
    s.state.hold = true;
    await s.next();
    s.enter("ab");
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths().length], ["/a", 1]);
    s.state.hold = false;
    answerPage(s.requests[0], "/a?page=2");
    await settle();
    assert.deepEqual([s.now(), s.box().value], [second, "ab"]);
    await s.wait(queryWriteGap);
    assert.deepEqual([s.address(), shown(s.doc)], ["/a?page=2&q=ab", "0 false ab 2"]);
  });

  // -------------------------------------------------------------------------
  // A choice is a move, bound or not

  const pick = (attributes) => () => {
    const { nodes, ...rest } = record()();
    return { ...rest, nodes: [...nodes, h("select", { id: "pick", ...attributes }, h("option", { value: "" }), h("option", { value: "a" }), h("option", { value: "b" }))] };
  };
  for (const [what, attributes] of [
    ["bound", { "data-ts-model": '[["0:5"]]' }],
    ["with a handler", on("change", "e2.15", [["0:5"]])],
  ]) {
    const choose = async (s, value) => {
      const el = s.doc.getElementById("pick");
      s.doc.dispatchEvent({ type: "pointerdown", target: el, button: 0 });
      el.value = value;
      el.dispatch("input", { isTrusted: true });
      el.dispatch("change", { isTrusted: true });
      s.doc.dispatchEvent({ type: "change", target: el, isTrusted: true });
      await s.wait(0);
    };

    test(`${driver}: a select ${what} beside a draft asks the guard; declined, it shows the page's value again`, async (t) => {
      const s = await setup(t, { answer: false, more: pick(attributes) });
      for (const value of ["a", "b"]) {
        await choose(s, value);
        assert.deepEqual([s.asked.splice(0), s.now(), s.signal("q").value(), s.doc.getElementById("pick").value], [["Leave?"], first, "", ""]);
      }
    });

    test(`${driver}: a select ${what} renders the page of its choice`, async (t) => {
      const s = await setup(t, { answer: true, more: pick(attributes) });
      await choose(s, "a");
      assert.deepEqual([s.asked, s.address(), s.signal("q").value(), s.note().value], [["Leave?"], "/a?q=a", "a", ""]);
    });
  }

  for (const type of ["checkbox", "radio", "range", "color", "date", "time", "week"]) {
    test(`${driver}: a ${type} whose handler sets a key moves, and goes back when declined`, async (t) => {
      const more = () => {
        const { nodes, ...rest } = record()();
        const attributes = { type, name: "pick", ...on("change", "e2.15", [["0:5"]]) };
        return { ...rest, nodes: [...nodes, h("input", { id: "pick", value: "a", ...attributes }), h("input", { id: "other", value: "b", checked: "", ...attributes })] };
      };
      const s = await setup(t, { answer: false, more });
      const el = s.doc.getElementById("pick");
      const other = s.doc.getElementById("other");
      const state = () => [el.checked, el.value, other.checked, other.value];
      const before = state();
      if (type === "checkbox" || type === "radio") el.checked = true;
      else el.value = "b";
      if (type === "radio") other.checked = false;
      el.dispatch("change", { isTrusted: true });
      await s.wait(0);
      assert.deepEqual([s.asked, state(), s.now()], [["Leave?"], before, first]);
    });
  }

  test(`${driver}: a range being dragged moves once, as it is let go`, async (t) => {
    const s = await setup(t, { answer: true, more: () => ({ ...record()(), nodes: [...record()().nodes, h("input", { id: "pick", type: "range", value: "50", "data-ts-model": '[["0:5"]]' })] }) });
    const el = s.doc.getElementById("pick");
    for (const value of ["51", "52", "53"]) {
      s.doc.dispatchEvent({ type: "input", target: el, isTrusted: true });
      el.value = value;
      el.dispatch("input", { isTrusted: true });
      await s.wait(100);
      assert.deepEqual([el.value, s.asked, s.signal("q").value()], [value, [], ""]);
    }
    s.doc.dispatchEvent({ type: "change", target: el, isTrusted: true });
    el.dispatch("change", { isTrusted: true });
    await s.wait(0);
    assert.deepEqual([s.asked, s.paths()], [["Leave?"], ["/a?q=53"]]);
  });

  // -------------------------------------------------------------------------
  // A move no event of the visitor's made

  const said = (method) => method.mock.calls.map((c) => String(c.arguments[0]));

  test(`${driver}: a timer that writes a key under a true guard never asks: dropped, said once, then stopped by the brake`, async (t) => {
    const s = await setup(t, { answer: true, dev: true });
    const warned = t.mock.method(console, "warn", () => {});
    const errors = t.mock.method(console, "error", () => {});
    const left = [];
    s.doc.addEventListener("templstack:leave", () => left.push(1));
    for (let i = 2; i < 12; i++) {
      s.signal("page").set(BigInt(i));
      await s.wait(0);
      assert.deepEqual([s.now(), s.paths(), s.asked, left], [first, [], [], []]);
      await s.wait(1000);
    }
    assert.equal(said(warned).filter((text) => text.includes("was dropped")).length, 1);
    assert.match(said(warned).find((text) => text.includes("was dropped")), /a write of "page" that no event of the visitor's made.*a leave guard is true/);
    assert.equal(said(errors).filter((text) => text.includes("rendered no more")).length, 1);
  });

  test(`${driver}: a timer's write is dropped for a draft without a guard, and made once it is gone`, async (t) => {
    const s = await setup(t, { answer: true, dirty: false });
    s.signal("page").set(2n);
    await s.wait(5000);
    assert.deepEqual([s.now(), log.includes("leave 1")], [first, false]);
    s.note().typeInto("", 0);
    await settle();
    s.signal("page").set(2n);
    await s.wait(0);
    assert.deepEqual([s.now(), log.includes("leave 1")], [second, true]);
  });

  // Leave work asked for before the fetch may change the page: a script's
  // move, whose first answer said that nothing would be lost, asks again.
  test(`${driver}: a timer's move runs the leave work before the page it shows is fetched`, async (t) => {
    const more = () => {
      const { nodes, ...rest } = record()();
      return { ...rest, nodes: nodes.map((el) => (el.getAttribute("id") === "leaves" ? h("p", { "data-ts-e2.13": `t leave/beforeFetch ${JSON.stringify([["0:4"], "leave"])}` }) : el)) };
    };
    const s = await setup(t, { dirty: false, more });
    s.note().typeInto("", 0);
    await settle(); // the update of the typing is over
    log.length = 0;
    s.signal("page").set(2n);
    await s.wait(0);
    assert.deepEqual([s.now(), s.paths(), log.filter((line) => /^leave \d/.test(line))], [second, ["/a?page=2", "/a?page=2"], ["leave 1"]]);
  });

  // An effect that sets the key it reads: dropped, its value never changed,
  // so it does not run again for it; a page that renders reaches the brake.
  test(`${driver}: an effect that writes the key it reads asks nothing and does not loop on a dropped move`, async (t) => {
    const s = await setup(t, { answer: true });
    const errors = t.mock.method(console, "error", () => {});
    let runs = 0;
    const page = s.signal("page");
    t.after(effect(() => (runs++, page.set(page.get() + 1n))));
    for (let i = 0; i < 10; i++) await s.wait(1000);
    assert.deepEqual([runs, s.asked, s.now(), errors.mock.callCount()], [1, [], first, 0]);
  });

  test(`${driver}: an effect of each page that writes its key is stopped after five renders`, async (t) => {
    const s = await open(t, driver);
    const errors = t.mock.method(console, "error", () => {});
    const effects = [];
    t.after(() => effects.forEach((stop) => stop()));
    const run = () => {
      const page = s.signal("page");
      effects.push(effect(() => page.set(page.get() + 1n)));
    };
    s.doc.addEventListener("templstack:navigate", run);
    run();
    for (let i = 0; i < 12; i++) await s.wait(100);
    assert.deepEqual([s.paths().length, s.address()], [5, "/a?page=6"]);
    assert.equal(said(errors).filter((text) => text.includes("rendered no more")).length, 1);
  });

  test(`${driver}: what a delayed handler of a click writes is no visitor's`, async (t) => {
    const more = () => ({ ...record()(), nodes: [...record()().nodes, h("button", { id: "late", ...on("click/debounce:300", "e2.11", [["0:4"]]) })] });
    const s = await setup(t, { answer: true, more });
    s.doc.getElementById("late").dispatch("click", { isTrusted: true });
    await s.wait(300);
    await s.wait(0);
    assert.deepEqual([s.asked, s.now()], [[], first]);
  });

  // After an await the click is over, so is one a script dispatches, in a
  // handler of the visitor's too.
  test(`${driver}: what a handler writes after an await is no visitor's`, async (t) => {
    const s = await setup(t, { answer: true });
    s.act(async () => {
      await null;
      s.signal("page").set(2n);
    });
    s.act(() => s.doc.getElementById("stSetPage").dispatch("click"));
    await s.wait(5000);
    assert.deepEqual([s.asked, s.now()], [[], first]);
  });

  test(`${driver}: a click right after typing in a Lazy field writes as a click`, async (t) => {
    const s = await setup(t, { answer: false, box: "lazy" });
    s.type("a"); // held back; the click makes it first
    await s.next();
    assert.deepEqual([s.asked.length, s.now().page, s.signal("q").value(), s.address()], [1, 1n, "a", "/a?q=a"]);
  });

  // -------------------------------------------------------------------------
  // A redirect to another page, a network that fails

  test(`${driver}: a field's write redirected to another page keeps a page that holds a draft`, async (t) => {
    const s = await setup(t, { dirty: false });
    const warned = t.mock.method(console, "warn", () => {});
    s.state.redirect = (path) => (path.startsWith("/a?q=") ? "/login" : null);
    s.enter("a");
    await s.wait(5000);
    assert.deepEqual([s.now(), s.paths()], [{ ...first, address: "/a?q=a" }, ["/a?q=a"]]);
    assert.match(warned.mock.calls.map((c) => c.arguments.join(" ")).join("\n"), /redirects to \/login/);
    s.note().typeInto("", 0);
    s.enter("ab");
    await s.wait(5000);
    assert.equal(s.address(), "/login");
  });

  test(`${driver}: a click's write redirected to another page asked the guard before, once`, async (t) => {
    const s = await setup(t, { answer: true });
    s.state.redirect = (path) => (path.startsWith("/a?page=2") ? "/login" : null);
    const left = [];
    s.doc.addEventListener("templstack:leave", (event) => left.push(new URL(event.detail.url).pathname));
    log.length = 0;
    await s.next();
    await s.wait(0);
    assert.deepEqual([s.asked, s.address(), left, log.filter((line) => /^leave \d/.test(line))], [["Leave?"], "/login", ["/a"], ["leave 1"]]);
  });

  test(`${driver}: a field's write no answer comes for keeps the page, said once; the next write tries again`, async (t) => {
    const s = await setup(t, { dirty: false });
    s.note().typeInto("", 0);
    const warned = t.mock.method(console, "warn", () => {});
    s.state.hold = true;
    for (const text of ["a", "ab"]) {
      s.enter(text);
      await s.wait(queryWriteGap);
      s.requests.at(-1).fail(offline());
      await s.wait(0);
    }
    assert.deepEqual([s.address(), s.window.loads, s.paths().length, warned.mock.callCount(), s.box().value], ["/a?q=ab", [], 2, 1, "ab"]);
    s.state.hold = false;
    s.enter("abc");
    await s.wait(queryWriteGap);
    assert.equal(shown(s.doc), "0 false abc 1");
  });

  // -------------------------------------------------------------------------
  // The brake

  test(`${driver}: a page that shows the next slide every three seconds is never stopped`, async (t) => {
    const s = await open(t, driver);
    s.state.hold = true;
    for (let i = 2; i <= 9; i++) {
      s.signal("page").set(BigInt(i));
      await s.wait(queryWriteDelay);
      await s.wait(1300);
      answerPage(s.requests.at(-1), `/a?page=${i}`);
      await s.wait(1400);
      assert.equal(s.doc.getElementById("stPage").textContent, String(i));
    }
  });

  test(`${driver}: only a new write counts for the brake, not one tried again`, async (t) => {
    const s = await open(t, driver, { box: "layout", more: () => ({ nodes: [h("form", { id: "form" }, h("input", { id: "file", type: "file" }))] }) });
    const errors = t.mock.method(console, "error", () => {});
    chooseFiles(s.doc.getElementById("file"), [{ name: "a" }]);
    s.box().typeInto("a", 1);
    await s.wait(queryWriteDelay);
    for (let i = 0; i < 9; i++) {
      s.doc.dispatchEvent({ type: "reset", target: s.doc.getElementById("form") });
      await s.wait(0);
      await s.wait(100);
    }
    chooseFiles(s.doc.getElementById("file"), []);
    s.doc.dispatchEvent({ type: "reset", target: s.doc.getElementById("form") });
    await s.wait(0);
    await s.wait(100);
    assert.deepEqual([shown(s.doc), errors.mock.callCount()], ["0 false a 1", 0]);
  });

  // -------------------------------------------------------------------------
  // What comes after

  // Back over a change of a followed key asks for nothing, also when the
  // page showed a flash before the write: the page rendered has none.
  test(`${driver}: after a flashed page was rendered back over a followed key fetches nothing`, async (t) => {
    const s = await open(t, driver, { first: "flash /a?side=y", at: "/a?side=y", more: (params) => ({ nodes: [h("a", { id: "side", href: "/a?side=z&q=a" }), h("input", { "data-ts-model": '[["0:45"]]' })], entries: [["0:45", "t", params.get("side") ?? "", ["q", "side", ""]]] }) });
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.paths()], ["/a?side=y&q=a", ["/a?side=y&q=a"]]);
    await s.go("side");
    await settle();
    assert.equal(s.address(), "/a?side=z&q=a");
    s.back();
    await s.wait(0);
    assert.deepEqual([s.address(), s.signal("side").value(), s.paths().length], ["/a?side=y&q=a", "y", 1]);
  });

  // A plain link keeps what it always kept: a State whose seed peeks at a
  // key that a link changed alone before starts again with the next link
  // that renders the page.
  test(`${driver}: after a link that changed a followed key alone, a State seeded from it starts again at the next render`, async (t) => {
    const s = await setup(t, { dirty: false, more: record(["tab"]) });
    await s.go("tabz");
    await settle();
    assert.deepEqual([s.address(), s.paths(), s.note().value], ["/a?tab=z", [], "typed"]);
    await s.go("both");
    await settle();
    assert.deepEqual([s.address(), s.note().value], ["/a?page=2&tab=z", ""]);
  });

  test(`${driver}: a write after such a link renders the address with both`, async (t) => {
    const s = await setup(t, { dirty: false });
    await s.go("tabz");
    await settle();
    await s.next();
    assert.deepEqual([s.paths(), s.now()], [["/a?tab=z&page=2"], { ...second, address: "/a?tab=z&page=2" }]);
  });

  test(`${driver}: a navigation meanwhile ends a click's write`, async (t) => {
    const s = await setup(t, { dirty: false });
    s.state.hold = true;
    await s.next();
    s.state.hold = false;
    await follow("/b", {});
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths()], ["/b", ["/a?page=2", "/b"]]);
  });
}
