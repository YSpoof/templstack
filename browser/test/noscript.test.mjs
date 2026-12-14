import { test } from "node:test";
import assert from "node:assert/strict";
import { withoutNoscript } from "../noscript.js";

const head = (inner, rest = "<body><p>x</p></body>") => `<!DOCTYPE html><html><head><meta charset="utf-8">${inner}</head>${rest}`;

test("noscript regions in the head are removed", () => {
  const cases = [
    [head("<noscript><img src=/p.gif></noscript><link rel=stylesheet href=s.css>"), head("<link rel=stylesheet href=s.css>")],
    [head("<NOSCRIPT>b</NoScript><title>t</title>"), head("<title>t</title>"), "any case"],
    [head(`<noscript class="x" data-y='>'>b</noscript ><meta name=a>`), head("<meta name=a>"), "attributes, a > in a value, space in the end tag"],
    [head("<noscript>a</noscript><noscript>b</noscript>"), head(""), "two"],
    [head("<noscript>b<!-- </noscript> -->c"), head(" -->c"), "with scripting on its content is text: a comment there does not hide the end tag"],
    [head("<noscript>a</noscripts>b</noscript>"), head(""), "</noscripts> is not its end tag"],
    [head("<!-- x --><noscript>a</noscript>"), head("<!-- x -->")],
    [head("<!--><noscript>a</noscript>"), head("<!-->"), "<!--> is a whole comment"],
    [head("<script>'<noscript>'</script><noscript>a</noscript>"), head("<script>'<noscript>'</script>"), "after a script"],
    // The text after <!x=">, a quote and ">", starts the body.
    [head(`<!x=">"><noscript>a</noscript>`), head(`<!x=">"><noscript>a</noscript>`), "text after it ends the head"],
  ];
  for (const [html, want, label] of cases) assert.equal(withoutNoscript(html), want, label ?? html);
  // <!x="> and <?x="> end at the first ">": the noscript after them is a tag.
  assert.equal(withoutNoscript(`<head><!x="><noscript><img src=x></noscript><link rel=stylesheet href=s.css>`), `<head><!x="><link rel=stylesheet href=s.css>`);
  assert.equal(withoutNoscript(`<head><?x="><noscript><img src=x></noscript><link rel=stylesheet href=s.css>`), `<head><?x="><link rel=stylesheet href=s.css>`);
});

test("an unclosed noscript in the head makes the page unfit: null", () => {
  // With scripting on it runs to the end: a normal load shows nothing of
  // "kept", so no removal can give the same page.
  assert.equal(withoutNoscript(head("<noscript><img src=x>")), null);
  assert.equal(withoutNoscript("<head><noscript><img src=x><body><p>kept</p>"), null);
  assert.equal(withoutNoscript("<head><noscript>a</noscript><noscript>b"), null);
});

test("where the tokenizer sees no tag in the head, nothing is removed", () => {
  for (const inner of [
    "<!-- <noscript>x</noscript> -->",
    `<script>const s = "<noscript><img src=x></noscript>";</script>`,
    "<SCRIPT type=module>'<noscript>'</SCRIPT >",
    "<style>p::after { content: '<noscript>' }</style>",
    "<title><noscript>t</noscript></title>",
    `<meta content="<noscript>x</noscript>">`,
  ]) {
    assert.equal(withoutNoscript(head(inner)), head(inner), inner);
  }
});

test("a script that holds <!-- stops the removal; what came before stays removed", () => {
  const html = head("<noscript>a</noscript><script><!--<script>x</script>--></script><noscript>b</noscript>");
  assert.equal(withoutNoscript(html), head("<script><!--<script>x</script>--></script><noscript>b</noscript>"));
});

test("the body is left untouched", () => {
  const bodies = [
    "<body><noscript><img src=x></noscript></body>",
    // Foreign content and select: noscript is ordinary markup there.
    "<body><svg><noscript>A</noscript></svg><math><noscript>B</noscript></math></body>",
    "<body><select><noscript>C</noscript></select></body>",
    // The review's construct: removing the svg's noscript as text would make
    // the image live; untouched, the textarea keeps it as text.
    "<body><svg><noscript>A</svg><textarea></noscript><img src=x onerror=alert(1)></textarea></body>",
    "<body><plaintext><noscript>x</noscript>",
    "<body><svg><![CDATA[<noscript>]]></svg><noscript>y</noscript></body>",
  ];
  for (const body of bodies) assert.equal(withoutNoscript(head("", body)), head("", body), body);
});

test("the head ends where the parser ends it", () => {
  for (const html of [
    "<head><title>t</title></head><noscript>x</noscript>",
    "<head><div><noscript>x</noscript></div>",
    "<head><svg><noscript>A</svg><textarea></noscript><img src=x onerror=alert(1)></textarea>",
    "<head>text<noscript>x</noscript>",
    "<head><select><noscript>x</noscript></select>",
    "<head></head ><noscript>x</noscript>",
  ]) {
    assert.equal(withoutNoscript(html), html, html);
  }
});
