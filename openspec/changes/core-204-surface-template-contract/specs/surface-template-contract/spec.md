## ADDED Requirements

### Requirement: Beamfall owns a versioned template registry

Beamfall SHALL own every plugin-selectable surface template, its native renderers, typed slot schema,
state mapping, variants, budgets, and conformance fixtures. A plugin surface SHALL name a stable
shape-based template ID and an inclusive `major.minor` compatibility range contained within one
major. Plugins SHALL NOT supply executable or interpreted UI.

#### Scenario: Plugin package contains a renderer

- **WHEN** a package supplies HTML, script, CSS, native view code, downloaded bytecode, or a dynamic
  template definition
- **THEN** admission fails before any client evaluates the payload

### Requirement: The initial registry covers complete plugin workflows

The registry SHALL provide versioned families for catalog browse, catalog detail, catalog search,
form/configuration, multi-step wizard, durable job, staged review/commit, status/diagnostics,
playback companion, and CORE-205 interactive sessions. Account, profile, global navigation,
consent, authorization, recovery, update, global settings, player transport, real-time session
transport, and input authority SHALL remain non-replaceable host surfaces.

#### Scenario: Plugin adds read-along cues

- **WHEN** a plugin binds timed cues to a playback companion surface
- **THEN** the host may render cues beside playback but the plugin cannot replace transport or the
  player shell

#### Scenario: Emulator plugin offers remote play

- **WHEN** a plugin binds a target, compatible runtime choices, controller options, and launch
  action to `interactive.session`
- **THEN** the host renders its native interactive-session workflow and retains exclusive authority
  over authenticated real-time transport and input

### Requirement: Named slots are typed and bounded

Each template version SHALL publish stable named slots with a closed data shape, binding kind,
minimum and maximum cardinality, text/artwork/result bounds, paging and hydration policy, semantic
role, supported states, allowed variants, and absence behavior. Bindings SHALL be a tagged union and
SHALL reuse existing `SourceSpec`, `LocaleString`, artwork, `ConfigFieldSpec`, permission, and
`ActionSpec` contracts where those shapes apply. Unknown, duplicate, dangling, wrong-shaped, or
over-budget bindings SHALL fail validation.

#### Scenario: Media feed is bound to copy

- **WHEN** a surface binds a `media-feed` source to a slot whose shape is `copy`
- **THEN** bundle validation rejects the surface

#### Scenario: Large collection is returned

- **WHEN** a valid source has more results than its slot's first-window budget
- **THEN** the host renders a bounded window and exposes template-owned paging without materializing
  the full collection

### Requirement: Copy, theme, and artwork variants stay host-safe

Plugin copy SHALL be bounded plain `LocaleString` text with an English fallback. Hosts SHALL own
validation, permission, risk, navigation, and state copy. Presentation choices SHALL come from each
template's closed theme, density, card, emphasis, and artwork-role vocabularies; raw styling,
breakpoints, animation, markup, external URLs, local paths, and image transforms SHALL be rejected.
The host SHALL choose platform, high-contrast, large-text, reduced-motion, low-power, derivative,
crop, and fallback variants.

#### Scenario: Plugin requests raw styling

- **WHEN** a binding contains a color, font, CSS rule, layout constraint, or animation program
- **THEN** validation fails rather than forwarding it to clients

### Requirement: Capability negotiation and fallback are deterministic

A client SHALL advertise each supported template major, maximum minor, optional capabilities, and
hard limits. Core SHALL select the highest implemented version in the plugin's range whose required
capabilities are present. Unknown templates, majors, required slots, required capabilities, and
binding tags SHALL fail closed. Unknown optional additions in a compatible minor MAY be skipped.
On failure the host SHALL follow an acyclic, bounded fallback to another independently valid surface;
otherwise it SHALL omit an optional surface or show a host-owned incompatible state for a required
surface. It SHALL NOT guess or leave a blank shell.

#### Scenario: Required capability is absent

- **WHEN** a required surface needs staged conflict selection and the client does not advertise it
- **THEN** the host uses the declared compatible fallback or renders the host-owned incompatible
  state without partially committing changes

### Requirement: Actions and workflow transitions remain server-authoritative

An action binding SHALL reference an existing validated `ActionSpec`. Core SHALL execute it only
after rechecking session, Reveal scope, target, permission, risk, and current state. Forms SHALL use
closed typed fields and SHALL keep secret values solely in a secret store. Wizards SHALL use bounded
server-validated steps and opaque scoped resume tokens. Jobs SHALL use durable host states and
bounded progress/log/artifact feeds. Staged review SHALL bind a typed preview revision and SHALL
reject stale commit attempts. No binding SHALL contain a callback, network request, script, query,
or executable transition.

#### Scenario: Preview changes before commit

- **WHEN** a user submits a review surface with a revision older than the current preview
- **THEN** Core refuses the commit and the host renders the `conflict` state

### Requirement: Interactive sessions are host-owned and independently negotiated

An `interactive.session` template SHALL provide typed bounded slots for target and launch,
preflight checks, controller assignment/mapping, runtime choice, authoritative session/reconnect
state, latency/quality telemetry, save states, and suspend/resume/reset/quit/error actions. It SHALL
be distinct from ordinary playback. Core and the client SHALL own authenticated real-time media,
session arbitration, short-lived launch grants, input capture/routing, reconnect authorization,
quality adaptation, and action execution. Plugin bindings SHALL be data and existing host action
references only and SHALL NOT contain a transport, protocol handler, input callback, arbitrary UI,
or credential.

Clients SHALL separately advertise interactive transport, codec, controller, haptic, save-state,
and telemetry capabilities and limits. A semantic fallback MAY reduce quality or controller
features, or offer an authorized local-launch action. Missing required input semantics or transport
SHALL render an explicit unsupported/fallback state and SHALL NOT be guessed, emulated by plugin
code, or treated as media playback.

#### Scenario: Reconnect grant has expired

- **WHEN** a disconnected client attempts to reuse an expired or differently scoped input grant
- **THEN** Core refuses input and the host reauthorizes or ends the session without forwarding the
  event to the emulator runtime

#### Scenario: Client lacks a required controller capability

- **WHEN** the selected target requires an input capability the client did not advertise
- **THEN** negotiation chooses a declared compatible mapping/fallback or blocks launch with the
  host-owned unsupported state

### Requirement: Templates use complete host-owned state families

Template schemas SHALL map applicable data into `loading`, `ready`, `empty`, `partial`, `stale`,
`offline`, `unauthorized`, `permission-required`, `restricted`, `unsupported`, `unavailable`,
`validation-error`, `conflict`, `success`, `failure`, and `cancelled`. Interactive-session schemas
SHALL additionally map preflight, ready, launching, connected, degraded, reconnecting, suspended,
ended, and failed phases into those state families with safe host actions. Unknown states SHALL map to
`unavailable`. Restricted or unauthorized content SHALL contribute no identifying copy, counts,
artwork, timing, focus targets, cache data, or diagnostics. Skeletons SHALL be non-focusable; focus
SHALL move to a stable host anchor when visible content disappears.

#### Scenario: Profile relocks a restricted surface

- **WHEN** the focused item disappears after relock
- **THEN** the host removes all identifying state and restores focus to a stable visible anchor

### Requirement: Overrides cannot broaden authority

Surface resolution SHALL apply signed plugin defaults, then operator overrides, then permitted
profile overrides, then final host safety, accessibility, and performance policy. A plugin SHALL
enumerate which visibility, order, filter, sort, density, card, theme, and artwork choices are
overridable. Overrides SHALL NOT change template versions, shapes, actions, permissions, risk,
required states, or data access, and SHALL NOT reveal content hidden by policy. Invalid or stale
overrides SHALL be ignored with a reveal-neutral diagnostic.

#### Scenario: Profile chooses an undeclared sort

- **WHEN** a profile override requests a sort not allowed by the plugin surface
- **THEN** the host retains the last valid resolved/default sort without changing the signed bundle

### Requirement: Child composition is explicit and non-escalating

A child module MAY fill only a child-composable typed slot explicitly exposed by its selected
parent. The fill SHALL remain within the slot's interface/API range, shape, cardinality, placement,
actions, content budget, and CORE-202 permission/resource ceilings. Effective authority SHALL be the
intersection. A child SHALL NOT replace required parent content or a host shell, declare another
child slot, or compose recursively. Removing the child SHALL restore the parent's declared fallback
or empty state.

#### Scenario: Child attempts recursive composition

- **WHEN** a child declares or exposes another child surface slot
- **THEN** update planning or bundle validation fails before activation

### Requirement: Security and privacy budgets fail closed

Declarations and runtime results SHALL be bounded by template-owned byte, string, slot, row,
hydration, refresh, cache, and recursion limits. Reads and actions SHALL reauthorize at use time.
Queries SHALL use parameterized host APIs. Caches, snapshots, errors, telemetry, and diagnostics
SHALL be Reveal-safe, plugin-scoped, bounded, and free of secrets and submitted credential values.
Hosts SHALL reject arbitrary URLs, host paths, markup, dynamic expressions, handlers, and unbounded
payloads.

#### Scenario: Restricted result appears in a diagnostic

- **WHEN** hydration fails after filtering a restricted item
- **THEN** the diagnostic identifies only the fixed surface/slot error code and exposes no item data

### Requirement: Accessibility and adaptive performance are normative

Every template version SHALL define WCAG 2.2 AA semantics, names and values, reading/focus order,
focus restoration, Dynamic Type/reflow, contrast, reduced motion, screen-reader announcements,
keyboard/D-pad behavior, touch targets, and error identification. It SHALL also define bounded
mounting, paging, independent hydration/cancellation, caching, artwork, refresh, and effect budgets.
A host MAY reduce optional effects, prefetch, artwork resolution, mounted rows, and animation under
device pressure without changing meaning or hiding required actions.

#### Scenario: Low-power client cannot sustain an effect

- **WHEN** an optional visual effect exceeds the client's frame-time or thermal budget
- **THEN** the host substitutes the template's reduced effect while preserving semantic content and
  actions

### Requirement: Cross-client fixtures prove semantic parity

Each advertised template version SHALL have canonical machine-readable fixtures for every slot and
state, bounds, localization/RTL, accessibility modes, constrained devices/networks, hostile input,
capability/fallback behavior, action/form/wizard/job/review transitions, interactive-session
preflight/launch/reconnect/controller/save/suspend/quit/error behavior, overrides, child removal,
Reveal/relock, and legacy fallback. iOS, Android, web, TV, and Manager implementations SHALL emit a
normalized semantic trace covering nodes, actions, states, focus, requests, paging, diagnostics,
and budgets. A client SHALL NOT advertise a version until all required fixtures pass. Pixel identity
SHALL NOT be required.

#### Scenario: Renderer has only partial support

- **WHEN** a client renders a template but fails its required keyboard fixture
- **THEN** it does not advertise that template version or capability

### Requirement: Existing LayoutSpec wire behavior remains unchanged

The template contract SHALL be additive. A bundle containing only current `LayoutSpec`,
`SectionSpec`, `SourceSpec`, and `ActionSpec` fields SHALL encode, decode, validate, render, and accept
Core layout overrides exactly as before. Template-aware clients SHALL use a new declaration only
after negotiation. A browse/detail template MAY independently fall back to an explicitly named
legacy layout, but hosts SHALL NOT reinterpret or synthesize template bindings from legacy fields.

#### Scenario: Existing bundle is loaded by a template-aware host

- **WHEN** a released bundle contains no surface declaration
- **THEN** the host serves and renders its legacy layouts without changed JSON or semantics
