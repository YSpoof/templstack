import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { boot } from "../runtime.js";
import { captureErrors, start } from "./testStart.mjs";
import { readToken, runtimeUrl } from "../bind.js";
import { comment, fakeFetch, h, makeDocument, svg } from "./fakeDom.mjs";

const token = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"; // 26 characters, as the server writes
const other = "ZYXWVUTSRQPONMLKJIHGFEDCBA";

// script is the framework's script element, the one that loaded this
// runtime, announcing a token and, with dev, development mode.
const script = (announced, { dev = false, src = runtimeUrl } = {}) =>
  h("script", { type: "module", src, ...(announced === undefined ? {} : { "data-templstack-token": announced }), ...(dev ? { "data-templstack-dev": "x" } : {}) });

// counter is a page part: a button whose click raises signal 0 and a text
// attribute showing it, both written with the given marker prefix.
const table = { a: [[(n) => () => n.set(n.get() + 1n), "s"], [(n) => n.get(), "s"]] };
const marker = (prefix, kind, name, ref, payload) => ({ [`data-ts-${ref}`]: `${prefix}${kind} ${name} ${JSON.stringify(payload)}` });
const counter = (prefix) =>
  h("button", {
    ...marker(prefix, "e", "click", "a.0", [[0, "i", "0"]]),
    ...marker(prefix, "b", "title", "a.1", [[0, "i", "0"]]),
  });

// run clicks the button twice and returns its title afterwards, or null.
const run = async (button) => {
  button.dispatch("click");
  button.dispatch("click");
  await settle();
  return button.getAttribute("title");
};

// text writes a reactive text in the form with token (or without, for
// prefix ""), showing signal 0.
const text = (prefix, end = prefix === "" ? "/ts$" : `/ts$ ${prefix.trim()}`) => [
  comment(`ts$ ${prefix}a.1 [[0,"i","0"]]`),
  "0",
  comment(end),
];

// ---------------------------------------------------------------------------
// Where the token comes from

test("the token is read from the script element that loaded the runtime", (t) => {
  const errors = captureErrors(t);
  const read = (...scripts) => readToken(makeDocument(h("html", {}, h("head", {}, ...scripts))));
  assert.equal(read(script(token)), token);
  assert.equal(read(script(token), script(token)), token, "several that agree");
  assert.equal(read(script(token, { src: `${runtimeUrl}?v=2#x` })), token, "query and fragment do not count");
  assert.equal(read(script(other, { src: "https://elsewhere.test/runtime.js" }), script(token)), token, "another script does not count");
  assert.deepEqual(errors, []);
  assert.equal(read(), null, "no framework script");
  assert.equal(read(script(undefined)), null, "it announces none");
  assert.equal(read(script(other, { src: "https://elsewhere.test/runtime.js" })), null, "an announcement, none on this runtime's script");
  assert.equal(read(script(token), script(other)), null);
  assert.equal(read(script(token), script(undefined)), null);
  assert.equal(read(script("")), null);
  assert.deepEqual(
    errors.map(([message]) => message),
    [
      ...Array(3).fill("templstack: the runtime did not find its own script element; nothing was bound"),
      ...Array(3).fill("templstack: the page announces conflicting tokens; markers are ignored"),
    ],
  );
  for (const [message] of errors) {
    assert.ok(!message.includes(token) && !message.includes(other), "the token stays out of the console");
  }
});

// atSite returns a document at https://site.test/page holding nodes.
const atSite = (...nodes) => {
  const doc = makeDocument(h("html", {}, ...nodes));
  doc.defaultView = { location: { href: "https://site.test/page" } };
  return doc;
};
const siteRuntime = "https://site.test/_templstack/runtime.js";

test("a base element in the body does not hide the runtime's script", async (t) => {
  const errors = captureErrors(t);
  const good = counter(`${token} `);
  const forged = counter("");
  const doc = atSite(
    h("head", {}, h("script", { src: "/_templstack/runtime.js", "data-templstack-token": token })),
    h("body", {}, h("base", { href: "https://cdn.example/" }), good, forged),
  );
  assert.equal(doc.baseURI, "https://cdn.example/", "the base element moved the base");
  const found = readToken(doc, { runtime: siteRuntime });
  assert.equal(found, token, "matched against the document's own URL");
  start(doc, table, { token: found });
  assert.equal(await run(good), "2");
  assert.equal(await run(forged), null);
  assert.deepEqual(errors, []);
});

test("a script matched only through the base counts too", () => {
  const doc = atSite(h("head", {}, h("base", { href: "https://site.test/app/" }), h("script", { src: "../_templstack/runtime.js", "data-templstack-token": token })));
  assert.equal(readToken(doc, { runtime: siteRuntime }), token);
});

test("an announcement but no script of this runtime: nothing binds", async (t) => {
  const errors = captureErrors(t);
  const button = counter("");
  const doc = atSite(h("head", {}, h("script", { src: "/_templstack/runtime.js", "data-templstack-token": token })), h("body", {}, button));
  // The module was redirected: its URL matches no script.
  const found = readToken(doc, { runtime: "https://other.test/runtime.js", dev: true });
  assert.equal(found, null);
  start(doc, table, { token: found });
  assert.equal(await run(button), null);
  assert.deepEqual(
    errors.map(([message]) => message),
    ["templstack: the runtime did not find its own script element; nothing was bound"],
  );
  assert.equal(readToken(doc, { runtime: "https://other.test/runtime.js" }), null, "closed without development mode too");
  assert.equal(errors.length, 1, "once per document");
  const other = atSite(h("head", {}, h("script", { src: "/_templstack/runtime.js", "data-templstack-token": token })));
  assert.equal(readToken(other, { runtime: "https://other.test/runtime.js" }), null);
  assert.equal(errors.length, 2, "also in production, once for each document");
  assert.ok(!errors.flat().join(" ").includes(token), "without the token");
});

test("a document without its own announced token binds nothing, not even the form without token", async (t) => {
  const errors = captureErrors(t);
  const button = counter("");
  const plain = atSite(h("head", {}, h("script", { src: "/_templstack/runtime.js" })), h("body", {}, button, ...text("")));
  const found = readToken(plain, { runtime: siteRuntime });
  assert.equal(found, null);
  start(plain, table, { token: found });
  assert.equal(await run(button), null);
  assert.deepEqual(
    errors.map(([message]) => message),
    ["templstack: the runtime did not find its own script element; nothing was bound"],
  );
  start(makeDocument(counter("")), table, { token: undefined });
  assert.equal(errors.length, 1, "start without a token binds nothing, silently");
});

test("an extra token element in the body is ignored", () => {
  const forged = h("div", { "data-templstack-token": other }, h("script", { "data-templstack-token": other }));
  const doc = makeDocument(h("html", {}, h("head", {}, script(token)), h("body", {}, forged)));
  assert.equal(readToken(doc), token);
});

test("elements named like DOM methods cannot stand in for them", () => {
  const doc = makeDocument(h("html", {}, h("head", {}, script(token))));
  // As <form name="querySelectorAll"> would make document.querySelectorAll.
  doc.querySelectorAll = () => [script(other)];
  Object.defineProperty(doc, "baseURI", { value: "https://elsewhere.test/" });
  const el = doc.documentElement.childNodes[0].childNodes[0];
  el.getAttribute = () => other;
  assert.equal(readToken(doc), token);
});

// ---------------------------------------------------------------------------
// Attribute markers

test("with a token announced, markers carrying it are bound", async () => {
  const button = counter(`${token} `);
  start(makeDocument(button), table, { token });
  assert.equal(await run(button), "2");
});

test("markers without the token or with another are ignored, silently", async (t) => {
  const errors = captureErrors(t);
  for (const prefix of ["", `${other} `, `${token}`, `${token}x `, ` ${token} `, `${token.toLowerCase()} `]) {
    const button = counter(prefix);
    const { signals } = start(makeDocument(button), table, { token });
    assert.equal(await run(button), null, JSON.stringify(prefix.slice(0, 4)));
    assert.equal(signals.size, 0, "nothing was decoded");
  }
  assert.deepEqual(errors, []);
});

test("in development mode a marker without the token is reported once per element", async (t) => {
  const errors = captureErrors(t);
  start(makeDocument(counter(""), counter(`${other} `)), table, { token, dev: true });
  assert.deepEqual(
    errors.map(([message]) => message),
    ["templstack: data-ts-a.0 without the page's token ignored", "templstack: data-ts-a.0 without the page's token ignored"],
  );
  for (const [message] of errors) assert.ok(!message.includes(other));
});

test("without a token announced, markers have the form without token", async (t) => {
  captureErrors(t); // the tokened markers are malformed in this form
  const button = counter("");
  start(makeDocument(button), table, {});
  assert.equal(await run(button), "2");
  const tokened = counter(`${token} `);
  start(makeDocument(tokened), table, {});
  assert.equal(await run(tokened), null, "a token where none is announced is a malformed marker");
});

test("a marker with a token where none is announced is reported without the token", async (t) => {
  const errors = captureErrors(t);
  start(makeDocument(counter(`${token} `)), table, {});
  assert.equal(errors.length, 2);
  for (const args of errors) assert.ok(!args.map((a) => String(a?.message ?? a)).join(" ").includes(token));
});

test("with conflicting tokens no marker counts", async (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(
    h("html", {}, h("head", {}, script(token), script(other)), h("body", {}, counter(`${token} `), counter(`${other} `), counter(""), text(`${token} `))),
  );
  const { signals } = start(doc, table, { token: readToken(doc) });
  for (const button of doc.body.childNodes.filter((n) => n.nodeType === 1)) assert.equal(await run(button), null);
  assert.equal(signals.size, 0);
  assert.equal(errors.length, 1);
});

test("data-ts-model carries the token too", async (t) => {
  const errors = captureErrors(t);
  const good = h("input", { "data-ts-model": `${token} ${JSON.stringify([[0, "t", "a"]])}` });
  const forged = h("input", { "data-ts-model": JSON.stringify([[1, "t", "b"]]) });
  const { signals } = start(makeDocument(good, forged), {}, { token });
  assert.equal(good.value, "a");
  good.typeInto("ab", 2);
  assert.equal(signals.get("0").get(), "ab");
  assert.equal(signals.has("1"), false);
  assert.equal(forged.value, "");
  assert.deepEqual(errors, []);
});

// ---------------------------------------------------------------------------
// Comment markers

test("comment markers carry the token: start and end", async () => {
  const doc = makeDocument(...text(`${token} `), counter(`${token} `));
  start(doc, table, { token });
  await run(doc.childNodes.at(-1));
  assert.equal(doc.textContent, "2");
});

test("forged comments on a page with a token bind nothing and send nothing", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const effects = [];
  const t2 = {
    a: [
      ...table.a,
      [(n) => n.get(), "s"], // a.2: effect compute
      [() => (v) => effects.push(v), ""], // a.3: effect apply
    ],
  };
  const doc = makeDocument(
    comment('ts$ a.1 [[0,"i","0"]]'), // a forged text without the token
    "forged text",
    comment("/ts$"),
    comment('ts! a.2 a.3 [[[0,"i","0"]],[]]'), // a forged effect
    comment(`ts! ${other} a.2 a.3 [[[0,"i","0"]],[]]`), // with another token
    comment('ts# part 1 [[0,"i","0"]]'), // a forged shard over the button
    counter(`${token} `),
    comment("/ts#"),
  );
  start(doc, t2, { token, fetch });
  const button = doc.childNodes.find((n) => n.nodeType === 1);
  assert.equal(await run(button), "2", "the real marker works");
  assert.equal(doc.childNodes[1].data, "forged text");
  assert.deepEqual(effects, []);
  assert.equal(requests.length, 0);
  assert.deepEqual(errors, []);
});

test("a forged end comment cannot move the end of a region", async () => {
  // Data inside a reactive text (the server escapes text, but a sanitizer
  // may keep comments in HTML placed there) ends with a forged /ts$.
  const doc = makeDocument(comment(`ts$ ${token} a.1 [[0,"i","0"]]`), "0", comment("/ts$"), h("p", {}, "data"), comment(`/ts$ ${token}`), counter(`${token} `));
  start(doc, table, { token });
  await run(doc.childNodes.at(-1));
  assert.deepEqual(
    doc.childNodes.map((n) => (n.nodeType === 8 ? `<!--${n.data}-->` : n.textContent)),
    [`<!--ts$ ${token} a.1 [[0,"i","0"]]-->`, "2", `<!--/ts$ ${token}-->`, ""],
    "everything up to the real end was the region",
  );
});

test("a forged shard end does not close a shard early", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch((r) => [200, "text/html", "new", "", { "X-Templstack-Token": other }]);
  const doc = makeDocument(
    comment(`ts# ${token} part 1 [[5,"t","a"]]`),
    h("i", {}, "old"),
    comment("/ts#"), // forged, without the token
    h("b", {}, "still inside"),
    comment(`/ts# ${token}`),
    h("u", {}, "after"),
  );
  doc.fragments.set("new", () => [h("i", {}, "new")]);
  const { signals } = start(doc, table, { token, fetch });
  signals.get("5").set("b");
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(doc.textContent, "newafter");
});

test("in development mode a comment without the token is reported once per document", (t) => {
  const errors = captureErrors(t);
  start(makeDocument(...text(""), ...text(`${other} `)), table, { token, dev: true });
  assert.deepEqual(
    errors.map(([message]) => message),
    ["templstack: a comment marker without the page's token ignored"],
  );
});

// ---------------------------------------------------------------------------
// Navigation, shards and a second runtime

test("a page reached by navigation is bound with the token it announced", async (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("html", {}, h("head", {}, script(token, { dev: true })), h("body", {}, counter(`${token} `))));
  let startPage;
  await boot(doc, async (name) => {
    if (name === "exprs.js") return { default: table };
    if (name === "navigate.js") return { install: (_, given) => (startPage = given) };
    return { install: () => {} };
  });
  const fresh = counter(`${other} `);
  const stale = counter(`${token} `); // the old page's token, forged into the new page
  const body = h("body", {}, fresh, stale);
  doc.documentElement.childNodes[1].replaceWith(body);
  startPage(body, other);
  assert.equal(await run(fresh), "2");
  assert.equal(await run(stale), null);
  assert.deepEqual(
    errors.map(([message]) => message),
    ["templstack: data-ts-a.0 without the page's token ignored"],
    "development mode: the stale marker is reported",
  );
  const plain = counter("");
  const next = h("body", {}, plain);
  body.replaceWith(next);
  startPage(next, null);
  assert.equal(await run(plain), null, "a destination without a token binds nothing");
});

test("a shard's new content is bound with the token of its response, and without one binds nothing", async (t) => {
  const errors = captureErrors(t);
  const answers = [];
  const { fetch } = fakeFetch((request) => {
    const [headers] = answers.splice(0, 1);
    request.respond(200, "text/html", "content", "", headers);
  });
  const doc = makeDocument(comment(`ts# ${token} part 1 [[5,"t","a"]]`), comment(`/ts# ${token}`));
  const contents = [];
  doc.fragments.set("content", () => {
    const parts = [counter(`${other} `), counter(`${token} `), counter("")];
    contents.push(parts);
    return parts;
  });
  const { signals } = start(doc, table, { fetch, token, dev: true });
  const titles = async () => Promise.all(contents.at(-1).map(run));

  answers.push({ "X-Templstack-Token": other });
  signals.get("5").set("b");
  await settle();
  assert.deepEqual(await titles(), ["2", null, null], "the response's token, not the page's");
  assert.equal(errors.length, 2, "development mode: the two markers without the response's token");

  answers.push({ "X-Templstack-Token": null });
  signals.get("5").set("c");
  await settle();
  assert.deepEqual(await titles(), [null, null, null], "no header: nothing binds");
  assert.ok(errors.some(([message]) => /shard part answered without a token/.test(message)));
});


test("a second copy of the runtime does not bind the page again", async () => {
  const doc = makeDocument(h("html", {}, h("head", {}, script(token)), h("body", {}, counter(`${token} `))));
  const load = async (name) => (name === "exprs.js" ? { default: table } : { install: () => {} });
  const first = await boot(doc, load);
  const second = await boot(doc, load);
  assert.notEqual(first, null);
  assert.equal(second, null);
  assert.equal(await run(doc.body.childNodes[0]), "2", "one listener, not two");
});

test("the walk binds inside an SVG noscript, an ordinary element there", async () => {
  const inside = svg("text", {}, ...text(`${token} `));
  const doc = makeDocument(svg("svg", {}, svg("noscript", {}, inside)));
  const { signals } = start(doc, table, { token });
  assert.equal(signals.size, 1, "its marker is bound");
});

test("the walk skips noscript content", async (t) => {
  const errors = captureErrors(t);
  const hidden = counter("");
  const doc = makeDocument(h("noscript", {}, hidden, comment('ts$ a.1 [[0,"i","0"]]'), "0", comment("/ts$")), counter(""));
  const { signals } = start(doc, table, {});
  assert.equal(await run(hidden), null);
  assert.equal(await run(doc.childNodes[1]), "2", "markers outside it bind");
  assert.deepEqual(errors, []);
  assert.equal(signals.size, 1);
});

test("the runtime starts without URL.parse", async (t) => {
  const parse = Object.getOwnPropertyDescriptor(URL, "parse");
  delete URL.parse;
  t.after(() => Object.defineProperty(URL, "parse", parse));
  const doc = atSite(h("head", {}, h("script", { src: "/_templstack/runtime.js", "data-templstack-token": token })), h("body", {}, counter(`${token} `)));
  const found = readToken(doc, { runtime: siteRuntime });
  assert.equal(found, token);
  start(doc, table, { token: found });
  assert.equal(await run(doc.body.childNodes[0]), "2");
});
