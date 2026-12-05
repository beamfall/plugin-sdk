## 1. Contract (this slice)

- [x] 1.1 Inventory existing Layout/Section/Source/Action wire behavior, Core overrides, rendering
  conformance, real plugin workflows, and CORE-202 child-slot ceilings.
- [x] 1.2 Specify the minimum complete versioned template registry, typed slots, workflow/state
  model, CORE-205 interactive-session/remote-play boundary, negotiation/fallback, overrides, child
  composition, and security/a11y/performance floors.
- [x] 1.3 Specify cross-client semantic fixtures and explicit legacy wire compatibility.

## 2. Follow-on API review

- [ ] 2.1 Review template and result-shape ownership with Core, Apple, Android, web, TV, Manager,
  and plugin maintainers; record the binding ADR/API decision before exporting Go types.
- [ ] 2.2 Add optional `SurfaceSpec` declarations and strict bounded validation without changing
  current Layout/Section JSON; add legacy JSON and hostile-input/fuzz fixtures.
- [ ] 2.3 Publish the canonical machine-readable registry and generated SDK reference.

## 3. Follow-on host and clients

- [ ] 3.1 Add Core negotiation, authorization, override resolution, child-fill validation, and
  reveal-neutral diagnostics behind a default-off capability.
- [ ] 3.2 Implement normalized semantic fixture runners for Core, iOS/tvOS/Manager, Android, and web.
- [ ] 3.3 Ship template families only when every required fixture passes; keep unsupported
  capabilities absent rather than claiming partial compatibility.

## 4. Verification

- [ ] 4.1 Run strict OpenSpec validation when the shared validation lane is free.
- [ ] 4.2 Run SDK static/unit/fuzz and downstream conformance gates only after implementation exists
  and the validation lane is explicitly available.
