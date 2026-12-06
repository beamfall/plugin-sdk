## ADDED Requirements

### Requirement: Provider fetch clients expose only scoped document selection

The SDK SHALL define a provider-neutral host-issued client that accepts only an opaque purpose and
bounded non-secret parameter map and returns only document bytes or an error. The contract SHALL
NOT carry a capability bearer, provider origin, URL, path, header, query credential, secret
reference, resolved secret, transport request, schema or receipt.

#### Scenario: Plugin requests a declared document

- **WHEN** a plugin selects a host-declared purpose with its allowed non-secret parameters
- **THEN** the host may return that purpose's bounded document only after rejecting successful
  response bytes that reflect request authority, the provider origin or credential material

#### Scenario: Plugin supplies undeclared request material

- **WHEN** a purpose or parameter is absent from the scoped host policy, credential-shaped, stale,
  revoked, expired or otherwise invalid
- **THEN** the host fails closed before transport and returns no partial document or upstream detail

### Requirement: Provider fetch policy remains host-owned

The client implementation SHALL honor caller cancellation and preserve the host's exact secret,
egress, peer, redirect, content, byte, time, concurrency, rate, revocation and receipt-validation
policy. Plugins SHALL NOT receive a fallback raw transport or open a network connection themselves.

#### Scenario: Successful response echoes provider origin

- **WHEN** a 2xx provider response contains the bound origin, including an escaped structured field
  such as an Xtream-compatible `server_info.url`
- **THEN** the host rejects the whole response before returning any bytes to the plugin

#### Scenario: Structured transport is unavailable

- **WHEN** the host cannot validate or execute the structured request under every required policy
- **THEN** the client returns an error and does not degrade to a URL, public document fetcher, LAN
  connection or plugin-owned HTTP client

### Requirement: Provider fetch diagnostics are secret blind

Provider-facing errors and default formatting SHALL NOT expose authority, origins, paths, query
values, headers, secrets, upstream bodies or host receipt fields. The parameter map is borrowed for
the call and SHALL NOT be retained or mutated by the host client.

#### Scenario: Upstream failure contains submitted credentials

- **WHEN** an upstream or transport error includes credential-bearing request detail
- **THEN** the plugin receives only a fixed host failure and no response bytes
