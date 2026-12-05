package sdk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

const (
	testReadCapability    = "readcap_0123456789abcdef"
	testStagingCapability = "stagecap_0123456789abcdef"
	testCausationToken    = "cause_0123456789abcdef"
	testJobID             = "job_0123456789abcdef"
	testDigest            = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

func validProducerSpec() ProducerSpec {
	return ProducerSpec{
		SchemaVersion: ProducerSchemaVersion,
		JobKind:       "generate-media",
		Inputs: []StagedInputSpec{{
			Name: "source", Required: true, MaxBytes: 512 << 20,
			MediaTypes: []string{"text/plain", "text/markdown"},
		}},
		Provider: ProviderRequirement{
			TaskClass: "local-generation",
			Resources: ResourceSpec{
				CPUUnits: 4, MemoryBytes: 4 << 30, ScratchBytes: 8 << 30,
				WallTimeSeconds: 6 * 60 * 60, GPU: "optional",
			},
		},
		Outputs: []GeneratedOutputSpec{{
			Name: "media", MaxBytes: 4 << 30, MediaTypes: []string{"audio/mp4"},
		}},
	}
}

func validStagedFile() StagedFile {
	return StagedFile{
		Name: "source", Capability: testReadCapability, Filename: "book.txt",
		MediaType: "text/plain", SizeBytes: 1024, SHA256: testDigest,
	}
}

func validProducerJob() ProducerJob {
	return ProducerJob{
		SchemaVersion: ProducerSchemaVersion, JobID: testJobID, Kind: "generate-media",
		Inputs: []StagedFile{validStagedFile()}, ArtifactStagingCapability: testStagingCapability,
		PublicationIntentSHA256: testDigest,
		CausationToken:          testCausationToken, BindingSHA256: testDigest,
		Checkpoint: &ProducerCheckpoint{
			SchemaVersion: ProducerSchemaVersion, FormatVersion: 2,
			BindingSHA256: testDigest, Value: "segment-0042",
		},
	}
}

func validGeneratedArtifact() GeneratedArtifact {
	return GeneratedArtifact{
		JobID: testJobID, Name: "media", StagingObjectID: "artifact_0123456789abcdef", Filename: "book.m4b",
		MediaType: "audio/mp4", SizeBytes: 4096, SHA256: testDigest,
		Provenance: []ArtifactProvenance{{
			Role: "engine", Name: "local provider", Version: "1.2.3", SHA256: testDigest,
			LicenseExpression: "Apache-2.0", Attribution: "Copyright Example Authors",
			Notices: []ProvenanceNotice{{Filename: "NOTICE.txt", SHA256: testDigest}},
		}},
	}
}

func TestProducerSpecValidatesCanonicalContract(t *testing.T) {
	spec := validProducerSpec()
	if err := spec.Validate(); err != nil {
		t.Fatalf("Validate rejected canonical producer: %v", err)
	}
	job := validProducerJob()
	if err := spec.ValidateJob(job); err != nil {
		t.Fatalf("ValidateJob rejected canonical job: %v", err)
	}
	artifact := validGeneratedArtifact()
	if err := spec.ValidateArtifact(artifact); err != nil {
		t.Fatalf("ValidateArtifact rejected canonical artifact: %v", err)
	}
}

func TestProducerSpecFailsClosedAtBounds(t *testing.T) {
	cases := map[string]func(*ProducerSpec){
		"schema":          func(s *ProducerSpec) { s.SchemaVersion++ },
		"job kind":        func(s *ProducerSpec) { s.JobKind = "Generate" },
		"long job kind":   func(s *ProducerSpec) { s.JobKind = strings.Repeat("a", MaxProducerNameBytes+1) },
		"no inputs":       func(s *ProducerSpec) { s.Inputs = nil },
		"input traversal": func(s *ProducerSpec) { s.Inputs[0].Name = "../source" },
		"input bytes":     func(s *ProducerSpec) { s.Inputs[0].MaxBytes = MaxStagedFileBytes + 1 },
		"media params":    func(s *ProducerSpec) { s.Inputs[0].MediaTypes = []string{"text/plain; charset=utf-8"} },
		"huge media type": func(s *ProducerSpec) {
			s.Inputs[0].MediaTypes = []string{strings.Repeat("a", MaxProducerMediaTypeBytes+1) + "/x"}
		},
		"duplicate media": func(s *ProducerSpec) { s.Inputs[0].MediaTypes = []string{"text/plain", "text/plain"} },
		"task class":      func(s *ProducerSpec) { s.Provider.TaskClass = "" },
		"zero CPU":        func(s *ProducerSpec) { s.Provider.Resources.CPUUnits = 0 },
		"memory":          func(s *ProducerSpec) { s.Provider.Resources.MemoryBytes = MaxProviderMemoryBytes + 1 },
		"GPU posture":     func(s *ProducerSpec) { s.Provider.Resources.GPU = "ambient" },
		"no outputs":      func(s *ProducerSpec) { s.Outputs = nil },
		"output bytes":    func(s *ProducerSpec) { s.Outputs[0].MaxBytes = 0 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			spec := validProducerSpec()
			mutate(&spec)
			if err := spec.Validate(); !errors.Is(err, ErrInvalidProducerSpec) {
				t.Fatalf("Validate error = %v, want ErrInvalidProducerSpec", err)
			}
		})
	}
}

func TestStagedFileRejectsPathAndCapabilityLeaks(t *testing.T) {
	secret := "secretcap_0123456789abcdef"
	cases := map[string]func(*StagedFile){
		"blank capability": func(f *StagedFile) { f.Capability = "" },
		"long capability":  func(f *StagedFile) { f.Capability = strings.Repeat("a", MaxOpaqueCapabilityBytes+1) },
		"URL capability":   func(f *StagedFile) { f.Capability = "https://host/token" },
		"absolute path":    func(f *StagedFile) { f.Filename = "/etc/passwd" },
		"windows path":     func(f *StagedFile) { f.Filename = `C:\\secret.txt` },
		"traversal":        func(f *StagedFile) { f.Filename = "book..txt" },
		"invalid UTF-8":    func(f *StagedFile) { f.Filename = string([]byte{0xff}) },
		"uppercase digest": func(f *StagedFile) { f.SHA256 = strings.ToUpper(testDigest) },
		"zero bytes":       func(f *StagedFile) { f.SizeBytes = 0 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			file := validStagedFile()
			file.Capability = secret
			mutate(&file)
			capability := file.Capability
			err := file.Validate()
			if !errors.Is(err, ErrInvalidStagedFile) {
				t.Fatalf("Validate error = %v, want ErrInvalidStagedFile", err)
			}
			if capability != "" && strings.Contains(err.Error(), capability) {
				t.Fatal("validation error disclosed capability")
			}
		})
	}
}

func TestProducerJobBindsInputsCheckpointAndCausation(t *testing.T) {
	spec := validProducerSpec()
	cases := map[string]func(*ProducerJob){
		"unknown schema":        func(j *ProducerJob) { j.SchemaVersion++ },
		"wrong kind":            func(j *ProducerJob) { j.Kind = "other" },
		"no job ID":             func(j *ProducerJob) { j.JobID = "" },
		"no staging capability": func(j *ProducerJob) { j.ArtifactStagingCapability = "" },
		"no publication intent": func(j *ProducerJob) { j.PublicationIntentSHA256 = "" },
		"no causation":          func(j *ProducerJob) { j.CausationToken = "" },
		"duplicate input":       func(j *ProducerJob) { j.Inputs = append(j.Inputs, j.Inputs[0]) },
		"unknown input":         func(j *ProducerJob) { j.Inputs[0].Name = "other" },
		"undeclared media type": func(j *ProducerJob) { j.Inputs[0].MediaType = "application/pdf" },
		"declared size":         func(j *ProducerJob) { j.Inputs[0].SizeBytes = spec.Inputs[0].MaxBytes + 1 },
		"checkpoint schema":     func(j *ProducerJob) { j.Checkpoint.SchemaVersion++ },
		"checkpoint format":     func(j *ProducerJob) { j.Checkpoint.FormatVersion = 0 },
		"checkpoint binding":    func(j *ProducerJob) { j.Checkpoint.BindingSHA256 = strings.Repeat("a", 64) },
		"checkpoint control":    func(j *ProducerJob) { j.Checkpoint.Value = "segment\n42" },
		"job binding":           func(j *ProducerJob) { j.BindingSHA256 = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			job := validProducerJob()
			mutate(&job)
			if err := spec.ValidateJob(job); !errors.Is(err, ErrInvalidProducerJob) {
				t.Fatalf("ValidateJob error = %v, want ErrInvalidProducerJob", err)
			}
		})
	}
}

func TestGeneratedArtifactBindsOutputAndProvenance(t *testing.T) {
	spec := validProducerSpec()
	cases := map[string]func(*GeneratedArtifact){
		"unknown output":       func(a *GeneratedArtifact) { a.Name = "other" },
		"media type":           func(a *GeneratedArtifact) { a.MediaType = "audio/ogg" },
		"declared size":        func(a *GeneratedArtifact) { a.SizeBytes = spec.Outputs[0].MaxBytes + 1 },
		"no provenance":        func(a *GeneratedArtifact) { a.Provenance = nil },
		"invalid role":         func(a *GeneratedArtifact) { a.Provenance[0].Role = "Model Role" },
		"invalid license":      func(a *GeneratedArtifact) { a.Provenance[0].LicenseExpression = "MIT AND OR Apache-2.0" },
		"noncanonical license": func(a *GeneratedArtifact) { a.Provenance[0].LicenseExpression = "MIT  OR Apache-2.0" },
		"reserved license":     func(a *GeneratedArtifact) { a.Provenance[0].LicenseExpression = "NOASSERTION" },
		"notice traversal":     func(a *GeneratedArtifact) { a.Provenance[0].Notices[0].Filename = "../NOTICE" },
		"notice digest":        func(a *GeneratedArtifact) { a.Provenance[0].Notices[0].SHA256 = "bad" },
		"attribution control":  func(a *GeneratedArtifact) { a.Provenance[0].Attribution = "author\nname" },
		"duplicate component":  func(a *GeneratedArtifact) { a.Provenance = append(a.Provenance, a.Provenance[0]) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			artifact := validGeneratedArtifact()
			mutate(&artifact)
			if err := spec.ValidateArtifact(artifact); !errors.Is(err, ErrInvalidGeneratedArtifact) {
				t.Fatalf("ValidateArtifact error = %v, want ErrInvalidGeneratedArtifact", err)
			}
		})
	}
}

func TestProducerResultBindsPublicationSink(t *testing.T) {
	spec := validProducerSpec()
	job := validProducerJob()
	valid := ProducerResult{
		SchemaVersion: ProducerSchemaVersion, JobID: testJobID,
		PublicationIntentSHA256: testDigest, BindingSHA256: testDigest,
		Artifacts: []GeneratedArtifact{validGeneratedArtifact()},
	}
	if err := spec.ValidateResult(job, valid); err != nil {
		t.Fatalf("ValidateResult rejected canonical result: %v", err)
	}

	cases := map[string]func(*ProducerResult){
		"schema":            func(r *ProducerResult) { r.SchemaVersion++ },
		"different job":     func(r *ProducerResult) { r.JobID = "job_other" },
		"different intent":  func(r *ProducerResult) { r.PublicationIntentSHA256 = strings.Repeat("a", 64) },
		"different binding": func(r *ProducerResult) { r.BindingSHA256 = strings.Repeat("a", 64) },
		"artifact job":      func(r *ProducerResult) { r.Artifacts[0].JobID = "job_other" },
		"no artifacts":      func(r *ProducerResult) { r.Artifacts = nil },
		"duplicate":         func(r *ProducerResult) { r.Artifacts = append(r.Artifacts, r.Artifacts[0]) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			result := valid
			result.Artifacts = append([]GeneratedArtifact(nil), valid.Artifacts...)
			mutate(&result)
			if err := spec.ValidateResult(job, result); !errors.Is(err, ErrInvalidGeneratedArtifact) {
				t.Fatalf("ValidateResult error = %v, want ErrInvalidGeneratedArtifact", err)
			}
		})
	}
}

func TestProducerCapabilitiesAndCheckpointRedactFromLogs(t *testing.T) {
	job := validProducerJob()
	artifact := validGeneratedArtifact()
	result := ProducerResult{
		SchemaVersion: ProducerSchemaVersion, JobID: testJobID,
		PublicationIntentSHA256: testDigest, BindingSHA256: testDigest,
		Artifacts: []GeneratedArtifact{artifact},
	}
	for name, value := range map[string]any{
		"file": job.Inputs[0], "checkpoint": *job.Checkpoint, "job": job,
		"artifact": artifact, "result": result,
	} {
		t.Run(name, func(t *testing.T) {
			formatted := fmt.Sprintf("%v %#v", value, value)
			for _, secret := range []string{testReadCapability, testStagingCapability, testCausationToken, "segment-0042"} {
				if strings.Contains(formatted, secret) {
					t.Fatalf("fmt disclosed %q in %q", secret, formatted)
				}
			}
			var output bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&output, nil))
			logger.Info("producer value", "value", value)
			if strings.Contains(output.String(), testReadCapability) || strings.Contains(output.String(), testStagingCapability) {
				t.Fatalf("slog disclosed a capability: %s", output.String())
			}
		})
	}
}

func TestProducerJobJSONWireRoundTrip(t *testing.T) {
	want := validProducerJob()
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"schemaVersion"`, `"jobId"`, `"inputs"`, `"artifactStagingCapability"`, `"publicationIntentSha256"`, `"causationToken"`, `"bindingSha256"`, `"checkpoint"`} {
		if !strings.Contains(string(encoded), field) {
			t.Fatalf("wire JSON %s omits %s", encoded, field)
		}
	}
	if strings.Contains(string(encoded), `"path"`) || strings.Contains(string(encoded), `"url"`) {
		t.Fatalf("wire JSON exposes forbidden locator field: %s", encoded)
	}
	var got ProducerJob
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if err := validProducerSpec().ValidateJob(got); err != nil {
		t.Fatalf("round-tripped job failed validation: %v", err)
	}
}

func TestBundleProducerRequiresNarrowDeclaredPermissions(t *testing.T) {
	spec := validProducerSpec()
	b := validBundle()
	b.Permissions = []PermissionSpec{
		canonicalPermissionSpec(t, "plugin-job"),
		canonicalPermissionSpec(t, "publish-artifact"),
	}
	b.Actions = []ActionSpec{{
		ID: "generate", Label: L("Generate"), Risk: "high",
		RequiredPermissions: []string{"plugin-job", "publish-artifact"}, Producer: &spec,
	}}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle rejected producer action: %v", err)
	}

	missingActionPermission := b
	missingActionPermission.Actions = append([]ActionSpec(nil), b.Actions...)
	missingActionPermission.Actions[0].RequiredPermissions = []string{"plugin-job"}
	wantBundleError(t, missingActionPermission, `requires permission "publish-artifact"`)

	undeclared := b
	undeclared.Permissions = []PermissionSpec{canonicalPermissionSpec(t, "plugin-job")}
	wantBundleError(t, undeclared, `requires undeclared permission "publish-artifact"`)

	// RequiredPermissions duplicates were accepted before CORE-199. Preserve
	// that compatibility for existing and producer actions; the set is
	// idempotent and the two mandatory kinds are still present.
	duplicate := b
	duplicate.Actions = append([]ActionSpec(nil), b.Actions...)
	duplicate.Actions[0].RequiredPermissions = []string{"plugin-job", "publish-artifact", "plugin-job"}
	if err := ValidateBundle(duplicate); err != nil {
		t.Fatalf("ValidateBundle rejected compatible duplicate required permission: %v", err)
	}

	lowRisk := b
	lowRisk.Actions = append([]ActionSpec(nil), b.Actions...)
	lowRisk.Actions[0].Risk = "low"
	wantBundleError(t, lowRisk, `risk must be high`)

	inputCollision := b
	inputCollision.Actions = append([]ActionSpec(nil), b.Actions...)
	inputCollision.Actions[0].InputFields = []ConfigFieldSpec{{Name: "source", Type: "text", Label: L("Source")}}
	wantBundleError(t, inputCollision, `reuses input name "source"`)
}

func FuzzProducerJobValidationNeverLeaksCapability(f *testing.F) {
	f.Add([]byte(testReadCapability))
	f.Add(bytes.Repeat([]byte{'a'}, MaxOpaqueCapabilityBytes+1))
	f.Fuzz(func(t *testing.T, capability []byte) {
		job := validProducerJob()
		job.Inputs[0].Capability = string(capability)
		err := validProducerSpec().ValidateJob(job)
		if err != nil && len(capability) >= 8 && strings.Contains(err.Error(), string(capability)) {
			t.Fatal("validation error disclosed hostile capability")
		}
	})
}

func FuzzGeneratedArtifactValidation(f *testing.F) {
	f.Add([]byte("audio/mp4"), []byte("Apache-2.0"))
	f.Add(bytes.Repeat([]byte{'a'}, MaxProducerMediaTypeBytes+1), []byte("MIT AND OR Apache-2.0"))
	f.Fuzz(func(t *testing.T, mediaType, license []byte) {
		artifact := validGeneratedArtifact()
		artifact.MediaType = string(mediaType)
		artifact.Provenance[0].LicenseExpression = string(license)
		_ = validProducerSpec().ValidateArtifact(artifact)
	})
}
