// End-to-end driver of the service worker in development mode
// (add-service-worker, decision 8): a worker a production run registered
// on the same port is removed at the first page load of a development run.
// 1. production: the worker installs; the server switches to development
// mode; 2. the page does not announce the worker, and the removing worker
// unregisters and empties the caches.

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

const announced = () => document.querySelector("script[data-templstack-worker]") !== null;
const step = Number(sessionStorage.getItem("e2eStep") ?? "0") + 1;
sessionStorage.setItem("e2eStep", String(step));

if (step === 1) {
  const installed = await until(async () => (await navigator.serviceWorker.getRegistration())?.active != null && (await caches.keys()).length === 1);
  sessionStorage.setItem("e2eSeen", JSON.stringify({ installed, errors: globalThis.e2eErrors ?? [] }));
  await fetch("/e2e/dev");
  location.href = "/?step=2";
} else {
  const seen = JSON.parse(sessionStorage.getItem("e2eSeen"));
  seen.announcedInDevelopment = announced();
  seen.removed = await until(async () => (await navigator.serviceWorker.getRegistrations()).length === 0 && (await caches.keys()).length === 0);
  seen.errors = [...seen.errors, ...(globalThis.e2eErrors ?? [])];
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
