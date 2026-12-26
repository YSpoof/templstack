// Driver of the notes, run after more.js by TestMoreInTheBrowser, once with
// each navigation driver: the leave guard, the tab bar that replaces the
// entry, the search form followed in place, and a link that keeps the
// scroll position. window.confirm answers from a queue and records what it
// was asked.

import { one, seen, text, typeAt, until, untilFetched, visit, wait } from "./lib.js";

export default async () => {
  const asked = [];
  const answers = [];
  window.confirm = (message) => {
    asked.push(message);
    return answers.shift() ?? true;
  };
  await visit('nav a[href="/"]', "/", "p.more");
  one('a[href="/notes/edit"]').click();
  await untilFetched(() => document.querySelector("form.note") !== null);
  await wait(20);
  const draft = one("form.note .text");
  draft.focus();
  typeAt(draft, "milk");
  await until(() => text("form.note .state") === "Not saved");
  const entries = history.length;
  answers.push(false);
  one(".tabs .tab-list").click();
  await wait(300);
  seen.guardRefused = location.pathname === "/notes/edit" && one("form.note .text") === draft && draft.value === "milk";
  answers.push(true);
  one(".tabs .tab-list").click();
  seen.guardAccepted = (await untilFetched(() => location.pathname === "/notes" && document.querySelector("form.search") !== null)) && window.e2eMarker === "kept";
  seen.guardAsked = asked.splice(0);
  seen.tabReplaced = history.length === entries;
  await wait(20);
  // A form whose handler prevents the submit is the handler's: the page
  // stays, the handler counts.
  one("form.counted").requestSubmit();
  await wait(300);
  seen.preventedStayed = location.pathname === "/notes" && location.search === "" && text("form.counted .count") === "1";
  // The search form, followed in place with its query. Its field is bound
  // with Debounce: submitted at once after typing, the form's data are the
  // field's, while the signal's write still waits.
  const notesQuery = one("form.search input[name=q]");
  notesQuery.focus();
  typeAt(notesQuery, "ada");
  one("form.search").requestSubmit();
  seen.searchInPlace = (await untilFetched(() => location.search === "?q=ada" && text("ul.found") === "Call Ada")) && window.e2eMarker === "kept";
  seen.searchEntries = history.length - entries;
  await wait(20);
  // Back while guarded: the History driver never asks; the Navigation API
  // driver asks where the browser lets the back be cancelled (confirm
  // accepts here, so the back goes on either way).
  one(".tabs .tab-edit").click();
  await untilFetched(() => document.querySelector("form.note") !== null);
  await wait(20);
  typeAt(one("form.note .text"), "eggs");
  await until(() => text("form.note .state") === "Not saved");
  history.back();
  seen.backWhileGuarded = (await untilFetched(() => location.pathname === "/notes" && document.querySelector("form.search") !== null)) && window.e2eMarker === "kept";
  seen.backAsked = asked.splice(0);
  await wait(20);
  // A link with data-templstack-noscroll keeps the position; a plain one
  // scrolls to the top. A stylesheet the test adopts, which the policy
  // allows and navigation keeps, makes every page tall enough.
  const tall = new CSSStyleSheet();
  tall.replaceSync("body { min-height: 5000px; }");
  document.adoptedStyleSheets = [...document.adoptedStyleSheets, tall];
  window.scrollTo(0, 600);
  await wait(50);
  const pager = document.createElement("a");
  pager.href = "/notes?q=e";
  pager.setAttribute("data-templstack-noscroll", "");
  one("main").append(pager);
  pager.click();
  // The address changes before the page is there: wait for the list too.
  await untilFetched(() => location.search === "?q=e" && !text("ul.found").includes("Call Ada"));
  await wait(50);
  seen.noscrollKept = window.scrollY;
  one(".tabs .tab-list").click();
  await untilFetched(() => location.search === "" && text("ul.found").includes("Call Ada"));
  await wait(50);
  seen.plainScrolled = window.scrollY;
  document.adoptedStyleSheets = document.adoptedStyleSheets.filter((sheet) => sheet !== tall);
};
