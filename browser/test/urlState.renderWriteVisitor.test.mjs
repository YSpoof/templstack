// A write of a render key and the visitor: the page the write renders may be
// another visitor's, the session changed in another tab meanwhile. What was
// entered, opened or focused goes into it by the rule of a refresh
// (navigate.refreshVisitor.test.mjs): for the same visitor, or from a page
// that named none. Into another visitor's page only the address goes, which
// the server rendered it from, and the scroll; where text the visitor typed
// would be lost for it, the page on screen stays, as before a page of
// another address. Under both drivers (renderWriteFake.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { visitorAnswered } from "../visitor.js";
import { h, on } from "./fakeDom.mjs";
import { shown } from "./keepStatePages.mjs";
import { layout, settle } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";

const respond = (request, path) => request.respond(200, "text/html", path, "", { "X-Templstack-Page": "build1" });
const more = () => ({
  nodes: [
    h("dialog", { id: "dialog" }),
    h("div", { id: "popover", popover: "" }),
    h("input", { type: "search", id: "search", ...on("input", "e2.15", [["0:5"]]) }),
    h("textarea", { id: "free" }),
  ],
});

for (const driver of ["history", "api"]) {
  /** during has act write a render key of the page of the visitor tag from, which took the tag adopted from an answer (null: none), runs meanwhile, answers with the page at path of the tag to, and runs late as that is parsed, in the task that shows it. */
  const during = async (t, { from = "alice", adopted = null, to = "bob", box = "id", path = "/a?q=a", act, meanwhile = () => {}, late = () => {} }) => {
    let parsing = () => {};
    const s = await open(t, driver, { box, more: () => (parsing(), more()), visitor: from });
    if (adopted !== null) visitorAnswered(s.window, from ?? "", new Response(null, { headers: { "X-Templstack-Visitor": adopted } }), { content: false, moved: true });
    const body = s.doc.body;
    s.state.hold = true;
    act(s);
    await s.wait(queryWriteDelay);
    assert.deepEqual(s.paths(), [path]);
    meanwhile(s);
    await settle();
    s.doc.documentElement.scrollTop = 300;
    layout.visitor = to;
    s.state.hold = false;
    parsing = () => {
      parsing = () => {};
      late(s);
    };
    respond(s.requests[0], path);
    await settle();
    return { ...s, at: (id) => s.doc.getElementById(id), swapped: () => s.doc.body !== body };
  };
  const typed = (s) => s.type("a");
  /** ahead types on, changes another key, opens a dialog and a popover, and leaves the focus in the box. */
  const ahead = (s) => {
    s.doc.getElementById("popover").showPopover();
    s.doc.getElementById("dialog").show();
    s.signal("tab").set("y");
    s.type("ab");
  };
  const view = (s) => ({
    box: s.box().value,
    keys: [s.signal("q").value(), s.signal("tab").value()],
    open: [s.at("dialog").hasAttribute("open"), s.at("popover").matches(":popover-open")],
    focused: s.doc.activeElement === s.box(),
    scroll: s.doc.documentElement.scrollTop,
  });
  const kept = { box: "ab", keys: ["ab", "y"], open: [true, true], focused: true, scroll: 300 };
  const fresh = { box: "a", keys: ["a", ""], open: [false, false], focused: false, scroll: 300 };

  for (const [from, to, want, adopted = null] of [["alice", "alice", kept], [null, null, kept], [null, "alice", kept], ["alice", "bob", fresh], ["alice", null, fresh], [null, "alice", kept, "alice"], [null, "bob", fresh, "alice"], ["alice", "alice2", kept, "alice2"], ["alice", "alice", kept, "alice2"]]) {
    test(`${driver}: typed text, from a page of ${from}${adopted === null ? "" : `, by now of ${adopted},`} to one of ${to}: what ran ahead, is open and focused ${want === kept ? "stays" : "goes"}`, async (t) => {
      const s = await during(t, { from, adopted, to, act: typed, meanwhile: ahead });
      assert.equal(shown(s.doc), "0 false a 1", "the page of the address written");
      assert.deepEqual(view(s), want);
      if (want === kept) return;
      await s.wait(5000);
      assert.deepEqual([s.address(), s.paths()], ["/a?q=a", ["/a?q=a"]], "nothing of the page left is written later");
    });
  }

  // A locked page holds another visitor's content: its own visitor's page takes nothing of it.
  test(`${driver}: typed text, from a locked page of alice to one of alice: only the address and the scroll stay`, async (t) => {
    const lock = (s) => visitorAnswered(s.window, "alice", new Response(null), { content: true, moved: false });
    const s = await during(t, { from: "alice", to: "alice", act: typed, meanwhile: (s) => (ahead(s), lock(s)) });
    assert.deepEqual([shown(s.doc), view(s)], ["0 false a 1", fresh]);
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths()], ["/a?q=a", ["/a?q=a"]]);
  });

  test(`${driver}: a visitor's move shown as another visitor's page takes nothing along`, async (t) => {
    const s = await during(t, { path: "/a?page=2", act: (s) => s.act(() => s.signal("page").set(2n)), meanwhile: ahead });
    assert.deepEqual([shown(s.doc), view(s)], ["0 false  2", { ...fresh, box: "", keys: ["", ""] }]);
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths().length], ["/a?page=2", 1]);
  });

  test(`${driver}: a search box without a binding shows what another visitor's page renders`, async (t) => {
    const enter = (text) => (s) => {
      const search = s.doc.getElementById("search");
      search.focus();
      search.typeInto(text, text.length, text.length, { isTrusted: true });
    };
    const s = await during(t, { act: enter("a"), meanwhile: enter("ab") });
    assert.deepEqual([shown(s.doc), s.at("search").value, s.doc.activeElement === s.at("search")], ["0 false a 1", "", false]);
  });

  test(`${driver}: what a Lazy box holds back is written into no address of another visitor's page`, async (t) => {
    const s = await during(t, { box: "lazy", path: "/a?page=2", act: (s) => s.signal("page").set(2n), meanwhile: (s) => s.type("abc") });
    await s.wait(queryWriteGap);
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths().length, s.box().value, s.signal("q").value()], ["/a?page=2", 1, "", ""]);
  });

  // A page of another visitor is as another page: what the visitor entered
  // that no address holds would be lost, and is never put into it.
  for (const [what, act, path, edit] of [
    ["an edited snapshot, typed text", typed, "/a?q=a", (s) => s.doc.querySelector("input[name=note]")],
    ["the focused field without a binding, typed text", typed, "/a?q=a", (s) => s.doc.getElementById("free")],
    ["the focused field without a binding, a script's move", (s) => s.signal("page").set(2n), "/a?page=2", (s) => s.doc.getElementById("free")],
  ]) {
    const meanwhile = (s) => {
      edit(s).focus();
      edit(s).typeInto("mine", 4);
    };
    test(`${driver}: ${what}: the page stays where another visitor's would lose it`, async (t) => {
      const s = await during(t, { act, path, meanwhile });
      assert.deepEqual([s.swapped(), edit(s).value, s.window.loads], [false, "mine", []]);
    });
    test(`${driver}: ${what}: the same visitor's page is shown and keeps it`, async (t) => {
      const s = await during(t, { to: "alice", act, path, meanwhile });
      assert.deepEqual([shown(s.doc), edit(s).value], [path === "/a?q=a" ? "0 false a 1" : "0 false  2", "mine"]);
    });
  }

  // A move written on the page left, not started when the other is shown.
  for (const [to, address] of [["alice", "/a?page=2&q=a"], ["bob", "/a?q=a"]]) {
    test(`${driver}: a move written as a page of ${to} is shown is ${to === "bob" ? "dropped" : "made"}`, async (t) => {
      const s = await during(t, { to, act: typed, late: (s) => s.act(() => s.signal("page").set(2n)) });
      await s.wait(5000);
      const at = new URL(s.address(), "https://site.test");
      at.searchParams.sort();
      assert.equal(at.pathname + at.search, address);
    });
  }
}
