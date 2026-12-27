// The fake pages of these tests carry no script element of the framework's
// own: the runtime's report of that is left out of console.error, which
// passes everything else on. Imported for its effect.
const report = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || report(...args);
