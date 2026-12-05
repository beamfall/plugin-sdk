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

### Requirement: Placement discovery and multiplicity are deterministic

Cardinality SHALL be <=1 per plugin plus Library for `library-home`, entity kind for `entity-detail`,
server for search/manage/setup/status, job kind for `job-detail`, or session for playback/interactive.
`workflow` SHALL be <=16 per plugin+server.

#### Scenario: Two singleton management surfaces are declared

- **WHEN** one plugin exceeds the `plugin-manage` cardinality for the same scope
- **THEN** validation rejects the bundle instead of selecting by load order

### Requirement: Placement scopes and discovery are fixed

Library/entity surfaces SHALL use navigation/entity manifests; search, workflow, job, status, setup,
and inventory surfaces their matching host registries; companions the active session manifest.
Resolution SHALL apply Profile/Reveal or operator/admin/session scope appropriate to that registry.

#### Scenario: Search contribution bypasses Reveal scope

- **WHEN** a search surface is resolved for a Profile
- **THEN** only its Reveal-filtered search-registry contribution is discoverable

### Requirement: Placement ordering is stable

Ordered placements SHALL use bounded `order`, then `(pluginID, surfaceID)` tie-break. Library order
precedes that tie-break for library homes; exact entity/job kind and active plugin select their
singleton surfaces. Load order SHALL never decide presentation.

#### Scenario: Workflow order values tie

- **WHEN** two workflow surfaces have the same `order`
- **THEN** plugin and surface IDs produce the same order on every host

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
report SHALL bind to enrollment and include provenance-verified family, OS/build identity, registry
digest, and expiry. Family/build SHALL be server-derived, not trusted from the report payload.

#### Scenario: Report has unknown units

- **WHEN** a capability limit uses an unknown ID or unit
- **THEN** Core ignores that capability and fails any dependency on it closed

#### Scenario: Shared code reports as another client family

- **WHEN** a mobile payload claims the enrolled TV or desktop-viewer family/build
- **THEN** Core uses enrollment/build provenance and refuses the promoted capabilities

### Requirement: Version negotiation is deterministic

Core SHALL select the highest implemented version in the plugin range whose required capabilities
and limits are satisfied. Unknown templates, majors, required slots, capabilities, and binding tags
SHALL fail closed. A compatible minor's unknown optional addition MAY be skipped.

#### Scenario: Required capability is absent

- **WHEN** staged conflict selection is required but unadvertised
- **THEN** the host selects a valid fallback or its incompatible state without partial commit

### Requirement: Fallback is a bounded tagged union

Fallback SHALL be `surface`, `legacy-layout`, or `host-state`. Graphs SHALL be acyclic, same-placement,
and at most four edges deep. Before traversal, the failed surface SHALL be suppressed and cancelled.
The path SHALL use maximum sensitivity/union restrictions and intersect permissions/actions.

#### Scenario: Fallback escalates sensitivity

- **WHEN** a fallback would reveal data hidden by the original surface policy
- **THEN** validation or resolution rejects that edge

### Requirement: Legacy fallback is capability-negotiated

Before choosing `legacy-layout`, the host SHALL support and receive that layout's role/archetype, section and
source kinds, artwork, filters, sorts, and playback affordances. It SHALL NOT translate unknown
legacy vocabulary into template bindings.

#### Scenario: Client lacks a legacy section kind

- **WHEN** a required legacy fallback section is unsupported
- **THEN** fallback continues or reaches a host state instead of claiming full compatibility

#### Scenario: Matching archetype is not delivered

- **WHEN** an entity-detail fallback names an archetype absent from the delivered manifest
- **THEN** resolution remains on `host-state` or another valid fallback

### Requirement: Legacy detail fallback awaits resolved renderer delivery

Until the manifest additively delivers legacy detail role/archetype/entity-kind and Core's resolved
renderer choice, entity-detail legacy fallback SHALL remain unavailable/`host-state`.

#### Scenario: Old manifest omits resolved detail renderer

- **WHEN** a client negotiates an entity-detail fallback against that manifest
- **THEN** it stays on `host-state` rather than inferring a renderer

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
concurrency-limited, rotated on reconnect, and invalid after key-epoch change or restart.

#### Scenario: Reconnect grant is replayed

- **WHEN** a consumed, expired, cross-origin, cross-device, or cross-session control grant is reused
- **THEN** Core forwards zero input events and closes or reauthorizes the channel

### Requirement: Interactive revocation has explicit cutoffs

Logout, permission removal, replacement connection, relock, suspend, crash, revoke, and end SHALL
stop forwarding within 250 ms. Restart/key-epoch change SHALL invalidate grants before acceptance.
Authorization heartbeat SHALL be <=1 second with a 2.25-second hard lease on silent partition.

#### Scenario: Permission is removed

- **WHEN** control permission is removed during a session
- **THEN** forwarding stops within 250 ms and no later event reaches the runtime

### Requirement: Controller packets are ordered and fresh

Each packet SHALL carry authenticated session ID, physical-controller ID, monotonic sequence, and
client monotonic time. Core SHALL drop wrong IDs, duplicates/replays, sequence <= last accepted, and
events older than 100 ms after bounded clock-offset estimation.

#### Scenario: Old analog packet arrives late

- **WHEN** an older sequence arrives after its newer value
- **THEN** Core drops it without changing runtime state

### Requirement: Controller delivery matches control semantics

Button edges SHALL use a reliable ordered lane. Analog and motion values SHALL be latest-wins per
control. Clients SHALL send a complete held/neutral snapshot at >=20 Hz. Media backpressure SHALL
NOT delay controller delivery.

#### Scenario: Analog packets reorder

- **WHEN** several stick positions arrive out of order
- **THEN** only the newest accepted position is forwarded

### Requirement: Controller forwarding is bounded and safe

The standard profile SHALL support at least four physical controllers. Within one session, a physical
controller SHALL map to at most one player. The host SHALL own an unremappable secure-release chord.

#### Scenario: Two players claim one control

- **WHEN** two players claim one physical controller in a session
- **THEN** Core accepts at most one and forwards no ambiguous input

### Requirement: Controller loss always releases state

Blur, pointer-lock loss, detach, background, suspend, revoke, secure release, and quit SHALL synthesize
neutral/release and stop haptics within 250 ms, then forward nothing. Ten thousand lifecycle cycles
SHALL yield zero stuck controls and zero post-cutoff events.

#### Scenario: Controller detaches while a button is held

- **WHEN** the physical controller disconnects
- **THEN** the runtime receives release/neutral within 250 ms and no later input

### Requirement: Sensitive interactive channels default off

Microphone, camera, clipboard, and text injection SHALL be disabled unless separately authorized by
a scoped permission and channel grant. Control authorization SHALL NOT imply any of them.

#### Scenario: Game requests clipboard without a grant

- **WHEN** no clipboard permission/channel is active
- **THEN** the host returns unavailable and transfers no clipboard data

### Requirement: Input-to-photon tiers are normative

At 1% reference loss, physical-input-to-photon p95/p99 SHALL be <=50/75 ms wired LAN, <=70/100 ms
Wi-Fi LAN, <=120/180 ms WAN direct, and <=150/220 ms relay. Measurement SHALL start at physical
input capture and end at photodiode/presentation evidence, not an app acknowledgement.

#### Scenario: Relay misses its p99 gate

- **WHEN** relay p99 input-to-photon exceeds 220 ms on the reference matrix
- **THEN** that build cannot advertise the relay performance tier

### Requirement: Controller RTT and jitter tiers are normative

At 1% loss, controller RTT p95/p99 and jitter p95 SHALL be <=12/20/3 ms wired, <=30/50/8 ms Wi-Fi,
<=80/120/20 ms WAN direct, and <=110/160/30 ms relay. RTT SHALL use physical capture to an
authenticated runtime-receipt echo; jitter SHALL use accepted-event inter-arrival error.

#### Scenario: WAN controller jitter exceeds its gate

- **WHEN** WAN-direct p95 inter-arrival jitter exceeds 20 ms
- **THEN** the client cannot advertise that controller tier

### Requirement: Real-time video never becomes playback buffering

At 60 fps, video jitter buffering SHALL be <=2 frames and <=33 ms; 66 ms SHALL be allowed only when
labeled 30 fps. Capture and presentation queues SHALL be <=1 frame each. Encoding SHALL use no
B-frames, lookahead, or reorder queue. Late frames SHALL drop.

#### Scenario: Encoder falls behind at 60 fps

- **WHEN** a third/older frame would exceed 33 ms jitter buffering
- **THEN** the superseded frame drops instead of extending latency

### Requirement: Codec and adaptation gates are normative

Encode and decode p95 SHALL each be <=12 ms on advertised hardware and <=25 ms on fallback.
Adaptation order SHALL be bitrate, resolution, optional effects, then FPS. Failure to sustain
540p30 for five seconds SHALL pause with honest degraded state.

#### Scenario: Minimum ladder cannot be sustained

- **WHEN** 540p30 delivery misses its budget continuously for five seconds
- **THEN** the session pauses instead of lowering silently or accumulating frames

### Requirement: Higher loss degrades honestly

Executable 3%, 5%, and 10% loss cases SHALL enter `degraded` within one second, report actual tier
and quality, preserve input/no-buffer safety, and SHALL NOT claim the 1% latency SLO.

#### Scenario: Loss rises to ten percent

- **WHEN** the measured path enters the 10% fixture
- **THEN** quality state changes within one second and retained media remains bounded

### Requirement: Advanced controller features are optional and safe

Haptics SHALL use amplitude 0..1, <=2 seconds/effect, <=20 commands/second, and <=10 active seconds
per rolling minute, and stop on release/revoke. Gyro SHALL be <=250 samples/second, <=+/-2000
degrees/second and <=+/-16 g. Remapping SHALL preserve secure release and accessible actions.

#### Scenario: User remaps secure release

- **WHEN** a mapping attempts to remove or shadow secure release
- **THEN** the host rejects that mapping

### Requirement: Interactive capabilities negotiate independently

Clients SHALL separately advertise transport, codec, controller, haptic, gyro/motion, save-state,
telemetry, controller-count, and latency capabilities. Missing gyro/motion SHALL select a declared
neutral/non-motion mapping or honest unsupported/local fallback, never synthetic motion. Other
missing input semantics SHALL NOT be guessed or treated as playback.

#### Scenario: TV and mobile share a build

- **WHEN** only the TV enrollment advertises four-controller input
- **THEN** a mobile enrollment cannot inherit that capability from shared code or build identity

### Requirement: Real-time gates are transport-neutral

Conformance SHALL measure outcomes without requiring a wire protocol. A relay capability SHALL keep
media/input end-to-end confidential from the relay and satisfy its tier independently. Protocol and
byte-blind relay selection SHALL be decided by the binding transport ADR.

#### Scenario: Reliable transport buffers loss recovery

- **WHEN** a candidate protocol meets delivery but violates jitter/no-buffer gates
- **THEN** it fails conformance regardless of protocol name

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
work attributable to the template SHALL be p95 <=8 ms per rendered frame with no long task >50 ms;
animated interaction SHALL have p95 frame time <=16.7 ms. Native runners SHALL measure equivalent
UI-thread work, not require a browser task model.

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

Collection surfaces SHALL materialize <=72 item views, request <=100 rows per page, and overscan <=2
viewports. Page/seek SHALL do O(page-size) client work and at most one foreground source-page request;
artwork requests SHALL use a separate bound. "Item" means a materialized item view on each platform,
not every descendant DOM/semantic node.

#### Scenario: User pages through a large collection

- **WHEN** the user advances through ten pages
- **THEN** materialized item views and retained payloads stay within registry/cache limits

### Requirement: Cursors and retained collection cache are bounded

Cursors SHALL include stable sort tuple and canonical-ID tie-break. Equal sort values SHALL not
duplicate or omit items across page/seek. A surface SHALL retain <=3 pages/300 item records and <=64
MiB decoded artwork, evicting by deterministic LRU within Reveal scope.

#### Scenario: Equal titles cross a page boundary

- **WHEN** many results share the selected sort value
- **THEN** canonical-ID tie-break produces stable, duplicate-free forward and reverse paging

### Requirement: Slot hydration concurrency is tiered and independent

Active slot hydration SHALL be <=2 constrained, <=4 standard, and <=8 high tier per surface.
Only visible/soon-visible slots consume capacity. Slots SHALL hydrate independently; one failure
SHALL NOT block siblings. Inactive surfaces have zero slots.

#### Scenario: One of four standard-tier slots fails

- **WHEN** a visible slot returns an error
- **THEN** its siblings continue within the four-slot limit and expose their own states

### Requirement: Artwork loading has separate numeric budgets

Artwork request concurrency SHALL be 2/4/8 for constrained/standard/high tiers. Max response/total
in-flight bytes SHALL be 2/4, 4/8, and 8/16 MiB; max derivative long edge 320/640/1280 px; decoded
working set 32/64/64 MiB. Initial templates SHALL NOT request `original`.

#### Scenario: Standard-tier artwork exceeds response limit

- **WHEN** an artwork response exceeds 4 MiB
- **THEN** the host cancels it without decoding and renders the declared fallback

### Requirement: Superseded loads cancel before decode or cache

Source and artwork loads made hidden, off-screen, superseded, relocked, or unmounted SHALL cancel
within 100 ms. Bytes arriving after cancellation SHALL NOT be decoded, cached, or surfaced.

#### Scenario: Relock races an artwork response

- **WHEN** restricted artwork bytes arrive after relock cancellation
- **THEN** decoded working set/cache remain unchanged and no identifying pixels render

### Requirement: Inactive surfaces have zero continuing cost

Within 100 ms after cancellation settles, an unmounted, hidden, unsupported, inactive, or replaced
surface SHALL have zero polling, hydration, animation callbacks, media decode, and plugin work, and
retain no surface-owned item/artwork payloads.

#### Scenario: Fallback replaces a surface

- **WHEN** negotiation switches to fallback
- **THEN** the rejected surface reaches zero continuing work within 100 ms

### Requirement: Installed inactive plugins have zero runtime registration

An installed but inactive/disabled plugin SHALL contribute inventory metadata only: zero surface,
action, source, or route registration; hydration; assets; timers; hooks/callbacks; workers; and
plugin-owned cache entries.

#### Scenario: Installed plugin remains disabled

- **WHEN** Core inventories but does not activate the package
- **THEN** before/after registry and resource traces differ only by inventory metadata

### Requirement: Accessibility gates are measurable

Applicable automated fixtures SHALL fail on every WCAG 2.2 AA violation, not only severity-ranked
findings. Within each bounded materialized fixture window, every focusable node SHALL be reached once
in stable logical order, with at most one equivalent live announcement per transition.

#### Scenario: State changes once

- **WHEN** a job changes from running to failed
- **THEN** each applicable assistive modality receives one equivalent failure announcement

### Requirement: Accessibility size and scale gates are exact

Interactive targets SHALL be >=44 pt on Apple, >=44 CSS px on web, and >=48 dp on Android. Layouts
SHALL preserve meaning/actions at web 200% zoom, Apple maximum Dynamic Type, and Android font scale
2.0 without two-dimensional page scrolling except intrinsically two-dimensional content.

#### Scenario: Text reaches maximum supported scale

- **WHEN** the platform's required scale fixture is active
- **THEN** copy reflows without clipping or hiding a required action

### Requirement: Virtualized accessibility position is stable

Virtualized items SHALL expose logical position and total through platform semantics. Spacer,
sentinel, skeleton, and recycled placeholder views SHALL never be focusable or counted as content.

#### Scenario: Screen reader crosses a virtual page

- **WHEN** the next item window materializes
- **THEN** position/total remain monotonic and focus never lands on a spacer

### Requirement: Fixture modalities are explicit

Each fixture SHALL declare applicable `touch`, `keyboard`, `pointer`, `dpad`, `screen-reader`,
`controller`, `gyro`, and `haptics` modalities. A runner SHALL assert only advertised applicable
modalities. Absence of a template-required modality SHALL fail negotiation, not skip the fixture.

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

### Requirement: Real-time oracle matrix is executable

Each wired, Wi-Fi, WAN-direct, and relay tier SHALL run five deterministic ten-minute seeds at 1%
loss for hardware and fallback codec paths, with >=36,000 photon and >=10,000 controller RTT samples
per seed/path. The matrix SHALL also run 3%, 5%, and 10% loss and 10,000 controller lifecycle cycles.

#### Scenario: Sample count is short

- **WHEN** a tier/path produces fewer than its required valid samples
- **THEN** the oracle reports insufficient evidence instead of calculating a passing percentile

### Requirement: Network profiles are exact and versioned

The 1% profiles SHALL inject RTT/jitter/bandwidth of 2/0.5 ms/1 Gbit/s wired, 20/5 ms/100 Mbit/s
Wi-Fi, 60/15 ms/25 Mbit/s WAN direct, and 90/20 ms/15 Mbit/s relay. Profile/seed/runtime/codec and
measurement provenance SHALL appear in each oracle result.

#### Scenario: Runner changes relay jitter

- **WHEN** injected relay jitter differs from 20 ms
- **THEN** the result cannot be compared to or advertised as the canonical relay tier

### Requirement: Clients advertise only proven conformance

iOS, Android, web, TV, desktop-viewer, and Manager SHALL run common semantic fixture IDs. Pixel
identity SHALL NOT be required. A client SHALL NOT advertise a template/version/capability until its
required semantic, performance, security, and applicable-modality fixtures pass.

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
