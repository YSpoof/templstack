// Building trees of the fake DOM (fakeDom.mjs) for the runtime tests: h(),
// svg(), comment() and makeDocument(), the markers of a test page, and
// serialize() to compare trees. Tests import these from fakeDom.mjs.

import * as dom from "../dom.js";
import { Comment, Document, Element, Text, svgNamespace, xlinkNamespace } from "./fakeDom.mjs";
import { testToken } from "./fakeNet.mjs";

export const append = (parent, children) => {
  for (const child of children.flat(Infinity)) {
    parent.appendChild(typeof child === "string" ? new Text(child) : child);
  }
  return parent;
};

/**
 * h builds an element. Strings among the children become text nodes and
 * nested arrays are flattened. The value and checked attributes also set the
 * initial property, as the HTML parser does.
 */
export const h = (tagName, attributes = {}, ...children) => build(new Element(tagName), attributes, children);

/**
 * svg builds an element in the SVG namespace, where names keep their case
 * and, as the HTML parser does, an xlink: attribute is in the XLink
 * namespace.
 */
export const svg = (tagName, attributes = {}, ...children) =>
  build(new Element(tagName, svgNamespace), attributes, children);

const build = (el, attributes, children) => {
  for (const [name, value] of Object.entries(attributes)) {
    if (el.namespaceURI === svgNamespace && name.startsWith("xlink:")) el.setAttributeNS(xlinkNamespace, name, value);
    else el.setAttribute(name, value);
  }
  el.fromAttributes();
  return append(el, children);
};

export const comment = (data) => new Comment(data);

export const makeDocument = (...children) => append(new Document(), children);

/**
 * serialize writes a tree as HTML-like text, for before and after
 * comparisons. Nothing is escaped.
 */
export const serialize = (node) => {
  switch (node.nodeType) {
    case 3:
      return node.data;
    case 8:
      return `<!--${node.data}-->`;
    case 9:
      return node.childNodes.map(serialize).join("");
  }
  const attributes = node.attributes.map((a) => ` ${a.name}="${a.value}"`).join("");
  const tag = node.localName;
  return `<${tag}${attributes}>${node.childNodes.map(serialize).join("")}</${tag}>`;
};

/**
 * bound and on build the marker attribute of a reactive attribute and of an
 * event handler, data-ts-REF="b NAME PAYLOAD" and data-ts-REF="e EVENT
 * PAYLOAD", as an object to spread into h's attributes.
 */
export const bound = (name, ref, payload) => ({ [`data-ts-${ref}`]: `b ${name} ${JSON.stringify(payload)}` });
export const on = (event, ref, payload) => ({ [`data-ts-${ref}`]: `e ${event} ${JSON.stringify(payload)}` });

/**
 * clobber makes name an own property of target with value, as browsers do
 * for a form's controls (<input name="nextSibling"> is form.nextSibling)
 * and for the document's named elements (<img name="querySelector">).
 */
export const clobber = (target, name, value) => Object.defineProperty(target, name, { value, configurable: true, enumerable: false });

/**
 * testToken is the token of test pages. Tests write markers in a short form
 * without it (ts$ a.1 [...], data-ts-a.0="b title [...]", the signal table
 * ts= {...}); withToken rewrites
 * those under node the way the server writes them, with token, and returns
 * node. A marker that carries token already stays as it is.
 * It reaches the nodes through dom.js, as the runtime does, so markup that
 * shadows DOM members (see clobber) does not derail it.
 */
export const withToken = (node, token = testToken) => {
  if (dom.nodeType(node) === 8) {
    const start = /^(ts[$!#=%&]) /.exec(node.data);
    if (start && !node.data.startsWith(`${start[0]}${token} `)) node.data = `${start[0]}${token} ${node.data.slice(start[0].length)}`;
    else if (node.data === "/ts$" || node.data === "/ts#" || node.data === "/ts%" || node.data === "/ts&") node.data = `${node.data} ${token}`;
    else if (node.data.startsWith("/ts% [")) node.data = `/ts% ${token} ${node.data.slice("/ts% ".length)}`;
  }
  if (dom.nodeType(node) === 1) {
    for (const { name, value } of dom.attributeList(node)) {
      if (name.startsWith("data-ts-") && !value.startsWith(`${token} `)) dom.setAttribute(node, name, `${token} ${value}`);
      // Keep()'s mark: the token, then the names of the list form.
      if (name === "data-templstack-keep" && value !== token && !value.startsWith(`${token} `)) dom.setAttribute(node, name, `${token} ${value}`.trim());
    }
    if (dom.localName(node) === "template") withToken(dom.get(node, "content"), token);
  }
  for (let child = dom.firstChild(node); child; child = dom.nextSibling(child)) withToken(child, token);
  return node;
};
