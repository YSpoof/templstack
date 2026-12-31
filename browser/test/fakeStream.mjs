// streamFetch returns a fetch whose answers have streamed bodies that the
// test feeds: request.respond(status, type, headers) answers, then
// request.send(text) hands the reader a chunk, request.close() ends the
// body and request.failRead(error) fails the next read, as a connection
// dropped in the middle of a body does. request.reads counts the reader's reads, request.cancelled says
// whether the reader was cancelled. An abort rejects the answer and any
// read under way, as fetch does.
const utf8 = new TextEncoder();

export const streamFetch = () => {
  const requests = [];
  const fetch = (url, init = {}) => {
    const answer = Promise.withResolvers();
    const queue = [];
    let waiting = null;
    const request = { url: String(url), init, body: JSON.parse(init.body ?? "null"), aborted: false, reads: 0, cancelled: false };
    const abortError = () => new DOMException("aborted", "AbortError");
    const reader = {
      read: () => {
        request.reads++;
        if (queue.length > 0) {
          const item = queue.shift();
          return item instanceof Error ? Promise.reject(item) : Promise.resolve(item);
        }
        if (request.aborted) return Promise.reject(abortError());
        waiting = Promise.withResolvers();
        return waiting.promise;
      },
      cancel: async () => {
        request.cancelled = true;
      },
    };
    const feed = (item) => {
      if (waiting === null) {
        queue.push(item);
        return;
      }
      const { resolve } = waiting;
      waiting = null;
      resolve(item);
    };
    request.send = (text) => feed({ done: false, value: utf8.encode(text) });
    request.sendBytes = (bytes) => feed({ done: false, value: Uint8Array.from(bytes) });
    request.close = () => feed({ done: true, value: undefined });
    request.failRead = (error = new TypeError("network error")) => {
      if (waiting === null) {
        queue.push(error);
        return;
      }
      const { reject } = waiting;
      waiting = null;
      reject(error);
    };
    // fail rejects the answer, as a network error before it does.
    request.fail = (error = new TypeError("network error")) => answer.reject(error);
    request.respond = (status, type = "application/x-ndjson", headers = {}) => {
      const found = (name) => Object.keys(headers).find((key) => key.toLowerCase() === name.toLowerCase());
      answer.resolve({
        url: request.url,
        status,
        ok: status >= 200 && status < 300,
        headers: { get: (name) => (name.toLowerCase() === "content-type" ? type : (headers[found(name)] ?? null)) },
        body: { getReader: () => reader },
      });
    };
    // redirect answers with an HTTP redirect, as fetch hands it over: an
    // opaque answer with redirect "manual", else no answer.
    request.redirect = () => {
      if (init.redirect !== "manual") return request.fail(new TypeError("Failed to fetch"));
      answer.resolve({ type: "opaqueredirect", url: request.url, status: 0, ok: false, headers: { get: () => null }, body: null });
    };
    init.signal?.addEventListener("abort", () => {
      request.aborted = true;
      answer.reject(abortError());
      if (waiting !== null) {
        const { reject } = waiting;
        waiting = null;
        reject(abortError());
      }
    });
    requests.push(request);
    return answer.promise;
  };
  return { fetch, requests };
};
