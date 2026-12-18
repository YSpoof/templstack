// A page view with islands in the form the generator emits it
// (blockIsland.test.mjs): Page(name string) of the region fake's pattern
// /{} (navigateViewFake.mjs), whose captures are name and the shard handle
// app.cards. It places app.cards with Component and with Defer, app.feed
// with Lazy behind a box, and shows app.cards' Failed() (the test table's
// e6.0, blockIsland.navigate.test.mjs).
export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    const v_n = b.state("i", 1n);
    o += "<h1 id=\"viewHeading\">";
    o += b.esc(c0);
    o += "</h1>";
    o += b.island("component", "app.cards", [v_n, c0], null);
    o += b.island("defer", "app.cards", [v_n, "deferred"], (b) => {
      let o = "";
      o += "<p id=\"deferFallback\">Loading</p>";
      return o;
    });
    o += b.island("lazy", ["app.feed", "debounce=200"], [], (b) => {
      let o = "";
      o += "<div id=\"lazyBox\"></div>";
      return o;
    });
    o += "<p id=\"islandFailed\">";
    o += b.text("e6.0", [c1]);
    o += "</p>";
    return o;
  }, ["t", "h"]];
})();

export const handles = ["app.cards"];
export const code = null;
export const reads = () => {
return [];
};
