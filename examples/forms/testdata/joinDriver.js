// End-to-end driver of join_e2e_test.go, whose server puts it in the head
// of the first page, /: it navigates in place to /join, whose view the
// browser renders while views navigate, and back; submits the join form with
// errors, then valid. It posts what it saw to /e2e/result.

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
const modules = async () => Number(await (await fetch("/e2e/modules")).text());

// views resolves to the runtime's view navigation, once created
// (browser/navigateView.js viewsOf), from the module the runtime loaded.
const views = async () => {
  const module = await import(new URL("navigateView.js", $('script[type="module"][src$="/runtime.js"]').src));
  return module.viewsOf(document);
};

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

// fetched reports whether a resource whose name holds part was fetched.
const fetched = (part) => performance.getEntriesByType("resource").some((e) => e.name.includes(part) && e.responseEnd > 0);

const run = async () => {
  const seen = { ready: await until(() => document.documentElement.dataset.templstack === "ready") };
  seen.navigates = await until(() => fetched("/navigateView.js"));
  await views();
  seen.modulesOnFirst = await modules();
  // The first navigation to a route loads its view module; the next one
  // renders the page from it.
  seen.warmUp = await follow("/join");
  seen.viewLoaded = await until(() => fetched("/view-"));
  await (await views()).loadModule(new URL("/join", location.href));
  seen.back = await follow("/");
  seen.join = await follow("/join");
  const form = $("form");
  seen.form = { action: form.getAttribute("action"), marker: form.hasAttribute("data-ts-form"), name: form.elements.Name.getAttribute("name") };
  seen.modulesOnJoin = await modules();
  form.elements.Name.value = " ";
  $(".join-submit").click();
  await until(() => $(".join-name-error").textContent !== "" && !$(".join-submit").disabled);
  seen.failed = {
    name: $(".join-name-error").textContent,
    terms: $(".join-terms-error").textContent,
    invalid: form.elements.Name.getAttribute("aria-invalid"),
    described: form.elements.Name.getAttribute("aria-describedby"),
    url: location.pathname,
  };
  form.elements.Name.value = "ann";
  form.elements.Age.value = "30";
  form.elements.Terms.checked = true;
  $(".join-submit").click();
  await until(() => location.pathname === "/" && $(".flash") !== null);
  seen.joined = { url: location.pathname, flash: $(".flash")?.textContent ?? null };
  seen.again = await follow("/join");
  seen.modulesAtEnd = await modules();
  await report(seen);
};

run().catch((error) => report({ error: String(error?.stack ?? error) }));
