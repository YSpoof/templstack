// A file whose name the server's begin does not take (a tab, a line
// break: possible in a real file's name): the runtime sends the name as
// JSON escapes, and begin's 422 ends the uploads with the text the
// server worded as that field's error (the server's side:
// ui/formdirectnames_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { answerOf } from "../formExchange.js";
import { uploadDirect } from "../formDirect.js";

const worded = "não pôde ser enviado";

for (const [name, sent] of [
  ["a\tb.png", '"name":"a\\tb.png"'],
  ["a\nb.png", '"name":"a\\nb.png"'],
]) {
  test(`a begin 422 for ${JSON.stringify(name)} is the field's worded error`, async () => {
    const requests = [];
    const fetch = async (url, init) => {
      requests.push({ word: new URL(url).searchParams.get("_upload"), body: init.body });
      return new Response(JSON.stringify({ errors: { Files: worded } }), { status: 422, headers: { "Content-Type": "application/json" } });
    };
    const result = await uploadDirect({
      entries: [
        ["Title", "Hello"],
        ["Files", new File([new Uint8Array(3)], name, { type: "image/png" })],
      ],
      fields: ["Cover", "Files"],
      url: "http://localhost/post?_form=post",
      ctx: { fetch, loadFetch: fetch, view: null },
      answerOf,
      state: {},
      controller: new AbortController(),
      onProgress: () => {},
    });
    assert.deepEqual(result, { errors: { Files: worded } });
    assert.deepEqual(
      requests.map((r) => r.word),
      ["begin"],
    );
    assert.ok(requests[0].body.includes(sent), requests[0].body);
  });
}
