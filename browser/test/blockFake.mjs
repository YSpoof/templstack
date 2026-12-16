// The HTML parser of the fake DOM for blocks (block.js): a block's render in
// the browser parses markup the test did not write by hand, so the fake
// template element parses this small HTML instead of looking fragments up.
// It reads elements, double-quoted and bare attributes, text and comments,
// with the entities templ writes; enough for markup the tests' block
// functions write.

import { Comment, Element, Text } from "./fakeDom.mjs";

const voids = new Set(["area", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"]);
const entities = { amp: "&", lt: "<", gt: ">", "#34": '"', "#39": "'", quot: '"' };
const decode = (s) => s.replace(/&(amp|lt|gt|#34|#39|quot);/g, (_, name) => entities[name]);

/**
 * parseFake returns the nodes of html.
 */
export const parseFake = (html) => {
  const root = new Element("template");
  const stack = [root];
  const top = () => stack.at(-1);
  let i = 0;
  while (i < html.length) {
    if (html.startsWith("<!--", i)) {
      const end = html.indexOf("-->", i);
      top().appendChild(new Comment(html.slice(i + 4, end)));
      i = end + 3;
    } else if (html.startsWith("</", i)) {
      i = html.indexOf(">", i) + 1;
      stack.pop();
    } else if (html[i] === "<") {
      const tag = /^<([a-zA-Z][^\s/>]*)((?:\s+[^\s=>]+(?:="[^"]*")?)*)\s*\/?>/.exec(html.slice(i));
      const el = new Element(tag[1].toLowerCase());
      for (const [, name, value] of tag[2].matchAll(/\s+([^\s=>]+)(?:="([^"]*)")?/g)) el.setAttribute(name, decode(value ?? ""));
      el.fromAttributes();
      top().appendChild(el);
      if (!voids.has(el.localName)) stack.push(el);
      i += tag[0].length;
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
    get: (html) => () => {
      count++;
      return parseFake(html);
    },
  };
  return () => count;
};
