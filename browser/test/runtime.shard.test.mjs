import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { serverUrl } from "../procedure.js";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { withTimers } from "./liveFake.mjs";
import { outlast } from "./rereadFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const shard = (name, instance, payload, ...content) => [
  comment(`ts# ${name} ${instance} ${JSON.stringify(payload)}`),
  ...content,
  comment("/ts#"),
];

const html = (text) => [200, "text/html; charset=utf-8", text];

// calls counts how often each expression of the table ran.
const calls = { results: 0, local: 0 };
const table = {
  c: [
    [(query) => query.get(), "s"],
    [(r) => (calls.results++, r), "t"],
    [(n) => (calls.local++, n.get()), "s"],
    [(n) => () => { n.set($.add(n.get(), 1n)); }, "s"],
    [(n) => $.mul(n.get(), 2n), "s"], // c.4
    [(n) => $.mul(n.get(), 10n), "s"], // c.5
  ],
};

// results builds the content the server renders for a query: a list item
// showing it, and a local counter with the identity "1:0" and value count.
const results = (text, count = "0") => [
  h("li", { class: "result" }, reactive("c.1", [text], text)),
  h("button", { ...on("click", "c.3", [["1:0", "i", count]]) }),
  h("span", { class: "local" }, reactive("c.2", [["1:0", "i", count]], count)),
];

// searchPage is the page of the scenario "Search as you type": the shard
// "search" gets the signal query and the scalar 10.
const searchPage = (options = {}) => {
  const { fetch, requests } = fakeFetch(options.answer, options);
  const doc = makeDocument(
    h("p", {}, reactive("c.0", [[0, "t", ""]], "")),
    shard("search", "1", [[0, "t", ""], "10"], results("none")),
    h("footer", {}, "end"),
  );
  for (const text of ["go", "g", "gop", "golang", "x"]) {
    doc.fragments.set(`<li>${text}</li>`, () => results(text));
    doc.fragments.set(`<li>${text}</li>3`, () => results(text, "3"));
  }
  const owner = start(doc, table, { fetch });
  const query = owner.signals.get("0");
  const shown = () => doc.childNodes.filter((n) => n.nodeType === 1 && n.getAttribute("class") === "result").map((n) => n.textContent);
  return { doc, owner, query, requests, shown };
};

test("the first render sends nothing", async () => {
  const { requests, shown } = searchPage();
  await settle();
  assert.equal(requests.length, 0);
  assert.deepEqual(shown(), ["none"]);
});

// Scenarios "Search as you type" and "Scalar argument kept".
test("a signal change renders the shard again", async () => {
  const { requests, query, shown, doc } = searchPage({ answer: (r) => html(`<li>${r.body.args[0][2]}</li>`) });
  query.set("go");
  await settle();
  assert.equal(requests.length, 1);
  const [{ url, init, body }] = requests;
  assert.equal(url, serverUrl("/_templstack/shard/search"));
  assert.equal(init.method, "POST");
  assert.deepEqual(init.headers, { "Content-Type": "application/json", "X-Templstack-Request": "1" });
  assert.equal(init.credentials, "same-origin");
  assert.equal(init.redirect, "error");
  assert.deepEqual(body, { instance: "1", args: [[0, "t", "go"], "10"], signals: { "1:0": ["i", "0"] } });
  assert.deepEqual(shown(), ["go"]);
  assert.equal(doc.childNodes.at(-1).textContent, "end", "nodes after the shard stay");

  query.set("x");
  await settle();
  assert.deepEqual(requests[1].body.args, [[0, "t", "x"], "10"]);
  assert.deepEqual(shown(), ["x"]);
});

test("changes made together cause one request", async () => {
  const { requests, query, owner } = searchPage();
  query.set("g");
  query.set("go");
  owner.signals.get('"1:0"').set(2n); // not an argument: no request of its own
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body.args[0], [0, "t", "go"]);
  assert.deepEqual(requests[0].body.signals, { "1:0": ["i", "2"] });
});

// Scenario "Fast typing".
test("the latest request wins", async () => {
  const { requests, query, shown } = searchPage();
  for (const text of ["g", "go", "gop"]) {
    query.set(text);
    await settle();
  }
  assert.equal(requests.length, 3);
  assert.deepEqual(
    requests.map((r) => r.aborted),
    [true, true, false],
  );
  requests[2].respond(...html("<li>gop</li>"));
  await settle();
  assert.deepEqual(shown(), ["gop"]);
});

test("a response to a superseded request is ignored", async () => {
  const { requests, query, shown } = searchPage({ ignoreAbort: true });
  query.set("g");
  await settle();
  query.set("go");
  await settle();
  requests[1].respond(...html("<li>go</li>"));
  await settle();
  requests[0].respond(...html("<li>g</li>"));
  await settle();
  assert.deepEqual(shown(), ["go"]);
});

// Scenario "Local state survives".
test("signals inside the shard keep their values", async () => {
  const { requests, query, owner, doc } = searchPage();
  const local = () => doc.childNodes.find((n) => n.nodeType === 1 && n.getAttribute("class") === "local").textContent;
  for (let i = 0; i < 3; i++) doc.childNodes.find((n) => n.localName === "button").dispatch("click");
  await settle();
  assert.equal(local(), "3");
  query.set("go");
  await settle();
  assert.deepEqual(requests[0].body.signals, { "1:0": ["i", "3"] });
  // The server started "1:0" at the value sent.
  requests[0].respond(...html("<li>go</li>3"));
  await settle();
  assert.equal(local(), "3");
  assert.equal(owner.signals.get('"1:0"').get(), 3n);
  doc.childNodes.find((n) => n.localName === "button").dispatch("click");
  await settle();
  assert.equal(local(), "4", "the new content's handler uses the same signal");
});

test("signals of the instance's scope and of shards nested in it are sent", async () => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(
    reactive("c.0", [["10:0", "t", "other scope"]], "other scope"),
    reactive("c.0", [["1.1:0", "t", "nested scope"]], "nested scope"),
    reactive("c.0", [["1:2", "t", "mine"]], "mine"),
    shard("A1.b-c_d", "1", [[0, "b", false], true]),
  );
  const { signals } = start(doc, table, { fetch });
  signals.get("0").set(true);
  await settle();
  assert.equal(requests[0].url, serverUrl("/_templstack/shard/A1.b-c_d"));
  assert.deepEqual(requests[0].body, { instance: "1", args: [[0, "b", true], true], signals: { "1.1:0": ["t", "nested scope"], "1:2": ["t", "mine"] } });
});

// Scenarios "Old content gone" and "Kept button fires once".
test("the old content's bindings stop when the shard is rendered again", async () => {
  const { query, owner, doc, requests } = searchPage({ answer: () => html("<li>go</li>") });
  const oldButton = doc.childNodes.find((n) => n.localName === "button");
  query.set("go");
  await settle();
  assert.equal(requests.length, 1);
  const before = calls.local;
  assert.equal(doc.childNodes.find((n) => n.localName === "button"), oldButton, "the button is kept");
  oldButton.dispatch("click");
  assert.equal(owner.signals.get('"1:0"').get(), 1n, "the new handler fired once, the old one not");
  owner.signals.get('"1:0"').set(7n);
  await settle();
  assert.equal(calls.local, before + 1, "only the new content's expression ran");
});

// Scenario "Server error", browser side.
test("a failed render keeps the content and the next change tries again", async (t) => {
  withTimers(t);
  const errors = captureErrors(t);
  const answers = [
    [500, "text/plain", "500 internal server error"],
    [200, "application/json", "[]"],
    null, // network failure, also of each retry
    html("<li>go</li>"),
  ];
  let step = 0;
  const { query, requests, shown } = searchPage({
    answer: (request) => {
      const answer = answers[step];
      if (answer === null) request.fail(new TypeError("Failed to fetch"));
      return answer;
    },
  });
  for (const [i, text] of ["g", "go", "gop"].entries()) {
    step = i;
    query.set(text);
    await settle();
    assert.deepEqual(shown(), ["none"]);
  }
  await outlast();
  step = 3;
  assert.deepEqual(
    errors.map(([message, error]) => [message, error.message]),
    [
      ["templstack: shard search failed", "status 500"],
      ["templstack: shard search failed", "status 200 without HTML"],
      ["templstack: shard search failed", "Failed to fetch"],
    ],
  );
  query.set("go");
  await settle();
  assert.equal(requests.length, 9, "three, five retries, one");
  assert.deepEqual(shown(), ["go"]);
});

test("disposing the page disposes its shards", async () => {
  const { query, owner, requests } = searchPage();
  query.set("g");
  await settle();
  owner.dispose();
  assert.equal(requests[0].aborted, true, "the request under way is aborted");
  query.set("go");
  await settle();
  assert.equal(requests.length, 1);
});

test("a nested shard belongs to the content of the outer one", async () => {
  const { fetch, requests } = fakeFetch((r) => html(r.url.endsWith("outer") ? "outer" : "inner"));
  const inner = () => shard("inner", "1.1", [[1, "t", "a"]], h("i", {}, "inner content"));
  const doc = makeDocument(shard("outer", "1", [[0, "t", "a"]], inner(), h("b", {}, "outer content")));
  doc.fragments.set("outer", () => [inner(), h("b", {}, "new outer")]);
  doc.fragments.set("inner", () => [h("i", {}, "new inner")]);
  const { signals } = start(doc, table, { fetch });
  signals.get("1").set("b");
  await settle();
  assert.equal(doc.textContent, "new innerouter content");
  signals.get("0").set("b");
  await settle();
  assert.equal(doc.textContent, "inner contentnew outer");
  // The inner shard of the old content is gone: one request from the new one.
  signals.get("1").set("c");
  await settle();
  assert.deepEqual(
    requests.map((r) => r.url),
    [serverUrl("/_templstack/shard/inner"), serverUrl("/_templstack/shard/outer"), serverUrl("/_templstack/shard/inner")],
  );
});

test("options.document parses the new content", async () => {
  const { fetch } = fakeFetch(() => html("<li>go</li>"));
  const other = makeDocument();
  other.fragments.set("<li>go</li>", () => [h("li", {}, "from options")]);
  const doc = makeDocument(shard("search", "1", [[0, "t", ""]]));
  const { signals } = start(doc, table, { fetch, document: other });
  signals.get("0").set("go");
  await settle();
  assert.equal(doc.textContent, "from options");
});

test("malformed shards are reported and their content is bound as usual", async (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(
    comment("ts# search"), // no instance
    comment("ts#  1 []"), // no name
    comment("ts# search 1 [[0,"), // bad JSON
    comment("ts# search 1 {}"), // not an array
    comment("ts# search 1 [1]"), // a number is not an argument
    comment("ts# search 1 [[0,\"x\",\"1\"]]"), // bad signal
    reactive("c.0", [[0, "t", "a"]], "a"),
    comment("/ts#"),
    comment("ts# open 1 []"), // no end comment
  );
  const { signals } = start(doc, table, {});
  assert.deepEqual(
    errors.map(([message]) => message),
    [
      "templstack: shard search skipped",
      "templstack: shard  skipped",
      "templstack: shard search skipped",
      "templstack: shard search skipped",
      "templstack: shard search skipped",
      "templstack: shard search skipped",
      "templstack: shard open skipped",
    ],
  );
  signals.get("0").set("b");
  await settle();
  assert.match(doc.textContent, /^b/);
});

test("a redirected shard response is a failure and the content stays", async (t) => {
  withTimers(t);
  const errors = captureErrors(t);
  // fetch with redirect: "error" rejects when the server redirects, as
  // without an answer: it is sent again until its retries are used up.
  const { query, shown } = searchPage({
    answer: (request) => {
      if (request.init.redirect === "error") request.fail(new TypeError("Failed to fetch: redirect"));
      else return html("<li>go</li>");
    },
  });
  query.set("go");
  await settle();
  await outlast();
  assert.deepEqual(shown(), ["none"]);
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: shard search failed");
});

// clicks raises the local counter "1:0" of the search page n times.
const clicks = (doc, n) => {
  for (let i = 0; i < n; i++) doc.childNodes.find((node) => node.localName === "button").dispatch("click");
};
const localText = (doc) => doc.childNodes.find((n) => n.nodeType === 1 && n.getAttribute("class") === "local").textContent;

test("the server's declaration wins for the scope's signals the browser did not change meanwhile", async () => {
  const { requests, query, owner, doc } = searchPage();
  clicks(doc, 3);
  await settle();
  query.set("go");
  await settle();
  assert.deepEqual(requests[0].body.signals, { "1:0": ["i", "3"] });
  requests[0].respond(...html("<li>go</li>")); // the server reset the counter to 0
  await settle();
  assert.equal(owner.signals.get('"1:0"').get(), 0n);
  assert.equal(localText(doc), "0");
});

test("the browser's value wins for a signal changed while the request was under way", async () => {
  const { requests, query, owner, doc } = searchPage();
  clicks(doc, 3);
  await settle();
  query.set("go");
  await settle();
  clicks(doc, 1); // 4 now; the request carried 3
  await settle();
  requests[0].respond(...html("<li>go</li>"));
  await settle();
  assert.equal(owner.signals.get('"1:0"').get(), 4n);
  assert.equal(localText(doc), "4", "the new content shows the browser's value");
});

test("a computed of the scope is defined anew; identities outside keep their first declaration", async () => {
  const { fetch } = fakeFetch(() => html("again"));
  const doc = makeDocument(
    shard("calc", "1", [[0, "t", "a"]], reactive("c.0", [["1:9", "=", "c.4", [["1:0", "i", "2"]]]], "4")),
    h("p", {}, reactive("c.0", [[0, "t", "a"]], "a")),
  );
  doc.fragments.set("again", () => [
    reactive("c.0", [["1:9", "=", "c.5", [["1:0", "i", "2"]]]], "20"),
    reactive("c.0", [[0, "t", "server"]], "server"), // outside the scope
    reactive("c.0", [["1:0", "i", "7"]], "7"), // a second declaration in one render counts no more
  ]);
  const { signals } = start(doc, table, { fetch });
  const old = signals.get('"1:9"');
  signals.get("0").set("b");
  await settle();
  const renewed = signals.get('"1:9"');
  assert.notEqual(renewed, old);
  assert.equal(renewed.get(), 20n);
  assert.equal(signals.get("0").get(), "b");
  assert.equal(signals.get('"1:0"').get(), 2n);
  signals.get('"1:0"').set(3n);
  await settle();
  assert.ok(doc.textContent.startsWith("30"), doc.textContent);
});
