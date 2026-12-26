// Driver of the loading demo and the search with state, run from the home
// page by TestPendingInTheBrowser, once with each navigation driver. It
// follows links to a fast and a slow page, goes back, and types into a
// search whose shard renders slowly or fails.

import { at, one, seen, text, untilFetched } from "./lib.js";

const pending = "data-templstack-pending";
// ticks lets the microtasks run: the runtime's updates, but no timer. Under
// Chrome's virtual time a timer waits while a request is under way.
const ticks = async () => {
  for (let i = 0; i < 20; i++) await null;
};
// current lists the classes of the links of selector that carry
// aria-current="page".
const current = (selector) => [...document.querySelectorAll(`${selector} a[aria-current="page"]`)].map((a) => a.className);
const type = (value) => {
  const input = one("#searching .query");
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
};
const spinnerShown = () => !one("#searching .spinner").hidden;

export default async () => {
  const html = document.documentElement;
  // Every change of the html element's mark, in order.
  const documentMarks = [];
  new MutationObserver(() => documentMarks.push(html.hasAttribute(pending))).observe(html, { attributes: true, attributeFilter: [pending] });

  // A fast navigation: the document is never marked.
  const toLoading = document.createElement("a");
  toLoading.href = "/loading";
  document.body.append(toLoading);
  toLoading.click();
  seen.loading = await at("/loading", "#loading");
  seen.fastDocumentMarks = documentMarks.splice(0);
  seen.currentOnLoading = current("#loading");

  // A slow page: the link at once, both marks gone once the page is shown.
  // The document mark cannot show here: Chrome's virtual time, which the
  // test runs under, stands still while a request is under way, so the
  // 200 ms never pass during the fetch (node tests with a fake clock pin
  // them, browser/test/navigate.pending.test.mjs).
  const slow = one("#loading a.slow");
  slow.click();
  await ticks();
  seen.slowLinkMarked = slow.getAttribute(pending);
  seen.slowLinkSpinner = getComputedStyle(slow, "::after").content;
  seen.slow = await at("/loading/slow", "#slowPage");
  seen.marksAfterSlow = [html.hasAttribute(pending), slow.hasAttribute(pending)];
  seen.currentOnSlow = current("#slowPage");

  // Back, shown in place: no link is marked.
  history.back();
  seen.back = await at("/loading", "#loading");
  seen.markedAfterBack = document.querySelectorAll(`[${pending}]`).length;
  seen.currentAfterBack = current("#loading");

  // The search with state: the spinner while the shard renders again, the
  // failure text after a failed render, kept while the next one runs.
  one("#loading a.search").click();
  seen.searching = await at("/searching", "#searching");
  seen.spinnerInitially = spinnerShown();
  type("go");
  await ticks();
  seen.spinnerWhileSearching = spinnerShown();
  seen.searched = await untilFetched(() => !spinnerShown());
  seen.matches = [...document.querySelectorAll("#searching .matches li")].map((li) => li.textContent);
  type("fail");
  seen.failed = await untilFetched(() => text("#searching .failed") === "status 500");
  seen.spinnerAfterFailure = spinnerShown();
  seen.matchesAfterFailure = document.querySelectorAll("#searching .matches li").length;
  globalThis.e2eErrors.splice(0); // the runtime reports the failed render: expected
  type("golang");
  await ticks();
  seen.failureKeptWhileSearching = text("#searching .failed");
  seen.cleared = await untilFetched(() => !spinnerShown() && text("#searching .failed") === "");
};
