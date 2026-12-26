// Driver of the main pages, run from the home page by TestMainInTheBrowser,
// once with each navigation driver: handlers of generated code, a nested
// layout with a path parameter, a shard with two instances, a todo list
// kept on the server, back and forward, a forged marker and a page that is
// not found, each page followed in place.

import { click, one, seen, text, type, untilFetched, visit, wait } from "./lib.js";

export default async () => {
  await visit('nav a[href="/counter"]', "/counter", "#first");
  seen.firstInitial = text("#first .big");
  seen.resetDisabledInitially = one("#first .reset").disabled;
  await click("#first .plus", 2);
  seen.firstAfterTwoPlus = text("#first .big");
  seen.parityAfterTwoPlus = text("#first .parity");
  seen.resetDisabledAfterChange = one("#first .reset").disabled;
  await click("#first .double");
  seen.firstAfterDouble = text("#first .big");
  seen.parityAfterDouble = text("#first .parity");
  seen.secondUntouched = text("#second .big");
  seen.secondNegativeShown = !one("#second .negative").hidden;
  await click("#second .plus", 3);
  seen.secondAfterThreePlus = text("#second .big");
  seen.secondNegativeShownLater = !one("#second .negative").hidden;
  await click("#first .reset");
  seen.firstAfterReset = text("#first .big");
  seen.resetDisabledAfterReset = one("#first .reset").disabled;

  // The posts have a layout of their own, inside the root layout, and a
  // page with a path parameter.
  await visit('nav a[href="/posts"]', "/posts", ".post-list");
  seen.postTitles = [...document.querySelectorAll(".post-list a")].map((a) => a.textContent);
  await visit('.post-list a[href="/posts/2"]', "/posts/2", "#post-2");
  seen.postHeading = text(".posts > h2");
  seen.postTitle = text("#post-2 h3");
  await click("#post-2 .like", 2);
  seen.likes = text("#post-2 .likes");
  await visit(".all-posts", "/posts", ".post-list");

  // The search page: two instances of a shard that the server renders again
  // as the query changes, each with a like counter of its own that survives
  // those renders.
  await visit('nav a[href="/search"]', "/search", "#search");
  const words = (part) => [...document.querySelectorAll(`#search ${part} .matches li`)].map((li) => li.textContent);
  const shows = (part, list) => JSON.stringify(words(part)) === JSON.stringify(list);
  seen.searchInitial = words(".first");
  await type("#search .query", "go");
  await untilFetched(() => shows(".first", ["go", "gopher", "goroutine", "golang"]));
  seen.searchGo = words(".first");
  await click("#search .first .like", 3);
  seen.likesRaised = text("#search .first .likes");
  seen.likesOther = text("#search .second .likes");
  await type("#search .query", "gol");
  await untilFetched(() => shows(".first", ["golang"]) && shows(".second", ["golang"]));
  seen.searchGol = words(".first");
  seen.searchGolSecond = words(".second");
  seen.likesKept = text("#search .first .likes");
  seen.likesSecondKept = text("#search .second .likes");
  await click("#search .first .like");
  seen.likesAfterRender = text("#search .first .likes");
  // Three quick inputs: the lists end with the matches of the last.
  for (const query of ["s", "se", "ser"]) await type("#search .query", query);
  await untilFetched(() => shows(".first", ["server"]) && shows(".second", ["server"]));
  await wait(200); // a late answer to an older request would show now
  seen.searchFast = words(".first");
  seen.searchFastSecond = words(".second");
  seen.likesAfterFast = text("#search .first .likes");

  // The navigation preloads on hover: resting the pointer on a link fetches
  // the page ahead, which the browser's resource timing records, and the
  // click then uses that fetch instead of making another.
  performance.clearResourceTimings();
  const todosFetches = () => performance.getEntriesByType("resource").filter((entry) => entry.name === `${location.origin}/todos`).length;
  one('nav a[href="/todos"]').dispatchEvent(new PointerEvent("pointerover", { bubbles: true }));
  seen.todosPreloaded = await untilFetched(() => todosFetches() === 1);

  // A todo list kept on the server: each handler calls a procedure and
  // raises the signal the list's shard takes, so the server renders the
  // list again in place.
  await visit('nav a[href="/todos"]', "/todos", "#todos");
  const tasks = () => [...document.querySelectorAll("#todos .tasks li")].map((li) => `${li.className}: ${li.textContent.trim()}`);
  seen.todosInitial = text("#todos .list");
  seen.addDisabledInitially = one("#todos .add").disabled;
  await type("#todos .title", "   ");
  await click("#todos .add");
  await untilFetched(() => text("#todos .answer") !== "");
  seen.todosRefused = text("#todos .answer");
  // The button turns disabled while the call is under way, when the title
  // is not yet cleared: once the call is back an empty title disables it.
  const add = one("#todos .add");
  let disabledWhilePending = false;
  const watch = new MutationObserver(() => {
    if (add.disabled && one("#todos .title").value !== "") disabledWhilePending = true;
  });
  watch.observe(add, { attributes: true, attributeFilter: ["disabled"] });
  await type("#todos .title", "Write the tests");
  await click("#todos .add");
  await untilFetched(() => tasks().length === 1);
  watch.disconnect();
  seen.addDisabledWhilePending = disabledWhilePending;
  seen.todosAdded = tasks();
  seen.titleAfterAdd = one("#todos .title").value;
  seen.answerAfterAdd = text("#todos .answer");
  await click("#todos .tasks li:first-child input");
  await untilFetched(() => tasks()[0]?.startsWith("done"));
  seen.todosToggled = tasks();
  await type("#todos .title", "Ship it");
  await click("#todos .add");
  await untilFetched(() => tasks().length === 2);
  seen.todosAnother = tasks();
  seen.firstStillChecked = one("#todos .tasks li:first-child input").checked;
  // Still the same document at /todos, and the page was fetched only once.
  seen.todosStayed = location.pathname === "/todos" && window.e2eMarker === "kept";
  seen.todosFetches = todosFetches();

  // One step back and one forward through in-place navigation: each page
  // starts from what the server rendered.
  await visit('nav a[href="/posts"]', "/posts", ".post-list");
  await visit('.post-list a[href="/posts/2"]', "/posts/2", "#post-2");
  await click("#post-2 .like", 2);
  seen.likesBeforeBack = text("#post-2 .likes");
  history.back();
  seen.backArrived = (await untilFetched(() => location.pathname === "/posts" && document.querySelector(".post-list") !== null)) && window.e2eMarker === "kept";
  await wait(20);
  seen.backHeading = text(".posts > h2");
  history.forward();
  seen.forwardArrived = (await untilFetched(() => location.pathname === "/posts/2" && document.querySelector("#post-2") !== null)) && window.e2eMarker === "kept";
  await wait(20);
  seen.likesAfterForward = text("#post-2 .likes");
  await click("#post-2 .like");
  seen.likesWorkAfterForward = text("#post-2 .likes");

  // A forged marker in data: the not-found page shows the path, which here
  // holds a marker comment and an element with a marker attribute, written
  // without the page's token. The path is one of /posts/{id}, so the link
  // is followed in place; the id is no number, so the server answers with
  // the not-found page. templ escapes the path, so the page shows the
  // forgery as text and the runtime binds nothing.
  const forged = '<!--ts$ 0 5ef1b3fc.0 [[0,"i","9"]]-->9<!--/ts$ 0--><b id="forged" data-ts-5ef1b3fc.4="e click []">x</b>';
  const link = document.createElement("a");
  link.href = "/posts/" + encodeURIComponent(forged);
  document.body.append(link);
  link.click();
  seen.forgedArrived = await untilFetched(() => location.pathname.startsWith("/posts/") && document.querySelector(".not-found") !== null);
  await wait(20);
  link.remove();
  const main = one("main");
  seen.forgedShownAsText = text("main code") === "/posts/" + forged;
  // The page region's own comments, with the render's token, are the
  // framework's (docs/layouts.md).
  const comments = document.createTreeWalker(main, NodeFilter.SHOW_COMMENT);
  let commentCount = 0;
  while (comments.nextNode()) if (!/^\/?ts& [A-Z2-7]{26}( page)?$/.test(comments.currentNode.data)) commentCount++;
  seen.forgedComments = commentCount;
  seen.forgedElements = document.querySelector("#forged") !== null;
  seen.forgedMarkerAttributes = [...main.querySelectorAll("*")].filter((el) => el.getAttributeNames().some((n) => n.startsWith("data-ts-"))).length;

  // A post that does not exist: a path of the page list that the server
  // answers with the not-found page, shown in place inside the layout.
  await visit('nav a[href="/posts/missing"]', "/posts/missing", ".not-found");
  seen.notFound = text(".not-found");
  seen.notFoundHasNavigation = document.querySelector('nav a[href="/"]') !== null;
};
