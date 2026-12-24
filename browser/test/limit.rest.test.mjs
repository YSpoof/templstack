// The rules of "every request the runtime sends ends" that the other limit
// tests leave without a case (docs/timelimits.md): start-up's code module, a
// shard's busy mark, the hold and the swap, a ride under a carrier's limit,
// on.Failure, a form without an answer limit and its files.
//
// | rule                                                   | what is pinned                                |
// |--------------------------------------------------------|-----------------------------------------------|
// | a start-up code module past 30 s                       | fails as a failed one: probe, reload once     |
// | a shard's timeout                                      | busy marks end, Failed(), one error, status 0 |
// | an answer read whole at 29 s, held past 30 s           | swapped in, no timeout                        |
// | a ride under a call or a submission that times out     | released: no event, no timer, nothing resent  |
// | on.Failure                                             | Status 0, Reason timeout, as for network      |
// | a form with ui.NoLimit and files                       | 60 s stall still; no answer timer after       |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { boot } from "../runtime.js";
import { timeLimit } from "../policy.js";
import { codeLimit } from "../code.js";
import { busyAttribute } from "../busy.js";
import { bindForm, form } from "../form.js";
import { directLimits } from "../formDirect.js";
import { createOwner } from "../reactive.js";
import { resourceCache } from "../resource.js";
import { runtimeUrl } from "../ownScript.js";
import { captureErrors, reactive, releaseEach, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, testToken, withToken, withWindow } from "./fakeDom.mjs";
import { realEvents, trigger } from "./frameworkEventsFake.mjs";
import { flush, shard } from "./liveFake.mjs";
import { withTransitions } from "./transitionFake.mjs";
import { FakeFormData, SubmitEvent, json } from "./formFake.mjs";
import { timers } from "./limitFake.mjs";

releaseEach();

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

// 1. Start-up ---------------------------------------------------------------

const codeModule = `code-${"c".repeat(24)}.js`;
const buildProbe = `code-${"0".repeat(24)}.js`;

// startPage is a document whose start-up names a code module, with a window
// that counts its reloads.
const startPage = () => {
  const storage = new Map();
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b1" })),
        h("body", {}, comment('ts$ a.0 [[0,"t","x"]]'), "x", comment("/ts$"), comment(`ts= {"m":["${codeModule}"]}`)),
      ),
    ),
  );
  const view = { reloads: 0, location: { href: "https://site.test/" }, sessionStorage: { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)) } };
  view.location.reload = () => view.reloads++;
  doc.defaultView = view;
  return doc;
};

// hanging serves every module but the code module, whose import never settles.
const hanging = async (name) => {
  if (name === codeModule) return Promise.withResolvers().promise;
  if (name === "exprs.js") return { default: { a: [[(s) => s.get(), ["st"]]] } };
  if (name === "pages.js") return { default: [] };
  return { install: () => {}, register: () => {} };
};

const answered = (status, build) => () => new Response(null, { status, headers: { "X-Templstack-Page": build } });

// probed mocks fetch for the probes of a failed start-up module: the build
// probe gets build(), the module's address module(); it returns the names asked.
const probed = (t, build, module) => {
  const asked = [];
  t.mock.method(globalThis, "fetch", async (url) => {
    const name = String(url).split("/").pop();
    asked.push(name);
    return (name === buildProbe ? build : module)();
  });
  return asked;
};

test("a start-up code module past its 30 s fails as a failed one: probed once, the page reloads once", async (t) => {
  const clockOf = timers(t);
  captureErrors(t);
  const offline = () => {
    throw new TypeError("network");
  };
  const asked = probed(t, offline);
  const doc = startPage();
  boot(doc, hanging);
  await flush();
  assert.equal(clockOf.live(codeLimit), 1, "one timer for the module's wait");
  await tick(codeLimit - 1);
  assert.deepEqual([doc.defaultView.reloads, asked], [0, []], "nothing before the limit");
  await tick(1);
  assert.deepEqual([doc.defaultView.reloads, asked], [1, [buildProbe]], "as a module that failed to load: the build probe, no answer, a reload");
  await tick(10 * 60_000);
  assert.deepEqual([doc.defaultView.reloads, asked, clockOf.all()], [1, [buildProbe], 0], "once, and no timer left");
});

test("a start-up code module past its 30 s that the server refuses leaves the page unbound with the timeout as its cause", async (t) => {
  const clockOf = timers(t);
  captureErrors(t);
  const asked = probed(t, answered(404, "b1"), answered(403, "b1"));
  const doc = startPage();
  const result = boot(doc, hanging).then(
    (owner) => ({ owner }),
    (error) => ({ error }),
  );
  await flush();
  await tick(codeLimit);
  const { error } = await result;
  assert.match(String(error), new RegExp(`${codeModule}.*refused`));
  assert.equal(error.cause.short, "timeout");
  assert.deepEqual([doc.defaultView.reloads, asked, clockOf.all()], [0, [buildProbe, codeModule], 0]);
});

// 2, 3, 5. A shard's request ----------------------------------------------------

const table = {
  a: [
    [(s) => `${s.pending()}|${s.failed()}`, "h"], // a.0: the shard's state
  ],
  c: [
    [() => (f) => { seen.push(f); }, ""], // c.0: on.Failure
    [(p) => async () => { await p.call(); }, "p"], // c.1: a click calls p
  ],
};
const seen = [];

// shardPage binds the shard "stats" with words, inside an html element whose
// busy mark busy() reads, the text of its state, and the document's
// templstack:error events.
const shardPage = (t, words, { around = {}, transitions = null, content = [], payload = [] } = {}) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const state = h("span", {}, ...reactive("a.0", ["stats"], "false|"));
  const html = h("html", {}, h("body", {}, state, ...content, h("section", around, ...shard("stats", "1", words, payload, h("p", {}, "old")))));
  const doc = realEvents(makeDocument(html));
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const calls = transitions === null ? [] : withTransitions(doc, transitions);
  withWindow(doc);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail));
  const owner = start(doc, table, { fetch });
  return { doc, errors, requests, owner, events, state, calls, change: () => owner.signals.get("0").set("b"), busy: () => html.hasAttribute(busyAttribute), shown: () => doc.querySelector("p").textContent };
};

const timedOut = { kind: "shard", name: "stats", status: 0, reason: "timeout" };

test("a shard's timeout ends the busy marks, reads timeout, and reports one shard event of status 0", async (t) => {
  const clockOf = timers(t);
  const p = shardPage(t, [], { payload: [[0, "t", "a"]] });
  p.change(); // a request of its own, which the page's busy mark counts (a load's is not)
  await flush();
  await tick(1000);
  assert.deepEqual([p.state.textContent, p.busy(), p.requests.length], ["true|", true, 1], "pending, and the page's busy mark shows");
  await tick(timeLimit - 1000 - 1);
  assert.deepEqual([p.state.textContent, p.busy(), p.events], ["true|", true, []]);
  await tick(1);
  assert.deepEqual([p.state.textContent, p.busy(), p.events], ["false|timeout", false, [timedOut]]);
  assert.equal(clockOf.all(), 0, "no timer left, the busy mark's included");
  await tick(10 * timeLimit);
  assert.deepEqual([p.requests.length, p.events.length, p.state.textContent], [1, 1, "false|timeout"]);
});

test("an answer read whole at 29 s whose hold lasts past 30 s is swapped in, with no timeout", async (t) => {
  const clockOf = timers(t);
  const p = shardPage(t, ["defer"]);
  const gate = Promise.withResolvers();
  p.doc.addEventListener("templstack:beforeshard", (e) => e.detail.hold(gate.promise));
  await flush();
  await tick(29_000);
  p.requests[0].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(clockOf.live(timeLimit), 0, "read whole: the limit's timer is cleared");
  await tick(2000);
  assert.deepEqual([p.shown(), p.state.textContent, p.events], ["old", "true|", []], "30 s passed, still held");
  await tick(2000);
  gate.resolve();
  await flush();
  assert.deepEqual([p.shown(), p.state.textContent, p.events, p.errors], ["new", "false|", [], []]);
  await tick(10 * timeLimit);
  assert.deepEqual([p.events, p.state.textContent], [[], "false|"]);
});

test("an answer read whole at 29 s whose view transition lasts past 30 s is swapped in, with no timeout", async (t) => {
  timers(t);
  const p = shardPage(t, ["defer"], { around: { "data-templstack-transition": "" }, transitions: { hold: true } });
  await flush();
  await tick(29_800);
  p.requests[0].respond(200, "text/html", "<p>new</p>");
  await flush();
  await tick(300);
  assert.deepEqual([p.shown(), p.state.textContent, p.events], ["old", "true|", []], "the swap waits for the browser's frame, past 30 s");
  p.calls.at(-1).release();
  await flush();
  assert.deepEqual([p.shown(), p.state.textContent, p.events, p.errors], ["new", "false|", [], []]);
});

test("on.Failure gets a shard's and a procedure's timeout as it gets a network failure: Status 0, Reason timeout", async (t) => {
  timers(t);
  const button = h("button", on("click", "c.1", ["posts.remove"]));
  const p = shardPage(t, ["defer", "limit=1000"], { content: [h("ol", trigger("failure", "c.0")), button] });
  await flush();
  await tick(1000);
  assert.deepEqual(seen, [{ Kind: "shard", Name: "stats", Status: 0n, Reason: "timeout" }]);
  button.dispatch("click");
  await flush();
  await tick(timeLimit);
  assert.deepEqual(seen.slice(1), [{ Kind: "procedure", Name: "posts.remove", Status: 0n, Reason: "timeout" }]);
  assert.equal(p.events.length, 2);
  await tick(10 * timeLimit);
  assert.equal(seen.length, 2, "each once");
});

// 4. A ride under a carrier with a limit ---------------------------------------

const rideTable = {
  a: [
    [(add) => async () => { await add.call(); }, "p"], // a.0
    [(s) => `${s.pending()}|${s.failed()}`, "h"], // a.1
  ],
};
const carrierLimit = 5000;

// A shard's ride has no timer of its own: when its carrier times out it is
// released, as when the carrier fails, and its instance ends as it was.
test("a ride under a call that times out ends released: no event of its own, no timer, nothing sent again", async (t) => {
  const clockOf = timers(t);
  const errors = captureErrors(t);
  const entry = ["todos.add", "overlap", ["todos.list"], carrierLimit];
  const button = h("button", on("click", "a.0", [entry]));
  const { fetch, requests } = fakeFetch(null);
  const html = h("html", {}, h("body", {}, button, h("span", {}, ...reactive("a.1", ["todos.list"], "false|")), ...shard("todos.list", "1", [], [], h("p", {}, "old"))));
  const doc = realEvents(makeDocument(html));
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(`${e.detail.kind} ${e.detail.status} ${e.detail.reason}`));
  const owner = start(doc, rideTable, { fetch });
  const state = () => doc.querySelector("span").textContent;
  button.dispatch("click");
  await flush();
  assert.equal(requests.length, 1, "one request: the call carries the ride");
  assert.deepEqual([state(), clockOf.live(carrierLimit), clockOf.live(timeLimit)], ["true|", 1, 0], "the call's timer only");
  await tick(carrierLimit - 1);
  assert.deepEqual(events, []);
  await tick(1);
  assert.deepEqual(events, ["procedure 0 timeout"], "the carrier's report alone");
  assert.deepEqual([state(), html.hasAttribute(busyAttribute), clockOf.all()], ["false|", false, 0], "the ride ends idle with no failure; busy marks end");
  await tick(10 * timeLimit);
  assert.deepEqual([requests.length, events.length, errors.length], [1, 1, 1], "nothing sent again; only the handler's failure is told");
  owner.dispose();
});

test("a ride under a submission that times out ends released: no event of its own, no timer, nothing sent again", async (t) => {
  const clockOf = timers(t);
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const marker = JSON.stringify(["items.add", 0, "", [], [], ["items.list"], [], carrierLimit]);
  const el = h("form", { method: "post", action: "/?_form=items.add", "data-ts-form": marker }, h("input", { name: "Name", value: "milk" }));
  const html = h("html", {}, h("body", {}, el, h("span", {}, ...reactive("a.1", ["items.list"], "false|")), ...shard("items.list", "1", [], [], h("p", {}, "old"))));
  const doc = realEvents(makeDocument(html));
  withWindow(doc, "http://localhost/items");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    requests.push({ url: String(url), init });
    return promise;
  };
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(`${e.detail.kind} ${e.detail.status} ${e.detail.reason}`));
  const owner = start(doc, rideTable, { fetch });
  el.dispatchEvent(new SubmitEvent(null));
  await flush();
  assert.equal(requests.length, 1);
  assert.ok(new URLSearchParams(requests[0].init.body).has("_shards"), "the submission carries the ride");
  assert.deepEqual([doc.querySelector("span").textContent, clockOf.live(carrierLimit), clockOf.live(timeLimit)], ["true|", 1, 0], "the submission's timer only");
  await tick(carrierLimit);
  assert.deepEqual(events, ["form 0 timeout"], "the carrier's report alone");
  assert.deepEqual([doc.querySelector("span").textContent, html.hasAttribute(busyAttribute), clockOf.all()], ["false|", false, 0]);
  await tick(10 * timeLimit);
  assert.deepEqual([requests.length, events.length], [1, 1], "nothing sent again");
  owner.dispose();
});

// 6. A form with ui.NoLimit and files -----------------------------------------

const noLimitMarker = '["upload",8388608,"",[],[],[],[],0]';

// formPage binds the form of marker; its requests wait and reject when
// aborted, and templstack:error is recorded.
const formPage = (t, marker) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const el = h("form", { method: "post", "data-ts-form": marker }, h("input", { name: "Title", value: "Holiday" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/add");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    requests.push({ init, respond: (status, headers = {}, body = null) => resolve(new Response(body, { status, headers })) });
    return promise;
  };
  const owner = createOwner(new Map());
  t.after(() => owner.dispose());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const handle = form([JSON.parse(marker)[0], {}], ctx);
  bindForm(el, marker, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const submit = async () => {
    el.dispatchEvent(new SubmitEvent());
    await flush();
  };
  return { handle, requests, failures, submit, state: () => [handle.pending(), handle.failed()] };
};

const uploadTimedOut = { kind: "form", name: "upload", status: 0, reason: "timeout" };

test("files under ui.NoLimit: 60 s without upload progress still fails the submission", async (t) => {
  timers(t);
  const p = formPage(t, noLimitMarker);
  await p.submit();
  const { init } = p.requests[0];
  await tick(directLimits.stallMs - 10_000);
  init.onProgress(10, 100);
  await tick(directLimits.stallMs - 1);
  assert.deepEqual([p.state(), p.failures], [[true, ""], []], "progress restarted the 60 s");
  await tick(1);
  assert.deepEqual([p.state(), p.failures, init.signal.aborted], [[false, "timeout"], [uploadTimedOut], true]);
});

test("files under ui.NoLimit: once the body is sent no answer timer runs", async (t) => {
  const clockOf = timers(t);
  const p = formPage(t, noLimitMarker);
  await p.submit();
  const { init } = p.requests[0];
  await tick(1000);
  init.onProgress(100, 100);
  init.onSent();
  assert.equal(clockOf.all(), 0, "no timer after the body is sent");
  await tick(10 * 60_000);
  assert.deepEqual([p.state(), p.failures, init.signal.aborted], [[true, ""], [], false], "10 minutes: nothing");
  p.requests[0].respond(204, { "X-Templstack-Stay": "1" });
  await flush();
  assert.deepEqual([p.state(), p.failures], [[false, ""], []], "the answer, whenever it comes, is read");
});

test("files under ui.NoLimit: a body that never reports progress is bounded by the 60 s from its start", async (t) => {
  timers(t);
  const p = formPage(t, noLimitMarker);
  await p.submit();
  await tick(directLimits.stallMs - 1);
  assert.deepEqual([p.state(), p.failures], [[true, ""], []]);
  await tick(1);
  assert.deepEqual([p.state(), p.failures], [[false, "timeout"], [uploadTimedOut]]);
});
