package sdk

import (
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/beamfall/plugin-sdk/internal/spdx"
)

// Host ceilings for generic asynchronous producer declarations and values.
// Core may impose lower limits per server, plugin, action, input or provider.
const (
	ProducerSchemaVersion     = 1
	MaxProducerInputs         = 4
	MaxProducerOutputs        = 4
	MaxProducerMediaTypes     = 16
	MaxProducerMediaTypeBytes = 255
	MaxProducerNameBytes      = 64
	MaxStagedFileBytes        = int64(64 << 30)
	MaxArtifactBytes          = int64(64 << 30)
	MaxOpaqueCapabilityBytes  = 4096
	MaxProducerJobIDBytes     = 128
	MaxStagingObjectBytes     = 256
	MaxCheckpointBytes        = 256 << 10
	MaxDisplayFilenameBytes   = 255
	MaxProvenanceComponents   = 32
	MaxProvenanceNotices      = 16
	MaxAttributionBytes       = 4096
	MaxProviderCPUUnits       = 256
	MaxProviderMemoryBytes    = int64(1 << 40)
	MaxProviderScratchBytes   = int64(8 << 40)
	MaxProviderWallSeconds    = int64(7 * 24 * 60 * 60)
)

var (
	// ErrInvalidProducerSpec rejects an unbounded or malformed declaration.
	ErrInvalidProducerSpec = errors.New("sdk: invalid producer spec")
	// ErrInvalidStagedFile rejects unsafe or unauthenticated staged metadata.
	ErrInvalidStagedFile = errors.New("sdk: invalid staged file")
	// ErrInvalidProducerJob rejects an invocation that cannot be resumed or authorized safely.
	ErrInvalidProducerJob = errors.New("sdk: invalid producer job")
	// ErrInvalidGeneratedArtifact rejects output metadata that is not bound to validated bytes and provenance.
	ErrInvalidGeneratedArtifact = errors.New("sdk: invalid generated artifact")
)

var gpuPostures = []string{"none", "optional", "required"}

// GPUPostures returns the closed ResourceSpec GPU vocabulary.
func GPUPostures() []string { return copySlice(gpuPostures) }

// ProducerSpec declares the bounded asynchronous producer behind an action.
// It is pure metadata; a host must separately implement and authorize every
// staging, job and publication capability.
type ProducerSpec struct {
	SchemaVersion uint
	JobKind       string
	Inputs        []StagedInputSpec
	Provider      ProviderRequirement
	Outputs       []GeneratedOutputSpec
}

// StagedInputSpec declares one file input Core may stage for a producer.
type StagedInputSpec struct {
	Name       string
	Required   bool
	MaxBytes   int64
	MediaTypes []string
}

// ProviderRequirement declares the task-shaped provider and maximum resources
// a producer job may consume. It conveys no model, device, network, shell,
// credential or filesystem authority.
type ProviderRequirement struct {
	TaskClass string
	Resources ResourceSpec
}

// ResourceSpec is a producer's maximum resource envelope. CPUUnits is the
// maximum logical CPU concurrency, while memory, scratch and wall time are
// hard ceilings. GPU is one of GPUPostures.
type ResourceSpec struct {
	CPUUnits        int
	MemoryBytes     int64
	ScratchBytes    int64
	WallTimeSeconds int64
	GPU             string
}

// GeneratedOutputSpec declares one named output and the exact media types a
// worker may return for it.
type GeneratedOutputSpec struct {
	Name       string
	MaxBytes   int64
	MediaTypes []string
}

// StagedFile is the authenticated metadata Core supplies for one staged input.
// Capability is opaque and expiring. Filename is display metadata only and is
// never a host path.
type StagedFile struct {
	Name       string `json:"name"`
	Capability string `json:"capability"`
	Filename   string `json:"filename"`
	MediaType  string `json:"mediaType"`
	SizeBytes  int64  `json:"sizeBytes"`
	SHA256     string `json:"sha256"`
}

// ProducerCheckpoint is a bounded producer-owned resume value. Core persists
// it atomically but does not interpret Value.
type ProducerCheckpoint struct {
	SchemaVersion uint   `json:"schemaVersion"`
	FormatVersion uint   `json:"formatVersion"`
	BindingSHA256 string `json:"bindingSha256"`
	Value         string `json:"value"`
}

// ProducerJob is one capability-scoped invocation. PublicationIntentSHA256 is
// a non-secret digest of the Core-owned publication intent; Core never gives a
// worker the destination's bearer authority. ArtifactStagingCapability is a
// separate write-only capability confined to this job's private staging
// namespace. CausationToken binds every resulting mutation to Core's
// loop-containment chain.
type ProducerJob struct {
	SchemaVersion             uint         `json:"schemaVersion"`
	JobID                     string       `json:"jobId"`
	Kind                      string       `json:"kind"`
	Inputs                    []StagedFile `json:"inputs"`
	ArtifactStagingCapability string       `json:"artifactStagingCapability"`
	PublicationIntentSHA256   string       `json:"publicationIntentSha256"`
	CausationToken            string       `json:"causationToken"`
	// BindingSHA256 authenticates a Core-owned canonical job statement. Core
	// MUST bind at least the plugin, action, job identity, ordered staged input
	// metadata, generation plan, admitted provider/runtime revision,
	// publication destination and capability expiry. It is not worker-chosen.
	BindingSHA256 string              `json:"bindingSha256"`
	Checkpoint    *ProducerCheckpoint `json:"checkpoint,omitempty"`
}

// ArtifactProvenance binds one component involved in generating an artifact.
// Components include code, model, voice, dataset or converter artifacts; Role
// is plugin-owned shape data rather than a closed SDK vocabulary.
type ArtifactProvenance struct {
	Role              string             `json:"role"`
	Name              string             `json:"name"`
	Version           string             `json:"version"`
	SHA256            string             `json:"sha256"`
	LicenseExpression string             `json:"licenseExpression"`
	Attribution       string             `json:"attribution,omitempty"`
	Notices           []ProvenanceNotice `json:"notices,omitempty"`
}

// ProvenanceNotice binds a license, model-card, dataset-card, NOTICE or other
// attribution artifact by a safe display filename and exact digest. Core owns
// the corresponding bytes in its provenance record keyed by component digest.
type ProvenanceNotice struct {
	Filename string `json:"filename"`
	SHA256   string `json:"sha256"`
}

// GeneratedArtifact is a completed producer output. StagingObjectID is a
// non-secret name inside the job's private Core-owned staging namespace. It is
// not a path, URL or capability and conveys no read or publication authority.
type GeneratedArtifact struct {
	JobID           string               `json:"jobId"`
	Name            string               `json:"name"`
	StagingObjectID string               `json:"stagingObjectId"`
	Filename        string               `json:"filename"`
	MediaType       string               `json:"mediaType"`
	SizeBytes       int64                `json:"sizeBytes"`
	SHA256          string               `json:"sha256"`
	Provenance      []ArtifactProvenance `json:"provenance"`
}

// ProducerResult binds completed artifacts back to the exact non-secret
// publication intent Core selected for their job. Publication authority stays
// server-side and is never sent to or echoed by a worker.
type ProducerResult struct {
	SchemaVersion           uint                `json:"schemaVersion"`
	JobID                   string              `json:"jobId"`
	PublicationIntentSHA256 string              `json:"publicationIntentSha256"`
	BindingSHA256           string              `json:"bindingSha256"`
	Artifacts               []GeneratedArtifact `json:"artifacts"`
}

const redactedProducerValue = "[redacted producer capability]"

// String redacts the staged read capability under fmt.
func (StagedFile) String() string { return redactedProducerValue }

// GoString redacts the staged read capability under %#v.
func (StagedFile) GoString() string { return redactedProducerValue }

// LogValue redacts the staged read capability under slog.
func (StagedFile) LogValue() slog.Value { return slog.StringValue(redactedProducerValue) }

// String redacts the worker-controlled checkpoint under fmt.
func (ProducerCheckpoint) String() string { return redactedProducerValue }

// GoString redacts the worker-controlled checkpoint under %#v.
func (ProducerCheckpoint) GoString() string { return redactedProducerValue }

// LogValue redacts the worker-controlled checkpoint under slog.
func (ProducerCheckpoint) LogValue() slog.Value { return slog.StringValue(redactedProducerValue) }

// String redacts job capabilities, causation and checkpoint under fmt.
func (ProducerJob) String() string { return redactedProducerValue }

// GoString redacts job capabilities, causation and checkpoint under %#v.
func (ProducerJob) GoString() string { return redactedProducerValue }

// LogValue redacts job capabilities, causation and checkpoint under slog.
func (ProducerJob) LogValue() slog.Value { return slog.StringValue(redactedProducerValue) }

// String redacts an artifact read capability under fmt.
func (GeneratedArtifact) String() string { return redactedProducerValue }

// GoString redacts an artifact read capability under %#v.
func (GeneratedArtifact) GoString() string { return redactedProducerValue }

// LogValue redacts an artifact read capability under slog.
func (GeneratedArtifact) LogValue() slog.Value { return slog.StringValue(redactedProducerValue) }

// String redacts result capabilities and nested artifacts under fmt.
func (ProducerResult) String() string { return redactedProducerValue }

// GoString redacts result capabilities and nested artifacts under %#v.
func (ProducerResult) GoString() string { return redactedProducerValue }

// LogValue redacts result capabilities and nested artifacts under slog.
func (ProducerResult) LogValue() slog.Value { return slog.StringValue(redactedProducerValue) }

var (
	sha256Pattern      = regexp.MustCompile(`^[0-9a-f]{64}$`)
	opaqueTokenPattern = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)
)

// Validate checks the complete producer declaration independently of a
// Bundle. Bundle validation additionally checks action permissions.
func (s ProducerSpec) Validate() error {
	if s.SchemaVersion != ProducerSchemaVersion {
		return producerSpecError("unknown schema version")
	}
	if !validProducerName(s.JobKind) {
		return producerSpecError("invalid job kind")
	}
	if len(s.Inputs) == 0 || len(s.Inputs) > MaxProducerInputs {
		return producerSpecError("input count outside host bounds")
	}
	seen := make(map[string]bool, len(s.Inputs))
	for _, input := range s.Inputs {
		if !validProducerName(input.Name) || seen[input.Name] {
			return producerSpecError("invalid or duplicate input name")
		}
		seen[input.Name] = true
		if input.MaxBytes <= 0 || input.MaxBytes > MaxStagedFileBytes {
			return producerSpecError("input size outside host bounds")
		}
		if !validMediaTypes(input.MediaTypes) {
			return producerSpecError("invalid input media types")
		}
	}
	if err := s.Provider.Validate(); err != nil {
		return fmt.Errorf("%w: provider: %v", ErrInvalidProducerSpec, err)
	}
	if len(s.Outputs) == 0 || len(s.Outputs) > MaxProducerOutputs {
		return producerSpecError("output count outside host bounds")
	}
	clear(seen)
	for _, output := range s.Outputs {
		if !validProducerName(output.Name) || seen[output.Name] {
			return producerSpecError("invalid or duplicate output name")
		}
		seen[output.Name] = true
		if output.MaxBytes <= 0 || output.MaxBytes > MaxArtifactBytes {
			return producerSpecError("output size outside host bounds")
		}
		if !validMediaTypes(output.MediaTypes) {
			return producerSpecError("invalid output media types")
		}
	}
	return nil
}

// ValidateJob checks an invocation against this declaration. It rejects
// unknown inputs and enforces each input's declared media type and byte limit.
func (s ProducerSpec) ValidateJob(job ProducerJob) error {
	if s.Validate() != nil || job.Validate() != nil || job.Kind != s.JobKind {
		return ErrInvalidProducerJob
	}
	declared := make(map[string]StagedInputSpec, len(s.Inputs))
	for _, input := range s.Inputs {
		declared[input.Name] = input
	}
	provided := make(map[string]bool, len(job.Inputs))
	for _, input := range job.Inputs {
		spec, ok := declared[input.Name]
		if !ok || input.SizeBytes > spec.MaxBytes || !slices.Contains(spec.MediaTypes, input.MediaType) {
			return ErrInvalidProducerJob
		}
		provided[input.Name] = true
	}
	for _, input := range s.Inputs {
		if input.Required && !provided[input.Name] {
			return ErrInvalidProducerJob
		}
	}
	return nil
}

// ValidateArtifact checks a completed artifact against one declared output.
func (s ProducerSpec) ValidateArtifact(artifact GeneratedArtifact) error {
	if s.Validate() != nil || artifact.Validate() != nil {
		return ErrInvalidGeneratedArtifact
	}
	for _, output := range s.Outputs {
		if artifact.Name == output.Name && artifact.SizeBytes <= output.MaxBytes &&
			slices.Contains(output.MediaTypes, artifact.MediaType) {
			return nil
		}
	}
	return ErrInvalidGeneratedArtifact
}

// ValidateResult binds completed artifacts to their job and non-secret
// publication intent, then checks each against one distinct declared output.
func (s ProducerSpec) ValidateResult(job ProducerJob, result ProducerResult) error {
	if s.ValidateJob(job) != nil || result.SchemaVersion != ProducerSchemaVersion ||
		result.JobID != job.JobID ||
		result.PublicationIntentSHA256 != job.PublicationIntentSHA256 ||
		result.BindingSHA256 != job.BindingSHA256 ||
		len(result.Artifacts) == 0 || len(result.Artifacts) > MaxProducerOutputs {
		return ErrInvalidGeneratedArtifact
	}
	seen := make(map[string]bool, len(result.Artifacts))
	for _, artifact := range result.Artifacts {
		if seen[artifact.Name] || artifact.JobID != job.JobID || s.ValidateArtifact(artifact) != nil {
			return ErrInvalidGeneratedArtifact
		}
		seen[artifact.Name] = true
	}
	return nil
}

// Validate checks a provider requirement and its bounded resource envelope.
func (r ProviderRequirement) Validate() error {
	if !validProducerName(r.TaskClass) {
		return producerSpecError("invalid provider task class")
	}
	return r.Resources.Validate()
}

// Validate checks that every resource ceiling is explicit and host-bounded.
func (r ResourceSpec) Validate() error {
	if r.CPUUnits <= 0 || r.CPUUnits > MaxProviderCPUUnits ||
		r.MemoryBytes <= 0 || r.MemoryBytes > MaxProviderMemoryBytes ||
		r.ScratchBytes <= 0 || r.ScratchBytes > MaxProviderScratchBytes ||
		r.WallTimeSeconds <= 0 || r.WallTimeSeconds > MaxProviderWallSeconds ||
		!slices.Contains(gpuPostures, r.GPU) {
		return producerSpecError("resource value outside host bounds")
	}
	return nil
}

// Validate checks staged-file metadata without interpreting or echoing its
// capability.
func (f StagedFile) Validate() error {
	if !validProducerName(f.Name) || !validOpaqueToken(f.Capability) ||
		!validDisplayFilename(f.Filename) || !validCanonicalMediaType(f.MediaType) ||
		f.SizeBytes <= 0 || f.SizeBytes > MaxStagedFileBytes || !sha256Pattern.MatchString(f.SHA256) {
		return ErrInvalidStagedFile
	}
	return nil
}

// Validate checks a checkpoint while leaving its value opaque.
func (c ProducerCheckpoint) Validate() error {
	if c.SchemaVersion != ProducerSchemaVersion || c.FormatVersion == 0 || !sha256Pattern.MatchString(c.BindingSHA256) ||
		len(c.Value) == 0 || len(c.Value) > MaxCheckpointBytes || !utf8.ValidString(c.Value) || hasControl(c.Value) {
		return ErrInvalidProducerJob
	}
	return nil
}

// Validate checks one producer invocation without interpreting capabilities,
// causation or checkpoint values.
func (j ProducerJob) Validate() error {
	if j.SchemaVersion != ProducerSchemaVersion || !validProducerName(j.Kind) ||
		!validOpaqueID(j.JobID, MaxProducerJobIDBytes) || !validOpaqueToken(j.ArtifactStagingCapability) ||
		len(j.Inputs) == 0 || len(j.Inputs) > MaxProducerInputs ||
		!sha256Pattern.MatchString(j.PublicationIntentSHA256) || !validOpaqueToken(j.CausationToken) ||
		!sha256Pattern.MatchString(j.BindingSHA256) {
		return ErrInvalidProducerJob
	}
	seen := make(map[string]bool, len(j.Inputs))
	for _, input := range j.Inputs {
		if seen[input.Name] || input.Validate() != nil {
			return ErrInvalidProducerJob
		}
		seen[input.Name] = true
	}
	if j.Checkpoint != nil && (j.Checkpoint.Validate() != nil || j.Checkpoint.BindingSHA256 != j.BindingSHA256) {
		return ErrInvalidProducerJob
	}
	return nil
}

// Validate checks a generated-artifact declaration without interpreting or
// echoing its capability.
func (a GeneratedArtifact) Validate() error {
	if !validOpaqueID(a.JobID, MaxProducerJobIDBytes) || !validProducerName(a.Name) ||
		!validOpaqueID(a.StagingObjectID, MaxStagingObjectBytes) ||
		!validDisplayFilename(a.Filename) || !validCanonicalMediaType(a.MediaType) ||
		a.SizeBytes <= 0 || a.SizeBytes > MaxArtifactBytes || !sha256Pattern.MatchString(a.SHA256) ||
		len(a.Provenance) == 0 || len(a.Provenance) > MaxProvenanceComponents {
		return ErrInvalidGeneratedArtifact
	}
	seen := make(map[string]bool, len(a.Provenance))
	for _, component := range a.Provenance {
		key := component.Role + "\x00" + component.Name
		if seen[key] || component.Validate() != nil {
			return ErrInvalidGeneratedArtifact
		}
		seen[key] = true
	}
	return nil
}

// Validate checks one provenance component.
func (p ArtifactProvenance) Validate() error {
	if !validProducerName(p.Role) || !validBoundedText(p.Name, 256) ||
		!validBoundedText(p.Version, 128) || !sha256Pattern.MatchString(p.SHA256) ||
		!validSPDXExpression(p.LicenseExpression) || len(p.Attribution) > MaxAttributionBytes ||
		!utf8.ValidString(p.Attribution) || hasControl(p.Attribution) || len(p.Notices) > MaxProvenanceNotices {
		return ErrInvalidGeneratedArtifact
	}
	seen := make(map[string]bool, len(p.Notices))
	for _, notice := range p.Notices {
		if seen[notice.Filename] || !validDisplayFilename(notice.Filename) || !sha256Pattern.MatchString(notice.SHA256) {
			return ErrInvalidGeneratedArtifact
		}
		seen[notice.Filename] = true
	}
	return nil
}

func producerSpecError(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidProducerSpec, reason)
}

func validProducerName(value string) bool {
	return len(value) <= MaxProducerNameBytes && bundleSlugPattern.MatchString(value) && !strings.Contains(value, "..") &&
		!strings.ContainsAny(value, `/\\`)
}

func validMediaTypes(values []string) bool {
	if len(values) == 0 || len(values) > MaxProducerMediaTypes {
		return false
	}
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if seen[value] || !validCanonicalMediaType(value) {
			return false
		}
		seen[value] = true
	}
	return true
}

func validCanonicalMediaType(value string) bool {
	if value == "" || len(value) > MaxProducerMediaTypeBytes || value != strings.ToLower(value) || strings.Contains(value, ";") {
		return false
	}
	parsed, params, err := mime.ParseMediaType(value)
	return err == nil && len(params) == 0 && parsed == value && strings.Contains(parsed, "/")
}

func validOpaqueToken(value string) bool {
	return len(value) >= 16 && len(value) <= MaxOpaqueCapabilityBytes && opaqueTokenPattern.MatchString(value)
}

func validOpaqueID(value string, maxBytes int) bool {
	return len(value) > 0 && len(value) <= maxBytes && !strings.Contains(value, "..") && opaqueTokenPattern.MatchString(value)
}

func validDisplayFilename(value string) bool {
	return validBoundedText(value, MaxDisplayFilenameBytes) && value != "." && value != ".." &&
		!strings.Contains(value, "..") && !strings.ContainsAny(value, `/\\`) && filepath.Base(value) == value
}

func validBoundedText(value string, maxBytes int) bool {
	return value != "" && len(value) <= maxBytes && utf8.ValidString(value) && !hasControl(value)
}

func hasControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func validSPDXExpression(value string) bool {
	return spdx.Check(value) == nil
}
