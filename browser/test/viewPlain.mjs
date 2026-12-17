// A page view in the generator's form without captures: a heading and a
// component of the expression table (e.3).
import * as $ from "../expr.js";
export default (() => {
  return [() => (b) => {
    let o = "";
    o += "<h1>About</h1>";
    o += b.component("e.3", "us");
    return o;
  }, []];
})();
