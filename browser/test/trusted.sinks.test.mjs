// The runtime's three Trusted Types sinks under a browser that has Trusted
// Types (add-trusted-types-policy): each hands its sink the templstack
// policy's object, never a string. The fake factory goes on the global
// before any module of the runtime loads, as in a browser.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { fakeTrustedTypes, trustedText } from "./fakeTrustedTypes.mjs";

const factory = fakeTrustedTypes();
globalThis.trustedTypes = factory;
const { parseHtml, parseRendered } = await import("../shardRequest.js");
const { register } = await import("../workerRegister.js");
const { serverUrl } = await import("../procedure.js");
const { link, setup } = await import("./navigateApiFake.mjs");
const { start } = await import("./testStart.mjs");

test("the runtime creates one policy, templstack, for all its modules", () => {
  assert.deepEqual(
    factory.created.map((c) => c.name),
    ["templstack"],
  );
});

test("a shard's HTML and a block's markup reach innerHTML as the policy's TrustedHTML", () => {
  const seen = [];
  class Fragment {
    get childNodes() {
      return [];
    }
  }
  class Template {
    set innerHTML(value) {
      seen.push(trustedText(value, "TrustedHTML"));
    }
    get content() {
      return new Fragment();
    }
  }
  class Doc {
    createElement() {
      return new Template();
    }
  }
  parseHtml("<li>milk</li>", new Doc());
  parseRendered("<li>tea</li>", new Doc());
  assert.deepEqual(seen, ["<li>milk</li>", "<li>tea</li>"], "a block's markup the runtime rendered too");
});

test("a page fetched for a navigation in place reaches DOMParser as the policy's TrustedHTML", async (t) => {
  const { window, doc, path } = await setup(t, { start });
  const seen = [];
  const Parser = globalThis.DOMParser; // setup's, restored after the test
  globalThis.DOMParser = class extends Parser {
    parseFromString(value, type) {
      const text = trustedText(value, "TrustedHTML");
      seen.push(type);
      return super.parseFromString(text, type);
    }
  };
  const result = await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal(result.intercepted, true);
  assert.equal(path(), "/b");
  assert.equal(doc.body.getAttribute("class"), "/b", "shown in place");
  assert.deepEqual(seen, ["text/html"]);
});

test("the worker registers with the policy's TrustedScriptURL", async () => {
  const registered = [];
  const view = { navigator: { serviceWorker: { register: async (url, options) => registered.push([trustedText(url, "TrustedScriptURL"), options.scope]) } } };
  class Loaded {
    get readyState() {
      return "complete";
    }
  }
  register(new Loaded(), view);
  await settle();
  assert.deepEqual(registered, [[serverUrl("/_templstack/serviceWorker.js"), serverUrl("/")]]);
});
