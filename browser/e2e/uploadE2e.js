// End-to-end driver of a multipart form (form-uploads). upload_e2e_test.go
// serves the page, reads its submissions through a slow body and tells what
// the form's function received (/e2e/received). At / the driver submits in
// steps and posts what it saw to /e2e/result; at /stale it changes the
// server's build, then uploads 16 MiB, which reloads the page.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check, tries = 300) => {
  for (let i = 0; i < tries && !check(); i++) await wait(10);
  return Boolean(check());
};

const $ = (selector) => document.querySelector(selector);
const text = (id) => $(`#${id}`).textContent;
const received = async () => (await fetch("/e2e/received")).json();
const input = () => $("#files");

// put replaces the files of the input, as a script that converts a photo
// would.
const put = (...files) => {
  const transfer = new DataTransfer();
  for (const file of files) transfer.items.add(file);
  input().files = transfer.files;
};

// made returns n bytes of a pattern of seed.
const made = (n, seed) => {
  const bytes = new Uint8Array(n);
  for (let i = 0; i < n; i++) bytes[i] = (i * 31 + seed) & 255;
  return bytes;
};

const sha = async (file) => [...new Uint8Array(await crypto.subtle.digest("SHA-256", await file.arrayBuffer()))].map((b) => b.toString(16).padStart(2, "0")).join("");

// files compares what the function received with the files sent.
const files = async (list, sent) =>
  Promise.all(list.map(async ({ name, size, sha: sum }, i) => ({ name, size, same: sent[i] !== undefined && sum === (await sha(sent[i])) })));

const post = (seen) => fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [] }) });

const build = () => document.querySelector("script[data-templstack-build]").dataset.templstackBuild;

await e2eReady();
globalThis.e2eAlive = true;

if (location.pathname === "/stale") {
  const loads = Number(sessionStorage.getItem("e2eLoads") ?? "0") + 1;
  sessionStorage.setItem("e2eLoads", String(loads));
  if (loads === 1) {
    sessionStorage.setItem("e2eFirstBuild", build());
    $("#bump").click(); // the server's build changes
    await wait(500);
    put(new File([new Uint8Array(16 << 20)], "big.bin"));
    $("#submit").click(); // answered 412: the page reloads
  } else {
    const { runs } = await received();
    await post({ loads, newBuild: build() !== sessionStorage.getItem("e2eFirstBuild"), runs });
  }
} else {
  const seen = {};

  // A file over the form's limit (32 MiB): nothing is sent.
  put(new File([new Uint8Array(33 << 20)], "huge.bin"));
  $("#submit").click();
  await wait(300);
  const first = await received();
  seen.overLimit = { failed: text("failed"), pending: text("pending"), runs: first.runs };
  if (first.runs !== 0) seen.postsBefore = first.posts;

  // A file a script made: it arrives as made; the 422 keeps it in the
  // input and moves focus there.
  const photo = new File([made(300000, 7)], "photo.jpg", { type: "image/jpeg" });
  $("#title").value = "invalid";
  put(photo);
  $("#submit").click();
  await until(() => text("error") !== "");
  await until(() => text("pending") === "false");
  const invalid = await received();
  seen.invalid = {
    error: text("error"),
    kept: input().files.length === 1 && input().files[0] === photo,
    focused: document.activeElement === input(),
    failed: text("failed"),
    received: await files(invalid.files, [photo]),
  };

  // A cancel in the middle of the body: the function does not run, the
  // errors shown stay.
  const big = new File([made(12 << 20, 3)], "big.bin");
  $("#title").value = "ok";
  put(big);
  $("#submit").click();
  await until(() => Number(text("progress")) > 0);
  const share = Number(text("progress"));
  $("#cancel").click();
  await until(() => text("pending") === "false");
  await wait(1500); // the server would have run the function by now
  seen.cancel = {
    midBody: share > 0 && share < 1,
    pending: text("pending"),
    failed: text("failed"),
    progress: text("progress"),
    bytes: text("bytes"),
    error: text("error"),
    runs: (await received()).runs,
  };

  // Submitted again: the progress rises to 1 in several steps; the page
  // stays (cx.Stay) and the bytes are 0 again.
  $("#submit").click();
  const shares = [];
  let bytes = "";
  await until(() => text("pending") === "true");
  await until(() => {
    if (text("pending") !== "true") return true;
    shares.push(text("progress"));
    bytes = text("bytes");
    return false;
  }, 3000);
  const values = shares.map(Number);
  const [, total] = bytes.split("/").map(Number);
  const done = await received();
  seen.progress = {
    steps: new Set(values.filter((v) => v > 0 && v < 1)).size >= 3,
    rising: values.every((v, i) => i === 0 || v >= values[i - 1]),
    last: shares.at(-1),
    totalAboveSize: total > big.size && total < big.size + 2000,
    received: await files(done.files, [big]),
    runs: done.runs,
    after: text("progress"),
    failed: text("failed"),
  };
  if (done.runs !== 2) seen.posts = done.posts;
  await post(seen);
}
