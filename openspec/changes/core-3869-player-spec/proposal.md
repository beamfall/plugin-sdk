# Plugin-declared Player Spec

Ticket: CORE-3869 (`queue:core:main`), the plugin-sdk slice of ADR-0246.

## Why

ADR-0246 lets a plugin declare how the host player presents its plays: transport, skip, inputs,
the info sheet, playback options, up-next, Markers and overflow actions, all from closed
vocabularies that every client renders natively. Core owns the contract
(`contracts/player-spec/v1/`); plugins need the same types, vocabularies and validation in the SDK so
an invalid spec fails the plugin's own conformance tests instead of being found at core startup.

## What Changes

- Vendor core's `schema.json`, `presets.json` and `vectors-resolution.json` from commit `76c9c3dc1`
  under `contracts/player-spec/v1/`, with a provenance note recording the commit and file digests.
- Add `PlayerSpec` and its nested types, `PlayerSpecSchemaVersion`, and accessors for every closed
  vocabulary (stages, controls, inputs, tabs, options, artwork slots, up-next and post-play modes,
  Marker behaviours, segment kinds, host more-actions, presets) plus `PlayerSpecCapabilityIDs()`.
- Add `Bundle.PlayerSpecs`. `ValidateBundle` validates each declared spec against the bundle's own
  Entity Kinds, media classes and Actions, and returns a `*PlayerSpecError` (wrapping
  `ErrInvalidPlayerSpec`) listing each diagnostic's code and JSON path. `ValidatePlayerSpecs` runs
  the same rules on raw JSON specs.
- `PlayerSpec` keeps the declared JSON when a strict typed decode would lose information, so
  validation sees exactly what was declared and a newer `schemaVersion` round-trips unchanged.
- `sdktest.RunBundleConformance` runs `RequirePlayerSpecNegativeCorpus`.
- Release identity `0.7.0`.

## Non-goals

- Core resolution, the presentation snapshot and client rendering (later PLAYERSPEC tickets).
- Re-recording the compatibility matrix: that waits for plugins to re-release with ceiling `0.7.0`.
- Changing the contract: concerns found while porting are reported to core, not worked around.

## Failure modes

- Core and SDK disagree on a rule: plugins pass SDK conformance yet are rejected by core. The
  vectors, schema contract tests and a differential run against core's validator guard this.
- Vendored files drift from core: the provenance note pins digests; refreshing is a new release.

## Impact

Additive. Bundles that declare no Player Specs validate and serialize unchanged. A bundle that
declares Player Specs needs a core that understands them; older cores reject the unknown field.
Next release is the minor `v0.7.0`.

## Rollback

Revert the change before tagging. After `v0.7.0` is tagged the tag is immutable; a fix ships as
`v0.7.1`, and consumers stay on `v0.6.x` until they adopt it.
