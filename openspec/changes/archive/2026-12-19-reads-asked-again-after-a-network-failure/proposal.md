# Proposal

## Why

Chrome fails every request still connecting with `net::ERR_NETWORK_CHANGED`
when a network interface of the machine gains or loses an address (Wi-Fi
roaming, a VPN, Docker starting), also requests to `127.0.0.1`. A shard
request or a resource read that met it failed at once: `Failed()` read
`network`, the console and `templstack:error` reported it, and the page
stayed as it was until the visitor asked again. A read changes nothing on the
server, so it can be sent again; a call or a form post may have reached the
server, so it cannot. A leave handler's `keepalive` call was sent a second
time without `keepalive` when the browser refused it, which is a call sent
twice.

## What Changes

- A shard request (any kind: signal change, `Refresh`, a deferred or lazy
  first load, a poll) and a resource read that failed without an answer is
  sent again after 100, 200, 400, 800 and 1600 ms (each with a random part of
  up to a tenth), five retries, while it is the latest request and its part
  of the page lives. `Pending()` stays true and nothing is reported meanwhile;
  after the last retry the failure is as before (`browser/shardTiming.js`
  `reread`, `browser/shardSend.js`, `browser/resource.js`).
- An answer of any status, an abort by a release or a newer request, and a
  body that fails while it is read are not sent again. A poll's schedule does
  not double.
- When the browser reports `online`, each member of a live connection whose
  last request failed asks again (`browser/live.js`).
- A procedure call, a form post and an upload hook are never sent again.
- A leave handler's call is sent with `keepalive` or without, decided before
  it is sent by its body and the bytes of the page's `keepalive` calls under
  way; it is never sent a second time because the browser refused it
  (`browser/procedure.js`).
- `docs/server.md`, `docs/shards.md`, `docs/resources.md` and
  `docs/navigation.md` describe it.

## Impact

`browser/shardTiming.js`, `browser/shardSend.js`, `browser/resource.js`,
`browser/live.js`, `browser/liveRetry.js`, `browser/procedure.js`; tests in
`browser/test`. A leave call the browser refuses because other scripts use
the `keepalive` budget up now fails (`network`) where it was sent again.
