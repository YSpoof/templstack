// A page view that declares the Memory signal "playing" in the form the
// generator emits it (memoryState.test.mjs): Page(name string) of the
// region fake's pattern /{} (navigateViewFake.mjs), whose captures are name
// and the resource posts.list. Its expressions are the test table's e20:
// the text of the track that plays, and a block that marks the row of the
// track t7 as playing.
export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    const v_playing = b.stored("m", "playing", "t", "");
    o += "<p id=\"viewPlaying\">";
    o += b.text("e20.0", [v_playing]);
    o += "</p><ul id=\"viewRows\">";
    o += b.block("e20.2", [v_playing]);
    o += "</ul>";
    return o;
  }, ["t", "q"]];
})();

export const handles = ["posts.list"];
export const code = null;
export const reads = (c0) => [[1, [c0]]];
