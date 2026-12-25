// Controls written by f.Field (form.js bindField): aria-invalid and
// aria-describedby follow the form's errors in place; the controls of
// sensitive fields (ui.Sensitive) are emptied after an answer that keeps
// the controls. The server's side is rx/ref/formfield_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start, captureErrors } from "./testStart.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, json, response } from "./formFake.mjs";
import { showUnread } from "./fakeDomExtra.mjs";
import { morph } from "../morph.js";


// page builds a sign-in form whose Email and Password inputs carry the
// field marker, the form's marker formMarker, and starts it with fetch,
// which answers each request with answer(), or with what the promise it
// returns resolves to; a path of hints gets them as its marker's 4th member;
// the controls of more follow them.
const page = (t, { formMarker = '["signin"]', answer, attrs = {}, hints = {}, more = [] } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const marker = (path) => [["signin", {}], path, `ts:signin:${path}`, ...(path in hints ? [hints[path]] : [])];
  // What the visitor typed, unless attrs give the value: the author wrote
  // none, which the runtime restores after a 422 in place.
  const field = (path) => {
    const el = h("input", { name: path, "data-ts-field": JSON.stringify(marker(path)), ...attrs[path] });
    if (!("value" in (attrs[path] ?? {}))) el.value = "typed";
    return el;
  };
  const email = field("Email");
  const password = field("Password");
  const remember = h("input", { name: "Remember", type: "checkbox" });
  remember.checked = true; // the visitor's
  const form = h("form", { method: "post", action: "/?_form=signin", "data-ts-form": formMarker }, email, password, remember, ...more);
  const doc = makeDocument(h("html", {}, h("body", {}, form)));
  withWindow(doc, "http://localhost/");
  const fetch = () => Promise.resolve(answer()).then((parts) => response(...parts));
  const { signals } = start(doc, {}, { fetch });
  const submit = async () => {
    form.dispatchEvent(new SubmitEvent(null));
    await settle();
    await settle();
  };
  return { form, email, password, remember, submit, signals };
};

const aria = (el) => [el.getAttribute("aria-invalid"), el.getAttribute("aria-describedby")];

// Requirement "Field attributes follow errors in place".
test("aria-invalid and aria-describedby follow the errors in place", async (t) => {
  let errors = { Email: "is taken" };
  let answer = () => [422, json, JSON.stringify({ errors })];
  const p = page(t, { answer: () => answer() });
  assert.deepEqual(aria(p.email), [null, null]);
  await p.submit();
  assert.deepEqual(aria(p.email), ["true", "ts:signin:Email"]);
  assert.deepEqual(aria(p.password), [null, null]);
  errors = { Password: "is wrong" };
  await p.submit();
  assert.deepEqual(aria(p.email), [null, null]);
  assert.deepEqual(aria(p.password), ["true", "ts:signin:Password"]);
  // A stay clears the errors, and the two attributes.
  answer = () => [204, { "X-Templstack-Stay": "keep" }];
  await p.submit();
  assert.deepEqual(aria(p.password), [null, null]);
});

test("the attributes the server rendered stay until the errors change", async (t) => {
  const p = page(t, {
    attrs: { Email: { "aria-invalid": "true", "aria-describedby": "ts:signin:Email" } },
    answer: () => [422, json, JSON.stringify({ errors: { Password: "x" } })],
  });
  assert.deepEqual(aria(p.email), ["true", "ts:signin:Email"]);
  await p.submit();
  assert.deepEqual(aria(p.email), [null, null]);
});

// Requirement "A field's hints stay described" (ui.DescribedBy).
test("a field's hints stay in aria-describedby, the error's id after them while it shows", async (t) => {
  let errors = { Email: "is taken" };
  let answer = () => [422, json, JSON.stringify({ errors })];
  const p = page(t, { answer: () => answer(), hints: { Email: "emailHint more" }, attrs: { Email: { "aria-describedby": "emailHint more" } } });
  assert.deepEqual(aria(p.email), [null, "emailHint more"]);
  await p.submit();
  assert.deepEqual(aria(p.email), ["true", "emailHint more ts:signin:Email"]);
  assert.deepEqual(aria(p.password), [null, null]);
  errors = { Password: "is wrong" };
  await p.submit();
  assert.deepEqual(aria(p.email), [null, "emailHint more"]);
  answer = () => [204, { "X-Templstack-Stay": "keep" }];
  await p.submit();
  assert.deepEqual(aria(p.email), [null, "emailHint more"]);
});

test("a malformed field marker is skipped", (t) => {
  const errors = captureErrors(t);
  const markers = ['[["signin",{}],"Email"]', '[["signin",{}],"","x"]', '[["signin",{}],"email","x"]', '[["signin",{}],"Email",""]', '[["signin"],"Email","x"]', "{"];
  // Hints: a text of ids, each without whitespace, between single spaces.
  markers.push('[["signin",{}],"Email","x",""]', '[["signin",{}],"Email","x","a  b"]', '[["signin",{}],"Email","x"," a"]', '[["signin",{}],"Email","x","a\\tb"]', '[["signin",{}],"Email","x",["a"]]', '[["signin",{}],"Email","x","a","b"]');
  for (const marker of markers) {
    const el = h("input", { name: "Email", "data-ts-field": marker });
    start(makeDocument(h("html", {}, h("body", {}, el))), {});
  }
  assert.equal(errors.length, 12);
  assert.ok(errors.every(([text]) => text === "templstack: binding data-ts-field skipped"));
});

// Requirement "Sensitive fields are never given back".
test("a sensitive control is emptied after a 422 in place; the others keep what was typed", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Password","Remember"]]', answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(p.remember.checked, false);
  assert.equal(p.email.value, "typed");
});

// A row's sensitive field, which the marker names without its index
// (Users.Pin), is emptied in every row whatever control writes it, as the
// server's 422 page shows it empty; a row's other field keeps what was
// typed.
test("a sensitive row field's controls are emptied in every row after a 422 in place", async (t) => {
  // A control named Users.Pin, without an index, is taken as sensitive
  // too; the server knows no such field and answers a body that sends one
  // 400 (internal/render TestSensitiveRowLeaf), so no 422 shows it.
  const rows = ["Users.0.Pin", "Users.7.Pin", "Users.Pin", "Users.0.Name"].map((name) => h("input", { name }));
  for (const el of rows) el.value = "typed";
  const p = page(t, { formMarker: '["signin",0,"",[],["Users.Pin"]]', more: rows, answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await p.submit();
  assert.deepEqual(rows.map((el) => el.value), ["", "", "", "typed"]);
  assert.equal(p.email.value, "typed");
});

// After a 422 in place a sensitive field's control shows what the server's
// 422 page shows for it (internal/coherence/blocks TestSecretKinds422Page):
// what its author wrote, at the top and in a row: a text input its own
// value, a password input none, a textarea its text, radios, a select and
// a multiple select the author's choice; a checkbox written with Field
// unchecked, as the server writes it on a page that shows an outcome, and
// one written without Field its author's checked.
test("a sensitive control shows what its author wrote after a 422 in place, as the server's page does", async (t) => {
  const kinds = (prefix) => {
    const marker = (path) => JSON.stringify([["signin", {}], path, `ts:signin:${path}`]);
    const field = (tag, path, attrs, ...children) => h(tag, { name: path, "data-ts-field": marker(path), ...attrs }, ...children);
    const option = (v, attrs = {}) => h("option", { value: v, ...attrs }, v);
    return {
      text: field("input", `${prefix}Text`, { value: "mine" }),
      pass: field("input", `${prefix}Pass`, { type: "password" }),
      note: field("textarea", `${prefix}Note`, {}, "author"),
      agree: field("input", `${prefix}Agree`, { type: "checkbox", value: "true", checked: "" }),
      own: h("input", { name: `${prefix}Own`, type: "checkbox", value: "true", checked: "" }),
      x: field("input", `${prefix}Mode`, { type: "radio", value: "x" }),
      y: field("input", `${prefix}Mode`, { type: "radio", value: "y", checked: "" }),
      plan: field("select", `${prefix}Plan`, {}, option("a"), option("b", { selected: "" })),
      tags: field("select", `${prefix}Tags`, { multiple: "" }, option("a"), option("b", { selected: "" })),
    };
  };
  const top = kinds("");
  const row = kinds("Users.3.");
  const sensitive = ["Text", "Note", "Agree", "Own", "Mode", "Plan", "Tags"].flatMap((f) => [f, `Users.${f}`]);
  const p = page(t, { formMarker: JSON.stringify(["signin", 0, "", [], sensitive]), more: [...Object.values(top), ...Object.values(row)], answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  for (const c of [top, row]) {
    // What the visitor chose before submitting.
    c.text.value = c.pass.value = c.note.value = "typed";
    c.own.checked = false;
    [c.x.checked, c.y.checked] = [true, false];
    c.plan.value = "a";
    c.tags.options[0].selected = true;
    c.tags.options[1].selected = false;
  }
  await p.submit();
  for (const [name, c] of [["top", top], ["row", row]]) {
    const shown = [c.text.value, c.pass.value, c.note.value, c.agree.checked, c.own.checked, c.x.checked, c.y.checked, c.plan.value, c.tags.selectedOptions.map((o) => o.value)];
    assert.deepEqual(shown, ["mine", "", "author", false, true, false, true, "b", ["b"]], name);
  }
});

// A block that renders the form again after a 422 in place (one that reads
// its errors) from an answer that carries no values renders it with no outcome:
// its author's attributes, morphed in after restoreSensitive ran (showErrors
// restores, then sets the errors). morph writes defaults, never the live
// state, so the controls keep what the server's 422 page shows: a checkbox
// written with Field stays unchecked beside the author's checked.
test("a block rendered again after a 422 in place leaves a sensitive control as the server's page shows it", async (t) => {
  const marker = (path) => JSON.stringify([["signin", {}], path, `ts:signin:${path}`]);
  const controls = () => [
    h("input", { name: "Agree", type: "checkbox", value: "true", checked: "", "data-ts-field": marker("Agree") }),
    h("select", { name: "Plan", "data-ts-field": marker("Plan") }, h("option", { value: "a" }, "a"), h("option", { value: "b", selected: "" }, "b")),
  ];
  const [agree, plan] = controls();
  const p = page(t, { formMarker: '["signin",0,"",[],["Agree","Plan"]]', more: [agree, plan], answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  plan.value = "a";
  await p.submit();
  morph(p.form, p.remember, null, controls());
  assert.ok(p.form.childNodes.includes(agree) && p.form.childNodes.includes(plan), "the controls are kept");
  assert.deepEqual([agree.checked, plan.value], [false, "b"]);
});

// What the runtime gives a sensitive control back is its author's, not the
// visitor's: a later answer's default counts, as for a control never changed
// (docs/shardstate.md). Chrome: browser/e2e/sensitiveRestore_e2e_test.go.
const restored = [
  ["a 422 in place", () => [422, json, JSON.stringify({ errors: { Email: "x" } })]],
  ["a stay that keeps the values", () => [204, { "X-Templstack-Stay": "keep" }]],
];
const optionsOf = (words) => words.split(" ").map((word) => h("option", { value: word.replace("!", ""), ...(word.endsWith("!") ? { selected: "" } : {}) }));
const radiosOf = (words) => words.split(" ").map((word) => h("input", { type: "radio", name: "Mode", value: word.replace("!", ""), ...(word.endsWith("!") ? { checked: "" } : {}) }));

for (const [name, answer] of restored) {
  test(`a sensitive control that shows its author's is not written after ${name}: it shows a later default`, async (t) => {
    const controls = (text, on, tags) => [
      h("input", { name: "Text", value: text }),
      h("textarea", { name: "Note" }, text),
      h("input", { name: "Agree", type: "checkbox", ...(on ? { checked: "" } : {}) }),
      h("select", { name: "Tags", multiple: "" }, ...optionsOf(tags)),
    ];
    const more = controls("a", false, "a b!");
    const [text, note, agree, tags] = more;
    const p = page(t, { formMarker: '["signin",0,"",[],["Text","Note","Agree","Tags"]]', more, answer });
    await p.submit();
    assert.deepEqual([text.valueWrites, note.valueWrites], [0, 0]);
    morph(p.form, p.remember, null, controls("b", true, "a! b"));
    assert.ok(more.every((el) => p.form.childNodes.includes(el)), "the controls are kept");
    assert.deepEqual([text.value, note.value, agree.checked, tags.selectedOptions.map((o) => o.value)], ["b", "b", true, ["a"]]);
  });

  // A number or a date shows text its value, "" then, does not tell of; a
  // write of the value takes it off the screen (Chrome: the e2e case above).
  test(`a sensitive control that may show text its value hides is written after ${name}, though its value is its author's`, async (t) => {
    const types = ["number", "date", "time", "month", "week", "datetime-local", "NUMBER", "email", "text"];
    const more = types.map((type, i) => h("input", { name: `F${i}`, type }));
    showUnread(more[7]); // an address the browser cannot take
    const p = page(t, { formMarker: JSON.stringify(["signin", 0, "", [], types.map((_, i) => `F${i}`)]), more, answer });
    await p.submit();
    assert.deepEqual(more.map((el) => el.valueWrites), [1, 1, 1, 1, 1, 1, 1, 1, 0]);
  });

  for (const changed of [false, true]) {
    test(`a sensitive select and radio group, ${changed ? "changed" : "untouched"}, follow a later mark after ${name}, until the visitor chooses`, async (t) => {
      const controls = (options, radios) => [h("select", { name: "Plan" }, ...optionsOf(options)), ...radiosOf(radios)];
      const more = controls("a b!", "x y!");
      const [plan, x, y] = more;
      const p = page(t, { formMarker: '["signin",0,"",[],["Plan","Mode"]]', more, answer });
      if (changed) [plan.value, x.checked, y.checked] = ["a", true, false];
      await p.submit();
      assert.deepEqual([plan.value, x.checked, y.checked], ["b", false, true]);
      morph(p.form, p.remember, null, controls("a! b", "x! y"));
      assert.ok(more.every((el) => p.form.childNodes.includes(el)), "the controls are kept");
      assert.deepEqual([plan.value, x.checked], ["a", true]);
      // The visitor's now.
      [plan.value, x.checked, y.checked] = ["b", false, true];
      plan.dispatch("input");
      y.dispatch("click");
      morph(p.form, p.remember, null, controls("a! b c", "x! y"));
      assert.deepEqual([plan.value, x.checked, y.checked], ["b", false, true]);
    });
  }
}

// A password input is never given back, sensitive or not (aud3): one no
// ui.Sensitive names, a row's field among them, is emptied as a sensitive
// control is; a text input from the start keeps what was typed.
test("a password input is emptied after a 422 in place without ui.Sensitive", async (t) => {
  const p = page(t, { attrs: { Password: { type: "PassWord" } }, answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(p.email.value, "typed");
  const shown = page(t, { attrs: { Password: { type: "text" } }, answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await shown.submit();
  assert.equal(shown.password.value, "typed");
});

// A show-password toggle makes the password input a text input before the
// submission: it was a password input when it was bound, so it is emptied
// all the same, after a 422 in place and after a stay that keeps the
// values, with input and change, and its bound signal follows.
for (const [name, answer] of [
  ["a 422 in place", () => [422, json, JSON.stringify({ errors: { Email: "x" } })]],
  ["a stay that keeps the values", () => [204, { "X-Templstack-Stay": "keep" }]],
]) {
  test(`a password input shown as text is emptied after ${name}`, async (t) => {
    const p = page(t, { attrs: { Password: { type: "password", "data-ts-model": JSON.stringify([[0, "t", "typed"]]) } }, answer });
    p.password.typeInto("hunter2", 7);
    p.password.setAttribute("type", "text"); // the toggle
    const seen = [];
    for (const type of ["input", "change"]) p.password.addEventListener(type, () => seen.push(type));
    await p.submit();
    assert.equal(p.password.value, "");
    assert.deepEqual(seen, ["input", "change"]);
    assert.equal(p.signals.get("0").get(), "");
    assert.equal(p.email.value, "typed");
  });
}

test("a sensitive control is emptied after a stay that keeps the values", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Password"]]', answer: () => [204, { "X-Templstack-Stay": "keep" }] });
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(p.email.value, "typed");
});

// A checkbox written with Field keeps its author's checked after a stay
// that keeps the values: the stay shows no outcome, and the server's page
// of that state writes the author's checked; after a 422 it is unchecked.
test("a sensitive checkbox written with Field keeps its author's checked after a stay, unchecked after a 422", async (t) => {
  for (const [answer, want] of [
    [() => [204, { "X-Templstack-Stay": "keep" }], true],
    [() => [422, json, JSON.stringify({ errors: { Email: "x" } })], false],
  ]) {
    const agree = h("input", { name: "Agree", type: "checkbox", value: "true", checked: "", "data-ts-field": JSON.stringify([["signin", {}], "Agree", "ts:signin:Agree"]) });
    const p = page(t, { formMarker: '["signin",0,"",[],["Agree"]]', more: [agree], answer });
    agree.checked = false; // the visitor's
    await p.submit();
    assert.equal(agree.checked, want);
  }
});

// A control whose value attribute its author wrote, which the visitor sent
// as it was: the server's 422 page shows that value too, so it stays.
test("a sensitive control that sent the value its author wrote keeps it", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Password"]]', attrs: { Password: { value: "typed" } }, answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await p.submit();
  assert.equal(p.password.value, "typed");
});

// A hidden input of a sensitive field that still holds what was sent is
// emptied after a 422 in place, one a script wrote and one whose value its
// author wrote alike: in a browser a hidden input's default is its live
// value, so there is no author's value to go back to. A hidden input of
// another field keeps its value.
test("a sensitive hidden input that holds what was sent is emptied after a 422 in place, an author's value too", async (t) => {
  const hidden = ["Token", "Challenge", "Ref"].map((name) => h("input", { name, type: "hidden", value: "mine" }));
  const [token, challenge, ref] = hidden;
  const p = page(t, { formMarker: '["signin",0,"",[],["Token","Challenge"]]', more: hidden, answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  challenge.value = "solved"; // a script's
  await p.submit();
  assert.deepEqual([token.value, challenge.value, ref.value], ["", "", "mine"]);
});

// A bound control whose value attribute holds what was sent (a block's
// render writes its signal there) is emptied, its signal too: its default
// is no author's.
test("a bound sensitive control whose value attribute holds what was sent is emptied", async (t) => {
  const p = page(t, {
    formMarker: '["signin",0,"",[],["Password"]]',
    attrs: { Password: { value: "typed", "data-ts-model": JSON.stringify([[0, "t", "typed"]]) } },
    answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })],
  });
  await p.submit();
  assert.deepEqual([p.password.value, p.signals.get("0").get()], ["", ""]);
});

// The radios of one name are one control: a group where the visitor picked
// another radio while the request was in flight is left as they chose; an
// untouched group goes back to its author's checked.
test("a sensitive radio group picked again during the submission keeps the pick; an untouched one gets its author's", async (t) => {
  const gate = Promise.withResolvers();
  const group = (name) => ["x", "y", "z"].map((v) => h("input", { name, type: "radio", value: v, ...(v === "y" ? { checked: "" } : {}) }));
  const [moved, untouched] = [group("Mode"), group("Size")];
  const p = page(t, { formMarker: '["signin",0,"",[],["Mode","Size"]]', more: [...moved, ...untouched], answer: () => gate.promise.then(() => [422, json, JSON.stringify({ errors: { Email: "x" } })]) });
  for (const radios of [moved, untouched]) [radios[0].checked, radios[1].checked] = [true, false]; // the visitor picks x
  await p.submit();
  [moved[0].checked, moved[2].checked] = [false, true]; // then z, in flight
  gate.resolve();
  await settle();
  await settle();
  assert.deepEqual(moved.map((r) => r.checked), [false, false, true]);
  assert.deepEqual(untouched.map((r) => r.checked), [false, true, false]);
});

test("a form marker with sensitive fields is checked", (t) => {
  const errors = captureErrors(t);
  for (const marker of ['["signin",0,"",[],[]]', '["signin",0,"",[],["Password","Password"]]', '["signin",0,"",[],[""]]', '["signin",5,"",["Doc"],["Password"]]', '["signin",0,"",null,["Password"]]']) {
    const form = h("form", { method: "post", "data-ts-form": marker });
    start(makeDocument(h("html", {}, h("body", {}, form))), {});
  }
  assert.equal(errors.length, 5);
  assert.ok(errors.every(([text]) => text === "templstack: binding data-ts-form skipped"));
});

// A sensitive control bound to a signal: emptying it sends input and
// change, as an edit would, so the signal follows with every binding
// option, and the answer's errors, shown after, stay.
test("a bound sensitive control's signal is emptied too", async (t) => {
  for (const options of ["", " lazy", " debounce:300"]) {
    const p = page(t, {
      formMarker: '["signin",0,"",[],["Password"]]',
      attrs: { Password: { "data-ts-model": `${JSON.stringify([[0, "t", "typed"]])}${options}` } },
      answer: () => [422, json, JSON.stringify({ errors: { Password: "is wrong" } })],
    });
    p.password.typeInto("hunter2", 7);
    p.password.dispatch("change");
    assert.equal(p.signals.get("0").get(), "hunter2", options);
    await p.submit();
    assert.equal(p.password.value, "", options);
    assert.equal(p.signals.get("0").get(), "", options);
    assert.deepEqual(aria(p.password), ["true", "ts:signin:Password"], options);
  }
});

// A sensitive control that is empty already gets no input or change: an
// application's handler does not run for nothing.
test("an empty sensitive control is left alone", async (t) => {
  const p = page(t, {
    formMarker: '["signin",0,"",[],["Password","Remember"]]',
    attrs: { Password: { value: "" } },
    answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })],
  });
  p.remember.checked = false;
  const seen = [];
  for (const el of [p.password, p.remember]) for (const type of ["input", "change"]) el.addEventListener(type, () => seen.push(type));
  await p.submit();
  assert.deepEqual(seen, []);
});

// A sensitive control is emptied only if it still holds what was submitted:
// what the visitor or a script (a challenge widget renewing its token)
// wrote while the request was in flight was never sent, and stays. A
// control added meanwhile was not submitted either.
const inFlight = async (t, answer) => {
  const gate = Promise.withResolvers();
  const p = page(t, { formMarker: '["signin",0,"",[],["Email","Password","Remember"]]', answer: () => gate.promise.then(answer) });
  const seen = [];
  for (const el of [p.email, p.password, p.remember]) for (const type of ["input", "change"]) el.addEventListener(type, () => seen.push(`${el.getAttribute("name")} ${type}`));
  await p.submit();
  p.email.value = "renewed";
  p.remember.checked = false;
  const added = h("input", { name: "Password", value: "added" });
  p.form.appendChild(added);
  gate.resolve();
  await settle();
  await settle();
  assert.equal(p.email.value, "renewed");
  assert.equal(p.remember.checked, false);
  assert.equal(added.value, "added");
  assert.equal(p.password.value, "");
  assert.deepEqual(seen, ["Password input", "Password change"]);
};

test("a sensitive control written again during a 422 submission keeps what was written", async (t) => {
  await inFlight(t, () => [422, json, JSON.stringify({ errors: { Email: "x" } })]);
});

test("a sensitive control written again during a submission that stays with its values keeps what was written", async (t) => {
  await inFlight(t, () => [204, { "X-Templstack-Stay": "keep" }]);
});

test("a sensitive checkbox checked again during the submission stays checked", async (t) => {
  const gate = Promise.withResolvers();
  const p = page(t, { formMarker: '["signin",0,"",[],["Remember"]]', answer: () => gate.promise.then(() => [422, json, JSON.stringify({ errors: { Email: "x" } })]) });
  p.remember.checked = false;
  await p.submit();
  p.remember.checked = true;
  gate.resolve();
  await settle();
  await settle();
  assert.equal(p.remember.checked, true);
});

// Only an input, a select or a textarea holds what is sent: a button, a
// fieldset or an output of a sensitive field's name is left alone.
test("a button, fieldset or output named by a sensitive field is left alone", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Password"]]', answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  const others = [h("button", { name: "Password", value: "go" }), h("fieldset", { name: "Password" }), h("output", { name: "Password" })];
  for (const el of others) p.form.appendChild(el);
  const seen = [];
  for (const el of others) for (const type of ["input", "change"]) el.addEventListener(type, () => seen.push(`${el.localName} ${type}`));
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(others[0].value, "go");
  assert.deepEqual(seen, []);
});

// A select-multiple sends each selected option: all of them are deselected
// when its author selected none, also when the first one's value is "".
test("a sensitive select-multiple loses every option the visitor selected", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Codes"]]', answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  const options = [h("option", { value: "" }, "none"), h("option", { value: "a" }, "a"), h("option", { value: "b" }, "b")];
  options[0].selected = options[1].selected = true; // the visitor's
  const codes = h("select", { name: "Codes", multiple: "" }, ...options);
  p.form.appendChild(codes);
  const seen = [];
  for (const type of ["input", "change"]) codes.addEventListener(type, () => seen.push(type));
  await p.submit();
  assert.deepEqual(options.map((o) => o.selected), [false, false, false]);
  assert.deepEqual(seen, ["input", "change"]);
});

test("a sensitive select-multiple chosen again during the submission keeps its options", async (t) => {
  const gate = Promise.withResolvers();
  const p = page(t, { formMarker: '["signin",0,"",[],["Codes"]]', answer: () => gate.promise.then(() => [422, json, JSON.stringify({ errors: { Email: "x" } })]) });
  const options = [h("option", { value: "a" }, "a"), h("option", { value: "b" }, "b")];
  options[0].selected = true; // the visitor's
  p.form.appendChild(h("select", { name: "Codes", multiple: "" }, ...options));
  await p.submit();
  options[1].selected = true;
  gate.resolve();
  await settle();
  await settle();
  assert.deepEqual(options.map((o) => o.selected), [true, true]);
});
