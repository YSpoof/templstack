// The transport of a multipart submission (upload.js) against a fake
// XMLHttpRequest: the request, its progress, the Response of the answer,
// and its rejections.
import { test } from "node:test";
import assert from "node:assert/strict";
import { uploadFetch } from "../upload.js";

// FakeXhr records the request and lets the test answer it.
class FakeXhr {
  static last = null;
  listeners = {};
  upload = { listeners: {}, addEventListener: (type, fn) => (this.upload.listeners[type] = fn) };
  headers = {};
  aborted = false;
  status = 0;
  statusText = "";
  responseURL = "";
  response = null;
  answerHeaders = "";
  constructor() {
    FakeXhr.last = this;
  }
  open(method, url) {
    Object.assign(this, { method, url });
  }
  setRequestHeader(name, value) {
    this.headers[name] = value;
  }
  addEventListener(type, fn) {
    this.listeners[type] = fn;
  }
  send(body) {
    this.body = body;
  }
  abort() {
    this.aborted = true;
    this.listeners.abort?.();
  }
  getAllResponseHeaders() {
    return this.answerHeaders;
  }
  // answer ends the request with an answer from url.
  answer(status, headers = {}, body = "", url = this.url, statusText = "S") {
    Object.assign(this, { status, statusText, responseURL: url, response: new TextEncoder().encode(body).buffer });
    this.answerHeaders = Object.entries(headers)
      .map(([name, value]) => `${name.toLowerCase()}: ${value}\r\n`)
      .join("");
    this.listeners.load();
  }
  progress(loaded, total, lengthComputable = true) {
    this.upload.listeners.progress({ loaded, total, lengthComputable });
  }
}

const fake = (t) => {
  const original = globalThis.XMLHttpRequest;
  globalThis.XMLHttpRequest = FakeXhr;
  t.after(() => {
    globalThis.XMLHttpRequest = original;
  });
};

const url = "http://localhost/upload?_form=upload";

test("the request is sent with its headers, its body and no Content-Type of its own", async (t) => {
  fake(t);
  const body = new FormData();
  const answer = uploadFetch(`${url}#top`, { method: "POST", headers: { "X-Templstack-Request": "1", "X-Templstack-Page": "b1" }, body });
  const xhr = FakeXhr.last;
  assert.equal(xhr.method, "POST");
  assert.equal(xhr.url, url, "without the hash");
  assert.deepEqual(xhr.headers, { "X-Templstack-Request": "1", "X-Templstack-Page": "b1" });
  assert.equal(xhr.responseType, "arraybuffer");
  assert.equal(xhr.body, body);
  xhr.answer(422, { "Content-Type": "application/json" }, '{"errors":{"Avatar":"x"}}');
  const response = await answer;
  assert.ok(response instanceof Response);
  assert.equal(response.status, 422);
  assert.equal(response.headers.get("content-type"), "application/json");
  assert.deepEqual(await response.json(), { errors: { Avatar: "x" } });
});

test("progress events report the bytes sent and the total, 0 while unknown", async (t) => {
  fake(t);
  const seen = [];
  const answer = uploadFetch(url, { method: "POST", onProgress: (sent, total) => seen.push([sent, total]) });
  const xhr = FakeXhr.last;
  xhr.progress(0, 0, false);
  xhr.progress(1024, 4096);
  xhr.progress(4096, 4096);
  xhr.answer(204, { "X-Templstack-Redirect": "/done" });
  const response = await answer;
  assert.deepEqual(seen, [
    [0, 0],
    [1024, 4096],
    [4096, 4096],
  ]);
  assert.equal(response.status, 204);
  assert.equal(response.body, null, "204 has no body");
  assert.equal(response.headers.get("X-Templstack-Redirect"), "/done");
});

// The headers the form reads on an answer that does not navigate, and the
// build check's, arrive unchanged.
test("the answer's headers reach the Response unchanged", async (t) => {
  fake(t);
  const headers = {
    "X-Templstack-Flash": "success%3ASaved%20%C3%A9",
    "X-Templstack-Stay": "keep",
    "X-Templstack-Refresh": "items, other",
    "X-Templstack-Emit": '[["app:saved",{"n":1}]]',
    "X-Templstack-Redirect": "/a?b=c d",
    "X-Templstack-Page": "b2",
  };
  const answer = uploadFetch(url, { method: "POST" });
  FakeXhr.last.answer(204, headers);
  const response = await answer;
  for (const [name, value] of Object.entries(headers)) assert.equal(response.headers.get(name), value, name);
});

test("a network error rejects with a TypeError", async (t) => {
  fake(t);
  const answer = uploadFetch(url, { method: "POST" });
  FakeXhr.last.listeners.error();
  await assert.rejects(answer, TypeError);
});

test("an answer that a redirect led to is refused", async (t) => {
  fake(t);
  const answer = uploadFetch(url, { method: "POST" });
  FakeXhr.last.answer(200, { "Content-Type": "text/html" }, "<p>login</p>", "http://localhost/login");
  await assert.rejects(answer, (error) => error instanceof TypeError && error.redirected === true);
});

test("an abort rejects with the signal's reason and stops the request", async (t) => {
  fake(t);
  const controller = new AbortController();
  const answer = uploadFetch(url, { method: "POST", signal: controller.signal });
  const xhr = FakeXhr.last;
  controller.abort();
  assert.equal(xhr.aborted, true);
  await assert.rejects(answer, (error) => error === controller.signal.reason);
  // Aborted before: nothing is sent.
  FakeXhr.last = null;
  await assert.rejects(uploadFetch(url, { signal: controller.signal }), (error) => error === controller.signal.reason);
  assert.equal(FakeXhr.last, null);
});

test("an abort after the answer does nothing", async (t) => {
  fake(t);
  const controller = new AbortController();
  const answer = uploadFetch(url, { method: "POST", signal: controller.signal });
  const xhr = FakeXhr.last;
  xhr.answer(204, { "X-Templstack-Stay": "1" });
  await answer;
  controller.abort();
  assert.equal(xhr.aborted, false);
});

// An answer a Response cannot hold rejects as a network error instead of
// leaving the request unsettled.
test("an answer with a status outside 200 to 599 or an odd status text is a network error", async (t) => {
  fake(t);
  for (const [status, statusText] of [
    [0, ""],
    [99, ""],
    [101, ""],
    [600, ""],
    [200, "bad\ntext"],
    [200, "caf\u00e9 \u2603"],
  ]) {
    const answer = uploadFetch(url, { method: "POST" });
    const xhr = FakeXhr.last;
    xhr.answer(status, {}, "", url, statusText);
    await assert.rejects(answer, TypeError, `${status} ${JSON.stringify(statusText)}`);
  }
});

test("onSent is called once the body is sent whole, before the answer", async (t) => {
  fake(t);
  const seen = [];
  const answer = uploadFetch(url, { method: "POST", onProgress: (sent) => seen.push(sent), onSent: () => seen.push("sent") });
  const xhr = FakeXhr.last;
  xhr.progress(4096, 4096);
  xhr.upload.listeners.load();
  xhr.answer(204, {});
  await answer;
  assert.deepEqual(seen, [4096, "sent"]);
  uploadFetch(url, { method: "POST" });
  assert.equal(FakeXhr.last.upload.listeners.load, undefined, "no listener without onSent");
});
