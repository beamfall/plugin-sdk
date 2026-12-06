# Define the opaque structured provider-fetch client contract

Ticket: CORE-249.

## Why

Core can now issue an origin-, owner-, Library-, secret-epoch- and purpose-bound capability for
structured provider requests. Plugins still need a provider-neutral seam that lets them select a
closed purpose and bounded non-secret parameters without receiving a capability bearer, provider
origin, credential reference, credential value, or assembled URL.

## What Changes

- Add the minimal `ProviderFetchClient` interface for a host-issued scoped client.
- Keep purposes opaque and parameters non-secret; the host remains responsible for schema,
  egress, secret resolution, admission, successful-response secret/origin reflection checks,
  receipt validation, redaction and revocation.
- Return only a document or a fixed host error. The SDK does not expose Core's capability identity,
  binding, origin commitment, transport request, schema, secret references, or receipts.
- Stage adoption structurally until this additive API receives independent review and a new SDK
  tag. No consumer may commit a floating module pin or local replacement.

## Non-goals

- Defining provider-specific purpose names or request parameters.
- Allowing raw URLs, headers, secret references, resolved credentials, LAN peers or transport
  policy through this interface.
- Activating any provider or changing existing public document-fetch behavior.

## Impact

This is an additive source-compatible contract. Core and plugin drafts may implement the exact Go
method shape independently, but a plugin may name the SDK interface directly only after the SDK is
reviewed, tagged and pinned under the repositories' release policy. The release follow-up must
first repair the current main/version identity mismatch; the immutable `v0.5.0` tag is never moved
or recreated.
