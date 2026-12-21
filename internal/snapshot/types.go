// Package snapshot defines the Samebox snapshot schema: a portable,
// versioned JSON fingerprint of a development environment.
//
// The schema is designed so that:
//
//   - Older snapshots remain readable by newer binaries (forward
//     compatibility via unknown-field tolerance and a schema version).
//   - Snapshots never contain secret values, only redacted metadata.
//   - Serialization is deterministic when requested (stable field order,
//     zeroed volatile fields).
package snapshot

// SchemaVersion is the version of the snapshot format. It is incremented on
// every breaking schema change. Readers must accept any version <= current
// and reject only versions from the future (with a helpful error).
const SchemaVersion = 1

// Snapshot is the root object of a samebox snapshot file.
type Snapshot struct {
	SchemaVersion int    `json:"schemaVersion"`
	CapturedAt    string `json:"capturedAt"` // RFC 3339, UTC
	Deterministic bool   `json:"deterministic"`
	Label         string `json:"label,omitempty"`

	Machine Machine `json:"machine"`
	Project Project `json:"project"`

	Tools []Tool `json:"tools"`

	Env EnvSummary `json:"env"`

	Collection Collection `json:"collection"`
}

// Machine describes the host platform: OS, architecture, kernel, and shell.
type Machine struct {
	OS        string `json:"os"`
	OSVersion string `json:"osVersion"`
	Arch      string `json:"arch"`
	Kernel    string `json:"kernel,omitempty"`
	Shell     string `json:"shell,omitempty"`
	Hostname  Hash   `json:"hostname"` // hashed, never raw
}

// Project describes the project found in the working directory.
type Project struct {
	Name          string            `json:"name,omitempty"`
	Root          string            `json:"root,omitempty"` // redacted path
	Manifests     []Manifest        `json:"manifests"`
	Lockfiles     []string          `json:"lockfiles"`
	ConfigDigests map[string]string `json:"configDigests"` // path -> sha256:...
}

// Manifest is a detected package manifest with the toolchain it declares.
type Manifest struct {
	Kind             string            `json:"kind"`                       // "go.mod", "package.json", ...
	Path             string            `json:"path"`                       // path relative to project root
	DeclaredVersions map[string]string `json:"declaredVersions,omitempty"` // e.g. "node": ">=20"
}

// Tool is a detected toolchain or runtime, or an explicit "missing" marker.
type Tool struct {
	Name    string `json:"name"`              // "node", "python", "git", ...
	Version string `json:"version,omitempty"` // parsed semantic-ish version
	Raw     string `json:"raw,omitempty"`     // first line of --version output
	Path    string `json:"path,omitempty"`    // resolved executable path (redacted)
	Status  string `json:"status"`            // "ok" | "missing" | "error" | "timeout"
	Detail  string `json:"detail,omitempty"` // explanation when status != ok
}

// EnvSummary contains safe environment-variable metadata: which sensitive
// variables are set, and how PATH is ordered. Never values.
type EnvSummary struct {
	SensitiveSet []string `json:"sensitiveSet"` // names of variables matching secret patterns
	SelectedVars []EnvVar `json:"selectedVars"` // allowlisted, known-safe variables
	Path         []string `json:"path"`         // PATH entries in order (redacted)
	PathSummary  string   `json:"pathSummary"`  // "N entries, M unique"
	Locale       string   `json:"locale,omitempty"`
	Timezone     string   `json:"timezone,omitempty"`
}

// EnvVar is a name plus a redaction-safe value. Values of sensitive
// variables are never captured; everything else is truncated.
type EnvVar struct {
	Name     string `json:"name"`
	Value    string `json:"value"` // truncated and redacted
	Redacted bool   `json:"redacted"`
}

// Collection records how the snapshot was gathered: how long it took,
// which probes timed out, and any warnings produced. It is evidence for the
// report, not debugging noise.
type Collection struct {
	Duration string    `json:"duration"`
	Warnings []Warning `json:"warnings"`
	Excluded []string  `json:"excluded,omitempty"` // tool names excluded by user
}

// Warning is a non-fatal collection problem, such as a version probe that
// timed out or a manifest that could not be parsed.
type Warning struct {
	Source  string `json:"source"` // collector name
	Message string `json:"message"`
}

// Hash is a hashed identifier (hostname, etc.) so two machines can be told
// apart without revealing the actual hostname.
type Hash struct {
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
}

// Status values for Tool.Status.
const (
	StatusOK      = "ok"
	StatusMissing = "missing"
	StatusError   = "error"
	StatusTimeout = "timeout"
)
