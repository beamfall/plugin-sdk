## ADDED Requirements

### Requirement: Setup fields may declare an API credential

`LibrarySetupField.Credential` SHALL be valid only on a `secret` field with `Secret` set, with
`Scope` `server`, `library` or empty (library). An optional field SHALL carry a `Degraded` line.

#### Scenario: Optional server key with a sign-up link

- **WHEN** a podcasts type declares a secret field with `Credential{Ref: "podcast-index-key",
  Scope: "server", SignupURL: "https://api.podcastindex.org/signup", SignupLabel, Degraded}`
- **THEN** the bundle validates

#### Scenario: Server key without a sign-up link

- **WHEN** a server credential declares no `SignupURL`
- **THEN** bundle validation returns a `*SetupCredentialError` with code `credential-signup`

#### Scenario: Ref shared with the plugin's scraper

- **WHEN** a server credential's `Ref` equals one of the same plugin's scraper `AuthRef`s
- **THEN** the bundle validates

### Requirement: Server credentials name a unique Ref and a sign-up link

A server credential SHALL name a `Ref` matching `^[a-z0-9][a-z0-9-]{0,63}$` and an absolute https
`SignupURL` with a `SignupLabel`. A `Ref` SHALL be unique within its Library type.

#### Scenario: Duplicate Ref in one Library type

- **WHEN** two fields in one Library type declare the same credential `Ref`
- **THEN** bundle validation returns a `*SetupCredentialError` with code `credential-ref`

### Requirement: Credential violations are typed errors

Bundle validation SHALL refuse a violation with a `*SetupCredentialError` carrying
`credential-scope`, `credential-ref`, `credential-signup` or `credential-degraded`.

#### Scenario: Optional credential without a degraded line

- **WHEN** an optional credential field carries no `Degraded` line
- **THEN** bundle validation returns a `*SetupCredentialError` with code `credential-degraded`
