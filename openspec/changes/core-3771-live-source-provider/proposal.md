# Live source provider vocabulary

Ticket: CORE-3771 (`queue:core:main`), the plugin-sdk slice of ADR-0244.

## Why

ADR-0244 puts live viewing of plugin-supplied linear feeds in 1.0 as a generic seam. Core keeps a
lineup of Live Sources and a rolling window of Schedule Slots per live Library (CORE-3772), and a
plugin supplies both and resolves an opaque locator to an origin at tune time. Plugins need a fixed
SDK vocabulary for that hand-off, named by shape so core and the SDK stay free of domain words.

## What Changes

- Add `FeatureLiveSource` (`"live-source"`) to `FeatureEligibilityCapabilities()`: a bundle that
  lists it offers a live source provider for its Libraries.
- Add the `LiveSourceProvider` compiled hook: `Lineup`, `Schedule` for a window, and `Resolve` of a
  locator to a `LiveOrigin`.
- Add the data types `LiveSource`, `ScheduleSlot`, `ScheduleWindow`, `LiveOrigin` and
  `OriginHeader`, whose lineup and slot fields match core's `internal/livesource` model so core can
  alias them.
- Publish the host bounds (`MaxLiveSourceKeyBytes`, `MaxLocatorBytes`, `MaxLineupSources`,
  `MaxSlotsPerLiveSource`, `MaxScheduleWindow` of 14d6h, `MaxOriginHeaders`), `ValidLiveSourceKey`,
  `LiveSource.Validate`, `ScheduleWindow.Validate` and `LiveOrigin.Validate`. `LiveOrigin` carries
  up to 16 request headers, all treated as secret: it redacts itself under every `fmt` verb, in
  JSON and in `slog`, and its validation errors never echo the URL or a header value.

## Non-goals

- Core wiring, refresh and storage (CORE-3772, CORE-3773), graph reads (CORE-3774), tune (CORE-3775).
- How core obtains a provider instance for a Library: that wiring stays in core, as it does for the
  importer `Source`.
- Schema types, query strings or rendering code.

## Impact

Additive. A bundle that lists `live-source` needs a core on this SDK release; older cores reject the
unknown capability. Bundles that do not list it validate unchanged. The next release is a minor
(v0.5.0); `Version` stays at the 0.4.7 compatibility identity.
