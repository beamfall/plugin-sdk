# Bind a LAN live origin to a host-enrolled peer

Ticket: Core #247 (`queue:core:main`).
Status: proposed.

## Why

ADR-0244 lets a live-source provider resolve an opaque locator to an HTTP origin at tune time. Its
public-origin URL cannot safely authorize a private-LAN connection: a hostname can rebind, an IP can
be reassigned, and a discovery-time device identifier is not proof that the same device owns the
eventual stream socket. A tuner connector must not gain general LAN SSRF authority.

## What Changes

- `LiveOrigin` gains an optional host-issued `PeerBindingID` plus an origin-form `RequestTarget`.
  A provider chooses exactly one route: the existing absolute public `URL`, or both bound fields.
- Bound fields are pure data. They do not carry a hostname, IP, interface, scheme, authority or
  redirect policy. Known credential-carrier names are rejected, but syntax cannot prove that an
  arbitrary path/query value is not secret; providers must use redacted headers and Core's binding
  policy is authoritative. Core resolves the opaque binding under its own scoped enrollment
  store, requires the target to match the binding's host-owned method/path/query policy, and owns
  every network operation. A binding for a stream route cannot reach device-management routes.
- SDK validation bounds and canonicalizes the opaque ID and request target, refusing absolute and
  network-path forms, fragments, backslashes, controls, dot/path separator encodings and
  recognized credential-carrier path/query names, including ticket/session/JWT/signature/password
  families. Nested percent encoding is refused rather than delegated to a device that might decode
  twice. Existing header bounds and redaction apply to both routes.
- Core #247 separately owns enrollment scope, actual-socket peer and identity verification,
  revocation, cancellation, resource bounds and hostile integration tests.

## Security boundary

This additive shape does not make raw HDHomeRun port 5004 safe. The documented plaintext stream
does not cryptographically bind the discovery `DeviceID` to the stream connection. Core and a
tuner plugin must remain disabled until Core #247 proves an acceptable stream-time identity policy;
IP equality alone must not be described as device identity.

## Non-goals

- No DNS, discovery, enrollment, socket, redirect or HTTP implementation in the SDK.
- No tuner-specific vocabulary or HDHomeRun activation.
- No fallback from a stale/refused bound origin to its URL or to a fresh discovery result.

## Acceptance evidence

Hostile validation tests for route ambiguity and request-target escapes; generated SDK docs;
`script/gate.sh` on the exact branch head. Core integration remains a blocking follow-up.

## Rollback

The fields are additive and dormant until Core consumes them. Revert the SDK change; bundles and
providers that return URL origins remain unchanged.
