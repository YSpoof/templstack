// Real-time driver for snapshots (snapshots_e2e_test.go). It runs on every
// load of /draft and /other and goes on by the step kept in session storage:
// type a draft, back in place, forward and back, forward and back while the
// forward page is held back, back to a document load, reload; then it posts
// what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  if (!check()) report(`gave up waiting for ${check}`);
  return check();
};
const box = () => document.querySelector("#box");
const onDraft = () => location.pathname === "/draft" && box() !== null;
const seen = JSON.parse(sessionStorage.getItem("e2eSeen") ?? "{}");
const step = (name) => sessionStorage.setItem("e2eStep", name);
const keep = () => sessionStorage.setItem("e2eSeen", JSON.stringify(seen));
// report tells the test how far the driver came, which it shows when no
// result arrives.
const report = (what) => fetch("/e2e/progress", { method: "POST", body: `${Math.round(performance.now())} ms ${location.pathname}: ${what}`, keepalive: true }).catch(() => {});

// persisted: the back-forward cache brought the page back.
const run = async (persisted) => {
  report(`load (${performance.getEntriesByType("navigation")[0]?.type}), step ${sessionStorage.getItem("e2eStep")}`);
  const ready = await e2eReady();
  report(`ready ${ready}${ready ? "" : `: ${globalThis.e2eErrors.join(" | ")}`}`);
  switch (sessionStorage.getItem("e2eStep")) {
    case null: {
      const field = box();
      field.focus();
      field.setRangeText("half a comment", 0, 0, "end");
      field.dispatchEvent(new Event("input", { bubbles: true }));
      document.querySelector("#other").click();
      await until(() => location.pathname === "/other");
      history.back();
      await until(() => onDraft() && box().value !== "");
      seen.inPlace = box().value;
      history.forward();
      await until(() => location.pathname === "/other");
      history.back();
      await until(() => onDraft() && box().value !== "");
      seen.again = box().value;
      // Forward and back again while the server holds the forward page back:
      // the back supersedes the forward during its fetch. No document loads
      // (this window's marker stays; a load would run the step below), and
      // the back page comes back with its draft.
      window.e2eMarker = "kept";
      keep();
      step("superseded");
      await fetch("/e2e/hold", { method: "POST" });
      history.forward();
      await until(() => location.pathname === "/other");
      history.back();
      await until(() => onDraft() && box().value !== "");
      await wait(300); // time for a wrong document load to start
      seen.superseded = { path: location.pathname, marker: window.e2eMarker ?? "lost", draft: box()?.value ?? null };
      keep();
      step("toDocument");
      document.querySelector("#otherDoc").click(); // a document load of /other
      return;
    }
    case "superseded":
      // A document load ended the superseded forward: report it at once.
      seen.superseded = `document load of ${location.pathname} (${performance.getEntriesByType("navigation")[0]?.type})`;
      step("done");
      await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
      return;
    case "toDocument":
      // On /other, loaded as a document: back loads /draft as a document
      // (the test turns the back-forward cache off; the result says how
      // the page came).
      step("documentBack");
      history.back();
      return;
    case "documentBack":
      await until(() => onDraft() && box().value !== "");
      seen.documentBack = box().value;
      seen.documentType = performance.getEntriesByType("navigation")[0]?.type;
      seen.persisted = persisted;
      keep();
      step("reloaded");
      location.reload();
      return;
    case "reloaded":
      await wait(200);
      seen.reloaded = box().value;
      seen.consoleErrors = globalThis.e2eErrors;
      step("done");
      await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
  }
};

// A page the back-forward cache brings back runs no script again.
const failed = (error) => report(`failed: ${error}`);
addEventListener("pageshow", (event) => event.persisted && run(true).catch(failed));
run(false).catch(failed);
