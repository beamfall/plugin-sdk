## 1. Contract (this slice)

- [x] 1.1 Inventory existing Layout/Section/Source/Action wire behavior, Core overrides, rendering
  conformance, real plugin workflows, and CORE-202 child-slot ceilings.
- [ ] 1.2 Complete review of the minimum versioned template registry, typed slots, workflow/state
  model, CORE-205 interactive-session/remote-play boundary, negotiation/fallback, overrides, child
  composition, and security/a11y/performance floors.
- [ ] 1.3 Ratify cross-client semantic/performance fixture profiles and explicit legacy wire
  compatibility with every client owner; this draft is not an implementation-complete claim.

## 2. Follow-on API review

- [ ] 2.1 Review template and result-shape ownership with Core, Apple, Android, web, TV, Manager,
  and plugin maintainers; record the binding ADR/API decision before exporting Go types.
- [ ] 2.2 Land a security-reviewed CORE-205 runtime-adapter and launch/input-grant ADR covering
  isolation, resource ceilings, origin/device/audience/channel binding, replay, concurrency,
  reconnect, and revocation. Interactive implementation remains blocked until it is accepted.
- [ ] 2.3 Design `SurfaceActionBinding` target/session/phase/idempotency/result/revision semantics,
  host confirmation/icon precedence, and the secret-ref field contract; do not infer them from
  current `ActionSpec` or `ConfigFieldSpec`.
- [ ] 2.4 Additively deliver legacy detail role/archetype/entity-kind and Core's resolved renderer
  choice in the negotiated manifest. Until shipped, detail fallback stays unavailable/`host-state`.
- [ ] 2.5 Add optional `SurfaceSpec` declarations and strict bounded validation without changing
  current Layout/Section JSON; add legacy JSON and hostile-input/fuzz fixtures.
- [ ] 2.6 Publish the canonical machine-readable registry and generated SDK reference.

## 3. Follow-on host and clients

- [ ] 3.1 Add Core negotiation, authorization, override resolution, child-fill validation, and
  reveal-neutral diagnostics behind a default-off capability.
- [ ] 3.2 Implement normalized semantic/performance fixture runners for Core, iOS/tvOS/Manager,
  Android, web, and desktop viewer, including the network/sample/controller lifecycle matrix.
- [ ] 3.3 Ship template families only when every required fixture passes; keep unsupported
  capabilities absent rather than claiming partial compatibility.

## 4. Verification

- [x] 4.1 Run the repository-local strict OpenSpec validator for this documentation-only change.
- [ ] 4.2 Run SDK static/unit/fuzz and downstream conformance gates only after implementation exists
  and the validation lane is explicitly available.
