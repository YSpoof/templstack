// A page view in the form the generator emits it (design-page-views.md
// section 2), served as view-X.js beside the runtime: posts.Index(sort
// string), whose captures are sort and the resource posts.list. Only the
// import's path differs from the served module's ("./expr.js").
import * as $ from "../expr.js";
export default (() => {
  const k0 = () => (b, v_title) => {
    let o = "";
    o += "<h1>";
    o += b.esc(v_title);
    o += "</h1>";
    return o;
  };
  return [(c0, c1) => (b) => {
    let o = "";
    const v_n = b.state("i", 0n);
    o += b.component(k0, "Posts by " + c0);
    o += "<p>";
    o += b.text("e.1", [v_n]);
    o += "<button";
    o += b.on("e", "click", "e.2", [v_n]);
    o += ">+</button></p><ul>";
    o += b.block("e.0", [c1, c0]);
    o += "</ul>";
    return o;
  }, ["t", "q"]];
})();
