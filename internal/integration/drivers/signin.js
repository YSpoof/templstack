// Driver of the sign-in, run from the home page by TestSignInInTheBrowser,
// once with each navigation driver. It follows the redirects of a layout
// guard, the sign-in and sign-out forms, the sign-in procedure and a page
// that moved, and navigates with ui.Go and ui.Back.

import { at, click, one, seen, text, type, untilFetched, wait } from "./lib.js";

export default async () => {
  const start = history.length;
  const entries = () => history.length - start;

  // A layout guard reached by a link: /account redirects to the sign-in
  // page, shown in place in the link's own entry.
  one('nav a[href="/account"]').click();
  seen.guard = await at("/signin?next=%2Faccount", "#signin");
  seen.guardEntries = entries();

  // A wrong password: the form's error shows in place.
  await type("#signin .name", "ada");
  await type("#signin .password", "wrong");
  await click("#signin .submit");
  seen.wrongShown = await untilFetched(() => text("#signin .wrong") === "Wrong password.");

  // The link to /account is fetched ahead while signed out: its answer is
  // the guard's redirect. The sign-in forgets it, so /account is asked for
  // again (signedIn below is the page, not the sign-in form).
  performance.clearResourceTimings();
  const accountFetches = () => performance.getEntriesByType("resource").filter((entry) => entry.name === `${location.origin}/account`).length;
  one('nav a[href="/account"]').dispatchEvent(new PointerEvent("pointerover", { bubbles: true }));
  seen.prefetchedSignedOut = await untilFetched(() => accountFetches() === 1);
  one('nav a[href="/account"]').dispatchEvent(new PointerEvent("pointerout", { bubbles: true }));

  // The right one: the form's answer redirects back to /account. The
  // button stays disabled while the submission and the navigation are under
  // way, and one entry is added.
  await type("#signin .password", "secret");
  const submit = one("#signin .submit");
  submit.click();
  seen.signedIn = await at("/account", "#account");
  // The button of the page left keeps what it last showed: released before
  // the destination was shown, it would have been enabled again.
  seen.disabledWhilePending = submit.disabled && !submit.isConnected;
  seen.fetchedAgain = accountFetches() === 2;
  seen.who = text(".who");
  seen.signedInEntries = entries();

  // ui.Go adds an entry; ui.Back goes back to it.
  await click("#account .settings");
  seen.settings = await at("/account/settings", "#settings");
  seen.settingsEntries = entries();
  await click("#settings .back");
  seen.back = await at("/account", "#account");

  // Sign out, a form: its answer redirects to /signin, a new entry. Back
  // goes to the entry of /account, a page that now redirects: it ends on
  // the guard's sign-in page, in place, and never shows the signed-in page
  // again; the next link (home, below) shows the browser is not stuck.
  await click("#account .sign-out");
  seen.signedOut = await at("/signin", "#signin");
  seen.signedOutEntries = entries();
  history.back();
  await untilFetched(() => location.search === "?next=%2Faccount" && document.querySelector("#signin") !== null);
  await wait(500);
  seen.notPrivateAfterBack = document.querySelector("#signin") !== null && document.querySelector("#account") === null && window.e2eMarker === "kept";
  seen.backSignedOut = location.pathname + location.search === "/signin?next=%2Faccount" && document.querySelector("#account") === null;

  // A chain: /profile moved to /account, whose guard redirects to the
  // sign-in page; both redirects are followed in place.
  one('nav a[href="/"]').click();
  seen.home = await at("/", "p.server");
  one('nav a[href="/profile"]').click();
  seen.chain = await at("/signin?next=%2Faccount", "#signin");

  // The sign-in procedure, beside the form: it redirects back to /account.
  await type("#signinCall .name", "ada");
  await type("#signinCall .password", "secret");
  await click("#signinCall .submit");
  seen.callSignedIn = await at("/account", "#account");

  // A sign-out in another tab: a page fetched ahead before it is forgotten
  // when this tab is shown again, so the link shows the guard's answer. The
  // link to the page on screen is never fetched ahead: start from home.
  one('nav a[href="/"]').click();
  await at("/", "p.server");
  performance.clearResourceTimings();
  one('nav a[href="/account"]').dispatchEvent(new PointerEvent("pointerover", { bubbles: true }));
  seen.prefetchedSignedIn = await untilFetched(() => accountFetches() === 1);
  await fetch("/account?_form=account.signOut", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded", "X-Templstack-Request": "1" },
    body: "",
  });
  document.dispatchEvent(new Event("visibilitychange"));
  one('nav a[href="/account"]').click();
  seen.otherTab = await at("/signin?next=%2Faccount", "#signin");
};
