# Naming preset alternatives and conditions (CORE-5042)

## Why

A library holds one naming preset, and a template has no "unless". A mixed
library's default therefore cannot name films one way and episodes another: the
Film and TV default renders an episode as `S02E03 · Name - S02E03.mkv`.

## What Changes

- `NamingPresetSpec.Alternatives`: preset IDs tried, in order, before the preset
  itself.
- `NamingPresetSpec.AppliesWhen`: declared media field values a Media item must
  hold for the preset to be used; an empty value requires the field to be absent.
- `FileManagementSpec.PresetRenderer` gives hosts and `sdktest` one selection
  rule. When no candidate applies and renders completely, the item has no name
  and the host leaves it alone.

## Impact

Additive. Presets that declare neither field render as before. A host built on
an earlier SDK ignores the fields on compiled-in bundles and refuses a
serialized bundle that carries them, as it does for any field it does not know.
`const Version` is unchanged.
