package sdk

import "context"

// ProviderFetchClient is an opaque, host-issued client for one provider
// capability. A plugin selects only a host-declared purpose and bounded
// non-secret parameters; it never receives the capability bearer, provider
// origin, request path, credentials, secret references, transport request or
// receipt.
//
// Implementations must honor ctx, must not mutate or retain parameters, and
// must return no response bytes on failure. They own request validation,
// secret resolution, egress and peer policy, redirects, response limits,
// successful-response authority-reflection checks, admission, revocation,
// receipt validation and secret-blind diagnostics. An implementation must fail
// closed rather than fall back to a raw URL or plugin-owned transport.
type ProviderFetchClient interface {
	FetchProviderDocument(ctx context.Context, purpose string, parameters map[string]string) ([]byte, error)
}
