// A page view with a render key, in the form the generator emits it: page
// is URL state that a statement reads ({{ n := page.Get() }}, written once
// in the page), so its declaration carries render; sort is URL state whose
// every read is followed. Page(name string) of the region fake's pattern
// /{} (navigateViewFake.mjs); its expressions are the test table's e30
// (blockIsland.renderKey.test.mjs); its reads note the URL's query.
import * as $ from "../expr.js";
import { untracked } from "../reactive.js";

export const queries = [];

export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    const v_page = $.query(b, "page", "i", 1n, true);
    const v_sort = $.query(b, "sort", "t", "");
    const n = untracked(() => v_page.value());
    o += "<p id=\"viewOnce\">" + String(n) + "</p><p id=\"viewSort\">";
    o += b.text("e30.0", [v_sort]);
    o += "</p>";
    return o;
  }, ["t", "q"]];
})();

export const handles = ["posts.list"];
export const code = null;
export const reads = (c0, $q) => {
  queries.push($q);
  return [[1, [c0]]];
};
