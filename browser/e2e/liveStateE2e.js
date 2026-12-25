// End-to-end driver for liveState_e2e_test.go and liveRows_e2e_test.go: what each row's control shows,
// in the page and in an answer loaded as a page, and the next render of the
// shard or the blocks. The test acts as the visitor over the DevTools Protocol.

// show returns what the control of row shows; for radio buttons those checked,
// also of the ones beside the row.
const show = (row) => {
  const select = row.querySelector("select");
  if (select !== null) return Array.from(select.selectedOptions, (option) => option.value).join(" ");
  const field = row.querySelector("input, textarea");
  switch (field.type) {
    case "checkbox":
      return field.checked ? "on" : "off";
    case "radio":
      return [row, row.ownerDocument.getElementById(`${row.id}-beside`)].flatMap((part) => Array.from(part?.querySelectorAll("input:checked") ?? [], (radio) => radio.value)).join(" ") || "none";
    default:
      return field.value;
  }
};

// read returns, by row id, what every control under root shows and its markup,
// without the comments around a block's rows.
const read = (root) => {
  const rows = Array.from(root.querySelectorAll(".row"));
  return {
    shown: Object.fromEntries(rows.map((row) => [row.id, show(row)])),
    markup: Object.fromEntries(rows.map((row) => [row.id, row.innerHTML.replaceAll(/<!--.*?-->/g, "")])),
  };
};

globalThis.e2eLive = {
  now: () => read(document),

  // fresh reads the answer of version loaded as a page.
  fresh: async (version) => {
    const answer = await (await fetch(`/e2e/answer?v=${version}`)).text();
    return read(new DOMParser().parseFromString(answer, "text/html"));
  },

  // renderAgain has the shard render version and waits for it.
  renderAgain: async (version) => {
    document.querySelector("#again").click();
    for (let i = 0; i < 300; i++) {
      if (document.querySelector("#version").textContent === version) return true;
      const { promise, resolve } = Promise.withResolvers();
      setTimeout(resolve, 10);
      await promise;
    }
    throw new Error(`timed out waiting for render ${version}`);
  },

  errors: () => globalThis.e2eErrors,
};
