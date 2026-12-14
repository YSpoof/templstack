import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { runtimeUrl } from "../bind.js";
import { eventsPath, install } from "../dev.js";
import { FakeEventSource, comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";

// A base element that data kept in the page points at another origin. A
// browser resolves a path-only URL against it; the requests must not.
const evilBase = () => h("base", { href: "https://evil.example/" });

// sent returns the URL a browser requests for url in doc: url resolved
// against the document's base, as fetch and EventSource do.
const sent = (url, doc) => new URL(url, doc.baseURI).href;
const onRuntime = (path) => new URL(path, runtimeUrl).href;

test("a procedure call goes to the runtime's origin whatever the document's base", async () => {
  const { fetch, requests } = fakeFetch(() => [200, "application/json", JSON.stringify(["b", true])]);
  const t = { c: [[(p) => async () => { await p.call(); }, "p"]] };
  const button = h("button", { ...on("click", "c.0", ["save"]) });
  const doc = makeDocument(evilBase(), button);
  start(doc, t, { fetch });
  button.dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(sent(requests[0].url, doc), onRuntime("/_templstack/call/save"));
  assert.equal(requests[0].init.mode, "same-origin");
  assert.equal(requests[0].init.credentials, "same-origin");
  assert.equal(requests[0].init.redirect, "error");
});

test("a shard request goes to the runtime's origin whatever the document's base", async () => {
  const { fetch, requests } = fakeFetch(() => [200, "text/html", ""]);
  const t = { c: [[(q) => q.get(), "s"]] };
  const doc = makeDocument(
    evilBase(),
    comment(`ts$ c.0 ${JSON.stringify([[0, "t", ""]])}`),
    comment("/ts$"),
    comment(`ts# part 1 ${JSON.stringify([[0, "t", ""]])}`),
    comment("/ts#"),
  );
  const { signals } = start(doc, t, { fetch });
  signals.get("0").set("x");
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(sent(requests[0].url, doc), onRuntime("/_templstack/shard/part"));
  assert.equal(requests[0].init.mode, "same-origin");
});

test("the development stream connects to the runtime's origin whatever the document's base", () => {
  const doc = makeDocument(h("html", {}, h("head", {}, evilBase()), h("body", {})));
  FakeEventSource.instances.length = 0;
  const source = install(doc, "one", { EventSource: FakeEventSource, reload: () => {} });
  assert.ok(URL.canParse(source.url), "the URL is absolute");
  assert.equal(sent(source.url, doc), onRuntime(eventsPath));
});
