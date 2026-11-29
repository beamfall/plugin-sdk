# Listener-selectable grid filters and sorts

## Why

CORE-3660 lets listeners change the progress filter and ordering while viewing a grid.
The SDK needs to declare the available choices and their defaults in the grid manifest.

## What Changes

- Add optional `ProgressFilterOptions` and `DefaultProgressFilter` to grid sections.
- Add optional `SortKeyOptions` and `DefaultSortKey` to grid sections. A sort choice carries
  a `SortKey` and, for a person relation, its `SortCreditRole`.
- Add `any` to the progress filter vocabulary so a grid can explicitly offer an unfiltered choice.
- Validate choices and defaults against the existing grid vocabularies and bundle credit roles.

## Impact

Bundles without choices keep their fixed or source-default settings. Hosts need to consume
the new manifest fields to expose the controls.
