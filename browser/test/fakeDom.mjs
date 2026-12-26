// A minimal document for the runtime tests: just the DOM surface runtime.js
// uses. Trees are built with h(), comment() and makeDocument(); there is no
// HTML parser on purpose. Here are the template, the document and its
// window.

import "./longTimers.mjs";
import { append, withToken } from "./fakeBuild.mjs";
import { Element } from "./fakeElement.mjs";
import { Fragment, Node, Text, alone, setHome } from "./fakeNode.mjs";
import { TreeWalker } from "./fakeTreeWalker.mjs";

/**
 * The network fakes live in fakeNet.mjs, the builders in fakeBuild.mjs, the
 * nodes in fakeNode.mjs and the elements in fakeElement.mjs; tests import
 * them from here too.
 */
export { FakeEventSource, asPage, fakeFetch, testBuild, testToken } from "./fakeNet.mjs";
export { bound, clobber, comment, h, makeDocument, on, serialize, svg, withToken } from "./fakeBuild.mjs";
export { Element, svgNamespace, xlinkNamespace } from "./fakeElement.mjs";
export { Comment, Fragment, Text, counters, moves, useMoveBefore } from "./fakeNode.mjs";

/**
 * Template stands for a template element; its content is in an inert
 * document sharing the page's fragments and token. innerHTML does not parse:
 * it calls the build a test set in fragments for the HTML, or fails.
 */
export class Template extends Element {
  #content = new Fragment();
  #document;

  get content() {
    return this.#content;
  }

  constructor(document) {
    super("template");
    this.#document = Object.assign(new Document(), { fragments: document.fragments, markerToken: document.markerToken });
    setHome(this.#content, this.#document);
  }

  set innerHTML(html) {
    const build = this.#document.fragments.get(html);
    if (!build) throw new Error(`fake template: no fragment for ${JSON.stringify(html)}`);
    this.#content = append(new Fragment(), [build()]);
    setHome(this.#content, this.#document);
    // A test page in token form gets its shard content in token form too.
    if (this.#document.markerToken) withToken(this.#content, this.#document.markerToken);
  }
}

export class Document extends Node {
  fragments = new Map(); // HTML text -> function returning its nodes
  #ready = "complete";
  #title = "";
  #view = null;
  #active = null;
  #visibility = "visible";

  constructor() {
    super(9);
  }

  get visibilityState() {
    return this.#visibility;
  }

  set visibilityState(state) {
    this.#visibility = state;
  }

  get readyState() {
    return this.#ready;
  }

  set readyState(state) {
    this.#ready = state;
  }

  get title() {
    return this.#title;
  }

  set title(title) {
    this.#title = title;
  }

  get defaultView() {
    return this.#view;
  }

  set defaultView(view) {
    this.#view = view;
  }

  /**
   * The focused element; tests set it.
   */
  get activeElement() {
    return this.#active;
  }

  set activeElement(el) {
    this.#active = el;
  }

  /**
   * The document's own address; a base element does not change it.
   */
  get URL() {
    return this.#view?.location.href ?? "about:blank";
  }

  /**
   * The base URL: the first base element's href, wherever it is, resolved
   * against the document's address; that address without one.
   */
  get baseURI() {
    const own = Object.getOwnPropertyDescriptor(Document.prototype, "URL").get.call(this);
    const base = Node.prototype.querySelector.call(this, "base[href]");
    return base === null ? own : (URL.parse(base.getAttribute("href"), own)?.href ?? own);
  }

  getElementById(id) {
    return Node.prototype.querySelector.call(this, `[id=${id}]`);
  }

  get documentElement() {
    return this.childNodes.find((n) => n.nodeType === 1) ?? null;
  }

  get head() {
    return this.documentElement?.childNodes.find((n) => n.localName === "head") ?? null;
  }

  get body() {
    return this.documentElement?.childNodes.find((n) => n.localName === "body") ?? null;
  }

  /**
   * adoptNode takes node out of its document, as browsers do.
   */
  adoptNode(node) {
    node.parentNode?.removeChild(node);
    return node;
  }

  createTreeWalker(root, whatToShow) {
    return new TreeWalker(root, whatToShow);
  }

  createTextNode(data) {
    return new Text(data);
  }

  createElement(tagName) {
    return tagName === "template" ? new Template(this) : new Element(tagName);
  }
}

alone.make = () => new Document();

/**
 * Window stands for a document's window: an event target outside the tree,
 * with an address. withWindow gives doc a window and returns it.
 */
export class Window extends Node {
  location;

  constructor(href = "http://localhost/") {
    super(0);
    this.location = new URL(href);
  }
}

export const withWindow = (doc, href) => {
  const view = new Window(href);
  doc.defaultView = view;
  return view;
};
