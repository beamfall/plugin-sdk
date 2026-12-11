# Signed library type listings in the catalog index

Ticket: CORE-4273 (`queue:core:main`), the plugin-sdk half. Follows CORE-4018, whose change
`core-4018-library-types` left catalog display fields as a non-goal. ADR-0248 D3.

## Why

Core can list library types only from compiled or installed bundles, so the Add Library flow cannot
offer a type whose plugin is in the catalogue but not installed. The signed catalog index names each
release but says nothing about the library types it offers.

## What Changes

- `catalogindex.Entry.LibraryTypes` (`[]LibraryTypeEntry`, JSON `library_types`, omitted when
  empty): per declared type its `id`, `display_name`, `description`, `icon`, `group`,
  `family_scope` and `setup_kind`. No setup fields, defaults or secrets. The registry signature
  covers it.
- Verification refuses a listing that `ValidateBundle` would refuse for `Bundle.LibraryTypes`. The
  bundle-independent checks move into the exported `sdk.ValidateLibraryTypeListings`, which both
  bundle validation and `catalogindex` call; bundle behaviour is unchanged.
- `LibraryTypesFromBundle` builds the listings from a bundle for the catalog builder.
- Schema version 3. Verifiers up to `v0.7.8` decode with `DisallowUnknownFields` and admit only
  schema version 2, so they reject any document carrying `library_types`
  (`json: unknown field "library_types"`). The field therefore ships as a new schema version, not as
  an optional v2 field. `ParseAndVerify` keeps accepting v2 (`SchemaVersionV2`), whose entries must
  carry no listings; committed v2 documents verify byte-for-byte unchanged.

## Non-goals

- Core's catalog builder, its SDK repin and the `libraryTypes` wire change for catalogue-only types
  (the core half of CORE-4273).
- Listings for plugins that declare no library types. `EffectiveLibraryTypes` synthesises their
  folder type from the bundle; the catalogue carries nothing for them.
- Tagging a release. The tag is a separate owner decision.

## Failure modes

- A consumer still on `v0.7.8` or earlier rejects a v3 document. It fails closed; a producer that
  must serve it keeps signing v2 without listings.
- A v2 document carrying listings is refused as invalid.

## Acceptance evidence

- Test vectors: `catalogindex/testdata/catalog-index.v3.json` (reproducible, verifies, carries the
  listings) and the unchanged v2 fixture; mutation tests for every listing rule and for signature
  coverage; the v2-with-listings refusal; the fuzz target seeded with the v3 fixture.
- `go test ./...`, gofmt, golangci-lint and `openspec validate --all --strict` pass.

## Rollback

Revert the change. v2 documents keep verifying; v3 documents are rejected as an unknown schema.
