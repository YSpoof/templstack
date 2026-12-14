// GET forms followed in place under both drivers (add-navigation-hooks):
// "GET forms followed in place", "Pending mark on GET forms" and "Forms
// left to the browser"; the leave guard and the link options apply.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { h } from "./fakeDom.mjs";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";

const settle = async () => {
  for (let i = 0; i < 5; i++) await setImmediate();
};

// FormData stands for the browser's: the name and value attributes of the
// form's inputs, then the submitter's.
class FormData {
  constructor(form, submitter) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value") ?? ""]);
    if (submitter?.hasAttribute("name")) this.entries.push([submitter.getAttribute("name"), submitter.getAttribute("value") ?? ""]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}

// searchForm adds <form ATTRS><input name=q value="a b"><button
// SUBMITTER></form> to the page on screen and returns submit(), which
// submits it as the browser would after the application's listeners, with
// the button as submitter or none.
const searchForm = (s, attributes, submitterAttributes = {}) => {
  s.window.FormData = FormData;
  const button = h("button", submitterAttributes);
  const form = h("form", attributes, h("input", { name: "q", value: "a b" }), button);
  s.doc.body.appendChild(form);
  return (withButton = true) => {
    const event = { type: "submit", target: form, submitter: withButton ? button : null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    bubble(s, form, event);
    return event;
  };
};

// bubble dispatches event as a browser does, in the bubble phase: at the
// target, the document, then the window (the fake DOM does not propagate).
const bubble = (s, target, event) => {
  target.dispatchEvent(event);
  s.doc.dispatchEvent(event);
  s.window.fire(event.type, event);
};

const drivers = {
  history: async (t, options) => {
    const s = await setupHistory(t, "/a", options);
    return { ...s, address: () => s.window.location.href, entries: () => s.history.entries.length };
  },
  api: async (t, options) => {
    const s = await setupApi(t, options);
    return { ...s, address: () => s.window.location.href, entries: () => s.window.entries.length, navigated: s.announced };
  },
};

for (const [driver, setup] of Object.entries(drivers)) {
  // Scenarios "Search box" and "Pending form".
  test(`${driver}: a GET form to a page is shown in place at its URL, the form pending meanwhile`, async (t) => {
    let answer = null;
    const s = await setup(t, { answer: (r) => (answer = r) && null });
    const submit = searchForm(s, { action: "/search" });
    const form = s.doc.querySelector("form");
    assert.equal(submit(false).defaultPrevented, true);
    await settle();
    assert.equal(form.getAttribute("data-templstack-pending"), "", "pending");
    answer.respond(200, "text/html", "/search", "", { "X-Templstack-Page": "build1" });
    await settle();
    assert.equal(s.address(), `${origin}/search?q=a+b`);
    assert.equal(s.doc.body.getAttribute("class"), "/search");
    assert.equal(s.entries(), 2, "an entry is added");
    assert.equal(form.hasAttribute("data-templstack-pending"), false, "the mark ends");
  });

  // Scenario "Submitter's own action", and the URL on screen replaced.
  test(`${driver}: the submitter's formaction decides; a form to the URL on screen replaces the entry`, async (t) => {
    const s = await setup(t);
    searchForm(s, { action: "/search" }, { formaction: "/find" })();
    await settle();
    assert.equal(s.address(), `${origin}/find?q=a+b`);
    searchForm(s, { action: "/find" })(false);
    await settle();
    assert.deepEqual([s.address(), s.entries()], [`${origin}/find?q=a+b`, 2]);
  });

  test(`${driver}: a GET form inside data-templstack-replace replaces the entry`, async (t) => {
    const s = await setup(t);
    searchForm(s, { action: "/search", "data-templstack-replace": "" })();
    await settle();
    assert.deepEqual([s.address(), s.entries()], [`${origin}/search?q=a+b`, 1]);
  });

  // Scenarios "Post form" and "Excluded form", and the other exclusions.
  test(`${driver}: forms left to the browser`, async (t) => {
    const s = await setup(t);
    const left = [
      searchForm(s, { method: "post", action: "/search" }),
      searchForm(s, { method: "dialog" }),
      searchForm(s, { action: "/search", target: "_blank" }),
      searchForm(s, { action: "https://other.test/search" }),
      searchForm(s, { action: "/a/b/c" }), // not a page of the list
    ];
    s.doc.body.appendChild(h("div", { "data-templstack-reload": "" }));
    left.push(searchForm(s, { action: "/search" }));
    s.doc.querySelector("div[data-templstack-reload]").appendChild(s.doc.querySelectorAll("form").at(-1));
    for (const submit of left) assert.equal(submit().defaultPrevented, false);
    // A submission the application cancelled.
    searchForm(s, { action: "/search" });
    bubble(s, s.doc.querySelectorAll("form").at(-1), { type: "submit", target: s.doc.querySelectorAll("form").at(-1), submitter: null, isTrusted: true, defaultPrevented: true, preventDefault() {} });
    await settle();
    assert.equal(s.requests.length, 0, "nothing fetched");
  });

  test(`${driver}: a leave guard asks before a GET form; kept, nothing changes`, async (t) => {
    const s = await setup(t);
    s.doc.body.appendChild(h("form", { "data-ts-a.0": 'g leave ["Discard?"]' }));
    const { start } = await import("./testStart.mjs");
    start(s.doc.body, { a: [[() => true, ""]] });
    const asked = [];
    s.window.confirm = (message) => asked.push(message) && false;
    searchForm(s, { action: "/search" })();
    await settle();
    assert.deepEqual([asked, s.requests.length, s.address()], [["Discard?"], 0, `${origin}/a`]);
  });
}

// Review finding 1: a submit event a script dispatched loads nothing in a
// browser, so it is not followed in place either.
for (const [driver, setup] of Object.entries(drivers)) {
  test(`${driver}: an untrusted submit event is left alone`, async (t) => {
    const s = await setup(t);
    searchForm(s, { action: "/search" });
    const event = { type: "submit", target: s.doc.querySelector("form"), submitter: null, isTrusted: false, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    bubble(s, event.target, event);
    await settle();
    assert.deepEqual([event.defaultPrevented, s.requests.length], [false, 0]);
  });
}

// Review finding 3: the drivers decide after the handlers of the element
// and of the document, also those registered after the runtime.
for (const [driver, setup] of Object.entries(drivers)) {
  test(`${driver}: a submit cancelled by an element's or the document's handler is left alone`, async (t) => {
    const s = await setup(t);
    const submit = searchForm(s, { action: "/search" });
    const form = s.doc.querySelector("form");
    // Each cancels the next submission only (the fake DOM keeps once
    // listeners).
    let cancels = [];
    const cancel = (where) => (event) => cancels.includes(where) && event.preventDefault();
    form.addEventListener("submit", cancel("form"));
    s.doc.addEventListener("submit", cancel("document"));
    cancels = ["form"];
    assert.equal(submit().defaultPrevented, true);
    cancels = ["document"];
    assert.equal(submit().defaultPrevented, true);
    await settle();
    assert.equal(s.requests.length, 0);
    cancels = [];
    submit();
    await settle();
    assert.equal(s.address(), `${origin}/search?q=a+b`, "uncancelled, it is followed");
  });
}

// data-templstack-noscroll on a GET form: the destination keeps the
// position.
test("history: a GET form with data-templstack-noscroll keeps the scroll position", async (t) => {
  const s = await setupHistory(t);
  s.window.scrollTo(0, 600);
  await settle();
  searchForm({ ...s, address: () => s.window.location.href }, { action: "/search", "data-templstack-noscroll": "" })();
  await settle();
  assert.deepEqual([s.window.location.href, s.window.scrolls.at(-1)], [`${origin}/search?q=a+b`, [0, 600]]);
});

test("api: a GET form with data-templstack-noscroll is shown without the browser's scroll", async (t) => {
  const s = await setupApi(t);
  const scrolled = [];
  const go = s.window.go;
  s.window.go = async (...args) => {
    const result = await go(...args);
    scrolled.push(result.scrolls);
    return result;
  };
  searchForm(s, { action: "/search", "data-templstack-noscroll": "" })();
  await settle();
  assert.deepEqual([s.window.location.href, scrolled], [`${origin}/search?q=a+b`, [[]]]);
});
