// A hint id computed at run time (ui.DescribedBy(hint.Get(), prefix+"Hint"))
// reaches formField as the text its expression gave: the bytes are those of
// the shared cases (browser/testdata/formrender.json, written by
// ui/formrender_test.go) for the same id, and a computed id that is no id
// fails the render with the message the server's panic has.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { esc } from "../blockRender.js";
import { formMethods } from "../formRender.js";
import { Panic } from "../expr.js";
import { signal } from "../reactive.js";

const table = JSON.parse(readFileSync(new URL("../testdata/formrender.json", import.meta.url), "utf8"));

const at = (target) => {
  const u = new URL(`http://example.test${target}`);
  return { token: table.token, view: { location: { pathname: u.pathname, search: u.search } } };
};

const formOf = (name, key, errors = {}, outcome = null) => {
  const shown = signal(errors);
  return { name, key, errors: () => shown.get(), outcome: () => outcome, shown };
};

const hinted = table.fields.filter((c) => c.hints !== undefined);

test("a hint read from a signal writes the bytes of the shared case", () => {
  assert.ok(hinted.length > 0);
  for (const c of hinted) {
    const f = c.errors === undefined ? formOf(c.form, c.key) : formOf(c.form, c.key, c.errors, { texts: {} });
    const ids = c.hints.map((id) => signal(id));
    assert.equal(formMethods(at("/"), esc).formField(f, c.path, c.kind, "", ...ids.map((s) => s.get())), c.html, JSON.stringify(c));
  }
});

test("a hint built from signals' values writes the bytes of the case of its text", () => {
  const prefix = signal("row");
  const index = signal(0);
  const c = table.fields.find((x) => x.hints?.[0] === "rowHint-0");
  const f = formOf(c.form, c.key, c.errors, { texts: {} });
  const m = formMethods(at("/"), esc);
  const id = () => `${prefix.get()}Hint-${index.get()}`;
  assert.equal(m.formField(f, c.path, c.kind, "", id()), c.html);
  // The same expression after its signals changed gives the case of its new text.
  prefix.set("other");
  index.set(7);
  assert.equal(m.formField(f, c.path, c.kind, "", id()), c.html.replaceAll("rowHint-0", "otherHint-7"));
});

test("a computed hint that is no id fails the render, naming the form, as the server's panics", () => {
  const empty = signal("");
  const spaced = signal("a b");
  const m = formMethods(at("/"), esc);
  for (const s of [empty, spaced]) {
    const id = s.get();
    assert.throws(
      () => m.formField(formOf("uiFormRender.plain", ""), "Title", "value", "", "ok", id),
      (e) => e instanceof Panic && e.message === `ui: form "uiFormRender.plain": Field: ui.DescribedBy: ${JSON.stringify(id)} is no id: write a text without whitespace`,
      JSON.stringify(id),
    );
  }
  // A signal that becomes an id later renders; one that stops being one fails again.
  const later = signal("");
  const f = formOf("uiFormRender.plain", "");
  assert.throws(() => m.formField(f, "Title", "value", "", later.get()), Panic);
  later.set("ok");
  assert.match(m.formField(f, "Title", "value", "", later.get()), / aria-describedby="ok" /);
  later.set("not ok");
  assert.throws(() => m.formField(f, "Title", "value", "", later.get()), Panic);
});
