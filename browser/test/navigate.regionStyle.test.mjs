// Style and the page region (keep-layouts-on-navigation with
// style-object-bounds) under a strict policy: a layout's element with a
// Style binding keeps its marker, of the first page's token, and its binding
// across a page swap; the new region's elements carry the navigation
// answer's token and get their styles at bind; a layout shard brought in
// line with the new page (refreshKept) morphs its kept Style element with
// that page's token, which the rule accepts as the answer's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { blocked, styleWrites } from "./fakeStyle.mjs";
import { layout, settle, setup } from "./navigateRegionFake.mjs";

/**
 * styled is a paragraph with Style("display:block", "width", w.Get()), w
 * the signal id rendered as width, under the policy.
 */
const styled = (id, signal, width) => blocked(h("p", { id, style: `display:block;width:${width};`, "data-ts-e2.8": `y width ${JSON.stringify([[signal, "t", width]])}` }));

const styleOf = (s, id) => Object.fromEntries(s.doc.getElementById(id).style.properties);

test("a layout's Style element keeps its binding across a page swap; the new region's binds with the answer's token", async (t) => {
  styleWrites.length = 0;
  const s = await setup(t, { extra: () => ({ layout: [styled("layoutStyled", 8, "10px")], region: [styled("regionStyled", "0:9", "20px")] }) });
  const kept = s.doc.getElementById("layoutStyled");
  const marker = kept.getAttribute("data-ts-e2.8");
  assert.deepEqual(styleOf(s, "layoutStyled"), { display: "block", width: "10px" });
  assert.deepEqual(styleOf(s, "regionStyled"), { display: "block", width: "20px" });
  const oldRegion = s.doc.getElementById("regionStyled");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.doc.getElementById("layoutStyled"), kept, "the layout's element stays");
  assert.equal(kept.getAttribute("data-ts-e2.8"), marker, "with its marker of the first page's token");
  const region = s.doc.getElementById("regionStyled");
  assert.notEqual(region, oldRegion, "the region's element is the new page's");
  assert.notEqual(region.getAttribute("data-ts-e2.8").split(" ")[0], marker.split(" ")[0], "of the answer's token");
  assert.deepEqual(styleOf(s, "regionStyled"), { display: "block", width: "20px" }, "styled at bind");
  s.current.owner.signals.get("8").set("15px");
  s.current.owner.signals.get('"0:9"').set("25px");
  await settle();
  assert.deepEqual(styleOf(s, "layoutStyled"), { display: "block", width: "15px" }, "the layout's binding follows its signal");
  assert.deepEqual(styleOf(s, "regionStyled"), { display: "block", width: "25px" }, "the region's binding follows its signal");
  assert.equal(kept.getAttribute("style"), "display:block;width:10px;", "no attribute written");
  assert.equal(region.getAttribute("style"), "display:block;width:20px;", "no attribute written");
});

test("a layout shard brought in line by a page swap morphs its Style element with the new page's token", async (t) => {
  const s = await setup(t, { menuStyle: "10px" });
  const el = s.doc.getElementById("menuStyled");
  const width = s.current.owner.signals.get('"1:1"');
  assert.deepEqual(styleOf(s, "menuStyled"), { display: "block", width: "10px" });
  width.set("12px");
  s.doc.getElementById("refreshMenu").dispatch("click"); // replaced content, which the swap brings in line
  await settle();
  assert.equal(s.doc.getElementById("menuStyled"), el, "kept by the shard's morph");
  assert.deepEqual(styleOf(s, "menuStyled"), { display: "block", width: "12px" });
  // A property of the application's own, which the runtime never set.
  el.style.setProperty("outline", "1px solid");
  // The new page renders the menu from its initial state, now 14px.
  layout.menuStyle = "14px";
  styleWrites.length = 0;
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.doc.getElementById("menuStyled"), el, "kept by the morph of the new page's content");
  assert.deepEqual(
    styleWrites.slice(0, 4),
    [
      ["removeProperty", "display"],
      ["removeProperty", "width"],
      ["setProperty", "display", "block"],
      ["setProperty", "width", "14px"],
    ],
    "the new page's style, accepted with its token",
  );
  assert.equal(width.get(), "12px", "the visitor's value stays");
  assert.deepEqual(styleOf(s, "menuStyled"), { display: "block", width: "12px", outline: "1px solid" }, "and shows, as the request that follows renders it; the application's property stays");
  assert.equal(el.getAttribute("style"), "display:block;width:10px;", "through the style object, never the attribute");
});
