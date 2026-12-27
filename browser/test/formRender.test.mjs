// A form written by a render in the browser is the server's
// (browser/testdata/formrender.json, written by ui/formrender_test.go), and
// raw HTML goes in as written.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { esc } from "../blockRender.js";
import { executableScript, formAt, formMethods, formValues, markerEntry } from "../formRender.js";
import { Panic } from "../expr.js";
import { formDescriptor, takeTable } from "../signalTable.js";
import { signal } from "../reactive.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/formrender.json", import.meta.url), "utf8"));

/** at returns a render context for the page at target, with the table's token. */
const at = (target, more = {}) => {
  const u = new URL(`http://example.test${target}`);
  return { token: table.token, view: { location: { pathname: u.pathname, search: u.search } }, ...more };
};

/** formOf returns a form value as form.js decodes one, showing errors. */
const formOf = (name, key, errors = {}, outcome = null) => {
  const shown = signal(errors);
  return { name, key, errors: () => shown.get(), outcome: () => outcome, shown };
};

/** carry puts the descriptors of the table in the page's, as a table the server wrote does. */
const carry = () => {
  const data = JSON.stringify({ d: table.forms.map((f) => f.descriptor) });
  const [state] = takeTable([makeDocument(h("body", {}, comment(`ts= ${table.token} ${data}`)))], table.token);
  assert.equal(state.problem, null);
};

test("the descriptors a table carries are the server's", () => {
  carry();
  for (const f of table.forms) assert.deepEqual(formDescriptor(f.name), f.descriptor, f.name);
});

test("f.Attrs() is the server's", () => {
  carry();
  for (const c of table.attrs) {
    assert.equal(formMethods(at(c.target), esc).formAttrs(formOf(c.form, c.key)), c.html, JSON.stringify(c));
  }
});

test("the address of a view navigation is its destination", () => {
  carry();
  const ctx = at("/on/screen", { location: { pathname: "/next", search: "?a=1" } });
  assert.match(formMethods(ctx, esc).formAttrs(formOf("uiFormRender.plain", "")), / action="\/next\?a=1&amp;_form=uiFormRender.plain"/);
});

test("a form without a descriptor fails the render", () => {
  assert.throws(() => formMethods(at("/"), esc).formAttrs(formOf("uiFormRender.none", "")), /no descriptor/);
});

test("f.Field(path) is the server's", () => {
  for (const c of table.fields) {
    // A case with errors shows a failed submission that sent nothing.
    const f = c.errors === undefined ? formOf(c.form, c.key) : formOf(c.form, c.key, c.errors, { texts: {} });
    assert.equal(formMethods(at("/"), esc).formField(f, c.path, c.kind, "", ...(c.hints ?? [])), c.html, JSON.stringify(c));
  }
});

test("a hint of f.Field that is no id panics, as the server's does", () => {
  const m = formMethods(at("/"), esc);
  for (const id of ["", "a b", "a\tb", "a\nb", "a\fb", "a\rb", "a\ud800b"]) {
    assert.throws(() => m.formField(formOf("uiFormRender.plain", ""), "Title", "value", "", "ok", id), (e) => e instanceof Panic && e.message === `ui: form "uiFormRender.plain": Field: ui.DescribedBy: ${JSON.stringify(id)} is no id: write a text without whitespace`, JSON.stringify(id));
  }
});

test("f.Field(path) shows the errors the instance shows, as its binding does", () => {
  const f = formOf("uiFormRender.plain", "", { Title: "is required", Agree: "<b>" });
  const html = formMethods(at("/"), esc).formField(f, "Title", "value", "");
  assert.equal(
    html,
    ` name="Title" aria-invalid="true" aria-describedby="ts:uiFormRender.plain:Title" data-ts-field="TOKEN [[&#34;uiFormRender.plain&#34;,{&#34;Agree&#34;:&#34;&lt;b&gt;&#34;,&#34;Title&#34;:&#34;is required&#34;}],&#34;Title&#34;,&#34;ts:uiFormRender.plain:Title&#34;]"`,
  );
  assert.equal(formMethods(at("/"), esc).formField(f, "Tags", "", ""), table.fields.find((c) => c.path === "Tags").html.replace("{}", "{&#34;Agree&#34;:&#34;&lt;b&gt;&#34;,&#34;Title&#34;:&#34;is required&#34;}"));
});

test("f.ErrorFor(path) is the server's", () => {
  for (const c of table.errorFor) {
    assert.equal(formMethods(at("/"), esc).errorFor(formOf(c.form, c.key), c.path, c.quiet), c.html, JSON.stringify(c));
  }
});

test("the marker grows only as far as the form needs", () => {
  assert.deepEqual(markerEntry(["f", false, 0, null, null, null, null], ""), ["f"]);
  assert.deepEqual(markerEntry(["f", true, 5, null, null, null, null], ""), ["f", 5]);
  assert.deepEqual(markerEntry(["f", false, 0, null, null, [], null], ""), ["f", 0, "", [], [], []]);
  assert.deepEqual(markerEntry(["f", false, 0, null, null, null, []], "k"), ["f", 0, "k", [], [], [], []]);
  // A hook limit (ui.DirectUpload's HookLimit) is the tenth member, the
  // time limit and the action null before it for the default and none.
  assert.deepEqual(markerEntry(["f", false, 0, ["Cover"], null, null, null, null, null, 5], ""), ["f", 0, "", ["Cover"], [], [], [], null, null, 5]);
  assert.deepEqual(markerEntry(["f", false, 0, ["Cover"], null, null, null, 300, "/a", 0], "k"), ["f", 0, "k", ["Cover"], [], [], [], 300, "/a", 0]);
});

test("templ.Raw goes in unescaped; a script element is reported once in development", () => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.join(" "));
  try {
    const plain = formMethods(at("/"), esc);
    assert.equal(plain.raw(`<b>&amp;</b><script>x()</script>`), `<b>&amp;</b><script>x()</script>`);
    assert.equal(errors.length, 0, "production says nothing");
    const dev = formMethods(at("/", { dev: true }), esc);
    assert.equal(dev.raw(`<svg><path d="M0"/></svg>`), `<svg><path d="M0"/></svg>`);
    const data = `<script type="application/ld+json">{"name":"\\u003c/script\\u003e"}</script>`;
    assert.equal(dev.raw(data), data);
    assert.equal(errors.length, 0, "a data block is never executed");
    dev.raw(`<p>a</p><SCRIPT\nsrc="x"></SCRIPT>`);
    dev.raw(`<script>y()</script>`);
    assert.equal(errors.length, 1);
    assert.match(errors[0], /script element/);
  } finally {
    console.error = original;
  }
});

test("an executable script element is one whose type is no data block's, as the HTML parser decides", () => {
  const executable = [
    `<script>x()</script>`,
    `<p>a</p><SCRIPT\nsrc="x"></SCRIPT>`,
    `<script type="">x()</script>`,
    `<script type="module">x()</script>`,
    `<script type="text/javascript">x()</script>`,
    `<script type="text/plain">x</script>`,
    `<script type="application/json+x">{}</script>`,
    `<script type="\vapplication/json">{}</script>`,
    `<script type="application/json\u00a0">{}</script>`,
    `<script type="application/&#106;son">{}</script>`,
    `<script data-type="application/json">{}</script>`,
    `<script type="module" type="application/json">x()</script>`,
    `<script type="application/json">{}</script><script>x()</script>`,
    `<script type="application/json">{}</script><p></p><script type=module>x()</script>`,
    `<script type="application/json">{"a":"</script><script>x()</script>"}</script>`,
    `<script type="application/json"`,
  ];
  for (const s of executable) assert.equal(executableScript(s), true, s);
  const inert = [
    ``,
    `<p>script</p><scripty></scripty>`,
    `<script type="application/ld+json">{"a":1}</script>`,
    `<script type="application/json">{}</script>`,
    `<SCRIPT TYPE=" Application/LD+JSON\n\t">{}</SCRIPT>`,
    `<script type='application/json'>{}</script>`,
    `<script type=application/json>{}</script>`,
    `<script/type="application/json" id="d">{}</script>`,
    `<script id = "d" type = "application/json" >{}</script>`,
    `<script type="application/json" type="text/javascript">{}</script>`,
    `<script type="application/json">{"a":"<script>"}</script>`,
    `<script type="application/json">{}</script><script type="application/ld+json">{}</script>`,
    `<script type="application/json">{}`,
  ];
  for (const s of inert) assert.equal(executableScript(s), false, s);
});

test("on a page that shows a failed submission, the controls give back what was sent", () => {
  const f = formOf("uiFormRender.plain", "", { Title: "bad" }, { texts: { Title: ["a\"<"], Agree: ["on"], Tags: ["x", "y"], Empty: [""] }, input: null });
  const m = formMethods(at("/"), esc);
  assert.match(m.formField(f, "Title", "value", ""), /^ name="Title" value="a&#34;&lt;" aria-invalid="true" aria-describedby="ts:uiFormRender.plain:Title" data-ts-field=/);
  assert.equal(m.formField(f, "Title", "hidden", ""), ` name="Title" value="a&#34;&lt;"`);
  assert.match(m.formField(f, "Agree", "checked", "on"), /^ name="Agree" checked data-ts-field=/);
  assert.match(m.formField(f, "Tags", "checked", "y"), /^ name="Tags" checked /);
  assert.match(m.formField(f, "Tags", "checked", "z"), /^ name="Tags" data-ts-field=/);
  assert.equal(m.formField(f, "Empty", "hidden", ""), ` name="Empty"`);
  assert.equal(m.formField(f, "Agree", "name", "on"), ` name="Agree"`);
  assert.match(m.formField(formOf("uiFormRender.plain", ""), "Title", "value", ""), /^ name="Title" data-ts-field=/);
  // A password input writes what kind "" writes: no value, sent or not.
  assert.equal(m.formField(f, "Title", "password", ""), m.formField(f, "Title", "", ""));
  assert.doesNotMatch(m.formField(f, "Title", "password", ""), /value=/);
});

test("f.Values gives back the input of the failed submission the page shows, else the initial values", () => {
  const initial = { Email: "", Count: 0n };
  assert.equal(formValues(formOf("f", ""), initial, "{Email:t,Count:i}"), initial);
  assert.equal(formValues(formOf("f", "", {}, { texts: {}, input: null }), initial, "{Email:t,Count:i}"), initial);
  assert.deepEqual(formValues(formOf("f", "", {}, { texts: {}, input: { Email: "a@b", Count: "3" } }), initial, "{Email:t,Count:i}"), { Email: "a@b", Count: 3n });
});

test("f.Values gives back a choice not made as null and a made one as its value, as member o holds them", () => {
  const type = "{Title:t,News:?b,Count:?i,Rate:?f,Pin:?i}";
  const initial = { Title: "", News: null, Count: null, Rate: null, Pin: null };
  const sent = (input) => formValues(formOf("f", "", {}, { texts: {}, input }), initial, type);
  assert.deepEqual(sent({ Title: "a", News: null, Count: null, Rate: null, Pin: null }), { Title: "a", News: null, Count: null, Rate: null, Pin: null });
  assert.deepEqual(sent({ Title: "", News: false, Count: "0", Rate: "1.5", Pin: null }), { Title: "", News: false, Count: 0n, Rate: 1.5, Pin: null });
  assert.deepEqual(sent({ Title: "", News: true, Count: "-1", Rate: null, Pin: null }), { Title: "", News: true, Count: -1n, Rate: null, Pin: null });
  assert.throws(() => sent({ Title: null, News: null, Count: null, Rate: null, Pin: null }), /string expected/);
});

test("f.At binds an instance; a key At refuses panics, naming the form", () => {
  const f = { ...formOf("shop.order", ""), at: (key) => ({ ...formOf("shop.order", key) }) };
  assert.equal(formAt(f, "a b/é").key, "a b/é");
  assert.equal(formAt(f, "x".repeat(128)).key.length, 128);
  for (const key of ["", "x".repeat(129), "é".repeat(65), "a\u0000", "a\u007f", "a\u0085", "a\ud800"]) {
    assert.throws(() => formAt(f, key), (e) => e instanceof Panic && e.message.includes('"shop.order"'), JSON.stringify(key));
  }
  assert.ok(formAt(f, "a\u2028").key, "U+2028 is no control character");
  assert.throws(() => formAt(formOf("shop.order", "k"), "j"), /which has a key already/);
});

// The server's Field and ErrorFor panic for a path that is no field of the
// input (render.KnownField). The browser does not hold the input's fields,
// but a path outside the grammar of a field path (formMarker.js isErrorKey, the
// server's ValidFieldPath) is none of any input: it throws here too, and no
// id or name is written from it. A path may be data (a component's
// parameter): one with a colon would give the id of another instance's
// field.
test("a path that is no field path fails the render, as the server's panics", () => {
  const f = formOf("uiFormRender.plain", "");
  const m = formMethods(at("/"), esc);
  for (const path of ["", "title", "K:Title", "Title ", "a b", "Title.", "Items.1", "1.Title", "__proto__", "constructor", "Title\u0000", "A".repeat(257), 'T"x']) {
    assert.throws(() => m.formField(f, path, "value", ""), /Field: .* is no field of the input/, JSON.stringify(path));
    assert.throws(() => m.formField(f, path, "checked", "on"), /Field: .* is no field of the input/, JSON.stringify(path));
    assert.throws(() => m.errorFor(f, path, false), /ErrorFor: .* is no field of the input/, JSON.stringify(path));
  }
  assert.equal(m.errorFor(f, "Items.1.Title", true), ' id="ts:uiFormRender.plain:Items.1.Title"');
});

// A form declared with ui.Action: the view writes its action, the
// server's, whatever the address (a view navigation's destination, the
// not-found page), and its marker of nine members.
test("a fixed action is written whatever the address", () => {
  carry();
  const ctx = at("/on/screen", { location: { pathname: "/missing/path", search: "?a=1" } });
  assert.match(formMethods(ctx, esc).formAttrs(formOf("uiAction.save", "")), / action="\/\?save&amp;_form=uiAction.save" data-ts-form="TOKEN \[&#34;uiAction.save&#34;,0,&#34;&#34;,\[\],\[\],\[\],\[\],2000,&#34;\/\?save&#34;\]"$/);
  assert.deepEqual(markerEntry(["f", false, 0, null, null, null, null, null, "/"], ""), ["f", 0, "", [], [], [], [], null, "/"]);
  assert.deepEqual(markerEntry(["f", true, 9, null, ["P"], null, null, 0, "/a"], "k"), ["f", 9, "k", [], ["P"], [], [], 0, "/a"]);
});

// Security: a table whose descriptor holds an action of another origin, or
// none after a null limit, is malformed whole.
test("a descriptor's action is a same-origin path", () => {
  const problem = (d) => {
    const data = JSON.stringify({ d: [d] });
    return takeTable([makeDocument(h("body", {}, comment(`ts= ${table.token} ${data}`)))], table.token)[0].problem;
  };
  const head = ["f", false, 0, null, null, null, null];
  // Before the action, null is the default and 0 none; a negative number
  // is refused, as for a limit alone.
  assert.equal(problem([...head, null, "/?save"]), null);
  assert.equal(problem([...head, 0, "/"]), null);
  assert.notEqual(problem([...head, -1, "/"]), null);
  // The browser's timer holds 2^31-1 ms at most, as the server checks.
  assert.equal(problem([...head, 2 ** 31 - 1, "/"]), null);
  assert.equal(problem([...head, 2 ** 31 - 1]), null);
  assert.notEqual(problem([...head, 2 ** 31, "/"]), null);
  assert.notEqual(problem([...head, 2 ** 31]), null);
  // A hook limit (ui.DirectUpload's HookLimit) is a tenth member.
  assert.equal(problem([...head, null, "/", 1]), null);
  assert.equal(problem([...head, null, null, 0]), null);
  for (const d of [[...head, null], [...head, null, "//evil.test/"], [...head, null, "/\\evil.test"], [...head, null, "https://evil.test/"], [...head, null, "/a#b"], [...head, null, 5], [...head, -2, "/"], [...head, null, "/", -1], [...head, null, "/", 1, 2], [...head, null, null], [...head, null, "/", null]]) {
    assert.notEqual(problem(d), null, JSON.stringify(d));
  }
});
