// A layout that shows a key of URL state through markers alone (a text, a
// bound box) has the same frame at every value of it (docs/layouts.md, "The
// rule"): a link that changes the key, and a write of it that renders the
// page again (docs/urlstatewrites.md, "Writing a render key"), swap the page
// region alone. The kept layout then shows the address reached, by the
// signal (browser/urlState.js applyUrl), though its own markup was rendered
// for another; and what the visitor typed into its box since stays.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { queryWriteDelay, queryWriteGap } from "../urlState.js";
import { h } from "./fakeDom.mjs";
import { settle, setup as setupRegion, text } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";
import { clock } from "./taskEnd.mjs";
import { reactive } from "./testStart.mjs";

const qOf = (path) => new URL(path, "https://site.test").searchParams.get("q") ?? "";
const entry = (id, path, ...words) => [id, "t", qOf(path), ["q", "q", "", "shared", ...words]];

// extra puts in the layout a text of q and a box bound to it, in the region
// a text of q, a render key there, and the links, each rendered for the q of
// path.
const extra = (path) => ({
  layout: [
    h("p", { id: "layoutQ" }, ...reactive("e2.0", [entry(6, path)], qOf(path))),
    h("input", { id: "box", type: "text", value: qOf(path), "data-ts-model": JSON.stringify([entry(6, path)]) }),
  ],
  region: [
    h("p", { id: "pageQ" }, ...reactive("e2.0", [entry("0:6", path, "render")], qOf(path))),
    h("a", { href: "/a?q=b", id: "qb" }),
    h("a", { href: "/b?q=c", id: "bqc" }),
    h("a", { href: "/a", id: "none" }),
  ],
});

// arrange opens /a with setup, the layout's counter counted up once, and
// returns what the tests do and read: look(), the layout's text, its box
// and the page's text; kept(), whether the layout is the one of the start,
// its State with its value; asked(), the page requests.
const arrange = async (t, setup, options = {}) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const s = await setup(t, { extra, answer: (path, r) => (options.hold?.() ? null : [200, "text/html", path + new URL(r.url).search]), ...options.more });
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  const nodes = () => ["layoutQ", "box", "count"].map((id) => s.doc.getElementById(id));
  const first = nodes();
  const from = s.swaps.length;
  const before = s.requests.length;
  return {
    ...s,
    swapped: () => s.swaps.slice(from).map(([, swap]) => swap),
    asked: () => s.requests.slice(before).map((r) => `${r.init.method ?? "GET"} ${new URL(r.url).pathname}${new URL(r.url).search}`),
    look: () => [text(s.doc, "layoutQ"), s.doc.getElementById("box").value, text(s.doc, "pageQ")],
    kept: () => nodes().every((node, i) => node === first[i]) && text(s.doc, "count") === "1",
    type: (value, at = value.length) => {
      s.doc.getElementById("box").focus();
      s.doc.getElementById("box").typeInto(value, at);
    },
    caret: () => {
      const box = s.doc.getElementById("box");
      return [box.selectionStart, box.selectionEnd, s.doc.activeElement === box];
    },
    wait: async (ms) => {
      await settle();
      mock.timers.tick(ms);
      await settle();
    },
  };
};

test("after a link the kept layout's text and box show the destination's value", async (t) => {
  const s = await arrange(t, setupRegion);
  for (const [link, want] of [["qb", "b"], ["bqc", "c"], ["none", ""]]) {
    s.click(link);
    await settle();
    assert.deepEqual([s.look(), s.kept()], [[want, want, want], true], link);
  }
  assert.deepEqual([s.swapped(), s.asked()], [["page", "page", "page"], ["GET /a?q=b", "GET /b?q=c", "GET /a"]]);
});

test("back shows the entry's value in the kept layout", async (t) => {
  const s = await arrange(t, setupRegion);
  s.click("bqc");
  await settle();
  s.window.history.back();
  await settle();
  assert.deepEqual([s.look(), s.kept(), s.swapped()], [["", "", ""], true, ["page", "page"]]);
});

test("a write by the layout's box renders the page alone, the box as it was", async (t) => {
  const s = await arrange(t, setupRegion);
  s.type("ab", 1);
  await s.wait(queryWriteDelay);
  assert.deepEqual([s.look(), s.kept(), s.swapped(), s.asked()], [["ab", "ab", "ab"], true, ["page"], ["GET /a?q=ab"]]);
  assert.deepEqual(s.caret(), [1, 1, true]);
});

test("text typed into the layout's box ahead of the render survives it and is rendered next", async (t) => {
  let hold = true;
  const s = await arrange(t, setupRegion, { hold: () => hold });
  s.type("ab");
  await s.wait(queryWriteDelay);
  s.type("abcd", 3);
  await settle();
  s.requests.at(-1).respond(200, "text/html", "/a?q=ab", "", { "X-Templstack-Page": "build1" });
  await settle();
  assert.deepEqual([s.look(), s.kept(), s.swapped()], [["abcd", "abcd", "abcd"], true, ["page"]]);
  assert.deepEqual(s.caret(), [3, 3, true]);
  hold = false;
  await s.wait(queryWriteGap);
  assert.deepEqual([s.look(), s.kept(), s.asked()], [["abcd", "abcd", "abcd"], true, ["GET /a?q=ab", "GET /a?q=abcd"]]);
});

test("where the page's view renders the write, no page is asked for and the layout stays alike", async (t) => {
  const view = {
    default: [() => (b) => `<p id="pageQ">${b.text("e5.4", [b.query("q", "t", "", true, true)])}</p>`, ["t", "q", "p"]],
    handles: ["posts.list", "app.save"],
    code: null,
    reads: () => [],
  };
  const s = await arrange(t, setupView, { more: { module: view } });
  s.type("ab", 1);
  await s.wait(queryWriteDelay);
  assert.deepEqual([s.look(), s.kept(), s.renders, s.asked()], [["ab", "ab", "ab"], true, ["browser"], ["POST /b?q=ab"]]);
  assert.deepEqual(s.caret(), [1, 1, true]);
});
