# SDK-VERSION-LOCKSTEP-STAGED-ROLLOUT-1 (CORE-0086)

## What was lockstep

On `origin/main` at `aa96701`, `compatibility.Verify` skipped any row whose `sdkVersion` differed
from the requested SDK and rejected any bundle whose floor or ceiling differed from its row, and
`TestCanonicalMatrixIsExactAndCurrent` required every row's `sdkVersion` to equal one pinned
version, a fixed row count and one row per consumer. A matrix holding one consumer on an old SDK
and another on a new one could not pass, so every SDK bump had to re-record all consumers at once.

## What replaces it

- Rows carry optional `supportedSDKVersions`; `Entry.ProvenSDKVersions()` is `sdkVersion` plus those.
- `Verify` needs a row for the bundle's ID and version that proves the requested SDK version, and
  the bundle's declared range must be contained in the row's recorded range.
- The canonical test checks per-row invariants against `sdk.Version`: proven versions are semver,
  inside the row's range, no newer than `sdk.Version`, and (ID, version) is unique. Every canonical
  consumer still needs a row, and every row must be a canonical consumer.

Staged rollout of a bump from `0.4.7` to `0.5.0`: a consumer first records an artifact whose
ceiling is `0.5.0`, proven on `0.4.7`. The SDK then bumps `Version`, and unmigrated rows stay valid.
Each consumer appends `0.5.0` to `supportedSDKVersions` once its conformance passes there.

## Proof

`GOWORK=off go test ./compatibility/ -count=1 -v`, 2026-12-10, rebased onto `origin/main` `faa6388`
(all rows recorded at `0.7.1`, `sdk.Version` `0.7.1`):

```
--- PASS: TestCanonicalMatrixIsExactAndCurrent (0.00s)
--- PASS: TestCanonicalMatrixMatchesRecordedConsumerHistory (0.48s)
--- PASS: TestVerifyRejectsUnprovedCompatibility (0.00s)
--- PASS: TestStagedRolloutTwoConsumersOnDifferentSDKVersions (0.00s)
--- PASS: TestStagedRolloutStillRejectsIncompatibleConsumers (0.00s)
--- PASS: TestValidateMatrixRejectsUnprovableRows (0.00s)
ok  	github.com/beamfall/plugin-sdk/compatibility	0.575s
```

- `TestStagedRolloutTwoConsumersOnDifferentSDKVersions`: with `sdk.Version` modelled as `0.5.0`,
  adult proven only on `0.4.7` and music proven on `0.4.7` and `0.5.0` both verify. The old
  `Verify` rejects music on `0.5.0` because its row's `sdkVersion` is `0.4.7`.
- `TestStagedRolloutStillRejectsIncompatibleConsumers`: the failure direction holds. An unmigrated
  consumer on the new SDK, a ceiling widened without new evidence, a floor below the recorded
  artifact and the next major are all rejected.
- `TestValidateMatrixRejectsUnprovableRows`: proof of an unreleased SDK, proof outside the row's
  range, duplicate artifacts, repeated proofs and malformed versions are rejected.

## Consumer listing

`script/sdk-version-consumers.sh` lists every consumer of `sdk.Version`, and
`script/sdk-version-consumers_test.sh` (run by `script/gate.sh`) proves it on a fixture workspace,
including aliased imports and look-alikes. On this workspace, 2026-12-10: 1 constant, 10 matrix
rows, 11 go.mod pins, 20 bundle range literals, 79 `Version` reads.

## Still open

Core (`internal/plugin/inventory.go`) and the plugins still compare bundle ranges with the SDK's
`Version`, and every first-party bundle declares `[0.7.1, 0.7.1]`. Bumping `Version` past `0.7.1`
still needs each consumer to widen its ceiling first. This change makes that possible one
consumer at a time; the consumer repins are out of this ticket's scope.
