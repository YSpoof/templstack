// A page view that declares the Memory signal "playing" and a Derived value
// over it, in the form the generator emits them (memoryState.more.test.mjs):
// Page(name string) of the region fake's pattern /{} (navigateViewFake.mjs).
// Its expressions are the table's e22: the derived value of the track that
// plays, in angle brackets, and its text.
export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    const v_playing = b.stored("m", "playing", "t", "");
    const v_label = b.derived("e22.5", [v_playing]);
    o += "<p id=\"viewDerived\">";
    o += b.text("e22.6", [v_label]);
    o += "</p>";
    return o;
  }, ["t", "q"]];
})();

export const handles = ["posts.list"];
export const code = null;
export const reads = (c0) => [[1, [c0]]];
