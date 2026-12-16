// End-to-end driver for the browser abilities of handlers.
// abilities_e2e_test.go adds this script to its page and runs Chrome in real
// time: the clipboard answers from the browser process, which Chrome's
// virtual time does not wait for. The driver acts on the page and posts what
// it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// until waits up to twenty seconds for check() to hold.
const until = async (check) => {
  for (let i = 0; i < 2000 && !check(); i++) await wait(10);
};

const one = (selector) => document.querySelector(selector);
const texts = (...ids) => ids.map((id) => one(`#${id}`).textContent);

const seen = {};
try {
  seen.ready = await e2eReady();

  // on.Toggle: e.Open() is true when shown, false when hidden.
  one("#tip").showPopover();
  await until(() => texts("opens")[0] !== "0");
  seen.toggleShown = texts("opens", "closes");
  one("#tip").hidePopover();
  await until(() => texts("closes")[0] !== "0");
  seen.toggleHidden = texts("opens", "closes");

  // ui.CopyText: one branch runs, once.
  one("#copy").click();
  await until(() => texts("copied", "copyFailed").join(" ") !== "0 0");
  await wait(100);
  const [copied, failed] = texts("copied", "copyFailed");
  seen.copyOneBranch = [copied, failed].sort().join(" ") === "0 1";

  // ui.After: shown for 2.5 seconds; a second click at 2 seconds restarts
  // the delay, so it is still shown at 3 seconds and gone at 5. Chrome runs
  // timers in the order they are due, so a late timer shifts the checks
  // with it.
  one("#check").click();
  await wait(0);
  seen.afterShown = one("#shown").textContent;
  await wait(2000);
  seen.afterStill = one("#shown").textContent;
  one("#check").click();
  await wait(1000);
  seen.afterRestarted = one("#shown").textContent;
  await wait(2000);
  seen.afterReverted = one("#shown").textContent;

  // e.TargetMatches: a click inside a custom element's shadow root reaches
  // the list with the element as target; a click on a plain item does not
  // match.
  customElements.define(
    "my-item",
    class extends HTMLElement {
      constructor() {
        super();
        this.attachShadow({ mode: "open" }).innerHTML = "<button>inner</button>";
      }
    },
  );
  const item = document.createElement("my-item");
  one("#items").append(item);
  item.shadowRoot.querySelector("button").click();
  await wait(50);
  const afterInner = one("#matched").textContent;
  one("#plain").click();
  await wait(50);
  seen.targetMatches = [afterInner, one("#matched").textContent];
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
