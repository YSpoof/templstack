// The transport of a multipart form's submission (form-uploads): fetch
// reports no upload progress, XMLHttpRequest does. uploadFetch has the
// shape of fetch, so the build check, the answer's reading and the tests
// above it are shared; it can give way to fetch once fetch reports
// progress.

/**
 * nullBody lists the statuses whose Response has no body.
 */
const nullBody = [204, 205, 304];

/**
 * headersOf returns the headers of an XMLHttpRequest's answer.
 */
const headersOf = (xhr) => {
  const headers = new Headers();
  for (const line of xhr.getAllResponseHeaders().split("\r\n")) {
    const at = line.indexOf(":");
    if (at > 0) headers.append(line.slice(0, at).trim(), line.slice(at + 1).trim());
  }
  return headers;
};

/**
 * uploadFetch sends a request as fetch(url, init) does and resolves to the
 * Response of its answer. init: { method, headers, body, signal,
 * onProgress(sent, total) }, total 0 while unknown. No Content-Type is set
 * unless headers name one: for a FormData body the browser writes it with
 * the boundary. It rejects with a TypeError for a network error and for an
 * answer that a redirect led to (XMLHttpRequest follows redirects; fetch
 * with redirect: "error" refuses them), the latter with redirected set,
 * and with the signal's reason when it aborts.
 */
export const uploadFetch = (url, init = {}) => {
  const { promise, resolve, reject } = Promise.withResolvers();
  const { method = "GET", headers = {}, body = null, signal = null, onProgress = null } = init;
  if (signal?.aborted) {
    reject(signal.reason);
    return promise;
  }
  const target = new URL(url, globalThis.location?.href);
  target.hash = "";
  const xhr = new XMLHttpRequest();
  xhr.open(method, target.href);
  xhr.responseType = "arraybuffer";
  for (const [name, value] of Object.entries(headers)) xhr.setRequestHeader(name, value);
  const abort = () => xhr.abort();
  signal?.addEventListener("abort", abort, { once: true });
  const settled = () => signal?.removeEventListener("abort", abort);
  if (onProgress !== null) {
    xhr.upload.addEventListener("progress", (event) => onProgress(event.loaded, event.lengthComputable ? event.total : 0));
  }
  xhr.addEventListener("load", () => {
    settled();
    if (xhr.responseURL !== target.href) {
      reject(Object.assign(new TypeError("the answer came from a redirect"), { redirected: true }));
      return;
    }
    const status = xhr.status;
    // A status outside 200 to 599, or a status text a Response cannot
    // hold, is no answer the runtime can read: a network error, as fetch
    // reports one, so the form does not stay pending.
    try {
      resolve(new Response(nullBody.includes(status) ? null : xhr.response, { status, statusText: xhr.statusText, headers: headersOf(xhr) }));
    } catch {
      reject(new TypeError(`an answer with status ${status} cannot be read`));
    }
  });
  xhr.addEventListener("error", () => {
    settled();
    reject(new TypeError("network error"));
  });
  xhr.addEventListener("abort", () => {
    settled();
    reject(signal?.reason ?? new DOMException("The request was aborted.", "AbortError"));
  });
  xhr.send(body);
  return promise;
};
