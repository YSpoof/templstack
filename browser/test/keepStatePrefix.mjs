// The page of navigate.keepState.prefix.test.mjs: a page region with URL
// state id, a render key; for an odd id a pinned Collapsible under an if,
// then two Collapsibles, Details and History, at the top level: each
// Collapsible declares its own open State, at one site for the three. As
// the server renders it (region, for the region fake's extra: member k
// lists the pinned one unknown, as VaryIn and VaryOut make the render list
// it) and as its view renders it (prefixView, b.vary).
import * as $ from "../expr.js";
import { comment, h, on } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import "./keepStatePages.mjs"; // the expressions e2.9 and e31

/** site is the one site of Collapsible's open State. */
const site = "c0111ab1:0";

/** links are the region's links, by id, of path. */
const links = (path) => ({ i1: `${path}?id=1`, i2: `${path}?id=2`, i3: `${path}?id=3`, i4: `${path}?id=4` });

/** pinned reports whether the document id has the pinned section. */
const pinned = (id) => Number(id) % 2 === 1;

/**
 * region returns the region's nodes and table as the server renders path:
 * { region, layout } for the region fake's extra.
 */
export const region = (path) => {
  const url = new URL(path, "https://site.test");
  const id = url.searchParams.get("id") ?? "1";
  const names = [...(pinned(id) ? ["Pin"] : []), "Details", "History"];
  const entries = [["0:0", "i", id, ["q", "id", "1", "render"]], ...names.map((_, i) => [`0:${i + 1}`, "b", false])];
  const k = names.map((name, i) => [`0:${i + 1}`, "b", site, name === "Pin" ? null : []]);
  return {
    region: [
      ...names.flatMap((name, i) => [h("p", { id: `open${name}` }, ...reactive("e2.0", [[`0:${i + 1}`]], "false")), h("button", { id: `toggle${name}`, ...on("click", "e2.9", [[`0:${i + 1}`]]) })]),
      ...Object.entries(links(url.pathname)).map(([key, href]) => h("a", { id: key, href })),
    ],
    layout: [comment(`ts= ${JSON.stringify({ s: entries, k })}`)],
  };
};

/**
 * prefixView is the page's view, in the form the generator emits it, for
 * the view fake's pattern /{}: its captures are the name and posts.list.
 */
export const prefixView = {
  default: (() => {
    const collapsible = () => (b, name) => {
      const v_open = $.seed(b.state("b", false), [], site);
      return `<p id="open${name}">` + b.text("e31.5", [v_open]) + `</p><button id="toggle${name}"` + b.on("e", "click", "e31.2", [v_open]) + "></button>";
    };
    return [
      (c0) => (b) => {
        let o = "";
        const v_id = $.query(b, "id", "i", 1n, true);
        if (pinned(v_id.value())) {
          b.vary(1);
          o += b.component(collapsible, "Pin");
          b.vary(-1);
        }
        o += b.component(collapsible, "Details");
        o += b.component(collapsible, "History");
        for (const [key, href] of Object.entries(links(`/${c0}`))) o += `<a id="${key}" href="${href}"></a>`;
        return o;
      },
      ["t", "q"],
    ];
  })(),
  handles: ["posts.list"],
  code: null,
  reads: (c0) => [[1, [c0]]],
};

/** shown returns what the region shows: each panel's open, "-" for none. */
export const shown = (doc) => ["openPin", "openDetails", "openHistory"].map((id) => doc.getElementById(id)?.textContent ?? "-").join(" ");
