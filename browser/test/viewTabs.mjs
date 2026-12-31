// A page view that declares the signals the tabs share in the form the
// generator emits them (tabState.view.test.mjs): Page(name string) of the
// region fake's pattern /{} (navigateViewFake.mjs). Its expressions are the
// test table's e23.
export default (() => {
  return [(c0, c1) => (b) => {
    let o = "";
    const v_theme = b.stored("b", "theme", "t", "light");
    const v_leads = b.stored("e", "poll", "b", false);
    o += "<p id=\"viewTheme\">";
    o += b.text("e23.0", [v_theme]);
    o += "</p><p id=\"viewLeads\">";
    o += b.text("e23.1", [v_leads]);
    o += "</p><button id=\"viewDark\"";
    o += b.on("e", "click", "e23.2", [v_theme]);
    o += ">dark</button><button id=\"viewLead\"";
    o += b.on("e", "click", "e23.3", [v_leads]);
    o += ">lead</button>";
    return o;
  }, ["t", "q"]];
})();

export const handles = ["posts.list"];
export const code = null;
export const reads = (c0) => [[1, [c0]]];
