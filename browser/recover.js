// Reloads the page once when its runtime failed to load, under stale.js's
// goneStop (runtime-load-recovery; ui/render.go, recoverScript).
{
  const script = document.currentScript;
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
      if (document.documentElement.hasAttribute("data-templstack")) return;
      const shown = () => {
        if (document.visibilityState === "hidden") return;
        document.removeEventListener("visibilitychange", shown);
        if (mayReload()) location.reload();
      };
      document.addEventListener("visibilitychange", shown);
      shown();
    });
  }
}
