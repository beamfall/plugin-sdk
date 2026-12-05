# Define the complete host-rendered plugin surface contract

## Why

`LayoutSpec` safely describes catalog browse and entity-detail pages, but it cannot describe the
setup, configuration, search, long-running job, staged review, or status workflows already needed
by Beamfall plugins. Filling those gaps client by client would create plugin-specific UI and
behavior drift. CORE-204 needs one additive contract in which Beamfall owns the native templates
and plugins only bind bounded data and host actions.

## What Changes

- Define a versioned registry of shape-named Beamfall templates for catalog, search, form, wizard,
  job, staged-review, status, playback-companion, and interactive-session surfaces, including
  CORE-205's emulator remote-play workflow.
- Define typed named slots, result shapes, cardinality, variants, state families, action/form
  bindings, fallback and capability negotiation.
- Define safe operator/profile overrides and one-level child-module composition consistent with
  CORE-202's permission and resource ceilings.
- Define mandatory security, accessibility, performance, and cross-client conformance fixtures.
- Preserve the current `LayoutSpec`, `SectionSpec`, `SourceSpec`, and `ActionSpec` wire meaning;
  template declarations are a future additive SDK field and require explicit negotiation. This
  does not freeze renderer defects or prevent corrections required by existing conformance rules.

## Impact

This change is design and contract only. It adds no arbitrary UI language and changes no current
bundle wire bytes. Follow-on implementation may add optional SDK declarations, validation, a Core
template registry, and client renderers only after the contract and conformance fixtures are
reviewed together.

CORE-204 owns the surface contract. CORE-202 may reference it for child-package planning, but the
update resolver remains independent of presentation.
