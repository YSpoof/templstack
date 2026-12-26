// Driver of the later pages, run from the home page by TestMoreInTheBrowser,
// once with each navigation driver, signed in as ada: chosen statuses on
// /staff, a redirect rule followed in place, a stream.

import { one, seen, text, untilFetched, visit as visitLink, wait } from "./lib.js";

// visit follows the navigation's link to path; visitMore follows the home
// page's link to path.
const visit = (path, ready) => visitLink(`nav a[href="${path}"]`, path, ready);
const visitMore = (path, ready) => visitLink(`p.more a[href="${path}"]`, path, ready);

// refusal is the console line of the refused join, reported as every
// failed call is.
const refusal = (line) => line.includes("procedure staff.join failed: status 409");

export default async () => {
  // Chosen statuses: the staff room's guard fails with 403 for ada, who is
  // signed in but does not lead the team, and the error page of staff is
  // shown in place in a new entry; the procedure join refuses a name on the
  // team with 409.
  await visit("/staff", "#staff");
  const before = history.length;
  one("#staff .admin").click();
  seen.staffRoomInPlace = (await untilFetched(() => location.pathname === "/staff/admin" && document.querySelector(".refused") !== null)) && window.e2eMarker === "kept";
  await wait(20);
  seen.staffRoomRefused = text(".refused");
  seen.staffRoomEntries = history.length - before;
  seen.staffRoomHasNavigation = document.querySelector('nav a[href="/staff"]') !== null;
  one("main .team").click();
  seen.staffBack = (await untilFetched(() => location.pathname === "/staff" && document.querySelector("#staff") !== null)) && window.e2eMarker === "kept";
  await wait(20);
  const name = one("#staff .name");
  name.value = "ada";
  name.dispatchEvent(new Event("input", { bubbles: true }));
  await wait(0);
  one("#staff .join").click();
  await untilFetched(() => text("#staff .failed") !== "");
  seen.joinRefused = text("#staff .failed");
  seen.joinedAfterRefusal = text("#staff .joined");
  name.value = "linus";
  name.dispatchEvent(new Event("input", { bubbles: true }));
  await wait(0);
  one("#staff .join").click();
  await untilFetched(() => text("#staff .joined") !== "");
  seen.joined = text("#staff .joined");
  seen.joinFailedCleared = text("#staff .failed");
  seen.joinReported = globalThis.e2eErrors.filter(refusal).length;
  globalThis.e2eErrors = globalThis.e2eErrors.filter((line) => !refusal(line));

  // A redirect rule over the page pattern /posts/{id}: the runtime fetches
  // /posts/latest as a page, gets the rule's 204 and shows /posts/3 in place.
  const latest = document.createElement("a");
  latest.href = "/posts/latest";
  latest.textContent = "latest";
  one("main").append(latest);
  latest.click();
  seen.latestInPlace = (await untilFetched(() => location.pathname === "/posts/3" && document.querySelector("#post-3") !== null)) && window.e2eMarker === "kept";

  // A stream fills the list word by word, then ends.
  await visit("/", "p.more");
  await visitMore("/stream", "#stream");
  const query = one("#stream .query");
  query.value = "te";
  query.dispatchEvent(new Event("input", { bubbles: true }));
  await untilFetched(() => text("#stream .done") === "done");
  seen.streamed = text("#stream .found");
};
