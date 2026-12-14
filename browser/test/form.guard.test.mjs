// Forms beside the leave guard and GET forms (add-navigation-hooks): a POST
// form of add-forms is handled once, by form.js; a GET form once, by the
// drivers' window listener; a guard on the form being submitted never asks,
// since the answer's redirect is a redirect.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { h } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { submittedForm } from "../getForm.js";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { FakeFormData, response } from "./formFake.mjs";

const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const settle = async () => {
  for (let i = 0; i < 5; i++) await setImmediate();
};

// SubmitEvent stands for the browser's trusted submit event, which reaches
// the form's listeners, then bubbles to the window's.
class SubmitEvent {
  #prevented = false;
  #target;
  #submitter;
  constructor(target, submitter) {
    this.#target = target;
    this.#submitter = submitter;
  }
  get type() {
    return "submit";
  }
  get isTrusted() {
    return true;
  }
  get target() {
    return this.#target;
  }
  get submitter() {
    return this.#submitter;
  }
  get defaultPrevented() {
    return this.#prevented;
  }
  preventDefault() {
    this.#prevented = true;
  }
}

// page adds a form to the page on screen: a POST form of add-forms with a
// leave guard that is true, and a GET form; window's submit listener stands
// for the drivers', recording what it takes. fetch answers the POST form
// with answer.
const page = (t, window, doc, answer) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  window.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const guard = { "data-ts-a.0": `g leave ${JSON.stringify([[0, "b", true], "Discard?"])}` };
  const plan = h("button", { name: "Plan", value: "pro" });
  const post = h("form", { method: "post", action: "/a?_form=signup", "data-ts-form": '["signup"]', ...guard }, h("input", { name: "Name", value: "Ann" }), plan);
  const search = h("form", { method: "get", action: "/b" }, h("input", { name: "q", value: "go" }));
  doc.body.appendChild(post);
  doc.body.appendChild(search);
  const requests = [];
  const fetch = async (url, init) => {
    requests.push({ url, init });
    return answer();
  };
  start(doc.body, { a: [[(dirty) => dirty.get(), "s"]] }, { fetch });
  const taken = [];
  window.addEventListener("submit", (event) => taken.push(submittedForm(event, doc, window.location, () => true)?.href ?? null));
  const asked = [];
  window.confirm = (message) => {
    asked.push(message);
    return false;
  };
  const submit = (form, submitter = null) => {
    const event = new SubmitEvent(form, submitter);
    form.dispatchEvent(event);
    window.fire("submit", event);
    return event;
  };
  return { post, search, plan, requests, taken, asked, submit };
};

for (const [driver, setup] of [
  ["history", setupHistory],
  ["api", setupApi],
]) {
  test(`${driver}: a POST form is submitted once, by form.js; a GET form once, by the drivers`, async (t) => {
    const s = await setup(t);
    const p = page(t, s.window, s.doc, () => response(422, { "Content-Type": "application/json" }, '{"errors":{}}'));
    p.submit(p.post, p.plan);
    await settle();
    assert.deepEqual([p.requests.length, p.taken, s.path()], [1, [null], "/a"], "the POST form: form.js only");
    // The drivers' listener comes first on the window and takes the GET
    // form: it prevents the default, and form.js sends nothing.
    const get = p.submit(p.search);
    await settle();
    assert.deepEqual([p.requests.length, get.defaultPrevented], [1, true], "the GET form: the drivers only");
    // A submitter of the POST form with formmethod="get" is the drivers'.
    p.plan.setAttribute("formmethod", "get");
    p.plan.setAttribute("formaction", "/b");
    const own = p.submit(p.post, p.plan);
    await settle();
    assert.deepEqual([p.requests.length, own.defaultPrevented], [1, true], "form.js leaves it, the drivers take it");
  });

  test(`${driver}: a guard on the form being submitted never asks: success redirects, a 422 stays`, async (t) => {
    const s = await setup(t);
    const answers = [() => response(422, { "Content-Type": "application/json" }, '{"errors":{"Name":"taken"}}'), () => response(204, { "X-Templstack-Redirect": "/c" })];
    const p = page(t, s.window, s.doc, () => answers.shift()());
    p.submit(p.post, p.plan);
    await settle();
    assert.deepEqual([p.asked, s.path()], [[], "/a"], "a 422: the page stays, nothing to ask");
    p.submit(p.post, p.plan);
    await settle();
    assert.deepEqual([p.asked, s.path()], [[], "/c"], "the redirect of a success is not asked");
  });
}
