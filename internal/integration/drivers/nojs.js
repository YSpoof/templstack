// Driver of TestFormsWithoutTheRuntime: the pages come without the
// framework's script, so their forms are the browser's own and every
// submission loads a document. This script plays the visitor on each page
// it lands on, keeps what it saw in sessionStorage across those loads, and
// writes it into <pre id="e2e"> on the last one. After signing out it
// uploads a file through a multipart form.

const seen = JSON.parse(sessionStorage.getItem("e2e") ?? "{}");
const text = (selector) => document.querySelector(selector)?.textContent.replace(/\s+/g, " ").trim();
const status = () => performance.getEntriesByType("navigation")[0]?.responseStatus;
// submit fills the fields of the form of selector and submits it as a
// click on its button does, after saving what was seen.
const submit = (selector, fields) => {
  const form = document.querySelector(selector);
  for (const [name, value] of Object.entries(fields)) form.elements[name].value = value;
  sessionStorage.setItem("e2e", JSON.stringify(seen));
  form.requestSubmit();
};
const address = () => location.pathname + location.search;
// choose puts a file of text into the upload form's file input.
const choose = (name, content) => {
  const transfer = new DataTransfer();
  transfer.items.add(new File([content], name, { type: "text/plain" }));
  document.querySelector('#upload input[type="file"]').files = transfer.files;
};

seen.runtime ??= document.documentElement.dataset.templstack ?? "absent";
switch (seen.step ?? 0) {
  case 0: // the guard of /account sent the visitor to the sign-in page
    seen.step = 1;
    seen.guard = address();
    submit("#signin form", { Name: "ada", Password: "wrong" });
    break;
  case 1: // a wrong password: the page again, the name kept
    seen.step = 2;
    seen.wrong = [status(), text("#signin .wrong"), document.querySelector('#signin input[name="Name"]').value, document.querySelector('#signin input[name="Password"]').value];
    submit("#signin form", { Password: "secret" });
    break;
  case 2: // the 303 to the page to return to, signed in
    seen.step = 3;
    seen.signedIn = [status(), address(), text(".who")];
    submit(".sign-out-form", {});
    break;
  case 3: // the sign-out's 303 to the sign-in page
    seen.step = 4;
    seen.signedOut = [status(), address()];
    sessionStorage.setItem("e2e", JSON.stringify(seen));
    location.assign("/upload");
    break;
  case 4: // a multipart form with a file and no title
    seen.step = 5;
    choose("photo.txt", "hello");
    submit("#upload form", { Title: "" });
    break;
  case 5: // the page again with 422: the error, the file input empty
    seen.step = 6;
    seen.uploadFailed = [status(), text("#upload .title-error"), document.querySelector('#upload input[type="file"]').files.length];
    choose("photo.txt", "hello");
    submit("#upload form", { Title: "Holiday" });
    break;
  default: {
    // the upload's 303 to the page, which shows what arrived
    seen.uploaded = [status(), address(), text("#upload .got")];
    delete seen.step;
    const out = document.createElement("pre");
    out.id = "e2e";
    out.textContent = JSON.stringify(seen);
    document.body.append(out);
  }
}
