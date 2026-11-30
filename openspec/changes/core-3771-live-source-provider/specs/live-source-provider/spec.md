## ADDED Requirements

### Requirement: A plugin may offer a live source provider

`FeatureEligibilityCapabilities()` SHALL include `live-source` (`FeatureLiveSource`). A bundle that
lists it in `FeatureEligibility` SHALL be valid; core uses it to decide which plugins supply a
`LiveSourceProvider` for their Libraries.

#### Scenario: Live source declared

- **WHEN** a bundle lists `live-source` in `FeatureEligibility`
- **THEN** bundle validation accepts it

### Requirement: Live source provider seam

The SDK SHALL publish a `LiveSourceProvider` interface with `Lineup`, which returns the Library's
Live Sources; `Schedule`, which returns Schedule Slots for a `ScheduleWindow`; and `Resolve`, which
turns a Live Source locator into a `LiveOrigin` at tune time. `Resolve` error text SHALL NOT contain
the origin URL, a header value or a credential. A later optional provider capability SHALL be a
separate interface that core discovers by type assertion, so `LiveSourceProvider` stays fixed.

#### Scenario: Provider implemented by a plugin

- **WHEN** a plugin type implements `Lineup`, `Schedule` and `Resolve` with the SDK signatures
- **THEN** it satisfies `LiveSourceProvider`

### Requirement: Lineup and slot shapes match core

A `LiveSource` SHALL carry a key, display number, title, artwork address, opaque locator and
concurrent-tune limit. A `ScheduleSlot` SHALL carry its Live Source key, start, exclusive end,
title, subtitle, summary, tags, artwork address and content rating. Field names and types SHALL
match core's `internal/livesource` model.

#### Scenario: Core aliases the SDK types

- **WHEN** core declares its lineup and slot types as aliases of `LiveSource` and `ScheduleSlot`
- **THEN** its existing field reads compile unchanged

### Requirement: Live source keys and bounds

`ValidLiveSourceKey` SHALL accept a key only when it is non-empty, valid UTF-8, at most
`MaxLiveSourceKeyBytes` (128) bytes, and holds no space or non-printable rune.
`ScheduleWindow.Validate` SHALL reject a window whose end is not after its start or which is longer
than `MaxScheduleWindow` (6 hours back plus 14 days ahead, 14d6h) with `ErrInvalidScheduleWindow`.

#### Scenario: Key with a space

- **WHEN** a key contains a space
- **THEN** `ValidLiveSourceKey` returns false

#### Scenario: Window longer than the bound

- **WHEN** a window spans 14 days 6 hours and one nanosecond
- **THEN** `Validate` returns `ErrInvalidScheduleWindow`

### Requirement: Live source locators are bounded

`LiveSource.Validate` SHALL reject an invalid key or a locator longer than `MaxLocatorBytes` (4096)
with `ErrInvalidLiveSource`, and its error SHALL NOT contain the locator.

#### Scenario: Oversized locator

- **WHEN** a Live Source's locator is 4097 bytes
- **THEN** `Validate` returns `ErrInvalidLiveSource` and the error text does not contain the locator

### Requirement: Live origins are validated

`LiveOrigin.Validate` SHALL accept only an absolute `http` or `https` URL with a host and no user
information, and at most `MaxOriginHeaders` (16) `OriginHeader` entries. Each header name SHALL be
a token and SHALL NOT be Host, Content-Length, Transfer-Encoding, Connection, Upgrade, TE, Trailer,
Keep-Alive or a Proxy- header (case-insensitive); each value SHALL hold no control character other
than tab.

#### Scenario: Request-framing header

- **WHEN** a provider resolves to an origin with a `Transfer-Encoding` or `Proxy-Authorization` header
- **THEN** `Validate` returns `ErrInvalidLiveOrigin`

### Requirement: Live origins stay secret

`LiveOrigin.Validate` errors SHALL wrap `ErrInvalidLiveOrigin` and SHALL NOT contain the URL or a header
value. Every header value is secret: no `fmt` verb, `json.Marshal` or `slog` handler SHALL print the
URL or a header value of a `LiveOrigin` or `OriginHeader`.

#### Scenario: Origin with credentials in the URL

- **WHEN** a provider resolves to `https://user:pass@origin.example/stream`
- **THEN** `Validate` fails and the error text contains neither the URL nor the password

#### Scenario: Origin formatted into a log line

- **WHEN** a `LiveOrigin` is formatted with any `fmt` verb, marshalled to JSON or logged with `slog`
- **THEN** the output contains neither its URL nor any header value

### Requirement: Live source identifiers use no domain words

Exported SDK identifiers SHALL NOT contain the words channel, programme, program, show, episode,
EPG, IPTV, guide, XMLTV, M3U or Xtream.

#### Scenario: Identifier vocabulary check

- **WHEN** the SDK tests scan the package's exported identifiers
- **THEN** none contains a domain word
