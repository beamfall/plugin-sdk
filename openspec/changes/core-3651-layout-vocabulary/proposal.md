# Extend the Plugin SDK layout vocabulary

Ticket CORE-3651, part 1.

## Why

Plugins need to distinguish people by credit role and declare playback progress and sorting
for a grid. The SDK defines these options as fixed values that hosts can validate.

## What changes

- Add an optional credit role to `entity-items` sources for the `person` archetype.
- Add optional progress and sort settings to grid sections.
- Validate the vocabulary and preserve it in the SDK bundle JSON.

Core manifest projection, feed evaluation, and client rendering are downstream work.
