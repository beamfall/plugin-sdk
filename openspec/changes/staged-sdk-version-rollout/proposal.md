# Stage SDK version rollouts through the compatibility matrix

Ticket: CORE-0086 (`queue:core:main`, SDK-VERSION-LOCKSTEP-STAGED-ROLLOUT-1).
Status: proposed.

## Why

`compatibility.Verify` and the canonical matrix test required every row's `sdkVersion` to equal
`sdk.Version` and every bundle's declared range to equal its row exactly, and forbade a second row
per consumer. An SDK bump therefore had to re-record every first-party plugin in one atomic step,
which is why `sdk.Version` has stayed at `0.4.7` across releases `v0.4.8`..`v0.4.16`. Nothing
listed the consumers of the constant, so the blast radius of a bump was invisible.

## What Changes

- `Entry` gains optional `supportedSDKVersions`: further SDK releases the same artifact passed
  conformance against. `Entry.ProvenSDKVersions` returns `sdkVersion` plus those.
- `Verify` accepts a bundle when a row for its ID and version proves the requested SDK version and
  the bundle's declared range is contained in the row's recorded range. Rows on other SDK versions
  do not block it.
- The matrix test no longer pins every row to `sdk.Version` or the row count. It requires each
  proven version to be semver, inside the row's declared range and no newer than `sdk.Version`,
  and at most one row per consumer artifact (ID, version).
- `script/sdk-version-consumers.sh` lists every consumer of `sdk.Version` in the workspace; its
  fixture test runs in `script/gate.sh`.

## Impact

No exported API removed. Every bundle the old `Verify` accepted is still accepted. It now also
accepts a narrower declared range and an SDK version listed in `supportedSDKVersions`, so
consumers can migrate one at a time. A bundle whose range excludes the SDK, or that claims SDK
support beyond its recorded artifact, is still rejected.
