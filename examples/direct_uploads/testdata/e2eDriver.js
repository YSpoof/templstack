// End-to-end driver of direct_uploads_e2e_test.go, whose server puts it in
// the page's head: uploads straight to the store of another origin, with
// the progress followed, a part tried again, a part that fails for good, a
// cancel, and an upload reused after a 422. It posts what it saw to
// /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// until waits up to ms for check to hold.
const until = async (check, ms = 5000) => {
  for (let i = 0; i < ms / 10 && !check(); i++) await wait(10);
  return Boolean(check());
};

const $ = (selector) => document.querySelector(selector);
const text = (selector) => $(selector)?.textContent.trim() ?? null;
const log = (step) => fetch("/e2e/log", { method: "POST", body: JSON.stringify({ step, saved: saved(), errors: [...document.querySelectorAll("[class$=error], .failed")].map((e) => e.textContent) }) });
const report = (result) => fetch("/e2e/result", { method: "POST", body: JSON.stringify(result) });
const pending = () => $(".cancel")?.disabled === false;
const saved = () => [...document.querySelectorAll(".saved li")].map((li) => [...li.querySelectorAll(".title, .file")].map((s) => s.textContent).join(" | "));

// file returns a file of size bytes.
const file = (name, size, type = "image/png") => new File([new Uint8Array(size).fill(7)], name, { type });

// edit sets the input named name as the visitor does: its value, or its
// files, then change.
const edit = (name, value) => {
  const input = $(`input[name="${name}"]`);
  if (typeof value === "string") input.value = value;
  else {
    const transfer = new DataTransfer();
    for (const f of value) transfer.items.add(f);
    input.files = transfer.files;
  }
  input.dispatchEvent(new Event("change", { bubbles: true }));
};

// submit fills the form and submits it with its button.
const submit = ({ title, cover = null, files = [] }) => {
  edit("Title", title);
  edit("Cover", cover === null ? [] : [cover]);
  edit("Files", files);
  $(".submit").click();
};

// savedAs waits for the post titled title to be listed and returns it.
const savedAs = async (title, ms) => ((await until(() => saved().some((s) => s.startsWith(`${title} |`)), ms)) ? saved().find((s) => s.startsWith(`${title} |`)) : null);

const run = async () => {
  const result = { ready: await until(() => document.documentElement.dataset.templstack === "ready") };
  log("ready");
  const logged = [];
  const consoleError = console.error;
  console.error = (...args) => (logged.push(String(args[0])), consoleError(...args));

  // A cover of three parts and a file: the progress, sampled while it
  // goes, reaches 1.
  let maxProgress = 0;
  let partial = false;
  const sampler = setInterval(() => {
    const bar = $("progress");
    if (bar === null || bar.hidden) return;
    maxProgress = Math.max(maxProgress, bar.value);
    partial ||= bar.value > 0 && bar.value < 1;
  }, 2);
  submit({ title: "First", cover: file("photo.png", 2621952), files: [file("notes.txt", 1000, "text/plain")] });
  const first = await savedAs("First");
  clearInterval(sampler);
  result.first = { saved: first, maxProgress, partial };
  log("first");

  // Part 2 answers 500 once: tried again after a second.
  submit({ title: "Flaky", cover: file("flaky.png", 1572864) });
  result.flaky = { saved: await savedAs("Flaky", 10000), coverError: text(".cover-error") };
  log("flaky");

  // Every part answers 500: after 1, 2 and 4 seconds of waits, the field's
  // error, and one abort.
  submit({ title: "Broken", cover: file("broken.png", 100000) });
  await until(() => text(".cover-error") !== "", 15000);
  result.broken = { coverError: text(".cover-error"), failed: text(".failed"), pending: pending() };
  log("broken");

  // The store holds the part: cancel stops it, nothing fails.
  submit({ title: "Slow", cover: file("slow.png", 200000) });
  await until(pending);
  await wait(300);
  $(".cancel").click();
  await until(() => !pending());
  result.cancel = { coverError: text(".cover-error"), failed: text(".failed"), pending: pending() };
  log("cancel");

  // A 422 for the title after the upload; the next submit reuses it, the
  // file still chosen.
  submit({ title: "", cover: file("again.png", 1258291) });
  await until(() => text(".title-error") !== "");
  result.reuse = { titleError: text(".title-error") };
  log("reuse");
  edit("Title", "Again");
  $(".submit").click();
  result.reuse.saved = await savedAs("Again");

  result.console = logged;
  console.error = consoleError;
  await report(result);
};

run().catch((error) => fetch("/e2e/log", { method: "POST", body: String(error?.stack ?? error) }));
