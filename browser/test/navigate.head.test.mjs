// The head region on a navigation in place: swapPage replaces the live
// region with the destination's when both are well formed, and copies the
// title otherwise. In the fake DOM the title is a plain property: a title
// that changes there was copied, not taken from a region.
import { test } from "node:test";
import assert from "node:assert/strict";
import { swapPage } from "../navigate.js";
import { headMarker } from "../navigatePage.js";
import { comment, h, makeDocument, serialize } from "./fakeDom.mjs";

const shown = "AAAAAAAAAAAAAAAAAAAAAAAAAA";
const coming = "BBBBBBBBBBBBBBBBBBBBBBBBBB";

const region = (token, ...nodes) => [comment(`${headMarker} ${token}`), ...nodes, comment(`/${headMarker} ${token}`)];
const title = (text) => h("title", {}, text);
const description = (text) => h("meta", { name: "description", content: text });

// page is a document with head as its head's children, and title as its
// title property.
const page = (head, text, body = []) => {
  const doc = makeDocument(h("html", {}, h("head", {}, h("meta", { charset: "utf-8" }), ...head), h("body", {}, ...body)));
  doc.title = text;
  return doc;
};

const headOf = (doc) => serialize(doc.head);

test("the region follows the page: title and description", () => {
  const doc = page(region(shown, title("First"), description("A")), "First");
  swapPage(doc, page(region(coming, title("Second"), description("B")), "Second"), shown, coming);
  assert.equal(headOf(doc), `<head><meta charset="utf-8"></meta><!--ts^ ${coming}--><title>Second</title><meta name="description" content="B"></meta><!--/ts^ ${coming}--></head>`);
  assert.equal(doc.title, "First", "taken from the region, not copied");
  // Back: the first page's region again, with the token of its new render.
  swapPage(doc, page(region(shown, title("First"), description("A")), "First"), coming, shown);
  assert.equal(headOf(doc), `<head><meta charset="utf-8"></meta><!--ts^ ${shown}--><title>First</title><meta name="description" content="A"></meta><!--/ts^ ${shown}--></head>`);
});

test("a destination without a description leaves none", () => {
  const doc = page(region(shown, title("First"), description("A")), "First");
  swapPage(doc, page(region(coming, title("Second")), "Second"), shown, coming);
  assert.equal(doc.head.querySelector("meta[name=description]"), null);
  assert.equal(doc.head.querySelector("title").textContent, "Second");
});

test("what scripts added to the head stays", () => {
  const added = h("meta", { name: "theme-color", content: "red" });
  const doc = page([...region(shown, title("First")), added], "First");
  swapPage(doc, page(region(coming, title("Second")), "Second"), shown, coming);
  assert.equal(added.parentNode, doc.head);
  assert.equal(doc.head.querySelector("title").textContent, "Second");
});

test("without a well-formed region on both sides the title is copied and the head stays", () => {
  const cases = {
    "a forged token in the destination": [region(shown, title("First")), page(region("CCCCCCCCCCCCCCCCCCCCCCCCCC", title("Second")), "Second"), shown],
    "no region on either side": [[title("First")], page([title("Second")], "Second"), shown],
    "no region in the destination": [region(shown, title("First")), page([title("Second")], "Second"), shown],
    "no region on screen": [[title("First")], page(region(coming, title("Second")), "Second"), shown],
    "two start markers": [region(shown, title("First")), page([comment(`${headMarker} ${coming}`), ...region(coming, title("Second"))], "Second"), shown],
    "the end before the start": [region(shown, title("First")), page(region(coming, title("Second")).reverse(), "Second"), shown],
    "the region in the body": [region(shown, title("First")), page([], "Second", region(coming, title("Second"))), shown],
    "no token on screen": [region(shown, title("First")), page(region(coming, title("Second")), "Second"), null],
  };
  for (const [name, [head, next, token]] of Object.entries(cases)) {
    const doc = page(head, "First");
    const before = headOf(doc);
    swapPage(doc, next, token, coming);
    assert.equal(doc.title, "Second", name);
    assert.equal(headOf(doc), before, name);
  }
});
