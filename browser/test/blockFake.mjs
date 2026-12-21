// The HTML parser of the fake DOM for blocks (block.js): a block's render in
// the browser parses markup the test did not write by hand, so the fake
// template element parses this small HTML instead of looking fragments up.
// It reads elements, double-quoted and bare attributes, text and comments,
// with the entities templ writes; enough for markup the tests' block
// functions write. As the HTML parser, it makes <svg> and <math> and what
// they hold elements of their namespace, and a foreignObject's content HTML
// again; markup parsed in the context of an element of SVG or MathML
// (fakeForeign.mjs) starts in its namespace. As the HTML parser, it drops
// the line feed right after <textarea>, <pre> and <listing>.

import { Comment, Element, Text, svgNamespace } from "./fakeDom.mjs";

const htmlNamespace = "http://www.w3.org/1999/xhtml";
const mathNamespace = "http://www.w3.org/1998/Math/MathML";

/**
 * inside returns the namespace of the children of el.
 */
const inside = (el) => (el.localName === "foreignObject" ? htmlNamespace : el.namespaceURI);

const voids = new Set(["area", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"]);
const entities = { amp: "&", lt: "<", gt: ">", "#34": '"', "#39": "'", quot: '"' };
const decode = (s) => s.replace(/&(amp|lt|gt|#34|#39|quot);/g, (_, name) => entities[name]);

/**
 * parseFake returns the nodes of html, parsed in the context of the element
 * context, or as a template's content.
 */
export const parseFake = (html, context = null) => {
  const root = new Element("template", context === null ? htmlNamespace : inside(context));
  const stack = [root];
  const top = () => stack.at(-1);
  let i = 0;
  while (i < html.length) {
    if (html.startsWith("<!--", i)) {
      const end = html.indexOf("-->", i);
      if (end < 0) throw new Error(`parseFake: an unclosed comment in ${JSON.stringify(html)}`);
      top().appendChild(new Comment(html.slice(i + 4, end)));
      i = end + 3;
    } else if (html.startsWith("</", i)) {
      i = html.indexOf(">", i) + 1;
      stack.pop();
    } else if (html[i] === "<") {
      const tag = /^<([a-zA-Z][^\s/>]*)((?:\s+[^\s=>]+(?:="[^"]*")?)*)\s*\/?>/.exec(html.slice(i));
      const name = tag[1].toLowerCase();
      const foreign = { svg: svgNamespace, math: mathNamespace }[name];
      const parent = inside(top());
      const namespace = parent === htmlNamespace ? (foreign ?? htmlNamespace) : parent;
      const el = new Element(namespace === htmlNamespace ? name : tag[1], namespace);
      for (const [, name, value] of tag[2].matchAll(/\s+([^\s=>]+)(?:="([^"]*)")?/g)) el.setAttribute(name, decode(value ?? ""));
      el.fromAttributes();
      top().appendChild(el);
      if (!voids.has(el.localName)) stack.push(el);
      i += tag[0].length;
      if (["textarea", "pre", "listing"].includes(el.localName) && namespace === htmlNamespace && html[i] === "\n") i++;
    } else {
      const end = html.indexOf("<", i) < 0 ? html.length : html.indexOf("<", i);
      top().appendChild(new Text(decode(html.slice(i, end))));
      i = end;
    }
  }
  const nodes = [...root.childNodes];
  for (const node of nodes) root.removeChild(node);
  return nodes;
};

/**
 * parsing makes the fake template elements of doc parse with parseFake, and
 * returns the count of parses so far, as a function.
 */
export const parsing = (doc) => {
  let count = 0;
  doc.fragments = {
    get: (html) => (context) => {
      count++;
      return parseFake(html, context);
    },
  };
  return () => count;
};
