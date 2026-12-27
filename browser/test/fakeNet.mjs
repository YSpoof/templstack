// Network fakes for the runtime tests: fetch, EventSource, and the token and
// build of test pages. fakeDom.mjs exports them too.

/**
 * testToken is the token of test pages (see withToken in fakeDom.mjs).
 */
export const testToken = "TESTTOKENTESTTOKENTESTTOKE";

/** parsed returns the value of a JSON body, any other (a form's) as it is. */
const parsed = (body) => {
  try {
    return JSON.parse(body);
  } catch {
    return body;
  }
};

/**
 * fakeFetch returns a fetch that records each request and lets the test
 * answer it later with request.respond(status, type, text) or
 * request.fail(error). answer(request), when given, may return
 * [status, type, text] to answer at once. An aborted request rejects with an
 * AbortError, unless ignoreAbort is set: then it can still be answered, as
 * when a response arrives just as the abort happens.
 */
export const fakeFetch = (answer, { ignoreAbort = false } = {}) => {
  const requests = [];
  const fetch = (url, init = {}) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    const request = {
      url,
      init,
      body: parsed(init.body ?? "null"),
      aborted: false,
      /**
       * url, when given, is the response's URL after a redirect; headers
       * holds further response headers. With redirect "manual" a redirect
       * to another URL is an opaque redirect, as in browsers.
       */
      respond: (status, type, text, url = "", headers = {}) => {
        if (url && url !== String(request.url) && init.redirect === "manual") {
          resolve({ type: "opaqueredirect", url: "", ok: false, status: 0, redirected: false, headers: { get: () => null }, body: null });
          return;
        }
        resolve(fakeResponse(status, type, text, url, headers));
      },
      fail: reject,
    };
    init.signal?.addEventListener("abort", () => {
      request.aborted = true;
      if (!ignoreAbort) reject(new DOMException("aborted", "AbortError"));
    });
    requests.push(request);
    const answered = answer?.(request);
    if (answered) request.respond(...answered);
    return promise;
  };
  return { fetch, requests };
};

/**
 * A response carries X-Templstack-Token with testToken unless headers name it (a
 * null value leaves it out), as the server's shard responses always do.
 */
const fakeResponse = (status, type, text, url = "", headers = {}) => ({
  url,
  ok: status >= 200 && status < 300,
  status,
  headers: {
    get: (name) => {
      if (name.toLowerCase() === "content-type") return type;
      const found = Object.keys(headers).find((key) => key.toLowerCase() === name.toLowerCase());
      if (found === undefined && name.toLowerCase() === "x-templstack-token") return testToken;
      return found === undefined ? null : headers[found];
    },
  },
  text: async () => text,
  json: async () => JSON.parse(text),
});

/**
 * FakeEventSource stands for EventSource: it records its URL and listeners,
 * and emit hands an event to them. Every instance is kept in instances.
 */
export class FakeEventSource {
  static instances = [];
  closed = false;
  #listeners = new Map();

  constructor(url) {
    this.url = url;
    FakeEventSource.instances.push(this);
  }

  addEventListener(type, listener) {
    this.#listeners.set(type, [...(this.#listeners.get(type) ?? []), listener]);
  }

  emit(type, data) {
    if (this.closed) return;
    for (const listener of this.#listeners.get(type) ?? []) listener({ type, data });
  }

  close() {
    this.closed = true;
  }
}

/**
 * isShard and isCall tell a recorded request of a shard and of a procedure
 * call.
 */
export const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
export const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");

/** offline is how fetch rejects a request that got no answer. */
export const offline = () => new TypeError("Failed to fetch");

/**
 * testBuild is the build test pages announce (data-templstack-build) and their
 * responses name (X-Templstack-Page). asPage wraps a fakeFetch answer so that its
 * responses carry that header, unless the answer names it (null leaves it
 * out).
 */
export const testBuild = "build1";
export const asPage = (answer) => (request) => {
  const answered = answer(request);
  if (!answered) return answered;
  const [status, type, text, url = "", headers = {}] = answered;
  return [status, type, text, url, { "X-Templstack-Page": testBuild, ...headers }];
};
