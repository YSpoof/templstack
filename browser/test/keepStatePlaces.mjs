// The pages of navigate.keepState.places.test.mjs: a page region with URL
// state mode and page, render keys; a counter at the top level (stCount,
// kept); under if mode == "notes" a note State, else a search State, at the
// same place in render order, of the same type (branch, written "y" by
// setText); and two rows, each through a component declaring its own open
// State (row1, row2, toggled by toggle1, toggle2). As the server renders it
// (region, for the region fake's extra: member k lists the branch's and
// the rows' States unknown, as the generated VaryIn, VaryOut make the
// render list them) and as its view renders it (placesView, b.vary).
import * as $ from "../expr.js";
import { untracked } from "../reactive.js";
import { comment, h, on } from "./fakeDom.mjs";
import { table } from "./navigateRegionFake.mjs";
import { reactive } from "./testStart.mjs";
import "./keepStatePages.mjs"; // the expressions e2 and e31

table.e2[12] = [(s) => () => s.set("y"), "s"]; // e2.12: a text's write

/** links are the region's links, by id, of path. */
const links = (path) => ({ tabSearch: `${path}?mode=search`, tabNotes: `${path}?mode=notes`, p2: `${path}?page=2`, other: "/b?page=2" });

/**
 * region returns the region's nodes and table as the server renders path:
 * { region, layout } for the region fake's extra.
 */
export const region = (path) => {
  const url = new URL(path, "https://site.test");
  const mode = url.searchParams.get("mode") ?? "notes";
  const page = url.searchParams.get("page") ?? "1";
  const entries = [
    ["0:0", "t", mode, ["q", "mode", "notes", "render"]],
    ["0:1", "i", page, ["q", "page", "1", "render"]],
    ["0:2", "i", "0"],
    ["0:3", "t", ""],
    ["0:4", "b", false],
    ["0:5", "b", false],
  ];
  const k = [["0:2", "i", "a1b2c3d4:0", []], ["0:3", "t", "a1b2c3d4:1", null], ["0:4", "b", "a1b2c3d4:3", null], ["0:5", "b", "a1b2c3d4:3", null]];
  const row = (n, id) => [h("p", { id: `row${n}` }, ...reactive("e2.0", [[id]], "false")), h("button", { id: `toggle${n}`, ...on("click", "e2.9", [[id]]) })];
  return {
    region: [
      h("p", { id: "stCount" }, ...reactive("e2.0", [["0:2"]], "0")),
      h("button", { id: "stInc", ...on("click", "e2.1", [["0:2"]]) }),
      h("p", { id: "branch" }, ...reactive("e2.0", [["0:3"]], "")),
      h("button", { id: "setText", ...on("click", "e2.12", [["0:3"]]) }),
      ...row(1, "0:4"),
      ...row(2, "0:5"),
      ...Object.entries(links(url.pathname)).map(([key, href]) => h("a", { id: key, href })),
    ],
    layout: [comment(`ts= ${JSON.stringify({ s: entries, k })}`)],
  };
};

table.e32 = [
  [(s) => () => s.set("y"), ["st"]], // e32.0: a text's write
];

/**
 * placesView is the page's view, in the form the generator emits it, for
 * the view fake's pattern /{}: its captures are the name and posts.list.
 */
export const placesView = {
  default: (() => {
    const k0 = () => (b, n) => {
      let o = "";
      const v_open = $.seed(b.state("b", false), [], "a1b2c3d4:3");
      o += `<p id="row${n}">` + b.text("e31.5", [v_open]) + `</p><button id="toggle${n}"` + b.on("e", "click", "e31.2", [v_open]) + "></button>";
      return o;
    };
    return [(c0) => (b) => {
      let o = "";
      const v_mode = $.query(b, "mode", "t", "notes", true);
      $.query(b, "page", "i", 1n, true);
      const v_count = $.seed(b.state("i", 0n), [], "a1b2c3d4:0");
      o += "<p id=\"stCount\">" + b.text("e31.0", [v_count]) + "</p>";
      o += "<button id=\"stInc\"" + b.on("e", "click", "e31.1", [v_count]) + "></button>";
      if (untracked(() => v_mode.value()) === "notes") {
        b.vary(1);
        const v_note = $.seed(b.state("t", ""), [], "a1b2c3d4:1");
        o += "<p id=\"branch\">" + b.text("e31.6", [v_note]) + "</p><button id=\"setText\"" + b.on("e", "click", "e32.0", [v_note]) + "></button>";
        b.vary(-1);
      } else {
        b.vary(1);
        const v_search = $.seed(b.state("t", ""), [], "a1b2c3d4:2");
        o += "<p id=\"branch\">" + b.text("e31.6", [v_search]) + "</p><button id=\"setText\"" + b.on("e", "click", "e32.0", [v_search]) + "></button>";
        b.vary(-1);
      }
      for (const n of [1, 2]) {
        b.vary(1);
        o += b.component(k0, n);
        b.vary(-1);
      }
      for (const [key, href] of Object.entries(links(`/${c0}`))) o += `<a id="${key}" href="${href}"></a>`;
      return o;
    }, ["t", "q"]];
  })(),
  handles: ["posts.list"],
  code: null,
  reads: (c0) => [[1, [c0]]],
};

/** shown returns what the region shows: count, branch, rows. */
export const shown = (doc) => ["stCount", "branch", "row1", "row2"].map((id) => doc.getElementById(id)?.textContent ?? null).join(" ");

/**
 * chosenRegion is region with, in place of the if, a component value the
 * code chooses by mode ({{ c := pick(mode.Get()) }} @c), whose own State
 * stands at the same position and of the same type whichever it is, but at
 * another site: what a value renders is not known where it is rendered, so
 * member k lists it unknown (VaryIn and VaryOut around @c; b.vary in the
 * view).
 */
export const chosenRegion = (path) => {
  const own = region(path);
  const mode = new URL(path, "https://site.test").searchParams.get("mode") ?? "notes";
  const table = JSON.parse(own.layout[0].data.slice("ts= ".length));
  table.k[1] = ["0:3", "t", mode === "notes" ? "a1b2c3d4:5" : "a1b2c3d4:6", null];
  return { ...own, layout: [comment(`ts= ${JSON.stringify(table)}`)] };
};

/** chosenView is placesView with that component value. */
export const chosenView = {
  ...placesView,
  default: (() => {
    const box = (site) => () => (b) => {
      const v_text = $.seed(b.state("t", ""), [], site);
      return "<p id=\"branch\">" + b.text("e31.6", [v_text]) + "</p><button id=\"setText\"" + b.on("e", "click", "e32.0", [v_text]) + "></button>";
    };
    const notes = box("a1b2c3d4:5");
    const search = box("a1b2c3d4:6");
    return [(c0) => (b) => {
      let o = "";
      const v_mode = $.query(b, "mode", "t", "notes", true);
      $.query(b, "page", "i", 1n, true);
      const v_count = $.seed(b.state("i", 0n), [], "a1b2c3d4:0");
      o += "<p id=\"stCount\">" + b.text("e31.0", [v_count]) + "</p>";
      o += "<button id=\"stInc\"" + b.on("e", "click", "e31.1", [v_count]) + "></button>";
      b.vary(1);
      o += b.component(untracked(() => v_mode.value()) === "notes" ? notes : search);
      b.vary(-1);
      for (const [key, href] of Object.entries(links(`/${c0}`))) o += `<a id="${key}" href="${href}"></a>`;
      return o;
    }, ["t", "q"]];
  })(),
};
