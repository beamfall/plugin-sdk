# Declare named multi-field Media sorts

Ticket: CORE-3812 (`queue:core:main`).
Status: proposed.

## Why

Karaoke declares Sortable text Media fields brand, disc-id and track (CORE-3134), and its design
(assign-media.md section 6) orders a songbook by disc: label, then disc, then track. Grid sort keys
are a fixed core list and a host field sort orders by one field then title, so a bundle has no way
to declare that order.

## What Changes

- `Bundle.MediaSorts []MediaSortSpec`: a plugin-named order with a slug `Name`, a `Label` and 1 to
  `MaxMediaSortFields` (4) declared Sortable text `MediaFields` in key order.
- Validation is fail-closed: a bad or duplicate name, a missing or non-English-anchored label, an
  empty or oversized key list, a repeated key, or a key that is not a declared Sortable text Media
  field rejects the bundle.
- Host semantics are documented on the type: each key in turn, ignoring case, then title; a blank
  value trails its key.

## Impact

Additive, released as minor v0.6.0. Bundles that declare no sort behave as before; hosts that
predate the field ignore it. Core applies it in library browse (core branch `claude/cl-3812`) once
it pins v0.6.0; karaoke declares Disc order after both.
