// End-to-end driver for the shard features: refresh, defer, the request
// options and kept elements. shards_e2e_test.go adds this script to each of
// its pages; it acts by the page's path as a visitor would and writes what
// it saw into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// frame waits for the next animation frame.
const frame = () => {
  const { promise, resolve } = Promise.withResolvers();
  requestAnimationFrame(resolve);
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

// shardRequests counts the shard requests the page sent so far.
const shardRequests = () => performance.getEntriesByType("resource").filter((e) => e.name.includes("/_templstack/shard/")).length;

const text = (selector) => one(selector).textContent;

// reported counts the console errors that contain text and takes them out
// of the errors the test expects to be none.
const reported = (text) => {
  const matching = globalThis.e2eErrors.filter((e) => e.includes(text));
  globalThis.e2eErrors = globalThis.e2eErrors.filter((e) => !e.includes(text));
  return matching.length;
};

const pages = {
  "/refresh": async (seen) => {
    seen.before = text("#list");
    seen.markedBefore = text("#marked");
    one("#add").click();
    await until(() => text("#list") === "milk", "the added item");
    seen.afterAdd = text("#list");
    seen.shardRequestsAfterAdd = shardRequests();
    one("#mark").click();
    await until(() => text("#marked") === "yes", "the mark");
    seen.markedAfter = text("#marked");
    seen.shardRequestsAfterMark = shardRequests();
  },
  "/toggle": async (seen) => {
    const states = () => [0, 1].map((i) => one(`#item${i}`).firstChild.textContent).join(",");
    seen.before = states();
    one("#toggle0").click();
    one("#toggle1").click();
    await until(() => states() === "done,done", "both items done");
    seen.after = states();
  },
  "/keep": async (seen) => {
    const player = one("#player");
    player.e2eState = "playing"; // stands for a video's playback or a widget's state
    const note = one("#note");
    note.focus();
    note.value = "hello";
    one("#menu").className = "open";
    const stamp = text("#stamp");
    one("#again").click();
    await until(() => text("#stamp") !== stamp, "the panel rendered again");
    seen.stampChanged = true;
    seen.samePlayer = one("#player") === player;
    seen.playerState = one("#player").e2eState;
    seen.note = one("#note").value;
    seen.noteFocused = document.activeElement === note;
    seen.playerText = one("#player span").textContent;
    seen.menuClass = one("#menu").className;
    seen.menuLink = one("#menu a").textContent;
  },
  // In real time: the panel inside an element that opted in renders again
  // inside a view transition; frames are checked while it runs.
  "/transition": async (seen) => {
    const note = one("#note");
    note.focus();
    note.value = "typed";
    const stamp = text("#stamp");
    const named = () => getComputedStyle(one("#player")).viewTransitionName.startsWith("templstack-keep-");
    seen.animated = false;
    seen.typeShard = false;
    seen.keptNamed = false;
    one("#again").click();
    for (let i = 0; i < 200 && text("#stamp") === stamp; i++) {
      const pseudo = document.getAnimations().some((a) => String(a.effect?.pseudoElement ?? "").startsWith("::view-transition"));
      seen.animated ||= pseudo;
      seen.typeShard ||= document.documentElement.matches(":active-view-transition-type(shard)");
      seen.keptNamed ||= named();
      await frame();
    }
    for (let i = 0; i < 60; i++) {
      seen.animated ||= document.getAnimations().some((a) => String(a.effect?.pseudoElement ?? "").startsWith("::view-transition"));
      seen.typeShard ||= document.documentElement.matches(":active-view-transition-type(shard)");
      seen.keptNamed ||= named();
      await frame();
    }
    await wait(500); // the animation finished
    seen.updated = text("#stamp") !== stamp;
    seen.keptNamedAfter = named();
    seen.noteFocused = document.activeElement === note && note.value === "typed";
  },
  // Rows whose inline handlers change with every render: the rows are
  // kept, their buttons replaced, and the field typed into stays.
  "/handlers": async (seen) => {
    const typed = one("#typed");
    typed.focus();
    typed.value = "typed";
    const rows = one("#rows");
    one("#again").click();
    await until(() => text("#rowsStamp") === "2", "the rows rendered again");
    seen.handlers = [...rows.querySelectorAll("button")].map((b) => b.getAttribute("onclick")).join(" ");
    seen.sameRows = one("#rows") === rows;
    seen.typedKept = one("#typed") === typed && typed.value === "typed" && document.activeElement === typed;
  },
  // Typed, then the shard's poll renders it again inside the debounce of
  // the field: the write waits on, and the new content's effect saves it
  // once. No handler runs meanwhile: one would make the focused field's
  // waiting write before it ran.
  "/held": async (seen) => {
    const field = one("#heldName");
    field.focus();
    field.select();
    field.setRangeText("new", field.selectionStart, field.selectionEnd, "end");
    field.dispatchEvent(new Event("input", { bubbles: true }));
    const stamp = text("#heldStamp");
    await until(() => text("#heldStamp") !== stamp, "the shard rendered again");
    seen.rendered = true;
    seen.savedBefore = (globalThis.e2eSaved ?? []).join(",");
    seen.keptField = one("#heldName") === field && field.value === "new" && document.activeElement === field;
    // The debounce is two and a half seconds, the poll one: the save is
    // watched for, never timed.
    await until(() => (globalThis.e2eSaved ?? []).length > 0, "the effect saved the text once the wait ended");
    await wait(300);
    seen.saved = (globalThis.e2eSaved ?? []).join(",");
  },
  // A count of renders no marker captures goes on over three refreshes.
  "/state": async (seen) => {
    seen.first = text("#count");
    const counts = [];
    for (const want of ["2", "3", "4"]) {
      one("#again").click();
      await until(() => text("#count") === want, `the count ${want}`);
      counts.push(text("#count"));
    }
    seen.counts = counts.join(",");
  },
  "/debounce": async (seen) => {
    const field = one("#search");
    field.focus();
    for (const key of "golang") {
      field.setRangeText(key, field.selectionStart, field.selectionEnd, "end");
      field.dispatchEvent(new Event("input", { bubbles: true }));
      await wait(50);
    }
    seen.noRequestWhileTyping = shardRequests() === 0;
    await until(() => text("#query") === "golang", "the render for golang");
    await wait(500);
    seen.shown = text("#query");
    seen.searchRequests = shardRequests();
  },
  // Driven over the DevTools Protocol (TestShardsInTheBrowser, oneTask).
  "/oneTask": async () => {},
  "/poll": async (seen) => {
    const ticks = () => Number(text("#ticks"));
    await until(() => ticks() >= 3, "two polls");
    seen.polled = true;
    globalThis.e2eHidden = true;
    document.dispatchEvent(new Event("visibilitychange"));
    // A poll under way when the document hid may still land.
    await wait(1500);
    const hiddenAt = ticks();
    await wait(4000);
    seen.pollsWhileHidden = ticks() - hiddenAt;
    globalThis.e2eHidden = false;
    document.dispatchEvent(new Event("visibilitychange"));
    await until(() => ticks() > hiddenAt, "a poll after showing");
    seen.resumed = true;
  },
  // Chrome under --dump-dom renders no frames, so IntersectionObserver never
  // reports there; in real time (?real) the part is scrolled into view.
  "/lazy": async (seen) => {
    await wait(300);
    seen.waitsBelowTheFold = shardRequests() === 0 && document.querySelector("#far") === null && text("#farFallback") === "later";
    if (location.search !== "?real") return;
    one("#farFallback").scrollIntoView();
    await until(() => document.querySelector("#far") !== null, "the lazy shard's content");
    seen.loadedWhenNear = text("#far");
  },
  "/defer": async (seen) => {
    await until(() => document.querySelector("#slow") !== null, "the slow shard's content");
    seen.slowLoaded = text("#slow");
    seen.slowFallbackGone = document.querySelector("#slowFallback") === null;
    await until(() => globalThis.e2eErrors.some((e) => e.includes("shard e2eShards.broken failed")), "the failure's report");
    await wait(100);
    seen.brokenFallback = text("#brokenFallback");
    seen.brokenReports = reported("shard e2eShards.broken failed");
  },
};

const seen = {};
try {
  // The deferred page is looked at before e2eReady: the runtime asks for its
  // shards before it is ready, and while a request is under way Chrome's
  // virtual time stands still, so e2eReady's timers would wait for the
  // answer. The server holds the slow shard's answer until the release.
  if (location.pathname === "/defer") {
    seen.fallbackFirst = document.querySelector("#slowFallback") !== null && document.querySelector("#slow") === null;
    await fetch("/e2e/releaseSlow", { method: "POST" });
  }
  seen.ready = await e2eReady();
  await pages[location.pathname](seen);
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;

// In real time the result is posted to the test (realTimeResult).
if (location.search === "?real") await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
