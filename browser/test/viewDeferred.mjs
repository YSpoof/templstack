// A page view in the generator's form: shop.Edit(), whose captures are the
// resources shop.status and shop.draft. Its Effect's value (e.4) reads
// shop.status and its leave guard's condition (e.6) shop.draft: the server
// evaluates both at render, the view once the page is bound.
import * as $ from "../expr.js";
import "../blockMarkers.js";
export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    o += b.effect("e.4", "e.5", [c0], []);
    o += "<form";
    o += b.guard("e.6", [c1], "Discard your changes?");
    o += "></form>";
    return o;
  }, ["q", "q"]];
})();
