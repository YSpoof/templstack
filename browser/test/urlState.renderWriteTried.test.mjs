// A value a handler only tried (docs/urlstatewrites.md, "Writing a render key";
// reactive.js attempt): the code that set a render key reads it until it
// returns, and nothing else ever does: not the address, the history entry's
// record or a request, not another handler, a leave guard or a leave
// handler that runs meanwhile, and not the next page. Under both drivers
// (renderWriteRecord.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { refreshPage } from "../expr.js";
import { h, on } from "./fakeDom.mjs";
import { log, settle, table } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";
import { enter, openRecord, visit } from "./renderWriteRecord.mjs";

// e2.22: id.Set(2); ui.Go("/b"). e2.23: ui.Go("/b"); id.Set(2).
table.e2[22] = [(page) => () => (page.set(2n), $.go("/b"), void log.push(`reads ${page.get()}`)), "s"];
table.e2[23] = [(page) => () => ($.go("/b"), page.set(2n)), "s"];
// e2.24: a guard on the first record alone. e2.25: a leave handler's note.
table.e2[24] = [(page) => page.get() === 1n, "s"];
table.e2[25] = [(page) => () => void log.push(`leaves ${page.get()}`), "s"];

const answerPage = (request, path) => request.respond(200, "text/html", path, "", { "X-Templstack-Page": "build1" });
const lazy = { nodes: (params) => [h("input", { id: "id", type: "number", value: params.get("page") ?? "1", "data-ts-model": '[["0:4"]] lazy' })] };

for (const driver of ["history", "api"]) {
  // The box goes with its page, as what is typed into any field a link
  // discards: the next record's shows its own number, and none is written.
  test(`${driver}: a number typed into a Lazy box while the next record is on its way is not that record's`, async (t) => {
    const s = await openRecord(t, driver, { draft: "", guarded: false, page: lazy });
    s.state.hold = true;
    await s.click("stSetPage");
    s.at("id").focus();
    visit(s.at("id"), "focusin");
    enter(s.at("id"), "7");
    await settle();
    answerPage(s.requests[0], "/a?page=2");
    await settle();
    s.state.hold = false;
    assert.deepEqual([s.now(), s.at("id").value, await s.saved()], [["/a?page=2", "2", "2"], "2", "2 body 2 "]);
    await s.wait(5000);
    assert.deepEqual([s.now(), s.paths()], [["/a?page=2", "2", "2"], ["/a?page=2"]]);
  });

  test(`${driver}: a Lazy number box of the layout stays, with what is typed, whose change is a move of its own`, async (t) => {
    const s = await open(t, driver, { box: "number" });
    s.state.hold = true;
    s.act(() => s.signal("page").set(2n));
    await s.wait(0);
    const box = s.box();
    box.focus();
    visit(box, "focusin");
    enter(box, "7");
    await settle();
    answerPage(s.requests[0], "/a?page=2");
    await settle();
    const now = () => [s.address(), s.signal("page").value(), s.doc.getElementById("stPage").textContent, s.box() === box, box.value];
    assert.deepEqual(now(), ["/a?page=2", 2n, "2", true, "7"]);
    s.state.hold = false;
    visit(box, "change");
    await s.wait(0);
    assert.deepEqual([now(), s.paths()], [["/a?page=7", 7n, "7", true, "7"], ["/a?page=2", "/a?page=7"]]);
  });

  test(`${driver}: a handler that sets a key and goes elsewhere leaves its entry and record the first record's`, async (t) => {
    const s = await openRecord(t, driver, { draft: "", guarded: false, page: { nodes: () => [h("button", { id: "off", ...on("click", "e2.22", [["0:4"]]) })] } });
    const items = new Map();
    s.window.sessionStorage = { getItem: (key) => items.get(key) ?? null, setItem: (key, value) => void items.set(key, value), removeItem: (key) => void items.delete(key) };
    s.at("body").typeInto("mine", 4);
    await settle();
    s.type("a"); // written 300 ms later, or as the page is left
    await settle();
    await s.click("off");
    assert.equal(log.includes("reads 2"), true, "the handler itself reads what it set");
    const records = [...items].filter(([key]) => key.startsWith("templstack:snapshot:")).map(([, text]) => JSON.parse(text).url);
    assert.deepEqual([s.address(), records.filter((url) => url.startsWith("/a"))], ["/b", ["/a?q=a"]]);
    s.back();
    await s.wait(0);
    assert.deepEqual([s.address(), s.at("body").value], ["/a?q=a", "mine"]);
  });

  for (const [what, ref] of [["then goes elsewhere", "e2.22"], ["after it went elsewhere", "e2.23"]]) {
    test(`${driver}: the guard and the leave handler of a record do not see a key its handler sets ${what}`, async (t) => {
      const nodes = () => [
        h("button", { id: "off", ...on("click", ref, [["0:4"]]) }),
        h("form", { "data-ts-e2.24": `g leave ${JSON.stringify([["0:4"], "The first?"])}` }),
        h("p", { "data-ts-e2.25": `t leave ${JSON.stringify([["0:4"]])}` }),
      ];
      const s = await openRecord(t, driver, { draft: "", guarded: false, page: { nodes } });
      await s.click("off");
      await s.wait(0);
      assert.deepEqual([s.asked, log.filter((line) => line.startsWith("leaves")), s.address()], [["The first?"], ["leaves 1"], "/b"], "nor does the next page get it");
    });
  }

  test(`${driver}: another handler, run by an event the first dispatches, saves the record on screen`, async (t) => {
    const s = await openRecord(t, driver, { draft: "" });
    s.act(() => {
      s.signal("page").set(2n);
      s.at("store").dispatch("click");
      assert.equal(s.signal("page").value(), 2n, "the first still reads its own");
    });
    assert.deepEqual(log.filter((line) => line.startsWith("save")), ["save 1 body 1 "]);
  });

  test(`${driver}: a refresh while digits wait in a Lazy box carries them into no key`, async (t) => {
    const s = await openRecord(t, driver, { draft: "", guarded: false, page: lazy });
    enter(s.at("id"), "7");
    refreshPage();
    await s.wait(0);
    await s.wait(5000);
    assert.deepEqual(s.now(), ["/a", "1", "1"]);
  });
}
