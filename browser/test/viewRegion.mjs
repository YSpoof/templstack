// A page view in the form the generator emits it (viewPosts.mjs), served as
// view-X.js for navigation (design-views-navigate.md section 4): the page
// of the region fake's pattern /{} (navigateViewFake.mjs), Page(name
// string), whose captures are name, the resource posts.list and the
// procedure app.save, its handles; its reads list the one set it reads,
// posts.list of the name. Its expressions are the test table's e5
// (navigate.view.test.mjs). seen records the captures of each render, for
// the tests to call a procedure of a render that was never shown.
import * as $ from "../expr.js";

export const seen = [];

export default (() => {
  return [(c0, c1, c2) => (b) => {
    let o = "";
    seen.push({ name: c0, save: c2 });
    const v_n = b.state("i", 0n);
    const v_on = b.state("b", false);
    const v_q = b.state("t", "");
    o += "<h1 id=\"viewHeading\">";
    o += b.esc(c0);
    o += "</h1><p id=\"viewCount\">";
    o += b.text("e5.0", [v_n]);
    o += "</p><button id=\"viewInc\"";
    o += b.on("e", "click", "e5.1", [v_n]);
    o += ">+</button><p id=\"viewToggled\"";
    o += b.classes("", [["on", "e5.2", [v_on]]]);
    o += "></p><button id=\"viewToggle\"";
    o += b.on("e", "click", "e5.3", [v_on]);
    o += "></button><input id=\"viewInput\"";
    o += b.bind("value", v_q, "", "");
    o += "><p id=\"viewEcho\">";
    o += b.text("e5.4", [v_q]);
    o += "</p><ul id=\"viewList\">";
    o += b.block("e5.5", [c1, c0]);
    o += "</ul><button id=\"viewCopy\"";
    o += b.on("e", "click", "e5.6", []);
    o += "></button><button id=\"viewSave\"";
    o += b.on("e", "click", "e5.7", [c2]);
    o += "></button>";
    return o;
  }, ["t", "q", "p"]];
})();

export const handles = ["posts.list", "app.save"];
export const code = null;
export const reads = (c0) => {
return [[1, [c0]]];
};
