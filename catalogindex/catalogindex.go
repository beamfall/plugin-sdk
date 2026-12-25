// Package catalogindex verifies and filters Beamfall's public global plugin
// catalog. Callers obtain the one static artifact without plugin identifiers,
// verify it offline, then filter it locally.
//
// Every entry carries signed legal metadata: an SPDX licence expression,
// notice files, the exact source and build provenance, an optional source
// offer and a rights attestation by a policy reviewer. What is acceptable is
// not decided here. The catalog operator signs a licence Policy (allowed SPDX
// expressions, each with its source-offer rule, the reviewer keyring and the
// maximum attestation age), the document embeds it, and the index payload is
// bound to its digest. This package ships no production policy, keyring or
// key; it only verifies the operator's signed data and fails closed on any
// omission or mismatch.
package catalogindex

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/beamfall/plugin-sdk/internal/semver"
)

// SchemaVersion is the catalog index schema this package writes. Version 3
// adds Entry.LibraryTypes, the signed listing of each plugin's library types.
// ParseAndVerify accepts version 3 and SchemaVersionV2.
const SchemaVersion = 3

// SchemaVersionV2 is the previous schema, which ParseAndVerify still accepts.
// Version 2 added the signed legal metadata (licence, notices, source,
// provenance, rights attestation) and the embedded licence policy. A version 2
// entry carries no LibraryTypes. Verifiers older than version 3 reject a
// version 3 document, so a producer that must serve them signs version 2.
// Version 1 documents carry no legal metadata and are rejected with
// ErrLegacySchema.
const SchemaVersionV2 = 2

// legacySchemaVersion is the pre-legal schema. It is never admitted; see
// MigrateV1.
const legacySchemaVersion = 1

var firstPartyPluginIDs = map[string]struct{}{
	"adult":         {},
	"archive":       {},
	"audiobook":     {},
	"enrichment":    {},
	"familyarchive": {}, // legacy compatibility alias for archive
	"filmtv":        {},
	"karaoke":       {},
	"livetv":        {},
	"music":         {},
	"photos":        {},
	"podcasts":      {},
	"requests":      {},
}

var thirdPartyPluginIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

const maxCatalogPluginIDBytes = 128

// VerifyOptions controls optional catalog verification policies beyond the
// signature, sequence, licence policy, and legal attestation checks.
type VerifyOptions struct {
	// AllowThirdParty admits valid lowercase-slug plugin IDs beyond the
	// bundled first-party allowlist. Signatures, sequence monotonicity,
	// embedded licence policy, and rights attestations remain mandatory.
	AllowThirdParty bool
}

// Entry is one plugin release in the catalog. Every field, including Legal
// and LibraryTypes, is covered by the registry signature.
type Entry struct {
	PluginID       string `json:"plugin_id"`
	Version        string `json:"version"`
	SDKFloor       string `json:"sdk_floor"`
	SDKCeiling     string `json:"sdk_ceiling"`
	ArtifactSHA256 string `json:"artifact_sha256"`
	DeliveryRef    string `json:"delivery_ref"`
	Legal          Legal  `json:"legal"`
	// LibraryTypes lists the library types the release declares (schema
	// version 3; see LibraryTypesFromBundle), so a host can offer a type
	// before its plugin is installed. Empty for a plugin that declares none.
	LibraryTypes []LibraryTypeEntry `json:"library_types,omitempty"`
}

// Index is the signed catalog payload. PolicySHA256 binds the index to the
// licence policy embedded in the SignedIndex document (see PolicyDigest).
type Index struct {
	SchemaVersion int       `json:"schema_version"`
	Sequence      uint64    `json:"sequence"`
	IssuedAt      time.Time `json:"issued_at"`
	PolicySHA256  string    `json:"policy_sha256"`
	Entries       []Entry   `json:"entries"`
}

// SignedIndex is the complete static catalog document: the index, the
// operator-signed licence policy it is bound to, and the registry signature
// over the index and RegistryKeyID.
type SignedIndex struct {
	Index         Index        `json:"index"`
	Policy        SignedPolicy `json:"policy"`
	RegistryKeyID string       `json:"registry_key_id"`
	Signature     string       `json:"signature"`
}

type signingPayload struct {
	Index         Index  `json:"index"`
	RegistryKeyID string `json:"registry_key_id"`
}

var (
	ErrInvalid            = errors.New("catalogindex: invalid index")
	ErrSignature          = errors.New("catalogindex: invalid signature")
	ErrUnknownKey         = errors.New("catalogindex: unknown registry key")
	ErrSequenceRegression = errors.New("catalogindex: sequence must increase monotonically")
	// ErrLegacySchema rejects a schema version 1 document: it carries no
	// licence, notice, provenance or rights metadata and is never admitted.
	// Re-issue it as version 2 (see MigrateV1).
	ErrLegacySchema = errors.New("catalogindex: schema version 1 carries no legal metadata; re-issue as version 2")
)

// ParseAndVerify decodes a complete static catalog, verifies it against caller-
// supplied bundled roots, and rejects equal or older publications. It verifies,
// in order: the schema version (SchemaVersion or SchemaVersionV2), the
// sequence, each entry's release fields and library type listings, the
// registry signature over the index (which covers the policy digest and every
// entry's legal fields and library types), the
// embedded licence policy's own signature and its digest binding, and then
// every entry's legal metadata against that policy. Any failure returns an
// empty Index.
func ParseAndVerify(raw []byte, roots map[string]ed25519.PublicKey, lastKnownSequence uint64) (Index, error) {
	return ParseAndVerifyWithOptions(raw, roots, lastKnownSequence, VerifyOptions{})
}

// ParseAndVerifyWithOptions decodes and verifies a static catalog using opts.
// With zero-value opts, behavior matches ParseAndVerify (first-party plugin IDs
// only).
func ParseAndVerifyWithOptions(raw []byte, roots map[string]ed25519.PublicKey, lastKnownSequence uint64, opts VerifyOptions) (Index, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var signed SignedIndex
	if err := dec.Decode(&signed); err != nil {
		return Index{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Index{}, fmt.Errorf("%w: trailing data", ErrInvalid)
	}
	if signed.Index.SchemaVersion == legacySchemaVersion {
		return Index{}, ErrLegacySchema
	}
	if signed.Index.Sequence <= lastKnownSequence {
		return Index{}, ErrSequenceRegression
	}
	key, ok := roots[signed.RegistryKeyID]
	if !ok || len(key) != ed25519.PublicKeySize {
		return Index{}, ErrUnknownKey
	}
	if err := validateWithOptions(signed.Index, opts); err != nil {
		return Index{}, err
	}
	if err := verifySignature(key, signingPayload{Index: signed.Index, RegistryKeyID: signed.RegistryKeyID}, signed.Signature); err != nil {
		return Index{}, err
	}
	policyDigest, err := verifyPolicy(signed.Policy, roots)
	if err != nil {
		return Index{}, err
	}
	if policyDigest != signed.Index.PolicySHA256 {
		return Index{}, fmt.Errorf("%w: index is bound to policy %s, embedded policy is %s", ErrPolicy, signed.Index.PolicySHA256, policyDigest)
	}
	if signed.Policy.Policy.IssuedAt.After(signed.Index.IssuedAt) {
		return Index{}, fmt.Errorf("%w: policy issued after the index", ErrPolicy)
	}
	for _, entry := range signed.Index.Entries {
		if err := verifyLegal(entry, signed.Policy.Policy, policyDigest, signed.Index.IssuedAt); err != nil {
			return Index{}, err
		}
	}
	return signed.Index, nil
}

func verifySignature(key ed25519.PublicKey, payload any, signature string) error {
	sig, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil {
		return ErrSignature
	}
	encoded, err := canonicalJSON(payload)
	if err != nil {
		return err
	}
	if !ed25519.Verify(key, encoded, sig) {
		return ErrSignature
	}
	return nil
}

// Filter returns only installed plugin IDs from an already verified index. It
// performs no I/O; plugin IDs remain local.
func Filter(index Index, pluginIDs map[string]struct{}) []Entry {
	out := make([]Entry, 0, len(pluginIDs))
	for _, entry := range index.Entries {
		if _, ok := pluginIDs[entry.PluginID]; ok {
			out = append(out, entry)
		}
	}
	return out
}

func validateWithOptions(index Index, opts VerifyOptions) error {
	if (index.SchemaVersion != SchemaVersion && index.SchemaVersion != SchemaVersionV2) || index.Sequence == 0 || index.IssuedAt.IsZero() || !isSHA256(index.PolicySHA256) {
		return ErrInvalid
	}
	seenIDs := make(map[string]struct{}, len(index.Entries))
	seenRefs := make(map[string]struct{}, len(index.Entries))
	for _, entry := range index.Entries {
		if opts.AllowThirdParty {
			if len(entry.PluginID) > maxCatalogPluginIDBytes || !thirdPartyPluginIDPattern.MatchString(entry.PluginID) {
				return ErrInvalid
			}
		} else if _, ok := firstPartyPluginIDs[entry.PluginID]; !ok {
			return ErrInvalid
		}
		if index.SchemaVersion == SchemaVersionV2 && len(entry.LibraryTypes) > 0 {
			return fmt.Errorf("%w: plugin %s: library types need schema version %d", ErrInvalid, entry.PluginID, SchemaVersion)
		}
		if err := validateEntry(entry); err != nil {
			return err
		}
		if _, exists := seenIDs[entry.PluginID]; exists {
			return ErrInvalid
		}
		seenIDs[entry.PluginID] = struct{}{}
		if _, exists := seenRefs[entry.DeliveryRef]; exists {
			return ErrInvalid
		}
		seenRefs[entry.DeliveryRef] = struct{}{}
	}
	return nil
}

// validateEntry checks one entry's release fields and library type listings
// (not its legal metadata).
func validateEntry(entry Entry) error {
	for _, value := range []string{entry.PluginID, entry.Version, entry.ArtifactSHA256, entry.DeliveryRef} {
		if strings.TrimSpace(value) == "" {
			return ErrInvalid
		}
	}
	if !isSHA256(entry.ArtifactSHA256) {
		return ErrInvalid
	}
	lowerRef := strings.ToLower(entry.DeliveryRef)
	if entry.DeliveryRef == "" ||
		entry.DeliveryRef == "." || entry.DeliveryRef == ".." ||
		strings.ContainsAny(entry.DeliveryRef, `/\?#`) ||
		strings.Contains(entry.DeliveryRef, "://") ||
		strings.Contains(lowerRef, "%2e") ||
		strings.Contains(lowerRef, "%2f") ||
		strings.Contains(lowerRef, "%5c") ||
		hasControlChar(entry.DeliveryRef) {
		return ErrInvalid
	}
	if !semver.Valid(entry.Version) ||
		(entry.SDKFloor != "" && !semver.Valid(entry.SDKFloor)) ||
		(entry.SDKCeiling != "" && !semver.Valid(entry.SDKCeiling)) ||
		(entry.SDKFloor != "" && entry.SDKCeiling != "" && semver.Compare(entry.SDKFloor, entry.SDKCeiling) > 0) {
		return ErrInvalid
	}
	return validateLibraryTypes(entry)
}

// isSHA256 reports whether value is a lowercase hex SHA-256 digest.
func isSHA256(value string) bool {
	return isLowerHex(value, 32)
}

func isLowerHex(value string, size int) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == size && value == strings.ToLower(value)
}

func canonicalJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	// Decode numbers as json.Number so they keep their exact text. Decoding
	// into float64 rounds an integer above 2^53 (a uint64 Sequence), which
	// would let two different values canonicalize, and therefore verify,
	// under the same signature.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	return marshalCanonical(generic)
}

func marshalCanonical(v any) ([]byte, error) {
	switch value := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		buf := []byte{'{'}
		for i, key := range keys {
			if i > 0 {
				buf = append(buf, ',')
			}
			encodedKey, err := json.Marshal(key)
			if err != nil {
				return nil, err
			}
			encodedValue, err := marshalCanonical(value[key])
			if err != nil {
				return nil, err
			}
			buf = append(buf, encodedKey...)
			buf = append(buf, ':')
			buf = append(buf, encodedValue...)
		}
		return append(buf, '}'), nil
	case []any:
		buf := []byte{'['}
		for i, item := range value {
			if i > 0 {
				buf = append(buf, ',')
			}
			encoded, err := marshalCanonical(item)
			if err != nil {
				return nil, err
			}
			buf = append(buf, encoded...)
		}
		return append(buf, ']'), nil
	default:
		return json.Marshal(value)
	}
}

func hasControlChar(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
