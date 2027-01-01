// Driver of the admin part, run from the home page by TestAdminInTheBrowser,
// once with each navigation driver. RequireAdmin answers a signed-out
// visitor with a redirect, which the runtime follows for a link, a
// procedure call and a shard request alike.

import { at, click, one, seen, text, type, untilFetched } from "./lib.js";

// signIn signs ada in on the sign-in page, which redirects back.
const signIn = async () => {
  await type("#signin .name", "ada");
  await type("#signin .password", "secret");
  await click("#signin .submit");
  return at("/admin", "#admin");
};

// expire ends the session on the server, as a session that runs out would:
// the sign-out form's submission, from outside the page.
const expire = () =>
  fetch("/account?_form=account.signOut", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded", "X-Templstack-Request": "1" },
    body: "",
  }).then((response) => response.status === 204);

// shardAnswers counts the shard requests answered so far.
const shardAnswers = () => performance.getEntriesByType("resource").filter((entry) => entry.name.includes("/_templstack/shard/")).length;

export default async () => {
  const start = history.length;
  const entries = () => history.length - start;

  // A signed-out link to /admin: the middleware's redirect shows the
  // sign-in page in place, in the link's entry.
  one('nav a[href="/admin"]').click();
  seen.linkGuard = await at("/signin?next=%2Fadmin", "#signin");
  seen.linkEntries = entries();

  // Signed in, the page, the procedure and the shard see the user the
  // middleware handed on.
  seen.signedIn = await signIn();
  seen.who = text(".admin-who");
  await click("#admin .purge");
  seen.purged = await untilFetched(() => text("#admin .result") === "purged by ada");
  // The count in the stats follows its signal in the browser, ahead of the
  // shard's request: that one must be answered before the session ends, or
  // its redirect races the procedure's below.
  const answered = shardAnswers();
  await click("#admin .refresh");
  seen.refreshed = await untilFetched(() => shardAnswers() > answered && text("#admin .stats") === "Stats for ada, refreshed 1 times.");

  // The session ends; a procedure click lands on the sign-in page, the
  // button disabled while the call and the navigation are under way: the
  // button of the page left still is, since nothing updates it after. Released
  // any earlier, it would have been enabled again.
  seen.expired = await expire();
  const purge = one("#admin .purge");
  purge.click();
  seen.procedureGuard = await at("/signin?next=%2Fadmin", "#signin");
  seen.pendingHeld = purge.disabled && !purge.isConnected;

  // Again, and a shard update after the session ended: the sign-in page
  // replaces the entry of /admin.
  seen.signedInAgain = await signIn();
  seen.expiredAgain = await expire();
  const before = entries();
  await click("#admin .refresh");
  seen.shardGuard = await at("/signin?next=%2Fadmin", "#signin");
  seen.shardReplaced = entries() === before;
};
