// A page view in the generator's form: shop.Status(), whose capture is the
// resource shop.status, read only by a derived value (e.4) that its first
// render does not show, as one a block over a closed state shows. The
// server computes the derived value where it is declared, so it read the
// resource.
import * as $ from "../expr.js";
export default (() => {
  return [(c0) => (b) => {
    let o = "";
    const v_st = b.derived("e.4", [c0]);
    o += "<h1>Status</h1>";
    return o;
  }, ["q"]];
})();
