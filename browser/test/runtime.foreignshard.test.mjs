// A shard placed in SVG or MathML (shard-answers-in-foreign-content): its
// answer parses where the shard stands, as the page's parser parsed it, so
// a circle stays an SVG circle and is kept across the update.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { reactive, start } from "./testStart.mjs";
import { Element, bound, comment, fakeFetch, h, makeDocument, svg, svgNamespace } from "./fakeDom.mjs";
import { madeIn } from "./fakeForeign.mjs";
import { parseHtml } from "../shardRequest.js";

const mathNamespace = "http://www.w3.org/1998/Math/MathML";

// circles builds n keyed circles of radius n as the parser does in context:
// of SVG under an element of SVG, of HTML (unknown elements) elsewhere.
const circles = (n) => (context) => {
  const make = context?.namespaceURI === svgNamespace ? svg : h;
  return Array.from({ length: n }, (_, i) => make("circle", { "data-templstack-key": `c${i + 1}`, r: String(n) }));
};

test("a shard in SVG: the answer's circles are SVG, and the kept one is the same node", async () => {
  const { fetch, requests } = fakeFetch();
  const group = svg("g", {}, comment(`ts# dots 1 ${JSON.stringify([[0, "i", "1"]])}`), ...circles(1)({ namespaceURI: svgNamespace }), comment("/ts#"));
  const doc = makeDocument(h("div", {}, svg("svg", {}, group)));
  doc.fragments.set("<circle>", circles(2));
  const owner = start(doc, {}, { fetch });
  const first = group.childNodes[1];
  owner.signals.get("0").set(2n);
  await settle();
  requests[0].respond(200, "text/html", "<circle>");
  await settle();
  const shown = group.childNodes.filter((n) => n.nodeType === 1);
  assert.deepEqual(
    shown.map((el) => [el.namespaceURI, el.getAttribute("data-templstack-key"), el.getAttribute("r")]),
    [
      [svgNamespace, "c1", "2"],
      [svgNamespace, "c2", "2"],
    ],
  );
  assert.equal(shown[0], first, "kept");
});

test("parseHtml parses as the children of an element of the parent's name and namespace", () => {
  const doc = makeDocument();
  const contexts = [];
  doc.fragments.set("<mn>1</mn>", (context) => {
    contexts.push(context);
    return [];
  });
  const parent = new Element("annotation-xml", mathNamespace);
  parent.setAttribute("encoding", "text/html");
  parent.setAttribute("id", "a");
  parseHtml("<mn>1</mn>", doc, parent);
  assert.equal(contexts.length, 1);
  const [context] = contexts;
  assert.notEqual(context, parent);
  assert.notEqual(madeIn(context), doc, "made in the template's inert document");
  assert.deepEqual([context.namespaceURI, context.localName, context.getAttribute("encoding"), context.getAttribute("id")], [mathNamespace, "annotation-xml", "text/html", null]);
});

test("parseHtml in an element of HTML, a document (or shadow root), under a prefixed or odd name, or without a parent, parses in a template", () => {
  const doc = makeDocument();
  const contexts = [];
  doc.fragments.set("<tr>", (context) => {
    contexts.push(context);
    return [];
  });
  parseHtml("<tr>", doc, h("tbody"));
  parseHtml("<tr>", doc, doc);
  parseHtml("<tr>", doc);
  // The page's parser makes <svg><x:title> an element named x:title, which
  // holds no HTML; createElementNS would make a title, which does.
  parseHtml("<tr>", doc, new Element("x:title", svgNamespace));
  // A name createElementNS refuses parses as it did before.
  parseHtml("<tr>", doc, new Element("a!b", svgNamespace));
  assert.deepEqual(contexts, [undefined, undefined, undefined, undefined, undefined]);
});

test("a shard in SVG on a page in token form: the answer's markers carry the token and bind", async () => {
  const { fetch, requests } = fakeFetch();
  const radius = [[1, "i", "5"]];
  const group = svg("g", {}, comment(`ts# dots 1 ${JSON.stringify([[0, "i", "1"]])}`), comment("/ts#"));
  const doc = makeDocument(h("p", {}, reactive("d.0", radius, "5")), svg("svg", {}, group));
  doc.fragments.set("<circle>", () => svg("circle", { r: "5", ...bound("r", "d.0", radius) }));
  const owner = start(doc, { d: [[(n) => n.get(), "s"]] }, { fetch });
  owner.signals.get("0").set(2n);
  await settle();
  requests[0].respond(200, "text/html", "<circle>");
  await settle();
  owner.signals.get("1").set(7n);
  await settle();
  const circle = group.childNodes.find((n) => n.nodeType === 1);
  assert.deepEqual([circle.namespaceURI, circle.getAttribute("r")], [svgNamespace, "7"]);
});
