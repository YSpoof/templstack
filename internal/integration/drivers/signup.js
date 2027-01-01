// Driver of the sign-up form, run from the home page by
// TestFormsInTheBrowser, once with each navigation driver. It submits the
// form in place: errors in place with focus on the first field in error,
// the typed values kept, pending during the hop, a double click sending
// once, the redirect followed in place.

import { at, one, seen, text, type, untilFetched } from "./lib.js";

const field = (name) => `#signup input[name="${name}"]`;

export default async () => {
  one('a[href="/signup"]').click();
  seen.page = await at("/signup", "#signup");
  const start = history.length;
  const posts = () => performance.getEntriesByType("resource").filter((entry) => entry.name.includes("_form=integration.signUp")).length;
  performance.clearResourceTimings();

  // Errors in place: the city and the terms are missing. A double click
  // sends once; the button is disabled while the submission is under way.
  await type(field("Name"), "ada");
  await type(field("Age"), "14");
  one(field("Name")).focus();
  one("#signup .submit").click();
  one("#signup .submit").click();
  // A microtask, not a timer: the bindings have updated and no answer can
  // have arrived.
  await null;
  seen.pendingDuringHop = one("#signup .submit").disabled;
  seen.errorsInPlace = await untilFetched(() => text("#signup .city-error") === "is required" && text("#signup .terms-error") === "must be accepted");
  seen.focus = document.activeElement?.getAttribute("name");
  seen.kept = one(field("Name")).value;
  seen.sentOnce = posts() === 1;

  // The form's own error: the name is taken.
  await type(field("Address.City"), "Lisbon");
  one(field("Terms")).click();
  one("#signup .submit").click();
  seen.formError = await untilFetched(() => text("#signup .form-error") === "This name is taken: try another." && text("#signup .city-error") === "");

  // Success: the redirect is followed in place, one entry added.
  await type(field("Name"), "linus");
  one("#signup .submit").click();
  seen.redirected = await at("/signup?welcome=linus", ".welcome");
  seen.welcome = text(".welcome");
  seen.entries = history.length - start;
  seen.posts = posts();

  // The theme form: a button's value sets the cookie, the answer redirects
  // back to the page, which reads it.
  one('nav a[href="/"]').click();
  await at("/", "p.more");
  one('a[href="/theme"]').click();
  await at("/theme", "#theme");
  one("#theme .dark").click();
  seen.themeDark = await untilFetched(() => text("#theme .current") === "This visitor's theme is dark.");
};
