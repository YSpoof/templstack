// The line feed the generator writes before the content of a bound or
// f.Field textarea with content of its own (internal/templgen
// boundselect.go): the browser's parser drops it, so a block rendered again
// and morphed in place (morph.js) shows and keeps the same as with the
// markup written before it existed, for content that does not start with a
// line break; content that does keeps it whole now.
import { test } from "node:test";
import assert from "node:assert/strict";
import { morph } from "../morph.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";

/**
 * run renders a block of two textareas from markup(content), the visitor
 * types into the first, the block renders again from markup(next), and it
 * returns the values seen after each step and the elements kept.
 */
const run = (markup, content, next) => {
  const start = comment("start");
  const end = comment("end");
  const root = h("main", {}, start, ...parseFake(markup(content)), end);
  makeDocument(root);
  const [typed, kept] = root.querySelectorAll("textarea");
  const seen = [[typed.value, kept.value]];
  typed.value = "typed";
  morph(root, start, end, parseFake(markup(next)));
  const [typedAfter, keptAfter] = root.querySelectorAll("textarea");
  seen.push([typedAfter.value, keptAfter.value], [typedAfter === typed, keptAfter === kept]);
  return seen;
};

// before is the markup generated at 8ee3d68ca, after the markup now.
const before = (content) => `<textarea>${content}</textarea><textarea>${content}</textarea>`;
const after = (content) => `<textarea>\n${content}</textarea><textarea>\n${content}</textarea>`;

test("a textarea's content that starts with no line break: the same before and after", () => {
  const was = run(before, "plain", "plain again");
  assert.deepEqual(run(after, "plain", "plain again"), was);
  assert.deepEqual(was, [["plain", "plain"], ["typed", "plain again"], [true, true]]);
});

test("a textarea's content that starts with a line break keeps it; typed text stays", () => {
  assert.deepEqual(run(before, "\nlead", "\nlead"), [["lead", "lead"], ["typed", "lead"], [true, true]], "before: the line break was lost");
  assert.deepEqual(run(after, "\nlead", "\nnext"), [["\nlead", "\nlead"], ["typed", "\nnext"], [true, true]]);
});
