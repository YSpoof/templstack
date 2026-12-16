// More of the fake DOM of fakeDom.mjs, for HTML parsed in the context of an
// element of SVG or MathML (parseHtml in shardRequest.js): the document's
// createElementNS, which refuses a name with other characters than letters,
// digits, ":", "." and "-", and the innerHTML of an element it made, which,
// like the fake template's, does not parse: it looks the HTML up in the
// document's fragments and calls the build with the context element, so
// that a test answers what the parser makes there. madeIn returns the
// document that made such an element.
import { Document, Element, withToken } from "./fakeDom.mjs";

const homes = new WeakMap(); // an element createElementNS made -> its document

export const madeIn = (el) => homes.get(el);

Document.prototype.createElementNS = function createElementNS(namespaceURI, name) {
  if (!/^[\w:.-]+$/.test(name)) throw new DOMException(`${name} is not a valid name`, "InvalidCharacterError");
  const el = new Element(name, namespaceURI);
  homes.set(el, this);
  return el;
};

Object.defineProperty(Element.prototype, "innerHTML", {
  configurable: true,
  set(html) {
    const home = homes.get(this);
    const build = home?.fragments.get(html);
    if (!build) throw new Error(`fake innerHTML: no fragment for ${JSON.stringify(html)}`);
    for (const node of [build(this)].flat()) this.appendChild(node);
    // A test page in token form gets its shard content in token form too.
    if (home.markerToken) withToken(this, home.markerToken);
  },
});
