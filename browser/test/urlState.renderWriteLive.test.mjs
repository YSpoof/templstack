// What the visitor types while a write of a render key renders the page
// again (docs/urlstate.md, "Render keys"): the render shows the address it
// was made for, and what ran ahead of it, the characters typed since, stays
// in the signal and in the box, and is written and rendered next. The box
// keeps its focus and its caret: in layouts that stay by staying, else by
// its id, or as the one box bound to its key, also when the body is replaced
// (box "frame"). Under both drivers
// (renderWriteFake.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { shown } from "./keepStatePages.mjs";
import { settle } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";

const page = (request, path) => request.respond(200, "text/html", path, "", { "X-Templstack-Page": "build1" });
const boxOf = (s) => {
  const el = s.box();
  return [el.value, el.selectionStart, el.selectionEnd, s.doc.activeElement === el];
};

for (const driver of ["history", "api"]) {
  for (const box of ["layout", "id", "bare", "frame"]) {
    test(`${driver}, box ${box}: characters typed across renders are neither lost nor moved`, async (t) => {
      const s = await open(t, driver, { box });
      const first = s.box();
      s.state.hold = true;
      // "abc", a pause that writes, then "def" while the render for abc is
      // on its way, answered after "abcde".
      for (const text of ["a", "ab", "abc"]) {
        s.type(text);
        await s.wait(80);
      }
      await s.wait(queryWriteDelay);
      assert.deepEqual(s.paths(), ["/a?q=abc"]);
      s.type("abcd");
      await s.wait(80);
      s.type("abcde");
      await settle();
      page(s.requests[0], "/a?q=abc");
      await settle();
      assert.equal(shown(s.doc), "0 false abc 1", "the page rendered for the written address");
      assert.deepEqual(boxOf(s), ["abcde", 5, 5, true]);
      assert.equal(s.box() === first, box === "layout", "the region's box is a new one");
      assert.equal(s.address(), "/a?q=abc");
      s.state.hold = false;
      await s.wait(80);
      s.type(`${s.box().value}f`);
      await s.wait(queryWriteGap);
      assert.deepEqual([s.address(), s.paths(), shown(s.doc)], ["/a?q=abcdef", ["/a?q=abc", "/a?q=abcdef"], "0 false abcdef 1"]);
      assert.deepEqual(boxOf(s), ["abcdef", 6, 6, true]);
      assert.equal(s.entries(), 1);
      await s.wait(5000);
      assert.equal(s.paths().length, 2, "and nothing more");
    });

    test(`${driver}, box ${box}: a caret in the middle of the text stays there`, async (t) => {
      const s = await open(t, driver, { box });
      s.state.hold = true;
      s.type("abc");
      await s.wait(queryWriteDelay);
      s.type("aXbc", 2);
      await settle();
      page(s.requests[0], "/a?q=abc");
      await settle();
      assert.deepEqual(boxOf(s), ["aXbc", 2, 2, true]);
    });
  }

  // A change of another key while the render is under way: not lost either.
  test(`${driver}: a followed key changed during the render keeps its value and is written`, async (t) => {
    const s = await open(t, driver);
    s.state.hold = true;
    s.signal("q").set("a");
    await s.wait(queryWriteDelay);
    s.signal("tab").set("y");
    await settle();
    page(s.requests[0], "/a?q=a");
    await settle();
    s.state.hold = false;
    assert.deepEqual([s.signal("tab").value(), s.address()], ["y", "/a?q=a"]);
    await s.wait(queryWriteGap);
    assert.deepEqual([s.address(), s.paths()], ["/a?q=a&tab=y", ["/a?q=a"]]);
  });

  test(`${driver}: a Lazy box renders the page on change alone`, async (t) => {
    const s = await open(t, driver, { box: "lazy" });
    s.type("abc");
    await s.wait(5000);
    assert.deepEqual([s.address(), s.paths()], ["/a", []]);
    // Another key's render leaves what the box holds back alone.
    s.signal("page").set(2n);
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.address(), s.paths(), s.box().value], ["/a?page=2", ["/a?page=2"], "abc"]);
    s.box().dispatch("change");
    await s.wait(queryWriteGap);
    assert.deepEqual([s.address(), s.paths().at(-1), shown(s.doc)], ["/a?page=2&q=abc", "/a?page=2&q=abc", "0 false abc 2"]);
  });

  // The page renders it with the value it had: the same thing is edited
  // (another record's: urlState.renderWriteSnapshot).
  test(`${driver}: a snapshot of the page keeps its value`, async (t) => {
    const s = await open(t, driver);
    const note = () => s.doc.querySelector("input[name=note]");
    const first = note();
    first.typeInto("draft", 5);
    s.typed("q", "a");
    await s.wait(queryWriteDelay);
    assert.deepEqual([shown(s.doc), note() === first, note().value], ["0 false a 1", false, "draft"]);
  });
}
