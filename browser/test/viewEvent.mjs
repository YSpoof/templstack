// A page view in the form the generator emits it for a server event's
// window handler (internal/templgen serverevent.go): Page(name string)
// listens to the server event app:two, whose handle the page declares with
// ui.NewEvent, and counts what arrives in a State. Its expressions are the
// test table's e9 (navigate.viewEvent.test.mjs); it reads nothing.
export default (() => {
  return [(c0) => (b) => {
    let o = "";
    const v_n = b.state("i", 0n);
    o += "<p id=\"heard\"";
    o += b.on("w", "app:two/server", "e9.0", [v_n]);
    o += ">";
    o += b.text("e9.1", [v_n]);
    o += "</p><h1 id=\"viewHeading\">";
    o += b.esc(c0);
    o += "</h1>";
    return o;
  }, ["t"]];
})();

export const handles = [];
export const code = null;
export const reads = () => [];
