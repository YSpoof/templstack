// The action of a form in a render the browser makes is the server's
// (browser/testdata/formaction.json; the Go side:
// internal/render/formaction_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { formAction } from "../formAction.js";
import { fixedAction, isFixedAction, isMarker, withForm } from "../formMarker.js";
import { bindForm } from "../form.js";
import { timeLimit } from "../policy.js";
import { createOwner } from "../reactive.js";
import { resourceCache } from "../resource.js";
import { takeTable } from "../signalTable.js";
import { settle } from "./taskEnd.mjs";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent } from "./formFake.mjs";
import { timers } from "./limitFake.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/formaction.json", import.meta.url), "utf8"));
const cases = table.cases.map((c) => {
  const filled = (s) => s.replaceAll("{fill}", "a".repeat(c.fill ?? 0));
  return { ...c, target: filled(c.target), action: filled(c.action) };
});

/** split returns the location parts of a request target, as the server cuts it. */
const split = (target) => {
  const [address] = target.split("#", 1);
  const at = address.indexOf("?");
  return at < 0 ? { pathname: address, search: "" } : { pathname: address.slice(0, at), search: address.slice(at) };
};

test("the action is the server's for each case of formaction.json", () => {
  assert.ok(cases.length >= 30);
  for (const c of cases) {
    assert.equal(formAction(split(c.target), c.name, c.key), c.action, JSON.stringify(c));
  }
});

test("each target that is not raw is what a browser's location holds", () => {
  for (const c of cases.filter((c) => !c.raw)) {
    const u = new URL(`http://example.test${c.target}`);
    assert.equal(u.pathname + u.search + u.hash, c.target, c.target);
    assert.equal(formAction(u, c.name, c.key), c.action, c.target);
  }
});

test("an empty search is no query", () => {
  assert.equal(formAction({ pathname: "/p", search: "?" }, "f", ""), "/p?_form=f");
});

// A long address is the visitor's (a link someone wrote): the server writes
// a short action for it, and so must the browser. Spreading the bytes of a
// pair's key or of the path as arguments overflows the stack from some
// hundred thousand on (65536 in one engine), which stopped the render.
test("a long path or query pair gives the action, as on the server", () => {
  const long = "a".repeat(600000);
  assert.equal(formAction({ pathname: "/p", search: `?${long}` }, "f", ""), "?_long=1&_form=f");
  assert.equal(formAction({ pathname: "/p", search: `?${long}=1&_form=x` }, "f", ""), "?_long=1&_form=f");
  assert.equal(formAction({ pathname: "/p", search: `?x=1&_form=${long}` }, "f", ""), "/p?x=1&_form=f");
  assert.equal(formAction({ pathname: `/${long}`, search: "" }, "f", ""), "?_long=1&_form=f");
  assert.equal(formAction({ pathname: `/_templstack/${long}`, search: "" }, "f", ""), "?_form=f");
});

// _long makes the server answer 414: a submission in place never takes it
// from the page's address, where a link can write it.
test("a submission in place goes to the document's URL without _long", () => {
  const at = (search) => new URL(`http://example.test/p${search}#top`);
  assert.equal(withForm(at("?_long=1&x=1&%5Flong=2"), "f", ""), "http://example.test/p?x=1&_form=f");
  const long = `q=${"a".repeat(5000)}`;
  assert.equal(withForm(at(`?${long}`), "f", "k"), `http://example.test/p?${long}&_form=f&_key=k`);
});

// A form declared with ui.Action posts to its action on every page: the
// action as declared with _form and _key, the server's FixedFormAction.
test("a fixed action is the server's for each fixed case of formaction.json", () => {
  const fixed = cases.filter((c) => c.fixed);
  assert.ok(fixed.length >= 4);
  for (const c of fixed) assert.equal(fixedAction(c.target, c.name, c.key), c.action, JSON.stringify(c));
});

// Security: a marker's action is a path of the page's origin, never
// another's, whatever a forged marker says; the time limit before it may
// be null, the default, in a marker of nine or ten members only; 0 is none
// and a negative number is refused, as for a limit alone.
test("a marker of nine members carries a same-origin action", () => {
  const head = ["f", 0, "", [], [], [], []];
  for (const action of ["/", "/?save", "/a/b?x=1&y", "/caf%C3%A9/"]) {
    assert.ok(isFixedAction(action), action);
    for (const limit of [null, 0, 300]) assert.ok(isMarker([...head, limit, action]), `${limit} ${action}`);
    for (const limit of [-1, -2, 1.5, 2 ** 31, "300", undefined]) assert.ok(!isMarker([...head, limit, action]), `${limit} ${action}`);
  }
  for (const action of ["", "save", "//evil.test/", "/\\evil.test/", "https://evil.test/", "/a#b", "/a b", "/a\tb", "/é", 1, null, `/${"a".repeat(4096)}`]) {
    assert.ok(!isFixedAction(action), JSON.stringify(action));
    assert.ok(!isMarker([...head, 0, action]), JSON.stringify(action));
  }
  assert.ok(!isMarker([...head, null]), "null is the default before an action only");
  assert.ok(isMarker([...head, 0]), "0 is none");
  // A tenth member is the hooks' limit of a direct form: the action
  // before it is checked as in nine, and an eleventh is refused.
  assert.ok(isMarker([...head, null, "/", 1]));
  assert.ok(isMarker([...head, null, null, 1]), "no action before a hook limit");
  for (const action of ["//evil.test/", "https://evil.test/", "save", ""]) assert.ok(!isMarker([...head, null, action, 1]), JSON.stringify(action));
  for (const limit of [-1, 1.5, 2 ** 31, "1", null, undefined]) assert.ok(!isMarker([...head, null, "/", limit]), String(limit));
  assert.ok(!isMarker([...head, null, "/", 1, 1]));
});

/**
 * submitted binds a form of marker on a page whose table carries
 * descriptor (none for null), submits it in place, and returns the URLs it
 * posted to and whether the binding was skipped. answer, when given, is
 * the fetch (url, init) that answers; the detail of each templstack:error
 * the page gets is pushed to errors.
 */
const submitted = async (t, marker, descriptor, { answer = null, errors = [] } = {}) => {
  const original = { FormData: globalThis.FormData, error: console.error };
  const skipped = [];
  globalThis.FormData = FakeFormData;
  console.error = (...args) => skipped.push(args.join(" "));
  t.after(() => {
    globalThis.FormData = original.FormData;
    console.error = original.error;
  });
  if (descriptor !== null) {
    const data = JSON.stringify({ d: [descriptor] });
    const [state] = takeTable([makeDocument(h("body", {}, comment(`ts= TOKEN ${data}`)))], "TOKEN");
    assert.equal(state.problem, null);
  }
  const el = h("form", { method: "post", "data-ts-form": marker }, h("input", { name: "A", value: "1" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/items");
  const posted = [];
  const fetch = (url, init) => (posted.push(url), answer === null ? Promise.withResolvers().promise : answer(url, init));
  doc.addEventListener("templstack:error", (e) => errors.push(e.detail));
  const owner = createOwner(new Map());
  t.after(() => owner.dispose());
  bindForm(el, marker, { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch });
  el.dispatchEvent(new SubmitEvent());
  await settle();
  return { posted, skipped: skipped.length > 0 };
};

// Security: the runtime never posts a form where its author did not name.
// A marker whose action is not its form's descriptor's in the page's table
// (an action beside none, none beside one, or another) is skipped as a
// malformed marker is; with equal actions, or without a descriptor (a page
// without a view), the marker decides.
test("a marker's action must be its descriptor's", async (t) => {
  const head = [false, 0, null, null, null, null];
  const marker = (name, action) => JSON.stringify(action === undefined ? [name, 0, "", [], [], [], [], 7] : [name, 0, "", [], [], [], [], null, action]);
  for (const [name, markerAction, descriptor, want] of [
    ["fa.equal", "/", ["fa.equal", ...head, null, "/"], ["http://localhost/?_form=fa.equal"]],
    ["fa.other", "/evil", ["fa.other", ...head, null, "/"], null],
    ["fa.added", "/evil", ["fa.added", ...head, 7], null],
    ["fa.dropped", undefined, ["fa.dropped", ...head, null, "/"], null],
    ["fa.none", "/x", null, ["http://localhost/x?_form=fa.none"]],
  ]) {
    const got = await submitted(t, marker(name, markerAction), descriptor);
    assert.deepEqual(got.posted, want ?? [], name);
    assert.equal(got.skipped, want === null, name);
  }
});

// The time limit before an action: null waits the default, 0 waits for
// ever, MS waits MS. No marker arms a timer of 0 ms, which would fail the
// submission at once.
test("the time limit before an action: null the default, 0 none, MS", async (t) => {
  for (const [limit, wait] of [
    [null, timeLimit],
    [0, null],
    [300, 300],
  ]) {
    await t.test(String(limit), async (t) => {
      const clockOf = timers(t);
      const marker = JSON.stringify([`fl.${limit}`, 0, "", [], [], [], [], limit, "/"]);
      const got = await submitted(t, marker, null);
      assert.deepEqual(got, { posted: [`http://localhost/?_form=fl.${limit}`], skipped: false }, marker);
      assert.equal(clockOf.live(0), 0, `${marker}: a timer of 0 ms`);
      assert.deepEqual([timeLimit, 300].map(clockOf.live), [Number(wait === timeLimit), Number(wait === 300)], marker);
    });
  }
});

// A form with an action posted at a path the tree answers with its slash
// redirect (the action spelt beside the tree's final slash): the runtime
// fetches with redirect "error", so a redirect rejects the fetch and the
// submission fails with "network" and status 0, never following it (docs/forms.md).
test("a submission in place that meets a redirect fails with network", async (t) => {
  const seen = [];
  const errors = [];
  const answer = (url, init) => {
    seen.push(init.redirect);
    return Promise.reject(new TypeError("Failed to fetch")); // what fetch does for redirect "error"
  };
  const marker = JSON.stringify(["fr.slash", 0, "", [], [], [], [], null, "/a/"]);
  const got = await submitted(t, marker, null, { answer, errors });
  assert.deepEqual(got, { posted: ["http://localhost/a/?_form=fr.slash"], skipped: false });
  assert.deepEqual(seen, ["error"]);
  assert.deepEqual(errors, [{ kind: "form", name: "fr.slash", status: 0, reason: "network" }]);
});
