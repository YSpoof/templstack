// executableScript on raw text that holds data blocks beside scripts: a data
// block's content ends at the first "</script" (the HTML standard's rule for
// script data, up to the escaped forms below), and what follows is read
// again. Whatever a browser would run is reported; a few texts it would not
// run are reported too, which is the safe side.
import { test } from "node:test";
import assert from "node:assert/strict";
import { executableScript } from "../formRender.js";

const block = (content) => `<script type="application/json">${content}</script>`;

test("an executable script before a data block, or after one, is reported", () => {
  assert.equal(executableScript(`<script>x()</script>${block("{}")}`), true);
  assert.equal(executableScript(`${block("{}")}<script>x()</script>`), true);
  assert.equal(executableScript(`${block("{}")}<p>a</p>${block("[]")}<script src="x.js"></script>`), true);
});

test("two data blocks, of either type, are not reported", () => {
  assert.equal(executableScript(`${block("{}")}${block(`{"a":[1,2]}`)}`), false);
  assert.equal(executableScript(`${block("{}")}<script type="application/ld+json">{}</script>`), false);
});

test("text that looks like a script inside a data block's string is not reported when the block does not end in it", () => {
  // Escaped, as a JSON encoder writes it: the browser sees no tag at all.
  assert.equal(executableScript(block(`{"a":"\\u003cscript\\u003ex()\\u003c/script\\u003e"}`)), false);
  // The slash escaped: "<\/script" does not end the block, and the "<script>" after it is data.
  assert.equal(executableScript(block(`{"a":"<\\/script><script>x()<\\/script>"}`)), false);
  // The first unescaped "</script" ends the block, in the string or not; nothing follows it.
  assert.equal(executableScript(block(`{"a":"<\\/script><script>x()</script>"}`)), false);
  // An opening tag in a string, never closed inside it: data.
  assert.equal(executableScript(block(`{"a":"<script>"}`)), false);
  assert.equal(executableScript(block(`{"a":"<script type=module>x()"}`)), false);
});

test("a data block ends at the first </script, whatever case, and what follows is read again", () => {
  // The string holds "</script": the block ends there, the rest is HTML. Nothing in it runs.
  assert.equal(executableScript(block(`{"a":"</script>"}`)), false);
  assert.equal(executableScript(block(`{"a":"</SCRIPT >"}`)), false);
  // Unescaped, the end in the string lets what follows it be a script of the page.
  assert.equal(executableScript(block(`{"a":"</script><script>x()</script>"}`)), true);
  assert.equal(executableScript(block(`{"a":"</ScRiPt/><script>x()</script>"}`)), true);
  assert.equal(executableScript(block(`{"a":"</script><img src=x onerror=y()>"}`)), false, "no script element: a handler is no script element");
});

test("a data block that does not end is not reported when nothing follows", () => {
  assert.equal(executableScript(`<script type="application/json">{"a":1}`), false);
  assert.equal(executableScript(`<p>x</p><script type="application/json">`), false);
});

test("known over-reports: a browser's escaped script data holds a script this check reads as one", () => {
  // "<script>" inside the content is data for a browser that is in a
  // double-escaped state after "<!--<script>", where the first "</script>"
  // does not end the block; the check ends the block there, and reports the
  // script that follows. Safe: it reports what a browser would not run.
  assert.equal(executableScript(`<script type="application/json"><!--<script></script><script>x()</script>`), true);
  // "</scripty" does not end a block for a browser; the check ends it there.
  assert.equal(executableScript(block(`{"a":"</scripty><script>x()</script>"}`)), true);
  // A script in a comment does not run either, and is reported.
  assert.equal(executableScript(`<!-- <script>x()</script> -->`), true);
});
