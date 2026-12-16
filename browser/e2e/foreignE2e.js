// End-to-end driver for shards placed in SVG, MathML and other parsing
// contexts. foreign_e2e_test.go adds this script to its page; it clicks the
// button that counts n up and writes what each shard then holds into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const one = (selector) => {
  const element = document.querySelector(selector);
  if (!element) throw new Error(`no element for ${selector}`);
  return element;
};

// until waits for check to hold, as a shard answer arrives in its own time.
const until = async (check, what) => {
  for (let i = 0; i < 300; i++) {
    if (check()) return;
    await wait(10);
  }
  throw new Error(`timed out waiting for ${what}`);
};

// shown returns the element children of the element selector names, but
// scripts and the nested svg: what a shard placed there rendered.
const shown = (selector) => Array.from(one(selector).children).filter((el) => el.localName !== "script" && el.id !== "inner");

// describe names each element shown in selector with its namespace, and a
// circle with its key, cx and r, any other element with its text.
const describe = (selector) =>
  shown(selector).map((el) => {
    if (el.localName === "circle") return `${el.namespaceURI} circle ${el.dataset.templstackKey} ${el.getAttribute("cx")} ${el.getAttribute("r")}`;
    return `${el.namespaceURI} ${el.localName} ${el.textContent}`;
  });

const seen = {};
try {
  seen.ready = await e2eReady();
  const dot = shown("#dots")[0];
  const innerDot = shown("#innerDots")[0];
  const digit = shown("#digits")[0];
  one("#add").click();
  await until(() => ["#dots", "#innerDots", "#rows", "#options", "#digits"].every((s) => shown(s).length === 2), "two of each");
  await until(() => ["#fo", "#word", "#annotation"].every((s) => shown(s).map((el) => el.textContent).join() === "2"), "the text answers");
  seen.dots = describe("#dots");
  seen.dotKept = shown("#dots")[0] === dot;
  seen.innerDots = describe("#innerDots");
  seen.innerDotKept = shown("#innerDots")[0] === innerDot;
  // Only an SVG circle is drawn: an element of HTML named circle has no box.
  seen.picShown = shown("#dots").every((el) => typeof el.getBBox === "function" && el.getBBox().width > 0);
  seen.note = describe("#fo");
  seen.rows = describe("#rows");
  seen.options = describe("#options");
  seen.digits = describe("#digits");
  seen.digitKept = shown("#digits")[0] === digit;
  seen.word = describe("#word");
  seen.annotation = describe("#annotation");
  // Time for a script of an answer to run, which must not happen.
  await wait(300);
  seen.scriptsRan = globalThis.e2eRan ?? [];
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
