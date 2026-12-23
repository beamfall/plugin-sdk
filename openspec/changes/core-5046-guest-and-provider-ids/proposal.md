## Why

CORE-5046: ABI v1 guests need to exchange Core's JSON envelopes without
losing fields. Book parsers and scrapers also need shared ISBN and ASIN keys.

## What Changes

- Align guest types and host calls with Core while retaining existing operations.
- Accept `isbn` and `asin` as provider keys in parse hints and scraper lookups.
- Allow bounded offset pagination for flat scraper child lists (P1-23).
- Resolve conditional artwork paths against the root object (P1-28).
- Represent aggregate play counts without expanding import records (P1-30).
- Publish the canonical guest API in `wasmguest/abiv1` and adapt the existing
  guest package to preserve Go source compatibility and runtime version 0.7.1.
