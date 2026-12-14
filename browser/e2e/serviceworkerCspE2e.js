// End-to-end driver of the service worker under a nonce-based content
// security policy (add-service-worker, decision 10): it reports whether the
// worker became active and which directives the browser enforced against it.

const violations = [];
document.addEventListener("securitypolicyviolation", (event) => violations.push(`${event.effectiveDirective} ${event.blockedURI}`));

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const active = await Promise.race([navigator.serviceWorker.ready.then(() => true), wait(5000).then(() => false)]);
const registration = await navigator.serviceWorker.getRegistration();
const seen = { active, installed: registration?.active != null, cacheKeys: (await caches.keys()).length, violations, errors: globalThis.e2eErrors ?? [] };
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
