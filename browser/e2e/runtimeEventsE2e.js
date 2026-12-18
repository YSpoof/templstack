// End-to-end driver of the framework's events for scripts
// (add-runtime-events). runtimeevents_e2e_test.go serves the page; the
// driver refreshes the shard, calls the procedure that fails after 600 ms,
// and posts the events and the busy mark it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check) => {
  for (let i = 0; i < 1000 && !check(); i++) await wait(10);
  return Boolean(check());
};

const shards = [];
const errors = [];
document.addEventListener("templstack:shard", (e) => {
  const { name, instance, elements } = e.detail;
  const stamp = document.querySelector("#stamp");
  shards.push({
    name,
    instanceIsText: typeof instance === "string" && instance !== "",
    stamp: stamp.textContent,
    // The live elements of the page: the stamp itself.
    elements: elements.map((el) => `${el.id}:${el.isConnected && el === stamp}`),
    bubbles: e.bubbles,
    cancelable: e.cancelable,
  });
});
document.addEventListener("templstack:error", (e) => errors.push({ ...e.detail, bubbles: e.bubbles }));
// templstack:content of the shard's answer: after templstack:shard, with
// the same elements. Ready may come before this script runs: not recorded.
const contents = [];
document.addEventListener("templstack:content", (e) => {
  const { cause, elements } = e.detail;
  if (cause !== "shard") return;
  const stamp = document.querySelector("#stamp");
  contents.push({ cause, afterShard: shards.length, elements: elements.map((el) => `${el.id}:${el.isConnected && el === stamp}`), bubbles: e.bubbles, cancelable: e.cancelable });
});

const ready = await e2eReady();
document.querySelector("#refresh").click();
await until(() => shards.length > 0);
const busy = () => document.documentElement.hasAttribute("data-templstack-busy");
const busyBefore = busy();
document.querySelector("#fail").click();
const busyShown = await until(busy);
// The server holds the call's answer until now.
await fetch("/e2e/releaseFail", { method: "POST" });
await until(() => errors.length > 0);
await wait(300); // a second event would come now
const busyAfter = busy();
await fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ready, shards, contents, errors, busyBefore, busyShown, busyAfter }) });
