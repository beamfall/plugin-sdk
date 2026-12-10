# live-source-seam Delta Specification

## ADDED Requirements

### Requirement: A live origin can name a host-enrolled peer binding

`LiveOrigin` SHALL select exactly one route. A public route SHALL contain an absolute HTTP(S) URL
and no bound-peer fields. A bound route SHALL contain no URL and SHALL contain both a valid opaque
host-issued peer-binding identifier and a valid origin-form request target. Headers SHALL retain the
same limits, reserved-name refusal and secret redaction for either route.

#### Scenario: Existing public origin

- **WHEN** a provider returns an HTTPS URL and no bound-peer fields
- **THEN** SDK validation accepts it exactly as before

#### Scenario: Enrolled peer origin

- **WHEN** a provider returns a valid host-issued peer-binding ID and `/auto/v7.1` request target
  with no URL
- **THEN** SDK validation accepts the pure-data origin for a capable host to open

#### Scenario: Ambiguous or incomplete route

- **WHEN** an origin contains both a URL and a bound field, or only one bound field
- **THEN** SDK validation refuses it without exposing the URL, target, binding ID or header values

### Requirement: The host owns bound-peer authority

Bound-origin SDK fields SHALL be pure data and SHALL NOT grant a plugin control of DNS, scheme,
authority, IP address, port, interface, redirect or proxy behavior. A host that does not implement
bound-peer opening SHALL refuse the bound route without falling back to discovery or a provider URL.
The host-owned binding SHALL also constrain the HTTP method, path shape and permitted query keys;
a stream binding SHALL NOT authorize device-management or unrelated service routes on the peer.

#### Scenario: Host lacks the bound-peer capability

- **WHEN** a provider returns a valid bound origin to a host without the capability
- **THEN** the host refuses the tune without resolving, discovering or dialing a peer

### Requirement: Bound live-origin request targets cannot select network authority

A bound `RequestTarget` SHALL be an origin-form HTTP request target of at most 2048 bytes beginning
with one `/`. It SHALL contain no scheme, authority, user information, fragment, backslash, raw or
percent-encoded control, encoded path separator, encoded dot segment or credential-like query key.
The SDK SHALL reject malformed or nested percent encoding and invalid UTF-8.

#### Scenario: Network-path and absolute targets

- **WHEN** a provider returns `//other-host/stream` or an absolute URL as the request target
- **THEN** validation refuses it before Core can attach a binding or credential

#### Scenario: Encoded traversal or credential

- **WHEN** a request target contains encoded slash/backslash/dot traversal, a fragment, or a query
  key such as `access_token`, `client_secret` or `x-api-key`
- **THEN** validation refuses it without including the target in the error

### Requirement: Bound request targets are in wire form

A bound `RequestTarget` SHALL be printable ASCII, with every other byte percent-encoded, and
identical to the request target the host sends, so the byte limit bounds the bytes on the wire. A
percent-decoded path, query key or query value SHALL NOT contain a control character.

#### Scenario: Target not in wire form

- **WHEN** a request target carries literal non-ASCII text, or a percent-encoded control such as
  `%C2%85`
- **THEN** validation refuses it

### Requirement: Bound request targets reject recognized credential carriers

Recognized credential-carrier path segments and query keys SHALL include ticket, session, JWT,
signature, password, secret, token, credential, authorization and API-key families. This syntax
check SHALL NOT claim to prove an arbitrary value is non-secret; Core's enrolled target policy
remains authoritative. Compound names SHALL match regardless of case or separators, so
`accessToken`, `access_token`, `accesstoken` and `ACCESSTOKEN` are all refused.

#### Scenario: Ticket carried in a path or query

- **WHEN** a request target contains `/ticket/<value>` or a `ticket=<value>` query parameter
- **THEN** validation refuses it without including the target or value in the error

#### Scenario: Benign word fragment

- **WHEN** a path or query key contains only a larger benign word such as `tickets`, `sessionize`,
  `signal`, `monkey` or `tokenizer`
- **THEN** the credential-carrier check does not reject that name

### Requirement: Peer binding identifiers are opaque bounded references

A `PeerBindingID` SHALL be a bounded opaque ASCII token suitable only as a reference to a
host-owned enrollment. SDK validation SHALL prove only its shape. Core SHALL issue unguessable IDs
and require that each ID is resolvable and current in the calling server, plugin, Library and device
scope. Possession of the identifier SHALL NOT itself authorize an open.

#### Scenario: Malformed binding identifier

- **WHEN** a binding identifier is empty, too long, too short, contains whitespace or contains
  punctuation outside the closed token alphabet
- **THEN** SDK validation refuses it without including the identifier in the error

### Requirement: Peer binding is verified on the actual stream connection

Before sending a request or credential for a bound live origin, Core SHALL verify that the actual
connected socket and its stream-time device identity satisfy the current server-, plugin-,
Library- and enrolled-device-scoped binding. Discovery-time DNS, an advertised device ID and peer
IP equality alone SHALL NOT be treated as stream-time device identity. A mismatch, stale epoch,
revocation, scope change or unavailable verifier SHALL fail closed without URL fallback.

#### Scenario: DNS rebinding or peer substitution

- **WHEN** discovery or DNS later names a different peer, or the dial returns a different remote
  address, port, interface, address family or cryptographic identity
- **THEN** Core closes the connection before request headers or credentials are sent

#### Scenario: Plain port-5004 stream lacks identity proof

- **WHEN** a tuner protocol cannot bind its discovered device identity to the actual plaintext
  stream connection
- **THEN** the tuner connector remains disabled until an explicitly reviewed stream-time identity
  policy exists and passes hostile integration tests
