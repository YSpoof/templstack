// Registering the service worker a page announces (add-service-worker).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { register } from "../workerRegister.js";
import { boot } from "../runtime.js";
import { runtimeUrl } from "../ownScript.js";
import { serverUrl } from "../procedure.js";
import { h, makeDocument, testToken, withToken } from "./fakeDom.mjs";

const worker = serverUrl("/_templstack/serviceWorker.js");
const options = { type: "module", scope: serverUrl("/"), updateViaCache: "none" };

// fakeView is a window whose service-worker container records
// registrations and answers with answer.
const fakeView = (answer = async () => ({})) => {
  const view = {
    registered: [],
    listeners: [],
    location: { href: "https://site.test/" },
    addEventListener: (type, listener, opts) => view.listeners.push({ type, listener, opts }),
    navigator: {
      serviceWorker: {
        register: (url, opts) => {
          view.registered.push([url, opts]);
          return answer();
        },
      },
    },
  };
  return view;
};

const loadedDocument = (readyState) => {
  const doc = makeDocument();
  doc.readyState = readyState;
  return doc;
};

const captureErrors = (t) => {
  const calls = [];
  t.mock.method(console, "error", (...args) => calls.push(args));
  return calls;
};

test("a loading page registers after load, with the module type, the site scope and no HTTP cache", async () => {
  const view = fakeView();
  register(loadedDocument("interactive"), view);
  await settle();
  assert.deepEqual(view.registered, []);
  assert.equal(view.listeners.length, 1);
  const [{ type, listener, opts }] = view.listeners;
  assert.equal(type, "load");
  assert.deepEqual(opts, { once: true });
  listener();
  await settle();
  assert.deepEqual(view.registered, [[worker, options]]);
});

test("a loaded page registers at once", async () => {
  const view = fakeView();
  register(loadedDocument("complete"), view);
  await settle();
  assert.deepEqual(view.registered, [[worker, options]]);
  assert.equal(view.listeners.length, 0);
});

test("without service workers nothing happens", async (t) => {
  const errors = captureErrors(t);
  const none = fakeView();
  none.navigator = {};
  register(loadedDocument("complete"), none);
  const blocked = fakeView();
  Object.defineProperty(blocked.navigator, "serviceWorker", {
    get() {
      throw new Error("SecurityError");
    },
  });
  register(loadedDocument("complete"), blocked);
  await settle();
  assert.deepEqual(errors, []);
});

test("a page on plain HTTP, where the browser offers no service workers, registers nothing and reports nothing", async (t) => {
  const errors = captureErrors(t);
  const view = fakeView();
  view.location = { href: "http://192.168.1.5:8081/p/abc" };
  delete view.navigator.serviceWorker; // as on an origin that is not secure
  const loading = loadedDocument("interactive");
  register(loading, view);
  register(loadedDocument("complete"), view);
  await settle();
  assert.deepEqual(view.registered, []);
  assert.deepEqual(view.listeners, [], "no wait for load either");
  assert.deepEqual(errors, []);
});

test("a refused registration is reported, not left unhandled", async (t) => {
  const errors = captureErrors(t);
  const refused = new TypeError("Failed to register a ServiceWorker");
  register(loadedDocument("complete"), fakeView(() => Promise.reject(refused)));
  register(
    loadedDocument("complete"),
    fakeView(() => {
      throw refused;
    }),
  );
  await settle();
  assert.deepEqual(errors, [
    ["templstack: the service worker did not register", refused],
    ["templstack: the service worker did not register", refused],
  ]);
});

// page returns a document whose runtime script announces the worker when
// worker is true.
const page = (worker) => {
  const attributes = { src: runtimeUrl, "data-templstack-token": testToken };
  if (worker) attributes["data-templstack-worker"] = "";
  const doc = withToken(makeDocument(h("html", {}, h("head", {}, h("script", attributes)), h("body", {}))));
  doc.readyState = "complete";
  return doc;
};

const bootPage = async (worker) => {
  const doc = page(worker);
  const view = fakeView();
  doc.defaultView = view;
  const loaded = [];
  let follow = null;
  await boot(doc, async (name) => {
    loaded.push(name);
    if (name === "exprs.js") return { default: {} };
    if (name === "pages.js") return { default: [] };
    if (name === "navigate.js") return { install: (_, replace) => void (follow = replace) };
    if (name === "workerRegister.js") return { register };
    throw new Error(`cannot load ${name}`);
  });
  await settle();
  return { doc, view, loaded, follow };
};

test("boot registers the worker a page announces, once, also after a navigation in place", async () => {
  const { view, loaded, follow } = await bootPage(true);
  assert.ok(loaded.includes("workerRegister.js"));
  assert.deepEqual(view.registered, [[worker, options]]);
  follow(h("body", {}), testToken);
  await settle();
  assert.equal(view.registered.length, 1);
});

test("boot loads nothing for a page without the worker", async () => {
  const { view, loaded } = await bootPage(false);
  assert.ok(!loaded.includes("workerRegister.js"));
  assert.deepEqual(view.registered, []);
});
