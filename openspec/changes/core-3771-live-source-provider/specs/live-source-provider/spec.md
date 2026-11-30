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
turns a Live Source locator into a `LiveOrigin` at tune time.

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
than `MaxScheduleWindow` (14 days) with `ErrInvalidScheduleWindow`.

#### Scenario: Key with a space

- **WHEN** a key contains a space
- **THEN** `ValidLiveSourceKey` returns false

#### Scenario: Window longer than the bound

- **WHEN** a window spans 15 days
- **THEN** `Validate` returns `ErrInvalidScheduleWindow`

### Requirement: Live origins stay secret

`LiveOrigin.Validate` SHALL accept only an absolute `http` or `https` URL with a host and no user
information, and SHALL require `AuthHeader` and `AuthValue` to be set together, with a header-name
token and a value free of control characters. Its errors SHALL wrap `ErrInvalidLiveOrigin` and SHALL
NOT contain the URL or the auth value. Formatting a `LiveOrigin` with `%v`, `%+v`, `%s` or `%#v`
SHALL NOT print the URL or the auth value.

#### Scenario: Origin with credentials in the URL

- **WHEN** a provider resolves to `https://user:pass@origin.example/stream`
- **THEN** `Validate` fails and the error text contains neither the URL nor the password

#### Scenario: Origin formatted into a log line

- **WHEN** a `LiveOrigin` is formatted with `%+v`
- **THEN** the output contains neither its URL nor its auth value

### Requirement: Live source identifiers use no domain words

Exported SDK identifiers SHALL NOT contain the words channel, programme, program, show, episode,
EPG, IPTV or guide.

#### Scenario: Identifier vocabulary check

- **WHEN** the SDK tests scan the package's exported identifiers
- **THEN** none contains a domain word
