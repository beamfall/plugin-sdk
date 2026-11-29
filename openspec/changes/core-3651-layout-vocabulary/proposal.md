# Extend the Plugin SDK layout vocabulary

Ticket CORE-3651, part 1.

## Why

Plugins need to distinguish people by credit role and declare playback progress and sorting
for a grid. The SDK defines the supported filter and sort shapes. Bundles supply their own
credit role IDs and display labels.

## What changes

- Declare up to 16 credit roles per bundle and let `entity-items` sources for the `person`
  archetype select a declared role.
- Add optional progress filters and grid sort keys, including person relations and existing
  ordered-container positions.
- Validate declarations and references and preserve them in the SDK bundle JSON.

Core manifest projection, feed evaluation, and client rendering are downstream work.
