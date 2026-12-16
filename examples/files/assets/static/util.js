// greeting is imported by app.js with a relative path, which resolves in
// the same hashed directory.
export const greeting = (name) => `Hello from ${name}: it imported ./util.js.`;
