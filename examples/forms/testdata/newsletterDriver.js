// End-to-end driver of newsletter_e2e_test.go, whose server puts it in the
// head of every page while views navigate: it submits the sign-up with the
// Newsletter placeholder in place, then as a document (the server's page),
// navigates away and back so the page's view renders it without the failed
// submission, compares the select and its error with the server's GET of the
// page, then chooses "no" and signs up.
// It posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check) => {
  for (let i = 0; i < 500 && !check(); i++) await wait(10);
  return Boolean(check());
};

const $ = (selector) => document.querySelector(selector);
const report = (result) => fetch("/e2e/result", { method: "POST", body: JSON.stringify(result) });
const ready = () => until(() => document.documentElement.dataset.templstack === "ready");

// follow follows a link to path in place and resolves to who rendered the
// page (templstack:navigate's render).
const follow = (path) => {
  const { promise, resolve } = Promise.withResolvers();
  const giveUp = setTimeout(() => resolve("timed out"), 20000);
  document.addEventListener(
    "templstack:navigate",
    (event) => {
      clearTimeout(giveUp);
      resolve(event.detail.render);
    },
    { once: true },
  );
  const link = document.createElement("a");
  link.href = path;
  document.body.append(link);
  link.click();
  link.remove();
  return promise;
};

// fill fills the sign-up but for Newsletter, which the visitor chooses.
const fill = () => {
  const form = $("form");
  form.elements.Name.value = "ann";
  form.elements.Age.value = "30";
  form.elements["Address.City"].value = "Lisbon";
  form.elements.Password.value = "correct horse";
  form.elements.Terms.checked = true;
  return form;
};

// written is the markup of el without the runtime's markers (data-ts-*
// attributes and comments), whose page tokens differ from render to render.
const written = (el) => {
  const copy = el.cloneNode(true);
  const walker = document.createTreeWalker(copy, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_COMMENT);
  const comments = [];
  for (let node = copy; node !== null; node = walker.nextNode()) {
    if (node.nodeType === Node.COMMENT_NODE) comments.push(node);
    else for (const name of node.getAttributeNames()) if (name.startsWith("data-ts-")) node.removeAttribute(name);
  }
  for (const comment of comments) comment.remove();
  return copy.outerHTML;
};

// markup is the select and the error element of Newsletter in root as
// written.
const markup = (root = document) => [written(root.querySelector("select[name=Newsletter]")), written(root.querySelector(".newsletter-error"))];

// fetched is the markup of the page at path as the server writes it for a
// GET.
const fetched = async (path) => {
  const response = await fetch(path);
  return markup(new DOMParser().parseFromString(await response.text(), "text/html"));
};

// snapshot is what the visitor sees of the choice.
const snapshot = () => {
  const select = $("select[name=Newsletter]");
  return { error: $(".newsletter-error").textContent, value: select.value, label: select.selectedOptions[0]?.textContent ?? null };
};

const run = async () => {
  const step = sessionStorage.getItem("e2eStep");
  if (step === null) {
    // A fresh load: the placeholder sent fails in place, the select keeps it.
    const seen = { ready: await ready() };
    fill();
    $(".submit").click();
    await until(() => $(".newsletter-error").textContent !== "" && !$(".submit").disabled);
    seen.inPlace = snapshot();
    // The same submission as a document: this script runs again on the
    // server's page for the 422.
    sessionStorage.setItem("e2eResult", JSON.stringify(seen));
    sessionStorage.setItem("e2eStep", "server");
    HTMLFormElement.prototype.submit.call(fill());
    return;
  }
  sessionStorage.removeItem("e2eStep");
  const seen = JSON.parse(sessionStorage.getItem("e2eResult"));
  await ready();
  seen.server = snapshot();
  // The failed submission belongs to the page it was shown on: back on the
  // page after another, its view renders no outcome, as the server's GET of
  // it. The first navigation to a route loads its view module; the next one
  // renders the page from it.
  await follow("/join");
  await follow("/");
  await wait(200); // the views' code and checks
  await follow("/join");
  seen.render = await follow("/");
  seen.view = snapshot();
  const [view, server] = [markup(), await fetched("/")];
  seen.sameMarkup = JSON.stringify(view) === JSON.stringify(server);
  if (!seen.sameMarkup) seen.markups = { view, server }; // what differs, in the failure
  // Chosen: the welcome names it.
  const form = fill();
  form.elements.Newsletter.value = "false";
  $(".submit").click();
  await until(() => $(".flash") !== null);
  seen.chosen = { url: location.pathname, flash: $(".flash")?.textContent ?? null };
  await report(seen);
};

run().catch((error) => report({ error: String(error?.stack ?? error) }));
