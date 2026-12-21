// End-to-end driver of TestFormsInPortuguese, whose server puts it in the
// page's head: the browser asks in pt-BR, a number that does not parse
// fails in place and the field's error is the application's Portuguese. It
// posts what it saw to /e2e/result.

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

const ready = await until(() => document.documentElement.dataset.templstack === "ready");
const form = $('form input[name="Age"]').form;
form.elements.Name.value = "linus";
// A number input holds no text that is not a number: the form sends what
// the control holds, so the control is a text one for this check.
form.elements.Age.type = "text";
form.elements.Age.value = "abc";
form.elements["Address.City"].value = "Lisbon";
form.elements.Password.value = "correct horse";
form.elements.Terms.checked = true;
$(".submit").click();
await until(() => $(".age-error").textContent !== "" && !$(".submit").disabled);
await fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ready, age: $(".age-error").textContent }) });
