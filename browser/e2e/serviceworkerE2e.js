// End-to-end driver of the service worker (add-service-worker).
// serviceworker_e2e_test.go serves the page; each load is a step, counted in
// sessionStorage, and the last posts what every step saw to /e2e/result:
// 1. the worker installs and precaches; the server then refuses runtime
//    modules; 2. the page still boots, from the cache; the server's build
//    changes, and a call of the page is answered 412, which reloads it;
//    3. the reloaded page, loaded through the old worker, has the new
//    build's exprs.js, and the new worker replaces the old cache; the
//    wrapper goes; 4. the removing worker unregisters and empties the
//    caches.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check) => {
  for (let i = 0; i < 1500; i++) {
    if (await check()) return true;
    await wait(10);
  }
  return false;
};

const build = () => document.querySelector("script[data-templstack-build]").dataset.templstackBuild;
// runtimeDir is the runtime directory the page's script element loads from.
const runtimeDir = () => new URL(".", document.querySelector("script[data-templstack-build]").src).pathname;
// exprsName is the name by its content under which the page loads exprs.js.
const exprsName = () => document.querySelector("script[data-templstack-exprs]").dataset.templstackExprs;
const announced = () => document.querySelector("script[data-templstack-worker]") !== null;
const keys = async () => (await caches.keys()).sort();
const cached = async (name, path) => Boolean(await (await caches.open(name)).match(path));

const seen = JSON.parse(sessionStorage.getItem("e2eSeen") ?? "{}");
const step = Number(sessionStorage.getItem("e2eStep") ?? "0") + 1;
sessionStorage.setItem("e2eStep", String(step));
const next = (url) => {
  seen.errors = [...(seen.errors ?? []), ...(globalThis.e2eErrors ?? [])];
  sessionStorage.setItem("e2eSeen", JSON.stringify(seen));
  if (url !== null) location.href = url;
};

const ready = await e2eReady();

if (step === 1) {
  const name = `templstack-${build()}`;
  seen.announced = announced();
  seen.installed = await until(async () => (await keys()).includes(name) && (await navigator.serviceWorker.getRegistration())?.active != null);
  seen.precached = (await cached(name, `${runtimeDir()}runtime.js`)) && (await cached(name, `${runtimeDir()}${exprsName()}`)) && (await cached(name, "/e2e/icon.svg"));
  seen.scope = new URL((await navigator.serviceWorker.getRegistration()).scope).pathname;
  await fetch("/e2e/refuse?on=1");
  next("/?step=2");
} else if (step === 2) {
  seen.bootedFromCache = ready;
  seen.controlled = navigator.serviceWorker.controller !== null;
  seen.refused = Number(await (await fetch("/e2e/refused")).text());
  await fetch("/e2e/refuse?on=0");
  sessionStorage.setItem("e2eFirstBuild", build());
  // A deploy: the server's build changes. Only its exprs.js holds the key.
  sessionStorage.setItem("e2eKey", await (await fetch("/e2e/bump")).text());
  next(null);
  document.querySelector("#ping").click(); // answered 412: the page reloads
} else if (step === 3) {
  const name = `templstack-${build()}`;
  seen.reloadedByCall = JSON.parse(sessionStorage.getItem("templstack.staleReloads") ?? "[]").length === 1;
  seen.newBuild = ready && build() !== sessionStorage.getItem("e2eFirstBuild");
  // The module the runtime loaded: an import of the same URL is the same
  // module, not a new request.
  seen.newExprs = Object.hasOwn((await import(`${runtimeDir()}${exprsName()}`)).default, sessionStorage.getItem("e2eKey"));
  seen.replaced = await until(async () => JSON.stringify(await keys()) === JSON.stringify([name]));
  await fetch("/e2e/off"); // the wrapper is removed and deployed
  next("/?step=4");
} else {
  seen.announcedWithout = announced();
  seen.removed = await until(async () => (await navigator.serviceWorker.getRegistrations()).length === 0 && (await keys()).length === 0);
  seen.errors = [...(seen.errors ?? []), ...(globalThis.e2eErrors ?? [])];
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
