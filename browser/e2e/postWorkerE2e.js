// End-to-end driver of ui.PostToWorker (postworker_e2e_test.go): the page's
// on.Mount posted "mount" to the worker; once the worker answered, the
// driver clicks the button that posts "click". It reports what the worker
// broadcast.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const heard = [];
new BroadcastChannel("e2e").addEventListener("message", (event) => heard.push(event.data));

const until = async (count) => {
  for (let i = 0; i < 200 && heard.length < count; i++) await wait(50);
};
await until(1);
document.querySelector("#post").click();
await until(2);
await fetch("/e2e/result", { method: "POST", body: JSON.stringify({ heard, errors: globalThis.e2eErrors ?? [] }) });
