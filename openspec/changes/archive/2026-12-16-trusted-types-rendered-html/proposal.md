# Proposal

## Why

A block's markup is built in the browser from its translated template and
parsed through the same sink as a shard's answer; the Trusted Types
requirement listed only the server's HTML and the worker's address.

## What Changes

- The policy also passes HTML the runtime renders from translated templates
  for a block (`renderedHtml`), whose safety rests on the template escaping
  every dynamic value.

## Capabilities

### Modified Capabilities

- `browser-runtime`: "The runtime runs under Trusted Types".
