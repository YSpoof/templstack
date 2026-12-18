// A page view with URL state, a storage signal and a snapshot in the form
// the generator emits it (design-pages-islands.md 3): Page(name string) of
// the region fake's pattern /{} (navigateViewFake.mjs), whose captures are
// name and the resource posts.list. Its expressions are the test table's
// e7 (blockIsland.state.test.mjs); its reads take the URL's query last, as
// every view's do, and note it in queries.
import * as $ from "../expr.js";

export const queries = [];

export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    const v_page = $.query(b, "page", "i", 1n);
    const v_add = $.queryFlag(b, "add");
    const v_fav = b.stored("l", "fav", "t", "x");
    const v_draft = b.snapshot("draft", "t", "");
    o += "<p id=\"viewPage\">";
    o += b.text("e7.0", [v_page]);
    o += "</p><p id=\"viewAdd\">";
    o += b.text("e7.1", [v_add]);
    o += "</p><p id=\"viewFav\">";
    o += b.text("e7.2", [v_fav]);
    o += "</p><button id=\"viewSetFav\"";
    o += b.on("e", "click", "e7.3", [v_fav]);
    o += "></button><p id=\"viewDraft\">";
    o += b.text("e7.4", [v_draft]);
    o += "</p>";
    o += b.island("defer", "app.cards", [v_fav, v_page], null);
    return o;
  }, ["t", "q"]];
})();

export const handles = ["posts.list"];
export const code = null;
export const reads = (c0, $q) => {
  queries.push($q);
  return [[1, [c0]]];
};
