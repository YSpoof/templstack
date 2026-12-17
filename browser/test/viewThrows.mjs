// A page view in the generator's form whose function panics, as a Go
// index out of range does in translated code.
import * as $ from "../expr.js";
export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    o += "<h1>";
    throw new Error("runtime error: index out of range [0] with length 0");
  }, ["t", "q"]];
})();
