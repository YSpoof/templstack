// End-to-end driver of a navigation in place to a path that names nothing.
// missingaccept_e2e_test.go serves the home page, which links to
// /absent/path, and an error page for every other path under /absent/. On
// the home page the driver marks the window and the layout, clicks the link,
// reads what is on screen, fetches another missing path with fetch's own
// Accept and with Accept: text/html, goes Back, and posts what it saw to
// /e2e/result. On /absent/doc, a document load, it only reports the page.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check, tries = 500) => {
  for (let i = 0; i < tries && !check(); i++) await wait(10);
  return Boolean(check());
};

const text = (id) => document.getElementById(id)?.textContent ?? null;

const screen = () => ({
  path: location.pathname,
  heading: text("heading"),
  where: text("where"),
  layout: document.getElementById("layout")?.dataset.mark ?? null,
  marker: globalThis.e2eMarker ?? null,
});

const answer = async (response) => {
  const body = await response.text();
  return {
    status: response.status,
    type: response.headers.get("content-type"),
    cache: response.headers.get("cache-control"),
    vary: response.headers.get("vary"),
    body,
  };
};

const post = (seen) =>
  fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [], uncaught: globalThis.e2eUncaught ?? [] }) });

const seen = { ready: await e2eReady() };

if (location.pathname === "/absent/doc") {
  await post({ ...seen, ...screen() });
} else {
  globalThis.e2eMarker = "kept";
  document.getElementById("layout").dataset.mark = "kept";
  seen.home = screen();

  const { promise: navigated, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (e) => resolve({ url: new URL(e.detail.url).pathname, status: e.detail.status }), { once: true });
  const timer = setTimeout(() => resolve("timeout"), 8000);
  document.getElementById("toMissing").click();
  seen.event = await navigated;
  clearTimeout(timer);
  seen.inPlace = screen();

  seen.plain = await answer(await fetch("/absent/other"));
  const { body, ...html } = await answer(await fetch("/absent/other", { headers: { Accept: "text/html" } }));
  seen.html = { ...html, errorPage: body.includes('<h1 id="heading">Not found</h1>') && body.includes("Nothing lives at /absent/other.") };
  seen.afterFetches = screen();

  history.back();
  await until(() => location.pathname === "/" && text("heading") === "Home");
  seen.back = screen();

  await post(seen);
}
