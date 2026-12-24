// The cost of the binding pass over a page of many rows: work the walk does
// for every element must not grow with what the page's elements carry when
// they carry no marker. Each test compares a page of few rows with one of
// many, or counts a read that must not happen at all.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start } from "../runtime.js";
import { decodeValue, parseValueType } from "../wireValues.js";
import { comment, counters, h, makeDocument, testToken, withWindow } from "./fakeDom.mjs";

/**
 * rowsPage builds a page of n rows as a server writes a table: cells, a
 * link and a button each, no marker.
 */
const rowsPage = (n) => {
  const rows = Array.from({ length: n }, (_, i) =>
    h("tr", { id: `row-${i}`, class: "row" }, h("td", { class: "id" }, `${i}`), h("td", {}, h("a", { href: `/items/${i}` }, "open")), h("td", {}, h("button", { type: "button", "data-id": `${i}` }, "Edit"))),
  );
  const doc = makeDocument(h("html", {}, h("body", {}, h("nav", {}, h("a", { href: "/" }, "Home")), h("table", {}, h("tbody", {}, ...rows)))));
  withWindow(doc, "https://site.test/items/1");
  return doc;
};

test("elements without markers are bound without reading their attributes", () => {
  const doc = rowsPage(50);
  counters.attributes = 0;
  start(doc, {}, { token: testToken }).dispose();
  assert.equal(counters.attributes, 0);
  assert.equal(doc.getElementById("row-1").querySelector("a").getAttribute("aria-current"), "page", "links are still marked");
});

/**
 * prototypeLookups counts the prototype lookups of a bind pass over a page
 * of n rows without links; with table, its signal table at the end, where
 * the search for it starts.
 */
const prototypeLookups = (n, table = true) => {
  const rows = Array.from({ length: n }, (_, i) => h("tr", { id: `row-${i}`, class: "row" }, h("td", { class: "id" }, `${i}`), h("td", {}, h("button", { type: "button" }, "Edit"))));
  const doc = makeDocument(h("html", {}, h("body", {}, h("table", {}, h("tbody", {}, ...rows)), table ? [comment(`ts= ${testToken} {"s":[]}`)] : [])));
  withWindow(doc, "https://site.test/");
  const original = Object.getPrototypeOf;
  let count = 0;
  Object.getPrototypeOf = (o) => {
    count++;
    return original(o);
  };
  try {
    start(doc, {}, { token: testToken }).dispose();
  } finally {
    Object.getPrototypeOf = original;
  }
  return count;
};

test("the walk looks its members up once, not once per node", () => {
  prototypeLookups(1); // every member once
  const [few, many] = [prototypeLookups(10), prototypeLookups(100)];
  assert.equal(few, many);
});

test("a page without a signal table is searched for one without a step in script per node", () => {
  prototypeLookups(1, false);
  const [few, many] = [prototypeLookups(10, false), prototypeLookups(100, false)];
  assert.equal(few, many);
});

/**
 * linkCosts counts the URL parses and the lookups up the tree of a bind
 * pass over a page of n rows with a link each, none to the page on screen.
 */
const linkCosts = (n) => {
  const doc = rowsPage(n);
  const original = globalThis.URL;
  const counts = { urls: 0, closest: 0 };
  globalThis.URL = class extends original {
    constructor(...args) {
      super(...args);
      counts.urls++;
    }
  };
  counters.closest = {};
  try {
    start(doc, {}, { token: testToken }).dispose();
  } finally {
    globalThis.URL = original;
  }
  counts.closest = Object.entries(counters.closest).reduce((sum, [selector, n]) => sum + (selector.includes("data-templstack-current") ? n : 0), 0);
  assert.equal(doc.getElementById("row-1").querySelector("a").getAttribute("aria-current"), "page");
  return counts;
};

test("a link's address is parsed once, and its mode read only when it points at the page", () => {
  const [few, many] = [linkCosts(10), linkCosts(100)];
  assert.equal(many.closest, few.closest, `${few.closest} and ${many.closest} mode lookups`);
  assert.equal(many.urls - few.urls, 90, `${few.urls} and ${many.urls} parses`);
});

test("a value that decodes builds no error message", () => {
  const type = parseValueType("[{ID:i,Name:t,Cents:f,Active:b,Tags:[t]}]");
  const rows = Array.from({ length: 100 }, (_, i) => ({ ID: String(i - 50), Name: `n${i}`, Cents: "1.5", Active: i % 2 === 0, Tags: ["a"] }));
  const original = JSON.stringify;
  let built = 0;
  JSON.stringify = (...args) => {
    built++;
    return original(...args);
  };
  let value;
  try {
    value = decodeValue(type, rows);
  } finally {
    JSON.stringify = original;
  }
  assert.equal(built, 0);
  assert.equal(value[57].ID, 7n);
  assert.throws(() => decodeValue(type, [{ ...rows[0], ID: "01" }]), { message: 'int expected, got "01"' });
  const int = parseValueType("i");
  for (const text of ["999999999999999999", "9223372036854775807", "-9223372036854775808"]) assert.equal(decodeValue(int, text), BigInt(text));
  for (const text of ["9223372036854775808", "-9223372036854775809"]) assert.throws(() => decodeValue(int, text), { message: `int out of 64-bit range: ${text}` });
});
