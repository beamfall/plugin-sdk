## ADDED Requirements

### Requirement: Beamfall owns a versioned template registry

Beamfall SHALL own every plugin-selectable template, native renderer, slot schema, state mapping,
budget, and fixture. A surface SHALL select a shape-based template ID and an inclusive `major.minor`
range within one major. Plugins SHALL NOT supply executable or interpreted UI.

#### Scenario: Package contains a renderer

- **WHEN** a package supplies HTML, script, CSS, native view code, bytecode, or a dynamic template
- **THEN** admission fails before any client evaluates it

### Requirement: Surface placements are closed

Placement SHALL be one of `library-home`, `entity-detail`, `search`, `plugin-manage`, `setup`,
`workflow`, `job-detail`, `status-detail`, `playback-companion`, or `interactive-session`. Each
template version SHALL list its allowed placements. Global host shells are not placements.

#### Scenario: Plugin requests a global account overlay

- **WHEN** a surface uses an unknown placement or attempts to replace an account shell
- **THEN** validation rejects it

### Requirement: The registry covers complete plugin workflows

The registry SHALL include catalog browse/detail/search, form, wizard, durable job, staged review,
status, playback companion, and CORE-205 interactive-session families. Account, profile,
navigation, consent, authorization, recovery, update, global settings, player transport, real-time
transport, and input authority SHALL remain host-owned.

#### Scenario: Plugin adds read-along cues

- **WHEN** a plugin binds timed cues to a playback companion
- **THEN** the host may render cues but the plugin cannot replace player transport

### Requirement: Named slots have closed shapes

Each template version SHALL publish stable named slots with a closed data shape and binding kind.
Bindings SHALL be a tagged union and SHALL reuse existing SDK leaf contracts only where their
semantics are sufficient. Unknown, duplicate, dangling, or wrong-shaped bindings SHALL fail.

#### Scenario: Media feed is bound to copy

- **WHEN** a surface binds `media-feed` data to a `copy` slot
- **THEN** validation rejects the surface

### Requirement: Slot cardinality and results are bounded

Each slot SHALL define binding cardinality, result/page limits, text/artwork limits, hydration,
paging, semantic role, supported states, variants, and absence behavior. `catalog.browse.content`
SHALL require 1..24 feed bindings; a valid feed MAY return zero visible rows and enter `empty`.

#### Scenario: Large collection is returned

- **WHEN** a source exceeds its first-window limit
- **THEN** the host renders a bounded window and pages without materializing the full result

### Requirement: Localized copy remains plain and bounded

Plugin copy SHALL be bounded plain `LocaleString` text with an English fallback. Hosts SHALL own
validation, permission, risk, navigation, and state copy. Markup and format programs SHALL fail.

#### Scenario: Plugin supplies markup

- **WHEN** localized copy contains an executable or markup payload
- **THEN** the host treats it as invalid rather than rendering it

### Requirement: Theme and artwork variants remain host-owned

Presentation SHALL select closed template vocabularies for theme, density, card, emphasis, artwork
role, and host icon token. Raw styling, breakpoints, animation, URLs, paths, image bytes, and image
transforms SHALL fail. The host SHALL resolve device and accessibility variants.

#### Scenario: Plugin requests raw styling

- **WHEN** a binding contains a color, CSS rule, constraint, or animation program
- **THEN** validation rejects it

### Requirement: Capability reports are typed and authenticated

Capabilities SHALL use closed IDs, dependency rules, fixed units, and comparison directions. A
report SHALL bind to enrollment and include client family, OS, build identity, registry digest, and
expiry. `mobile` and `tv` SHALL report independently even when sharing code.

#### Scenario: Report has unknown units

- **WHEN** a capability limit uses an unknown ID or unit
- **THEN** Core ignores that capability and fails any dependency on it closed

### Requirement: Version negotiation is deterministic

Core SHALL select the highest implemented version in the plugin range whose required capabilities
and limits are satisfied. Unknown templates, majors, required slots, capabilities, and binding tags
SHALL fail closed. A compatible minor's unknown optional addition MAY be skipped.

#### Scenario: Required capability is absent

- **WHEN** staged conflict selection is required but unadvertised
- **THEN** the host selects a valid fallback or its incompatible state without partial commit

### Requirement: Fallback is a bounded tagged union

Fallback SHALL be `surface`, `legacy-layout`, or `host-state`. Graphs SHALL be acyclic, same-placement,
and at most four edges deep. Each edge SHALL preserve or reduce authority, sensitivity, actions, and
required capabilities. An optional surface may be omitted only after fallback fails.

#### Scenario: Fallback escalates sensitivity

- **WHEN** a fallback would reveal data hidden by the original surface policy
- **THEN** validation or resolution rejects that edge

### Requirement: Legacy fallback is capability-negotiated

Before choosing `legacy-layout`, the host SHALL support that layout's role/archetype, section and
source kinds, artwork, filters, sorts, and playback affordances. It SHALL NOT translate unknown
legacy vocabulary into template bindings.

#### Scenario: Client lacks a legacy section kind

- **WHEN** a required legacy fallback section is unsupported
- **THEN** fallback continues or reaches a host state instead of claiming full compatibility

### Requirement: Surface actions add required invocation context

`SurfaceActionBinding` SHALL reference `ActionSpec` and add typed target, session phase, idempotency,
result shape, optional revision source, and closed host icon token. Current `ActionSpec` alone SHALL
NOT be treated as carrying those semantics.

#### Scenario: Commit lacks a preview revision

- **WHEN** a review commit requires a revision and its action binding has none
- **THEN** surface validation fails

### Requirement: Host risk copy has precedence

Core SHALL execute an action only after rechecking session, Reveal, target, permission, risk, phase,
and revision. The host SHALL own confirmation and permission copy. Existing plugin
`ActionSpec.Confirmation` SHALL NOT replace or weaken that copy.

#### Scenario: Plugin minimizes destructive risk

- **WHEN** plugin confirmation contradicts the host's destructive-action warning
- **THEN** the host warning remains authoritative and the plugin text is omitted

### Requirement: Forms distinguish non-secret and secret fields

`ConfigFieldSpec` MAY back non-secret fields only. A separately reviewed `secret-ref-field` SHALL
write directly to the host secret store and return configured/absent state plus opaque `AuthRef`.
Plaintext SHALL NOT enter declarations, manifests, restoration state, telemetry, snapshots, or
review output.

#### Scenario: Credential form is restored

- **WHEN** a client restores a credential form after restart
- **THEN** it receives configured state, not the prior plaintext value

### Requirement: Wizards, jobs, and reviews are server-authoritative

Wizards SHALL use bounded server-validated steps and scoped opaque resume tokens. Jobs SHALL use
durable host states and bounded progress/log/artifact feeds. Review SHALL bind a typed preview
revision and reject stale commit. Bindings SHALL NOT contain callbacks, queries, or transitions.

#### Scenario: Preview changes before commit

- **WHEN** a submitted review revision is stale
- **THEN** Core refuses commit and the host enters `conflict`

### Requirement: Interactive-session slots are state-dependent

`interactive.session` SHALL type and bound target/launch, preflight, controllers, runtime choices,
session/reconnect, telemetry, save states, and lifecycle actions. Its session reference SHALL have
cardinality 0..1 and SHALL be absent before successful launch and after terminal cleanup.

#### Scenario: Preflight surface has a session reference

- **WHEN** a declaration or response exposes a session before launch authorization
- **THEN** validation rejects it and no real-time channel opens

### Requirement: Interactive phases map exactly to state families

`preflight`/`launching` SHALL map to `loading`; `ready`/`connected` to `ready`; `degraded` to
`partial`; `reconnecting` to `stale` with an authorized last frame or `offline` without one;
`suspended` to `unavailable`; normal end to `success`; quit to `cancelled`; and failure to `failure`
or preflight `validation-error`.

#### Scenario: Session reconnects without a retained frame

- **WHEN** an authorized session enters `reconnecting` with no safe last frame
- **THEN** every client exposes `offline`, not `ready` or `stale`

### Requirement: Interactive runtime adapters require a binding ADR

Before implementation, a binding ADR SHALL define a Core-owned bounded runtime-adapter seam,
including isolation, lifecycle, resources, capability/error mapping, and revocation. An adapter SHALL
NOT receive account credentials or input grants, open arbitrary listeners, or define UI.

#### Scenario: Plugin names an unregistered runtime adapter

- **WHEN** a runtime choice does not reference a Core-registered adapter
- **THEN** preflight fails closed

### Requirement: Interactive grants are narrow and replay-safe

Launch/input grants SHALL bind server, origin, enrolled device, profile, audience, target, session,
channel, and expiry. Control grants SHALL be single-use per connection, replay-protected,
concurrency-limited, rotated on reconnect, and revoked on replacement, relock, revoke, or end.

#### Scenario: Reconnect grant is replayed

- **WHEN** a consumed, expired, cross-origin, cross-device, or cross-session control grant is reused
- **THEN** Core forwards zero input events and closes or reauthorizes the channel

### Requirement: Interactive latency and buffering gates are measurable

On the versioned reference LAN profile, input receipt to presented-frame acknowledgement SHALL be
p95 <=80 ms and p99 <=120 ms over ten minutes. Video queue SHALL be <=2 decoded frames and audio
queue <=60 ms. Late video SHALL drop rather than accumulate, and input SHALL not wait on media.

#### Scenario: Encoder falls behind

- **WHEN** real-time frames arrive later than the two-frame queue permits
- **THEN** superseded frames drop and the client does not build a playback buffer

### Requirement: Controller forwarding is bounded and safe

The standard profile SHALL support four assigned controllers. Assignment SHALL be unique by
session/player/control. Disconnect, revoke, relock, background, and end SHALL stop forwarding within
250 ms; zero later events SHALL reach the runtime.

#### Scenario: Two players claim one control

- **WHEN** concurrent assignments overlap the same session/player/control tuple
- **THEN** Core accepts at most one and forwards no ambiguous input

### Requirement: Interactive capabilities negotiate independently

Clients SHALL separately advertise real-time transport, codec, controller, haptic, save-state,
telemetry, controller-count, and latency capabilities. Fallback MAY reduce quality/features or offer
local launch. Missing input semantics SHALL NOT be guessed or treated as media playback.

#### Scenario: TV and mobile share a build

- **WHEN** only the TV enrollment advertises four-controller input
- **THEN** a mobile enrollment cannot inherit that capability from shared code or build identity

### Requirement: Templates use host-owned state families

Schemas SHALL select from `loading`, `ready`, `empty`, `partial`, `stale`, `offline`, `unauthorized`,
`permission-required`, `restricted`, `unsupported`, `unavailable`, `validation-error`, `conflict`,
`success`, `failure`, and `cancelled`. Unknown states SHALL map to `unavailable`.

#### Scenario: Unknown state arrives

- **WHEN** a client receives a state outside the selected template version
- **THEN** it renders `unavailable` and no enabled action inferred from that state

### Requirement: Restricted states reveal nothing

Restricted and unauthorized content SHALL contribute no identifying text, counts, artwork, timing,
focus target, cache payload, or diagnostic. Skeletons SHALL not focus. When visible content
disappears, focus SHALL move to a stable host anchor.

#### Scenario: Profile relocks a surface

- **WHEN** the focused restricted item disappears after relock
- **THEN** identifying state is removed and focus moves to a safe visible anchor

### Requirement: Overrides cannot broaden authority

Resolution SHALL apply signed defaults, operator override, permitted profile override, then host
policy. Plugins SHALL enumerate overridable presentation choices. Overrides SHALL NOT change
versions, shapes, actions, permissions, risk, states, or data access. Invalid overrides are ignored.

#### Scenario: Profile chooses an undeclared sort

- **WHEN** a profile requests a sort absent from allowed choices
- **THEN** the host retains the last valid/default sort without changing the bundle

### Requirement: Child composition is explicit

A child MAY fill only a child-composable typed slot exposed by its selected parent. It SHALL remain
within interface/API, shape, cardinality, placement, action, content, and CORE-202 permission/resource
ceilings. Effective authority SHALL be the intersection.

#### Scenario: Child exceeds the parent slot

- **WHEN** a child asks for another permission or more rows than the exposed slot allows
- **THEN** planning or validation fails before activation

### Requirement: Child composition cannot recurse

A child SHALL NOT replace required parent content or a host shell, declare a child slot, or compose
recursively. Removing it SHALL restore the parent's declared fallback or empty state.

#### Scenario: Child exposes another child slot

- **WHEN** a child declares a nested fill point
- **THEN** planning or validation fails before activation

### Requirement: Security and privacy budgets fail closed

Declarations/results SHALL obey byte, string, slot, row, hydration, refresh, cache, and recursion
limits. Reads/actions SHALL reauthorize. Host APIs SHALL parameterize queries. Caches, errors,
telemetry, and diagnostics SHALL be Reveal-safe, scoped, bounded, and secret-free.

#### Scenario: Restricted result fails hydration

- **WHEN** hydration fails after filtering a restricted item
- **THEN** diagnostics contain only fixed surface/slot error codes

### Requirement: Baseline rendering performance is measurable

On the versioned fixture client, available structure SHALL be usable within 100 ms. Main-thread
tasks SHALL be <=8 ms and animated interaction p95 frame time <=16.7 ms. A host MAY reduce optional
effects and resolution but SHALL preserve meaning and required actions.

#### Scenario: Low-power device exceeds frame budget

- **WHEN** an optional effect causes the p95 frame gate to fail
- **THEN** the host selects its reduced variant and the semantic trace stays equivalent

### Requirement: Search performance is measurable

Against the one-million-item fixture, indexed search SHALL return 50 first-page results in p95
<=200 ms warm and <=750 ms after process start. Superseded queries SHALL cancel within 100 ms.
Search SHALL NOT scan or materialize the complete collection.

#### Scenario: User rapidly changes a query

- **WHEN** a new query supersedes one in flight
- **THEN** old work cancels within 100 ms and cannot overwrite the new result state

### Requirement: Paging and mounting are bounded

Collection surfaces SHALL mount <=72 item nodes, request <=100 rows per page, and overscan <=2
viewports. Page navigation SHALL do O(page-size) client work and at most one foreground request.
Discarded pages SHALL release item/artwork references.

#### Scenario: User pages through a large collection

- **WHEN** the user advances through ten pages
- **THEN** mounted nodes and retained payloads stay within the registry/cache limits

### Requirement: Inactive surfaces have zero continuing cost

Within 100 ms after cancellation settles, an unmounted, hidden, unsupported, inactive, or replaced
surface SHALL have zero polling, hydration, animation callbacks, media decode, and plugin work, and
retain no surface-owned item/artwork payloads.

#### Scenario: Fallback replaces a surface

- **WHEN** negotiation switches to fallback
- **THEN** the rejected surface reaches zero continuing work within 100 ms

### Requirement: Accessibility gates are measurable

Applicable fixtures SHALL report zero serious/critical semantic violations, reach every focusable
node once in declared order, and emit at most one equivalent live announcement per transition.
Templates SHALL retain WCAG 2.2 AA, reflow, contrast, reduced-motion, input, and error semantics.

#### Scenario: State changes once

- **WHEN** a job changes from running to failed
- **THEN** each applicable assistive modality receives one equivalent failure announcement

### Requirement: Fixture modalities are explicit

Each fixture SHALL declare applicable `touch`, `keyboard`, `pointer`, `dpad`, `screen-reader`, and
`controller` modalities. A runner SHALL assert only advertised applicable modalities. Absence of a
template-required modality SHALL fail negotiation, not silently skip the fixture.

#### Scenario: Touch-only client runs TV fixtures

- **WHEN** a fixture requires D-pad input and the template requires that modality
- **THEN** the touch-only client cannot advertise that template profile

### Requirement: Conformance fixtures have an executable oracle

A fixture SHALL contain registry/profile digests, capability report, resolved input, virtual clock,
stimuli, expected trace assertions, and numeric budgets. A trace SHALL record semantic nodes,
states, focus, announcements, actions, requests, cancellation, paging, diagnostics, counters, and
timestamps.

#### Scenario: Required trace event is absent

- **WHEN** a renderer omits a required cancellation or focus event
- **THEN** the oracle fails at a stable assertion path with expected and actual values

### Requirement: Oracle normalization is deterministic

The oracle SHALL symbolize volatile IDs/time, sort only registry-declared unordered values, and
report percentile samples plus fixture/profile digests. Missing events and unexpected
authority-bearing events SHALL fail. Optional events SHALL be explicitly allowed by schema.

#### Scenario: Renderer emits an extra enabled action

- **WHEN** a trace contains an authority-bearing action absent from expected/optional events
- **THEN** conformance fails even if pixels match

### Requirement: Clients advertise only proven conformance

iOS, Android, web, TV, and Manager SHALL run common semantic fixture IDs. Pixel identity SHALL NOT
be required. A client SHALL NOT advertise a template/version/capability until its required semantic,
performance, security, and applicable-modality fixtures pass.

#### Scenario: Renderer has partial keyboard support

- **WHEN** its required keyboard fixture fails
- **THEN** it omits the version or capability instead of claiming partial compatibility

### Requirement: Existing LayoutSpec wire semantics remain unchanged

Current `LayoutSpec`, `SectionSpec`, `SourceSpec`, and `ActionSpec` fields SHALL retain their JSON and
declared meaning. New hosts SHALL use templates only after negotiation and SHALL NOT synthesize
bindings from legacy fields. This promise SHALL NOT freeze defects or prevent conformance fixes.

#### Scenario: Existing bundle loads on a new host

- **WHEN** a released bundle contains no surface declaration
- **THEN** the host uses its legacy layout contract and may correct renderer drift without changing
  the bundle wire meaning
