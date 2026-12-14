// Real-time driver for snapshots (snapshots_e2e_test.go). It runs on every
// load of /draft and /other and goes on by the step kept in session storage:
// type a draft, back in place, forward and back, back to a document load,
// reload; then it posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  return check();
};
const box = () => document.querySelector("#box");
const onDraft = () => location.pathname === "/draft" && box() !== null;
const seen = JSON.parse(sessionStorage.getItem("e2eSeen") ?? "{}");
const step = (name) => sessionStorage.setItem("e2eStep", name);
const keep = () => sessionStorage.setItem("e2eSeen", JSON.stringify(seen));

// persisted: the back-forward cache brought the page back.
const run = async (persisted) => {
  await e2eReady();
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
      keep();
      step("toDocument");
      document.querySelector("#otherDoc").click(); // a document load of /other
      return;
    }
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
addEventListener("pageshow", (event) => event.persisted && run(true));
run(false);
