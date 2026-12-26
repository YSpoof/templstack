// The runtime's long time limits, in tests. A test may leave a request
// unanswered on purpose; the limit that would end it (30 s and more) then
// kept the finished file's process alive until it passed. Here a timer of a
// second or more does not keep the process alive. It still fires while the
// file's tests run, and a test that waits for nothing else fails as one whose
// promise never settles.
const realTimeout = globalThis.setTimeout;

globalThis.setTimeout = (run, ms, ...args) => {
  const timer = realTimeout(run, ms, ...args);
  if (ms >= 1000) timer.unref();
  return timer;
};
