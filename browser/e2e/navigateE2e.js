// End-to-end driver for client-side navigation. navigate_e2e_test.go adds
// this script to every page; it runs on the first page, follows links like a
// person would and writes what it saw into <pre id="e2e">. Pages reached in
// place keep this script's element inert, so a second run means a document
// was loaded. Steps that end in a document load are not here: any document
// load started by a script keeps Chrome from ever dumping the page with
// --dump-dom and --virtual-time-budget (tried with location.assign alone).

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
const text = (selector) => one(selector).textContent.trim();
// description returns the contents of the head's description meta elements,
// joined with "|": "" for none.
const description = () => Array.from(document.head.querySelectorAll('meta[name="description"]'), (m) => m.content).join("|");
const counts = async () => (await fetch("/e2e/counts")).json();

// navigated runs action and resolves with the path of the next in-place
// navigation, or "timeout".
const navigated = async (action) => {
  const { promise, resolve } = Promise.withResolvers();
  const listener = (event) => resolve(new URL(event.detail.url).pathname);
  document.addEventListener("templstack:navigate", listener, { once: true });
  const timer = setTimeout(() => resolve("timeout"), 5000);
  action();
  const path = await promise;
  clearTimeout(timer);
  document.removeEventListener("templstack:navigate", listener);
  return path;
};

// leftAlone clicks selector with the given event fields and reports whether
// the runtime left the click to the browser. The window listener runs after
// the runtime's document listener and then stops the real navigation.
const leftAlone = (selector, fields = {}) => {
  let untouched = false;
  const listener = (event) => {
    untouched = !event.defaultPrevented;
    event.preventDefault();
  };
  window.addEventListener("click", listener, { once: true });
  one(selector).dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, button: 0, ...fields }));
  window.removeEventListener("click", listener);
  return untouched;
};

const hover = (selector) => one(selector).dispatchEvent(new PointerEvent("pointerover", { bubbles: true }));

// go follows a plain link to path, made for the purpose, and resolves with
// the path of the next in-place navigation. The link is put outside the
// body, so its click does not reach handlers bound on the body.
const go = (path) => {
  const link = document.createElement("a");
  link.href = path;
  document.documentElement.append(link);
  return navigated(() => link.click());
};

// requested resolves with the number of requests for path once it reaches
// want, or after two seconds.
const requested = async (path, want) => {
  let n = 0;
  for (let i = 0; i < 200 && n < want; i++) {
    await wait(10);
    n = (await counts())[path] ?? 0;
  }
  return n;
};

// followed clicks a plain link to path and resolves with the number of
// requests for path once it reaches want.
const followed = async (path, want) => {
  const link = document.createElement("a");
  link.href = path;
  document.documentElement.append(link);
  link.click();
  const n = await requested(path, want);
  link.remove();
  return n;
};

// popstated runs action and resolves with the scroll position seen when the
// next popstate arrived, recorded by the test's recorder script, whose
// listener comes before the runtime's.
const popstated = async (action) => {
  const seen = globalThis.e2ePopstateScroll.length;
  action();
  for (let i = 0; i < 100 && globalThis.e2ePopstateScroll.length === seen; i++) await wait(10);
  // null: no popstate came.
  return globalThis.e2ePopstateScroll.length === seen ? null : globalThis.e2ePopstateScroll.at(-1);
};

const ready = async () => {
  return e2eReady();
};

const write = (seen) => {
  const out = document.createElement("pre");
  out.id = "e2e";
  out.textContent = JSON.stringify(seen);
  document.body.append(out);
};

// first runs on /a, the document the test opens.
const first = async (seen) => {
  if (location.pathname !== "/a") throw new Error(`a document was loaded at ${location.pathname}`);
  seen.ready = await ready();
  window.e2eMarker = true;
  // A style added to the head after the start (a component library): every
  // navigation below still happens in place.
  const injected = document.createElement("style");
  injected.textContent = ".injected { color: red; }";
  document.head.append(injected);

  // Scenarios "Hover without the attribute" and "Turned off below".
  hover("#never");
  await wait(300);
  hover("#preloadOff");
  await wait(300);
  seen.neverRequested = (await counts())["/never"] ?? 0;

  // Requirement "Ordinary browser behavior is kept".
  seen.controlClickLeftAlone = leftAlone("#toB", { ctrlKey: true });

  // Scenarios "Link to a path not in the list" and "Link inside an excluded
  // navigation": the browser follows them. Both answer 204, so the document
  // stays; the server tells whether the runtime fetched them.
  for (const name of ["outside", "reloading"]) {
    one(`#${name}`).click();
    let requested = 0;
    for (let i = 0; i < 100 && requested === 0; i++) {
      await wait(10);
      requested = (await counts())[`/${name}`] ?? 0;
    }
    seen[`${name}Requested`] = requested;
  }
  seen.markerAfterBrowserLinks = window.e2eMarker === true;

  // Scenarios "Hover with preload" and "Plain link to a listed page".
  hover("#toB");
  await wait(300);
  // Proof that the prefetch ran before the click.
  seen.requestsForBHovered = (await counts())["/b"] ?? 0;
  seen.pathAfterClick = await navigated(() => one("#toB").click());
  seen.addressAfterClick = location.pathname;
  seen.titleAfterClick = document.title;
  seen.descriptionAfterClick = description();
  seen.headingAfterClick = text("h1");
  seen.bodyClassAfterClick = document.body.className;
  seen.elementsAfterClick = document.body.children.length;
  seen.markerAfterClick = window.e2eMarker === true;
  seen.requestsForB = (await counts())["/b"] ?? 0;

  // Scenario "New page is interactive".
  seen.countBefore = text("#count");
  one("#plus").click();
  await wait(0);
  seen.countAfter = text("#count");

  // Scenario "Back".
  seen.pathAfterBack = await navigated(() => history.back());
  seen.addressAfterBack = location.pathname;
  seen.titleAfterBack = document.title;
  seen.descriptionAfterBack = description();
  seen.headingAfterBack = text("h1");
  seen.bodyClassAfterBack = document.body.className;
  seen.markerAfterBack = window.e2eMarker === true;

  // Scenario "Not-found page".
  seen.pathMissing = await navigated(() => one("#missing").click());
  seen.addressMissing = location.pathname;
  seen.headingMissing = text("h1");
  seen.markerMissing = window.e2eMarker === true;
  seen.titleMissing = document.title;
  seen.descriptionMissing = description();
  seen.injectedStays = injected.parentNode === document.head;

  // a. Back restores the scroll position of a tall page.
  await go("/tall");
  window.scrollTo(0, 1200);
  await wait(50);
  seen.scrollBeforeLink = window.scrollY;
  await go("/tall2");
  seen.scrollAfterLink = window.scrollY;
  window.scrollTo(0, 700);
  await wait(50);
  seen.pathTallBack = await navigated(() => history.back());
  seen.scrollAtTallBackPopstate = globalThis.e2ePopstateScroll.at(-1);
  seen.scrollAfterBack = window.scrollY;
  seen.pathForwardTall2 = await navigated(() => history.forward());
  seen.scrollAfterForward = window.scrollY;
  await navigated(() => history.back());
  // Positions in this test come from reading the position; whether Chrome
  // dispatches scroll events under virtual time varies from run to run, so
  // the scroll listener is not what this step proves.

  // b. A fragment link of the shown page, then back and forward.
  window.scrollTo(0, 0);
  await wait(50);
  const middle = () => Math.round(one("#middle").getBoundingClientRect().top + window.scrollY);
  seen.scrollAtFragmentPopstate = await popstated(() => one("#frag").click());
  await wait(50);
  seen.atMiddleAfterFragment = window.scrollY === middle();
  seen.scrollAtBackPopstate = await popstated(() => history.back());
  await wait(50);
  seen.scrollAfterFragmentBack = window.scrollY;
  seen.scrollAtForwardPopstate = await popstated(() => history.forward());
  await wait(50);
  seen.atMiddleAfterForward = window.scrollY === middle();
  seen.markerAfterFragments = window.e2eMarker === true;

  // c. Two quick clicks; the first destination answers late.
  const paths = [];
  const collect = (event) => paths.push(new URL(event.detail.url).pathname);
  document.addEventListener("templstack:navigate", collect);
  const slow = document.createElement("a");
  slow.href = "/slow";
  document.body.append(slow);
  slow.click();
  seen.pathAfterTwoClicks = await go("/b");
  await wait(800); // longer than the slow answer takes
  document.removeEventListener("templstack:navigate", collect);
  seen.navigationsInTwoClicks = paths;
  seen.headingAfterTwoClicks = text("h1");

  // d. A link that the server redirects: the runtime does not follow the
  // redirect; the browser loads the link as a document (answered with 204
  // here, so the page stays).
  const redirectWarnings = globalThis.e2eErrors.length;
  const before = location.pathname;
  seen.redirectRequests = await followed("/redirect", 2);
  seen.redirectStayed = location.pathname === before;
  seen.redirectWarned = globalThis.e2eErrors.splice(redirectWarnings).some((line) => line.includes("answers with a redirect"));

  // e. A handler bound on the body goes with the old body.
  await go("/e");
  const oldBody = document.body;
  const errors = globalThis.e2eErrors.length;
  oldBody.click();
  seen.bodyHandlerFiredBefore = globalThis.e2eErrors.length === errors + 1;
  globalThis.e2eErrors.length = errors; // expected; not a failure
  await go("/b");
  oldBody.click();
  seen.oldBodyHandlerFiredAfter = globalThis.e2eErrors.length !== errors;

  // A path two levels below the rest pattern /deep/{...}.
  seen.pathDeep = await go("/deep/x/y");
  seen.headingDeep = text("h1");
  seen.markerDeep = window.e2eMarker === true;

  // f. Responses that are not pages of this build: the runtime refuses
  // them and the browser loads them as documents, which the server answers
  // with 204, so the page stays and the driver goes on.
  const warnings = globalThis.e2eErrors.length;
  seen.refused = {};
  for (const path of ["/noHeader", "/attachment", "/otherBuild"]) {
    const requests = await followed(path, 2);
    seen.refused[path] = { requests, shown: document.querySelector("#foreign") !== null, marker: window.e2eMarker === true };
  }
  // The pending marks are gone before the document load (add-pending-state):
  // the page that stays shows none.
  const refusedLink = document.createElement("a");
  refusedLink.href = "/noHeader";
  document.body.append(refusedLink);
  refusedLink.click();
  await requested("/noHeader", 4);
  seen.marksAfterDocumentLoad = [document.documentElement.hasAttribute("data-templstack-pending"), refusedLink.hasAttribute("data-templstack-pending")];
  refusedLink.remove();
  // The runtime warns before each document load: expected here.
  seen.refusedWarnings = globalThis.e2eErrors.splice(warnings).filter((line) => line.includes("loading the page instead")).length;

  // g. A link inside an open shadow root: followed in place, one entry
  // added.
  const host = document.createElement("div");
  host.attachShadow({ mode: "open" }).innerHTML = '<a href="/shadow">In a shadow root</a>';
  document.body.append(host);
  const entriesBeforeShadow = history.length;
  seen.shadowPath = await navigated(() => host.shadowRoot.querySelector("a").click());
  seen.shadowHeading = text("h1");
  // Chrome keeps at most 50 entries; the steps before made about ten, and
  // the document loads answered with 204 make none.
  seen.shadowAdded = history.length - entriesBeforeShadow;
  seen.shadowRequests = await requested("/shadow", 1);
  await wait(300); // time for a request it should not make
  seen.shadowMarker = window.e2eMarker === true;
  // The steps below need no particular page: /shadow has the head of every
  // page, as the one before had.
  // A link inside a closed shadow root, which a click does not show: the
  // browser's.
  const closedHost = document.createElement("div");
  const closed = closedHost.attachShadow({ mode: "closed" });
  closed.innerHTML = '<a href="/shadowClosed">In a closed shadow root</a>';
  document.body.append(closedHost);
  closed.querySelector("a").click();
  seen.closedShadowRequests = await requested("/shadowClosed", 1);
  await wait(300);
  seen.closedShadowMarker = window.e2eMarker === true;
  closedHost.remove();

  // A path a page pattern covers and a ! entry names: the browser's.
  seen.feedRequests = await followed("/feeds/rss", 1);
  await wait(300); // time for a request it should not make

  // A destination whose head has another inline style: a document load.
  const bareWarnings = globalThis.e2eErrors.length;
  seen.bareRequests = await followed("/bare", 2);
  seen.bareShown = document.body.className === "bare";
  globalThis.e2eErrors.splice(bareWarnings); // the runtime's warning before the load: expected

  // h. Prefetch triggers: a long list of visible links, all in the
  // viewport, is fetched ahead 8 at most (the server checks two at a time).
  await go("/list");
  const items = async () => Object.entries(await counts()).reduce((n, [path, count]) => n + (/^\/items\/\d+$/.test(path) ? count : 0), 0);
  let visible = 0;
  for (let i = 0; i < 300 && visible < 8; i++) {
    await wait(10);
    visible = await items();
  }
  seen.visibleRequested = visible;
  await wait(600); // time for requests it should not make
  seen.visibleAfterWait = await items();
  // A focus a script gives without any pointer input before is shown as the
  // keyboard's (:focus-visible), as tabbing to the link would be.
  const tab = one("#tab");
  tab.focus();
  seen.focusVisible = tab.matches(":focus-visible");
  seen.focusRequested = await requested("/items/tab", 1);
  // A click on a fetched item uses the page fetched ahead: the newest of
  // them, as the focus above made a ninth page, which dropped the oldest.
  seen.pathItem = await navigated(() => one("#item7").click());
  seen.headingItem = text("h1");
  seen.itemAfterClick = (await counts())["/items/7"] ?? 0;
};

// The driver that ran, as the runtime names it in its templstack:navigate event.
document.addEventListener("templstack:navigate", (event) => (globalThis.e2eDriver ??= event.detail.driver));

const seen = {};
try {
  await first(seen);
} catch (error) {
  seen.failure = String(error);
}
seen.driver = globalThis.e2eDriver;
seen.consoleErrors = globalThis.e2eErrors;
write(seen);
