// End-to-end driver of a page of an older build (add-build-check).
// stale_e2e_test.go serves the page; the first load makes the server change
// its build, then calls a procedure, which reloads the page; the second load
// calls again and posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  return Boolean(check());
};

const build = () => document.querySelector("script[data-templstack-build]").dataset.templstackBuild;
const pings = async () => Number(await (await fetch("/e2e/pings")).text());

await e2eReady();
const loads = Number(sessionStorage.getItem("e2eLoads") ?? "0") + 1;
sessionStorage.setItem("e2eLoads", String(loads));
if (loads === 1) {
  sessionStorage.setItem("e2eFirstBuild", build());
  document.querySelector("#bump").click(); // the server's build changes
  await wait(500);
  document.querySelector("#ping").click(); // answered 412: the page reloads
} else {
  const seen = { loads, newBuild: build() !== sessionStorage.getItem("e2eFirstBuild"), pingsBefore: await pings() };
  document.querySelector("#ping").click();
  await wait(500);
  seen.pingsAfter = await pings();
  await wait(500);
  seen.loadsAtEnd = Number(sessionStorage.getItem("e2eLoads"));
  seen.errors = globalThis.e2eErrors ?? [];
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
