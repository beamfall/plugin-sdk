# Design: versioned host-rendered plugin surfaces (CORE-204)

## Boundary and compatibility

Beamfall clients own templates and their native controls. Plugins choose a template and bind data;
they do not ship a renderer. This extends the existing model rather than replacing it:

- `LayoutSpec` remains the complete legacy browse/detail wire. No field is reinterpreted and its
  declared ordering, unknown-vocabulary behavior, 24-section budget, and Core override semantics
  stay unchanged. This compatibility promise does not preserve renderer bugs: clients remain
  required to correct drift against ADR-0014 and later binding conformance decisions.
- A future additive `Bundle.Surfaces` field may carry the declarations below. An absent or unknown
  field is invisible to legacy clients. A template-aware host uses it only after successful
  capability negotiation.
- `SourceSpec`, `LocaleString`, artwork slots, grid choices, `ConfigFieldSpec`, permissions, and
  `ActionSpec` remain reusable leaf contracts. CORE-204 does not create a second action executor or
  a second catalog query language.
- A browse/detail surface may declare a legacy layout as its independent fallback. A new host must
  not synthesize a template declaration from a legacy layout, because that would silently change
  the old declaration's meaning.

The proposed additive wire names are deliberately concrete enough to review, but this slice does
not add them to Go:

```text
SurfaceSpec {
  id, placement, required,
  template { id, minVersion, maxVersion },
  fallback,
  slots[] { name, value },
  allowedOverrides,
  exposedChildSlots[]
}
```

`id` is a bundle-local lowercase slug. Template IDs and slot names are lowercase dotted shape
names. Template versions are `major.minor`; a declaration's inclusive range must stay within one
major. Patch releases correct implementations without changing the contract. A minor version may
add only optional slots, choices, states, or capabilities. Removing, renaming, tightening, or
changing a slot or state is a new major.

`placement` is one of `library-home`, `entity-detail`, `search`, `plugin-manage`, `setup`,
`workflow`, `job-detail`, `status-detail`, `playback-companion`, or `interactive-session`; each
template publishes its allowed placements. The registry defines per placement: declaration
cardinality per plugin/scope, deterministic order key, scope key, discovery route, and permitted
legacy mapping. `library-home` maps only to legacy `browse`; `entity-detail` maps only to a delivered
matching kind/archetype `detail`; other placements have no legacy mapping. `fallback` is a tagged union: `surface` names another
fully valid same-placement surface in the bundle, `legacy-layout` names a matching browse/detail
layout, and `host-state` names a host-owned incompatible/unavailable state. Graphs are acyclic with
maximum depth four. Before following an edge, the failed surface is suppressed and cancelled. The
path uses the maximum sensitivity and union of restrictions across visited nodes; permissions and
actions are intersected, so fallback cannot escalate. The host negotiates a legacy layout's section
kinds, sources, delivered role/archetype,
artwork, filters, sorts, and playback affordances before selecting it. This makes fallback
deterministic and prevents translation between schemas or escalation through a simpler surface.
Until the negotiated manifest additively delivers legacy detail role/archetype/entity-kind plus
Core's resolved renderer choice, an entity-detail legacy fallback remains unavailable/`host-state`.

The initial placement registry is exact; `order` is a bounded signed integer and ties use
`(pluginID, surfaceID)`:

| Placement | Cardinality and scope | Discovery/order | Legacy mapping |
|---|---|---|---|
| `library-home` | <=1 per plugin+Library; resolved per Profile | navigation manifest; Library order then tie-break | that plugin's one `browse` layout |
| `entity-detail` | <=1 per plugin+entity kind; Library+entity+Profile | entity manifest; exact kind before archetype | delivered `detail` with exact kind/archetype |
| `search` | <=1 per plugin+server; resolved per Profile/Reveal | search registry; `order`, then tie-break | none |
| `plugin-manage` | <=1 per plugin+server; operator scope | plugin inventory; tie-break | none |
| `setup` | <=1 per plugin+server; setup/admin scope | setup manifest; `order`, then tie-break | none |
| `workflow` | <=16 per plugin+server; target/session scope | workflow registry; `order`, then tie-break | none |
| `job-detail` | <=1 per plugin+job kind; authorized job scope | job manifest; exact job kind | none |
| `status-detail` | <=1 per plugin+server; operator scope | status inventory; tie-break | none |
| `playback-companion` | <=1 per plugin+playback session | playback manifest; exact active plugin | none |
| `interactive-session` | <=1 per interactive session | session manifest; exact active plugin | none |

## Minimum template registry

The initial registry is intentionally small and shape-named. Each row is a template family; its
versioned schema declares exact required/optional slots, allowed choices, and budgets.

| Template ID | Purpose | Required typed slots | Optional typed slots |
|---|---|---|---|
| `catalog.browse` | Library landing and discovery | `content: media-feed[1..24]` | `hero: media-item[0..1]`, `filters: filter-set[0..1]`, `primaryActions: surface-action[0..4]` |
| `catalog.detail` | Item, container, person, or collection detail | `subject: entity-ref[1]` | `facts: field-list[0..1]`, `content: media-feed[0..24]`, `actions: surface-action[0..8]` |
| `catalog.search` | Query, facets, suggestions, and results | `query: search-input[1]`, `results: search-results[1]` | `facets: filter-set[0..1]`, `suggestions: suggestion-feed[0..1]`, `actions: surface-action[0..4]` |
| `operation.form` | Configuration, credentials, and one-step commands | `fields: form-field[1..32]`, `submit: surface-action[1]` | `intro: copy[0..1]`, `secondaryActions: surface-action[0..3]` |
| `operation.wizard` | Setup, linking, import, and multi-step work | `steps: wizard-step[1..16]` | `summary: field-list[0..1]`, `cancel: surface-action[0..1]` |
| `operation.job` | Durable progress, result, retry, and history | `job: job-ref[1]` | `log: status-feed[0..1]`, `artifacts: artifact-list[0..1]`, `actions: surface-action[0..4]` |
| `operation.review` | Preview/diff/conflict/review/commit | `changes: change-set[1]`, `commit: surface-action[1]` | `filters: filter-set[0..1]`, `conflicts: conflict-set[0..1]`, `cancel: surface-action[0..1]` |
| `system.status` | Health, diagnostics, connection, and integration state | `status: status-record[1]` | `metrics: metric-list[0..1]`, `events: status-feed[0..1]`, `actions: surface-action[0..4]` |
| `playback.companion` | Chapters, lyrics/read-along, queue, and contextual actions | `nowPlaying: media-item[1]` | `timeline: timed-cue-feed[0..1]`, `queue: media-feed[0..1]`, `actions: surface-action[0..4]` |
| `interactive.session` | CORE-205 emulator/game launch, remote play, reconnect, suspend, and quit | `target: interactive-target[1]`, `launch: surface-action[1]` | `session: interactive-session-ref[0..1]` (present only after launch), `preflight: preflight-check-list[0..1]`, `controllers: controller-assignment[0..8]`, `runtimeChoices: choice-set[0..1]`, `telemetry: realtime-metric-list[0..1]`, `saveStates: save-state-list[0..1]`, `actions: surface-action[0..6]` |

The playback companion never replaces transport, decoding, casting, captions, safety, or the player
shell. `interactive.session` is not playback: it has host-owned authenticated real-time video/audio,
input routing, controller capture/mapping, session arbitration, reconnect, and latency adaptation.
The plugin may bind emulator/runtime choices, launch targets, copy, artwork, preflight checks, save
state references, and host actions, but never receives raw account/session credentials or authority
to inject input outside the active authorized session. Account, profile, navigation, consent,
authorization, recovery, update, and global settings shells are likewise not plugin-selectable.

## Slot schemas and bindings

Every template registry entry publishes for each named slot:

- a closed data shape and whether the binding is a literal, existing `SourceSpec`, host query/ref,
  existing `ActionSpec` ID, existing `ConfigFieldSpec`-shaped field, or exposed child fill;
- minimum and maximum occurrences, maximum text bytes/lines, maximum returned rows, artwork roles,
  paging/windowing policy, and whether absence collapses the slot;
- supported state families, host capabilities, presentation choices, and fallback behavior;
- an accessibility name source, semantic role, focus contribution, and announcement policy;
- independent hydration, cancellation, cache/staleness, and refresh rules.

The closed result shapes are `media-item`, `media-feed`, `entity-ref`, `field-list`, `filter-set`,
`search-input`, `search-results`, `suggestion-feed`, `form-field`, `wizard-step`, `job-ref`,
`status-record`, `status-feed`, `artifact-list`, `change-set`, `conflict-set`, `metric-list`,
`timed-cue-feed`, `interactive-target`, `interactive-session-ref`, `preflight-check-list`,
`controller-assignment`, `choice-set`, `realtime-metric-list`, and `save-state-list`. A shape is
host-owned and versioned with the template registry. Plugin-owned field
names and values may populate a shape only through declared schema positions; they never become new
host vocabulary.

Slot cardinality counts bindings, not returned rows: `catalog.browse.content` requires at least one
declared feed, while that valid feed may resolve to zero visible rows and enter `empty` state.
Bindings are a tagged union, not `map[string]any`. Unknown tags, slots, duplicate singleton slots,
wrong shapes, excessive cardinality, dangling references, and values outside a closed choice set
fail bundle validation. Collection results are always paged or windowed. Slots hydrate independently
unless the template explicitly defines a transaction such as review-and-commit.

## Copy, theme, and artwork variants

Copy bindings use `LocaleString` with an English fallback and a template-defined purpose (heading,
label, help, empty-state explanation, or status). Hosts localize their own validation, risk,
permission, navigation, and state copy; a plugin cannot replace it. Untrusted plugin text is plain
text with fixed length/line bounds, never markup or a format string.

Themes are selections from host tokens such as emphasis, density, card style, and artwork treatment.
Templates publish the allowed values. Raw colors, fonts, CSS, constraints, breakpoints, animations,
shadows, shaders, and platform symbol names are not accepted. The host resolves light/dark,
high-contrast, increased-text, reduced-motion, low-power, and device-class variants.

Artwork bindings select existing artwork roles and an ordered host-known fallback chain (for example
backdrop to poster to neutral placeholder). The host selects derivative buckets, crops, contrast
treatment, and content-addressed caching. A binding cannot carry an external URL, local path, raw
bytes, or executable image transform.

## Actions, forms, wizards, jobs, and staged review

An action slot uses a new `SurfaceActionBinding` that references an existing validated `ActionSpec`
ID and adds typed target kind/reference, allowed session phase, idempotency mode/key source, result
shape, optional preview revision source, and a closed host icon token. `ActionSpec` alone lacks these
bindings and its plugin `Confirmation` cannot replace host-owned risk/permission copy; at most that
copy is separately reviewed additive context. The new type and confirmation precedence require API
and security review before implementation. Core remains the executor and
rechecks session, Reveal scope, target, permission, risk, and current state at invocation. The host
owns controls, confirmation, credential entry, errors, idempotency feedback, and audit affordances.
Plugins cannot bind callbacks, URLs, GraphQL, scripts, or arbitrary requests.

Forms reuse `ConfigFieldSpec` only for non-secret fields. It has no secret/AuthRef type. A future
separately reviewed `secret-ref-field` shape writes directly to the host secret store and returns
only configured/absent state plus an opaque `AuthRef`; plaintext never enters the declaration,
manifest, client state restoration, telemetry, snapshots, or review output. Submission errors bind
to a field or the form summary by a stable non-sensitive code.

Wizards are bounded state machines: the declaration gives stable step IDs, fields, host actions,
and allowed next step IDs. The server owns authoritative state and revalidates every transition;
clients cannot jump past prerequisites. Resume tokens are opaque, scoped, expiring, and never plugin
copy.

Job surfaces bind durable Core job identity and the host-owned states `queued`, `running`, `waiting`,
`succeeded`, `failed`, and `cancelled`. Progress is bounded and monotonic within an attempt; retry
and cancel are host actions, and logs/artifacts are separately authorized and paged.

Review surfaces model `preview -> review -> commit -> result`. A preview has an opaque revision and
bounded typed changes. Commit must submit that revision and fails stale on drift. Conflicts are data,
not plugin UI. Destructive or high-risk changes always use host confirmation and authorization.

Interactive sessions model `preflight -> ready -> launching -> connected`, with explicit
`degraded`, `reconnecting`, `suspended`, `ended`, and `failed` outcomes. Core issues an opaque,
short-lived, target/session/profile-bound launch grant and owns the authenticated real-time media
and input channels. Controller assignment and mapping select only host-known device/control
vocabularies; runtime selection is restricted to server-advertised compatible choices. Reconnect
rotates or revalidates authority, never reuses an expired input grant. Latency, bitrate, frame rate,
packet loss, and quality are bounded host telemetry rather than plugin-generated markup. Save,
load, suspend, resume, reset, and quit are separately authorized, idempotent host actions; save-state
labels/artwork are bounded data and a stale state cannot be applied silently. Capability fallback
may reduce resolution, frame rate, effects, haptics, or controller features, or offer local launch,
but it cannot emulate missing input semantics or fall through to ordinary media playback.

The phase-to-state mapping is fixed: `preflight` and `launching` are `loading`; `ready` and
`connected` are `ready`; `degraded` is `partial`; `reconnecting` is `stale` while an authorized last
frame is shown and `offline` otherwise; `suspended` is `unavailable` with resume/quit actions;
normal `ended` is `success`, user quit is `cancelled`, and `failed` is `failure` (or
`validation-error` when preflight input is invalid). No other mapping may be invented by a client.

Runtime choice references a Core-registered host adapter ID, not plugin code from the declaration.
A binding ADR must define a bounded neutral runtime-adapter seam: process/isolation boundary,
launch/stop/save lifecycle, resource ceilings, supported media/input capabilities, error mapping,
and revocation. The adapter never receives account credentials or input authorization tokens and
cannot open arbitrary listeners. CORE-204/205 implementation is blocked on that ADR and threat model.

Launch/input grants are signed or server-held opaque capabilities bound to server, origin, enrolled
device, profile, audience, target, session, channel (`media`, `control`, or `telemetry`), and expiry.
Control grants are single-use on connection, replay-protected, concurrency-limited, and rotated on
reconnect. Origin/audience/channel mismatch, replay, replacement connection, logout, permission
removal, key-epoch change, server restart, relock, suspend, adapter crash, or session end closes
forwarding; the runtime never decides authorization. Explicit revocation cuts forwarding within
250 ms. A one-second authorization heartbeat and 2.25-second hard lease bound silent partition; no
grant survives restart or key-epoch change.

Every input packet carries authenticated session ID, physical-controller ID, monotonically
increasing sequence and client monotonic time. Core drops a wrong ID, duplicate/replay, sequence at
or below the accepted sequence, or event older than 100 ms after bounded clock-offset estimation.
Button edges use the reliable ordered control lane; analog/motion is latest-wins per control. A full
held/neutral snapshot arrives at least 20 Hz. One physical controller maps to at most one player in
a session. The host owns an unremappable secure-release chord. Blur, pointer-lock loss, detach,
background, suspend, revoke, and quit synthesize neutral/release within 250 ms, stop haptics, and
forward nothing later. Microphone, camera, clipboard, and text injection are disabled unless a
separate scoped permission and channel grant authorize them.

CORE-205 gates are outcome-based and transport-neutral. Executable profiles inject 1% packet loss:

| Tier | Emulator RTT / jitter / bandwidth | Physical input-to-photon p95 / p99 | Controller RTT p95 / p99 | Controller jitter p95 |
|---|---|---|---|---|
| wired LAN | 2 ms / 0.5 ms / 1 Gbit/s | 50 / 75 ms | 12 / 20 ms | 3 ms |
| Wi-Fi LAN | 20 ms / 5 ms / 100 Mbit/s | 70 / 100 ms | 30 / 50 ms | 8 ms |
| WAN direct | 60 ms / 15 ms / 25 Mbit/s | 120 / 180 ms | 80 / 120 ms | 20 ms |
| relay | 90 ms / 20 ms / 15 Mbit/s | 150 / 220 ms | 110 / 160 ms | 30 ms |

Each tier runs five deterministic seeds for ten minutes, with at least 36,000 photon and 10,000
controller RTT samples per seed/runtime path. Separate 3%, 5%, and 10% loss cases enter `degraded`
within one second, report actual tier/quality, and retain no-buffer/input safety; they do not claim
the 1% latency SLO. Ten thousand attach/assign/detach/revoke cycles yield zero stuck controls and
zero post-cutoff events.

At 60 fps, total video jitter buffering is both <=2 frames and <=33 ms; 66 ms is permitted only
when explicitly labeled 30 fps. Capture and presentation queues are <=1 frame each. The encoder
uses no B-frames, lookahead, or reorder queue. Encode and decode are each p95 <=12 ms on advertised
hardware and <=25 ms on advertised fallback. Adaptation reduces bitrate, then resolution, then
optional effects, then frame rate. Failure to sustain 540p30 for five seconds pauses the session in
an honest degraded state instead of accumulating media.

The standard profile supports at least four simultaneous physical controllers. Haptics require a
separate capability: normalized amplitude 0..1, <=2 seconds per effect, <=20 commands/second, and
<=10 seconds active duty per rolling 60 seconds; they stop on release/revoke. Gyro/motion requires
independent enablement and calibration, <=250 samples/second, angular range <=+/-2000 degrees/second,
acceleration <=+/-16 g, and neutral fallback. Remapping uses host-known controls,
cannot remove secure release or accessible actions, exposes spoken labels/state, and works without
gesture, motion, color, or haptics.

Protocol selection belongs to the runtime/transport ADR. Current research favors WebRTC-style
real-time direct transport and a future TURN-style byte-blind relay where direct connectivity fails.
The relay cannot decrypt media or input. A reliable QUIC stream alone is not assumed because
head-of-line recovery can violate the no-buffer/latest-wins gates; the current reliable-QUIC path
is not accepted as the default remote-play transport unless it independently passes every tier.

## State families

Every slot and surface maps its domain state into the host-owned families `loading`, `ready`,
`empty`, `partial`, `stale`, `offline`, `unauthorized`, `permission-required`, `restricted`,
`unsupported`, `unavailable`, `validation-error`, `conflict`, `success`, `failure`, and `cancelled`.
Templates specify which families apply and their safe actions. Unknown states map to `unavailable`,
never `ready`. Restricted or unauthorized content contributes no title, count, artwork, timing,
focus target, cached payload, or diagnostic detail.

Skeletons are non-focusable; empty slots collapse unless the template defines an explanatory empty
state. Partial state identifies only visible failed portions. Offline/stale state states its age and
never pretends an action succeeded. Focus moves to a stable host anchor when content disappears.

## Negotiation and fallback

Each client reports template ID, supported major and maximum minor, optional capabilities, and hard
limits. Capability IDs and dependencies come from a closed registry; numeric limits declare fixed
units and comparison direction. Reports are authenticated to enrollment and carry server-derived,
provenance-verified family (`mobile`, `tv`, `web`, `desktop-viewer`, or `manager`), OS/build identity,
registry digest, and expiry. A payload cannot self-promote its family/build. Mobile, TV, and desktop
viewer report independently even when sharing code. Core intersects that report with the plugin range
and server policy, choosing the highest
implemented compatible minor. Required capabilities must be present. Optional capabilities may be
omitted using the template's named semantic fallback.

An unknown template, major, required slot, required capability, or binding tag fails closed. An
unknown optional slot introduced by a compatible minor is skipped and logged with a reveal-neutral
diagnostic. If negotiation fails, the host follows the bounded tagged `fallback`; otherwise it
omits an optional surface or renders a host-owned incompatible state for a required surface. It
never guesses, partially interprets a required contract, or shows a blank shell.

## Overrides and child composition

Resolution order is signed plugin default, operator override, profile override where permitted,
then final host safety/accessibility/performance policy. A declaration explicitly lists which slots
may be hidden/reordered and which filter, sort, density, card, artwork, or theme choices may change.
Overrides are stored outside the package, select only allowed values, and cannot alter template
versions, data shapes, actions, permissions, risk, required states, or reveal more data. An invalid
or stale override is ignored with a diagnostic rather than invalidating the signed default.

A parent may expose a named child fill only on a registry slot marked child-composable. The exposed
contract names the shape, cardinality, interface/API range, placement, allowed actions, and content
budget. CORE-202 additionally checks that the child's permissions and CPU, memory, scratch-disk,
and wall-time requests remain within the parent ceiling. The effective authority is the
intersection. A child cannot replace required parent content, global shells, or player transport;
cannot introduce another child slot; and cannot compose recursively. Removing or disabling the
child restores the parent's declared empty/fallback state.

## Security, accessibility, and performance floors

Admission rejects HTML, JavaScript, CSS, native view code, downloaded bytecode, markup, arbitrary
URLs, host paths, secrets, event handlers, dynamic template definitions, recursive bindings, or
unbounded values. All reads and actions reauthorize at use time. Caches and diagnostics are
Reveal-safe, plugin-scoped, size-bounded, and do not persist secret/form values. Host query results
use parameterized bounded APIs, not plugin expressions.

Every template version defines WCAG 2.2 AA semantics, heading/list/control relationships, accessible
names and values, Dynamic Type/reflow, contrast, reduced motion, screen-reader announcements,
keyboard/D-pad order, stable focus restoration, touch targets, and error identification. Plugin copy
cannot weaken these rules or make color, sound, motion, hover, or artwork the sole carrier of meaning.

Every registry entry also defines maximum declaration bytes, slots, rows, initial mounted items,
text, artwork requests, concurrent hydrations, refresh rate, and retained cache. Existing layouts
retain the 24-section maximum and shelf/grid virtualization rules. The registry-wide baseline is:

- structure/controls become usable within 100 ms of already-available manifest data on the fixture
  client; template-attributable main-thread work is p95 <= 8 ms per rendered frame, creates no long
  task > 50 ms, and animated interaction sustains p95 frame time <= 16.7 ms;
- no collection surface materializes more than 72 item views or requests more than 100 rows per page;
  viewport overscan is <= two viewports and discarded pages release their item/artwork references;
- indexed search over the canonical one-million-item fixture returns its first 50 results in
  p95 <= 200 ms warm and <= 750 ms after process start, cancels superseded queries within 100 ms,
  and neither scans nor materializes the full result set;
- cursors contain stable sort tuple plus canonical ID tie-break, preventing duplicate/omitted equal
  values; page/seek does O(page-size) work, makes at most one foreground source-page request
  (artwork separately bounded), and retains <=3 pages/300 records and <=64 MiB decoded artwork;
- an unmounted, hidden, unsupported, inactive, or fallback-replaced surface has zero polling,
  hydration, animation-frame callbacks, media decode, and plugin work after cancellation settles
  (within 100 ms), and retains no surface-owned item/artwork payloads;
- automated accessibility fixtures contain zero WCAG 2.2 AA violations; every focusable node in
  each bounded materialized fixture window is reachable once in stable logical order, and a state transition emits at most one
  equivalent live-region announcement; targets are >=44 pt Apple, >=44 CSS px web and >=48 dp
  Android, and pass web 200% zoom, Apple maximum Dynamic Type and Android font scale 2.0.

An installed but inactive/disabled plugin contributes inventory metadata only: zero surface/action/
source/route registration, hydration, asset load, timer, hook/callback, worker, and plugin cache.
Virtual lists expose stable position/total semantics through platform accessibility APIs; spacers,
sentinels, and recycled placeholders are never focusable.

Hydration and artwork have independent tier budgets:

| Device tier | Active slot hydrations | Artwork requests | Max artwork response / total in flight | Max derivative long edge | Decoded-image working set |
|---|---:|---:|---:|---:|---:|
| constrained | 2 | 2 | 2 MiB / 4 MiB | 320 px | 32 MiB |
| standard | 4 | 4 | 4 MiB / 8 MiB | 640 px | 64 MiB |
| high | 8 | 8 | 8 MiB / 16 MiB | 1280 px | 64 MiB |

Only visible/soon-visible slots consume the tier limit; sibling slots hydrate independently and a
failure does not block them. Superseded, hidden, off-screen, relocked, or unmounted source/artwork
loads cancel within 100 ms. Bytes arriving afterward are not decoded or cached. Initial templates
never request `original`; a later explicit full-screen/zoom contract needs its own budget.

The numeric gates are evaluated on versioned fixture hardware/network profiles stored with the
registry. A profile change is reviewed like a contract change and results record both threshold and
observed value. Templates render structure first, cancel off-screen/stale work, page large
collections, coalesce refreshes, reuse derivative/cache buckets, and expose no unbounded log, diff,
search, or queue. Hosts may reduce optional effects, prefetch, artwork resolution, mounted rows, and
animation for thermal, memory, battery, network, or frame-time pressure without changing meaning or
hiding required actions.

## Conformance fixtures

The canonical registry ships machine-readable fixtures and an executable oracle, not screenshots
alone. Each fixture is canonical JSON containing the registry/version digest, capability report,
resolved surface and overrides, authorized input data, virtual clock, network/device profile,
ordered stimuli, expected normalized trace assertions, and numeric budgets. The runner records
semantic nodes and relationships, state/focus/announcement transitions, action availability and
invocation, source requests/cancellation/paging, diagnostics, resource counters, and timestamps.
Fixtures declare applicable modalities (`touch`, `keyboard`, `pointer`, `dpad`, `screen-reader`,
`controller`, `gyro`, `haptics`) and only assert a modality on client profiles that advertise it;
absence of a required
template modality remains a negotiation failure rather than a skipped test. Volatile IDs and
wall-clock values are replaced by fixture symbols; arrays whose order is not
semantic are sorted by the registry rule. The same oracle evaluates every renderer trace and emits
machine-readable assertion paths, expected/actual values, percentile samples, and fixture/profile
digests. Missing events fail; unexpected authority-bearing events fail; permitted optional events
must be declared in the fixture schema. For every template
major/minor the fixture set covers:

- minimum, maximum, empty, large/paged, localized, RTL, large-text, high-contrast, reduced-motion,
  keyboard/D-pad, screen-reader, low-memory, slow-network, offline/stale, and cancellation cases;
- every slot and state family, action risk, form error, wizard resume, job transition, staged-review
  stale revision, interactive preflight/launch/reconnect/controller/save/suspend/quit/error state,
  artwork fallback, and host-owned copy boundary;
- unknown optional and required slots/capabilities, unsupported major/minor, fallback chains/cycles,
  malformed cardinality, hostile text, and bounded resource behavior;
- operator/profile override precedence, Reveal/relock focus, child authority intersection/removal,
  and the legacy `LayoutSpec` byte-for-byte/behavior fallback.

iOS, Android, web, TV, desktop-viewer, and Manager renderers consume the same fixture IDs and produce
that normalized trace. Conformance requires semantic equivalence, not pixel identity.
Visual goldens are additional evidence. A template version cannot be advertised by a client until
all required fixtures pass; partial support is represented as absent capabilities, never a false
version claim.
