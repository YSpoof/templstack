// End-to-end driver for elements kept across a navigation in place.
// keepnav_e2e_test.go loads this module in the head of page one, which stays
// across navigations in place; it puts state into the kept panel, follows a
// link, goes back and uses ui.Go, and writes what it saw after each step
// into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const one = (selector) => {
  const element = document.querySelector(selector);
  if (!element) throw new Error(`no element for ${selector}`);
  return element;
};

const until = async (check, what) => {
  for (let i = 0; i < 300; i++) {
    if (check()) return;
    await wait(10);
  }
  throw new Error(`timed out waiting for ${what}`);
};

// untilMedia is until for what the media element does on its own thread, in
// real time: virtual time runs ahead while the page waits on timers only,
// so on a loaded machine until's three seconds pass before a seek ends. A
// request holds virtual time for as long as the server takes to answer it
// (/e2e/beat: 25 ms), so this waits up to ten real seconds.
const untilMedia = async (check, what) => {
  for (let i = 0; i < 400; i++) {
    if (check()) return;
    await fetch("/e2e/beat", { cache: "no-store" });
  }
  throw new Error(`timed out waiting for ${what}`);
};

// navigated runs action and resolves once the next navigation in place is
// shown, with the id of the page's content.
const navigated = async (action) => {
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", () => resolve(), { once: true });
  action();
  await promise;
  return one("main").id;
};

const frameInput = () => one("#frame").contentDocument?.querySelector("input") ?? null;

// e2e-probe records each callback that sees it attached, and whether
// document.body is then the body it is in.
const probes = [];
customElements.define(
  "e2e-probe",
  class extends HTMLElement {
    connectedCallback() {
      probes.push(`connected ${document.body.contains(this)}`);
    }
    connectedMoveCallback() {
      probes.push(`moved ${document.body.contains(this)}`);
    }
  },
);

const seen = { steps: [], same: [], note: [], time: [], panelScroll: [], listScroll: [], focusInPanel: [], bodies: [], panelFirst: [], formAction: [], frame: [] };
try {
  if (!(await e2eReady())) throw new Error("timed out waiting for the runtime");
  seen.ready = true;
  seen.moveBefore = "moveBefore" in Element.prototype;
  seen.api = typeof window.navigation?.addEventListener === "function";

  const panel = one("#panel");
  const note = one("#note");
  const list = one("#list");
  const tone = one("#tone");
  panel.e2eMark = "mine";
  note.focus({ preventScroll: true });
  note.setRangeText("typed", 0, 0, "end");
  note.dispatchEvent(new Event("input", { bubbles: true }));
  list.scrollTop = 40;
  panel.scrollTop = 30;
  await until(() => frameInput() !== null, "the frame's field");
  frameInput().value = "framed";
  await untilMedia(() => tone.readyState >= 1, "the audio's metadata");
  tone.currentTime = 1.25;
  await untilMedia(() => !tone.seeking, "the seek");
  seen.loaded = true;

  const record = async (step) => {
    seen.steps.push(step);
    // Time for a frame that reloads to load.
    await wait(300);
    const now = one("#panel");
    seen.same.push(now === panel && now.e2eMark === "mine");
    seen.note.push(one("#note").value);
    seen.time.push(one("#tone").currentTime);
    seen.panelScroll.push(now.scrollTop);
    seen.listScroll.push(one("#list").scrollTop);
    seen.focusInPanel.push(now.contains(document.activeElement));
    seen.bodies.push(document.querySelectorAll("body").length);
    seen.panelFirst.push(now.compareDocumentPosition(one("main")) === Node.DOCUMENT_POSITION_FOLLOWING);
    seen.formAction.push(one("#kept").getAttribute("action").split("/").at(-1));
    seen.frame.push(frameInput()?.value ?? null);
  };

  // Focus in the panel before each step: it must not survive the step.
  await record(await navigated(() => one("#toTwo").click()));
  note.focus({ preventScroll: true });
  await record(await navigated(() => history.back()));
  note.focus({ preventScroll: true });
  await record(await navigated(() => one("#go").click()));
  seen.probe = probes;
} catch (error) {
  seen.failure = String(error);
}
const frameReport = /holds a frame, which reloaded/;
seen.frameReports = globalThis.e2eErrors.filter((e) => frameReport.test(e)).length;
seen.consoleErrors = globalThis.e2eErrors.filter((e) => !frameReport.test(e));

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
