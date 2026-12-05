# Design: versioned host-rendered plugin surfaces (CORE-204)

## Boundary and compatibility

Beamfall clients own templates and their native controls. Plugins choose a template and bind data;
they do not ship a renderer. This extends the existing model rather than replacing it:

- `LayoutSpec` remains the complete legacy browse/detail wire. No field is reinterpreted and its
  section ordering, unknown-vocabulary behavior, 24-section budget, and Core override behavior stay
  unchanged.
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
  fallbackSurfaceID,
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

`fallbackSurfaceID` names another fully valid surface in the same bundle, not a partially compatible
template. Fallback graphs are acyclic and bounded. A special legacy fallback may name an existing
layout ID for the matching browse/detail placement. This makes fallback deterministic and prevents
hosts from attempting to translate bindings between schemas.

## Minimum template registry

The initial registry is intentionally small and shape-named. Each row is a template family; its
versioned schema declares exact required/optional slots, allowed choices, and budgets.

| Template ID | Purpose | Required typed slots | Optional typed slots |
|---|---|---|---|
| `catalog.browse` | Library landing and discovery | `content: media-feed[0..24]` | `hero: media-item[0..1]`, `filters: filter-set[0..1]`, `primaryActions: action-ref[0..4]` |
| `catalog.detail` | Item, container, person, or collection detail | `subject: entity-ref[1]` | `facts: field-list[0..1]`, `content: media-feed[0..24]`, `actions: action-ref[0..8]` |
| `catalog.search` | Query, facets, suggestions, and results | `query: search-input[1]`, `results: search-results[1]` | `facets: filter-set[0..1]`, `suggestions: suggestion-feed[0..1]`, `actions: action-ref[0..4]` |
| `operation.form` | Configuration, credentials, and one-step commands | `fields: form-field[1..32]`, `submit: action-ref[1]` | `intro: copy[0..1]`, `secondaryActions: action-ref[0..3]` |
| `operation.wizard` | Setup, linking, import, and multi-step work | `steps: wizard-step[1..16]` | `summary: field-list[0..1]`, `cancel: action-ref[0..1]` |
| `operation.job` | Durable progress, result, retry, and history | `job: job-ref[1]` | `log: status-feed[0..1]`, `artifacts: artifact-list[0..1]`, `actions: action-ref[0..4]` |
| `operation.review` | Preview/diff/conflict/review/commit | `changes: change-set[1]`, `commit: action-ref[1]` | `filters: filter-set[0..1]`, `conflicts: conflict-set[0..1]`, `cancel: action-ref[0..1]` |
| `system.status` | Health, diagnostics, connection, and integration state | `status: status-record[1]` | `metrics: metric-list[0..1]`, `events: status-feed[0..1]`, `actions: action-ref[0..4]` |
| `playback.companion` | Chapters, lyrics/read-along, queue, and contextual actions | `nowPlaying: media-item[1]` | `timeline: timed-cue-feed[0..1]`, `queue: media-feed[0..1]`, `actions: action-ref[0..4]` |
| `interactive.session` | CORE-205 emulator/game launch, remote play, reconnect, suspend, and quit | `target: interactive-target[1]`, `launch: action-ref[1]`, `session: interactive-session-ref[1]` | `preflight: preflight-check-list[0..1]`, `controllers: controller-assignment[0..8]`, `runtimeChoices: choice-set[0..1]`, `telemetry: realtime-metric-list[0..1]`, `saveStates: save-state-list[0..1]`, `actions: action-ref[0..6]` |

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

An action slot references an existing validated `ActionSpec` ID. Core remains the executor and
rechecks session, Reveal scope, target, permission, risk, and current state at invocation. The host
owns controls, confirmation, credential entry, errors, idempotency feedback, and audit affordances.
Plugins cannot bind callbacks, URLs, GraphQL, scripts, or arbitrary requests.

Forms use the closed SDK field types plus host-owned validation rules. Secret fields store only an
`AuthRef`/secret-store handle; values never round-trip into the surface declaration, manifest,
telemetry, snapshots, or review output. Submission errors bind to a field or the form summary by a
stable non-sensitive code.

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
limits. Core intersects that report with the plugin range and server policy, choosing the highest
implemented compatible minor. Required capabilities must be present. Optional capabilities may be
omitted using the template's named semantic fallback.

An unknown template, major, required slot, required capability, or binding tag fails closed. An
unknown optional slot introduced by a compatible minor is skipped and logged with a reveal-neutral
diagnostic. If negotiation fails, the host follows the acyclic `fallbackSurfaceID`; otherwise it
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
retain the 24-section maximum and shelf/grid virtualization rules. Templates render structure first,
cancel off-screen/stale work, page large collections, coalesce refreshes, reuse derivative/cache
buckets, and expose no unbounded log, diff, search, or queue. Hosts may reduce optional effects,
prefetch, artwork resolution, mounted rows, and animation for thermal, memory, battery, network, or
frame-time pressure without changing meaning or hiding required actions.

## Conformance fixtures

The canonical registry ships machine-readable fixtures, not screenshots alone. For every template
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

iOS, Android, web, TV, and Manager renderers consume the same semantic fixture IDs and produce a
normalized trace: rendered semantic nodes, actions, states, focus order, source requests, paging,
diagnostics, and budget counters. Conformance requires semantic equivalence, not pixel identity.
Visual goldens are additional evidence. A template version cannot be advertised by a client until
all required fixtures pass; partial support is represented as absent capabilities, never a false
version claim.
