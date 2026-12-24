// End-to-end driver of a page the built-in worker leaves to the network
// (Worker.Network): serviceworker_e2e_test.go serves it.
// 1. "/": the worker installs; the page reloads until the worker controls
//    it, then waits until no registration job runs; 2. the controlled page
//    navigates to /cleanup, which redirects to
//    /cleanup/, answered with Clear-Site-Data: the page loads, shows its
//    text, its handler ran once (no navigation preload reached it), and
//    no registration is left. Clear-Site-Data empties
//    sessionStorage too, so the steps go by path.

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

if (location.pathname === "/") {
  if (navigator.serviceWorker.controller === null) {
    await until(async () => (await navigator.serviceWorker.getRegistration())?.active != null);
    location.reload();
  } else {
    // The runtime registers the worker again after every load
    // (workerRegister.js): a Clear-Site-Data that lands while that job
    // runs leaves the worker registered. A registration of the driver's
    // own queues behind the runtime's: once it settles, none runs. The
    // runtime imports that module while it starts, which may end after the
    // load on a busy machine: the driver waits for the module too, then for
    // the task in which the runtime calls it.
    if (document.readyState !== "complete") {
      const { promise, resolve } = Promise.withResolvers();
      addEventListener("load", resolve, { once: true });
      await promise;
    }
    const imported = () =>
      performance.getEntriesByType("resource").some((entry) => new URL(entry.name).pathname.endsWith("/workerRegister.js"));
    await until(imported);
    await wait(100);
    const { active } = await navigator.serviceWorker.getRegistration();
    await navigator.serviceWorker.register(active.scriptURL, { type: "module", scope: "/", updateViaCache: "none" });
    location.href = "/cleanup";
  }
} else {
  const seen = { path: location.pathname, text: document.querySelector("#done")?.textContent ?? null };
  seen.unregistered = await until(async () => (await navigator.serviceWorker.getRegistrations()).length === 0);
  seen.runs = Number(await (await fetch("/e2e/runs")).text());
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
