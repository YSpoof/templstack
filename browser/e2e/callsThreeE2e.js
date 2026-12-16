// End-to-end driver for the browser calls of add-browser-calls-three.
// callsthree_e2e_test.go adds this script to its page and runs Chrome in real
// time. The driver acts on the page and posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const one = (selector) => document.querySelector(selector);

const seen = {};
try {
  seen.ready = await e2eReady();

  // e.TargetData: the row of a click on an element inside its button; a
  // row without data-key reads "", not the list's own data-key.
  one("#deep7").click();
  await wait(50);
  const first = one("#picked").textContent;
  one("#playBare").click();
  await wait(50);
  seen.targetData = [first, one("#picked").textContent];

  // Pointer facts: a pen's tip down, then a key, which has none.
  one("#pad").dispatchEvent(new PointerEvent("pointerdown", { bubbles: true, pointerType: "pen", button: 0, buttons: 1 }));
  await wait(50);
  const pen = one("#pointer").textContent;
  one("#pad").dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, key: "a" }));
  await wait(50);
  seen.pointer = [pen, one("#pointer").textContent];

  // ShowPopoverAt: below the opener, its left edges meeting; without an
  // anchor in the page, where a popover opens.
  const placed = () => {
    const menu = one("#menu").getBoundingClientRect();
    const opener = one("#opener").getBoundingClientRect();
    const open = one("#menu").matches(":popover-open");
    one("#menu").hidePopover();
    return { open, below: Math.abs(menu.top - opener.bottom) < 1 && Math.abs(menu.left - opener.left) < 1 };
  };
  one("#opener").click();
  seen.anchored = placed();
  one("#lost").click();
  seen.unanchored = placed();

  // FocusFirst("li, button") after ShowPopoverAt: the first match is a plain
  // <li>, which ignores focus(), and the next button is hidden, so the focus
  // goes to the second button.
  one("#openFocus").click();
  seen.focusFirst = { open: one("#focusMenu").matches(":popover-open"), active: document.activeElement.id };
  // e.Open() in a beforetoggle handler: the state the popover goes to, shown
  // by the reactive text after each change.
  const menu = one("#focusMenu");
  await wait(50);
  const opened = one("#beforeState").textContent;
  menu.hidePopover();
  await wait(50);
  const closed = one("#beforeState").textContent;
  // beforetoggle fires inside the call, toggle after it returned.
  const order = [];
  menu.addEventListener("beforetoggle", (e) => order.push(`before ${e.newState}`));
  menu.addEventListener("toggle", (e) => order.push(`toggle ${e.newState}`));
  menu.showPopover();
  order.push("returned");
  await wait(50);
  seen.beforeToggle = { states: [opened, closed], order: [...order] };
  menu.hidePopover();

  // ScrollToChild(6, AlignCenter): the panel scrolls, the page does not.
  window.scrollTo(0, 60);
  await wait(50);
  const pageBefore = window.scrollY;
  one("#centre").click();
  await wait(50);
  const panel = one("#panel");
  const area = panel.getBoundingClientRect().top + panel.clientTop + panel.clientHeight / 2;
  const line = one("#six").getBoundingClientRect();
  seen.centred = {
    panelScrolled: panel.scrollTop > 0,
    centred: Math.abs((line.top + line.bottom) / 2 - area) <= 1,
    pageScrollKept: pageBefore === 60 && window.scrollY === pageBefore,
  };

  // Smooth: on its way right after the click, unless the visitor prefers
  // reduced motion; there in the end either way.
  const target = one("#panel").scrollTop - 4 * 30;
  one("#smooth").click();
  const atOnce = one("#panel").scrollTop === target;
  for (let i = 0; i < 200 && one("#panel").scrollTop !== target; i++) await wait(10);
  seen.smooth = { reduced: matchMedia("(prefers-reduced-motion: reduce)").matches, atOnce, arrived: one("#panel").scrollTop === target };

  // Style under style-src 'self': bound at ready, then moved; the morph of
  // a kept element writes its new style.
  const margins = () => `${getComputedStyle(one("#margins")).marginLeft} ${getComputedStyle(one("#margins")).marginTop}`;
  const marginsBound = margins();
  one("#unset").click();
  await wait(50);
  const marginsEmptied = margins();
  const dot = getComputedStyle(one("#dot"));
  const bound = [dot.position, dot.left, dot.top];
  one("#move").click();
  await wait(50);
  // A Style whose value was empty at render wrote no style attribute; the
  // handler's value reaches the style object.
  const lazyAttribute = one("#lazy").hasAttribute("style");
  one("#fill").click();
  await wait(50);
  const runtime = one("script[data-templstack-token]").src;
  const { morph } = await import(new URL("./morph.js", runtime));
  const token = one("script[data-templstack-token]").dataset.templstackToken;
  // answer morphs the paragraph #id into the one html gives, as a shard
  // answer of the page's token would, and returns it if it was kept.
  const answer = (id, html) => {
    const old = one(`#${id}`);
    const next = new DOMParser().parseFromString(html, "text/html").body.firstChild;
    const marks = [document.createComment("s"), document.createComment("e")];
    old.before(marks[0]);
    old.after(marks[1]);
    morph(old.parentNode, marks[0], marks[1], [next], { token });
    return one(`#${id}`) === old ? old : null;
  };
  const plainBefore = getComputedStyle(one("#bar")).width;
  const plain = answer("bar", '<p id="bar" style="width:20px;">bar</p>');
  const marker = `data-ts-e2ec3a11.0="${token} y width [[8,&quot;t&quot;,&quot;20px&quot;]]"`;
  const styledBar = answer("styledBar", `<p id="styledBar" style="width:20px;" ${marker}>bar</p>`);
  await wait(50);
  // A new plain element with a static style attribute, as in the first
  // document: in a shard answer, which the runtime parses in a template and
  // morphs in, and in a page that navigation parses with DOMParser and
  // adopts. The policy blocks it every time; the template's parse reports
  // its violation from the runtime's module.
  const red = (id) => getComputedStyle(one(`#${id}`)).color === "rgb(255, 0, 0)";
  const fresh = '<p id="ID" style="color: rgb(255, 0, 0)">new</p>';
  const before = (globalThis.e2eViolations ?? []).length;
  const { parseHtml } = await import(new URL("./shardRequest.js", runtime));
  morph(one("#freshShard"), null, null, parseHtml(fresh.replace("ID", "shardNew"), document), { token });
  const parsed = new DOMParser().parseFromString(fresh.replace("ID", "pageNew"), "text/html");
  one("#freshShard").append(document.adoptNode(parsed.body.firstChild));
  await wait(50);
  seen.fresh = {
    red: [red("firstNew"), red("shardNew"), red("pageNew")],
    shardViolations: (globalThis.e2eViolations ?? []).slice(before).map((v) => `${v.directive} ${v.source.startsWith(new URL("./", runtime).href)}`),
  };
  const violations = globalThis.e2eViolations ?? [];
  seen.violations = violations;
  seen.style = {
    bound,
    lazy: { attribute: lazyAttribute, width: getComputedStyle(one("#lazy")).width },
    moved: getComputedStyle(one("#dot")).left,
    margins: [marginsBound, marginsEmptied],
    stored: [getComputedStyle(one("#stored")).display, getComputedStyle(one("#stored")).width],
    plainKept: plain !== null && getComputedStyle(plain).width === plainBefore,
    morphed: styledBar === null ? "replaced" : getComputedStyle(styledBar).width,
    fromParse: violations.filter((v) => v.source === location.href).length,
    fromRuntime: violations.filter((v) => v.source.startsWith(new URL("./", runtime).href)).length,
    runtimeDirective: violations.find((v) => v.source.startsWith(new URL("./", runtime).href))?.directive ?? "",
  };

  // A behavior member holding undefined is absent (Web IDL): the CSS
  // scroll-behavior of the box decides, smooth here, as without it.
  const box = one("#panel");
  box.style.scrollBehavior = "smooth";
  const smoothWhen = (options) => {
    box.scrollTo({ top: 0, behavior: "instant" });
    box.scrollTo(options);
    return box.scrollTop !== 90;
  };
  seen.undefinedBehavior = [smoothWhen({ top: 90 }), smoothWhen({ top: 90, behavior: undefined })];
  box.style.scrollBehavior = "";
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
