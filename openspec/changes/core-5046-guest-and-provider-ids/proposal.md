## Why

CORE-5046: ABI v1 guests need to exchange Core's JSON envelopes without
losing fields. Book parsers and scrapers also need shared ISBN and ASIN keys.

## What Changes

- Align guest types and host calls with Core while retaining existing operations.
- Accept `isbn` and `asin` as provider keys in parse hints and scraper lookups.
- Coordinate a minor release for the breaking Go API changes.
