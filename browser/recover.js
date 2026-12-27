// Reloads the page once when its runtime failed to load, under stale.js's
// goneStop (runtime-load-recovery; ui/render.go, recoverScript).
{
  // A named element of the markup (<img name="currentScript">) shadows the
  // document's members, so they are read from its prototypes, as dom.js
  // does; a classic script cannot import it.
  const member = (name) => Reflect.get(Document.prototype, name, document);
  const script = member("currentScript");
  const runtime = script?.nextElementSibling;
  const mayReload = () => {
    try {
      const key = "templstack.goneReloads";
      const now = Date.now();
      let times = [];
      try {
        times = JSON.parse(sessionStorage.getItem(key) ?? "[]");
      } catch {}
      if (Array.isArray(times) && times.some((t) => typeof t === "number" && now - t < 60000)) return false;
      sessionStorage.setItem(key, JSON.stringify([now]));
      return true;
    } catch {
      return false;
    }
  };
  if (runtime?.src === new URL("runtime.js", script.src).href) {
    runtime.addEventListener("error", () => {
      if (member("documentElement").hasAttribute("data-templstack")) return;
      const shown = () => {
        if (member("visibilityState") === "hidden") return;
        member("removeEventListener").call(document, "visibilitychange", shown);
        if (mayReload()) location.reload();
      };
      member("addEventListener").call(document, "visibilitychange", shown);
      shown();
    });
  }
}
