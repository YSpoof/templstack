// A control that was ever a password input while in its form is named to the
// server, which withholds what was sent for it from the answer, and is
// emptied after a 422, whatever its type is when the form is sent
// (docs/formfields.md, the show-password toggle).
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import "../formRender.js"; // the page renders forms: its submissions ask for the values
import { bindForm } from "../form.js";
import { createOwner } from "../reactive.js";
import { resourceCache } from "../resource.js";
import { start } from "../runtime.js";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { EditEvent, FakeFormData, SubmitEvent, json, response } from "./formFake.mjs";
import "./fakeDomExtra.mjs"; // a control's form

/** late binds a form, then inserts a password input into it, runs act with it, and submits; it returns the header and the control. */
const late = async (t, act, attrs = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const el = h("form", { method: "post" }, h("input", { name: "Name", value: "ann" }));
  const view = withWindow(makeDocument(h("html", {}, h("body", {}, el))), "http://localhost/");
  const owner = createOwner(new Map());
  t.after(() => owner.dispose());
  let headers = null;
  const fetch = async (_, init) => {
    headers = init.headers;
    return response(422, json, '{"errors":{"Name":"is taken"}}');
  };
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  bindForm(el, '["add"]', ctx);
  const pin = h("input", { name: "Pin", type: "password", ...attrs });
  el.appendChild(pin); // a block shows it
  act(el, pin);
  el.dispatchEvent(new SubmitEvent());
  await settle();
  return { asked: headers["X-Templstack-Values"], pin };
};

const show = (pin) => pin.setAttribute("type", "text");

test("a password input added later, typed in, then shown as text is withheld and emptied", async (t) => {
  const { asked, pin } = await late(t, (el, pin) => {
    pin.typeInto("hunter2", 7);
    el.dispatchEvent(new EditEvent("input", pin));
    show(pin);
  });
  assert.equal(asked, "1 Pin");
  assert.equal(pin.value, "");
});

test("one shown as text before anything is typed is too: the focus that comes first notes it", async (t) => {
  const { asked, pin } = await late(t, (el, pin) => {
    el.dispatchEvent(new EditEvent("focusin", pin)); // the toggle or the control takes the focus
    show(pin);
    pin.typeInto("hunter2", 7);
    el.dispatchEvent(new EditEvent("input", pin));
  });
  assert.equal(asked, "1 Pin");
  assert.equal(pin.value, "");
});

test("one added later with a value and never touched is noted as the form is sent", async (t) => {
  const { asked } = await late(t, () => {}, { value: "hunter2" });
  assert.equal(asked, "1 Pin");
});

test("a text input is not: what was typed stays", async (t) => {
  const { asked, pin } = await late(
    t,
    (el, pin) => {
      pin.typeInto("4711", 4);
      el.dispatchEvent(new EditEvent("input", pin));
    },
    { type: "text" },
  );
  assert.equal(asked, "1");
  assert.equal(pin.value, "4711");
});

/**
 * swapped starts a page whose form holds a block that writes the control
 * name as a text input while its state is true and as a password input
 * otherwise, as a toggle does that writes one or the other: each render
 * inserts another element, which the morph never keeps. It returns the state's
 * set, the control on the page, and submit, which returns the header.
 */
const swapped = (t, name, shown) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const input = (text) => h("input", { type: text ? "text" : "password", name });
  const region = [comment(`ts% T a.0 [[0,"b",${shown}]]`), input(shown), comment("/ts% T")];
  const el = h("form", { method: "post", "data-ts-form": 'T ["add"]' }, h("input", { name: "Name", value: "ann" }), ...region);
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  withWindow(doc, "http://localhost/");
  parsing(doc);
  const table = { a: [[(show) => () => (show.get() ? `<input type="text" name="${name}">` : `<input type="password" name="${name}">`), ["sb"]]] };
  let asked = null;
  const fetch = async (_, init) => {
    asked = init.headers["X-Templstack-Values"];
    return response(422, json, '{"errors":{"Name":"is taken"}}');
  };
  const { signals } = start(doc, table, { token: "T", fetch });
  const submit = async () => {
    el.dispatchEvent(new SubmitEvent());
    await settle();
    await settle();
    return asked;
  };
  return { show: (v) => (signals.get("0").set(v), settle()), control: () => region[0].nextSibling, submit };
};

for (const name of ["Pin", "Users.0.Pin"]) {
  test(`${name}: a text input a block writes in place of the password input is a password's`, async (t) => {
    const p = swapped(t, name, false);
    const before = p.control();
    await p.show(true);
    assert.notEqual(p.control(), before, "another element");
    p.control().typeInto("hunter2", 7);
    assert.equal(await p.submit(), `1 ${name}`);
    assert.equal(p.control().value, "");
  });

  test(`${name}: so is one after a password input the block showed only meanwhile, never touched`, async (t) => {
    const p = swapped(t, name, true);
    await p.show(false);
    await p.show(true);
    p.control().typeInto("hunter2", 7);
    assert.equal(await p.submit(), `1 ${name}`);
    assert.equal(p.control().value, "");
  });
}

test("a row's name noted in one row is a password's in every row, and another name is not", async (t) => {
  const p = swapped(t, "Users.0.Pin", false);
  const form = p.control().parentNode;
  const [other, plain] = [h("input", { name: "Users.3.Pin", type: "text" }), h("input", { name: "Users.0.Name", type: "text" })];
  form.appendChild(other);
  form.appendChild(plain);
  other.typeInto("hunter2", 7);
  plain.typeInto("ann", 3);
  assert.equal(await p.submit(), "1 Users.0.Pin");
  assert.deepEqual([other.value, plain.value], ["", "ann"]);
});
