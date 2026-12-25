// End-to-end driver of structured details (detail_e2e_test.go): the page's
// own script. It dispatches details for the window handler that reads them
// with DetailOf, clicks the button whose handler dispatches a struct, and
// reports what the page showed and what it received.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

for (let i = 0; i < 200 && document.documentElement.dataset.templstack !== "ready"; i++) await wait(25);

const shown = () => document.querySelector("#seen").textContent;
const send = async (detail) => {
  dispatchEvent(new CustomEvent("app:state", { detail }));
  await wait(50);
  return shown();
};

const seen = { before: shown() };
seen.fits = await send({ State: "paired", Peer: "Galaxy de Ana", LAN: true, Code: "4821" });
seen.malformed = await send({ State: "paired", Peer: "Galaxy de Ana", LAN: "yes", Code: "4821" });
seen.again = await send({ Code: "7", LAN: false, Peer: "", State: "waiting" });
seen.missing = await send({ State: "paired" });

const received = [];
document.addEventListener("app:track", (event) => received.push(JSON.stringify(event.detail)));
document.querySelector("#send").click();
await wait(50);
seen.received = received;
seen.errors = globalThis.e2eErrors ?? [];
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
