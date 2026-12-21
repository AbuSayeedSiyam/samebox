package snapshot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ValidationError reports a malformed snapshot with field-level detail.
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid snapshot: %s", strings.Join(e.Errors, "; "))
}

// Validate checks structural invariants that don't depend on parsing JSON:
// schema version, required fields, and status enum values. It's used both
// after parsing and on programmatically constructed snapshots (tests, demo).
func (s *Snapshot) Validate() error {
	var errs []string

	if s.SchemaVersion <= 0 {
		errs = append(errs, "schemaVersion missing or zero")
	}
	if s.SchemaVersion > SchemaVersion {
		errs = append(errs, fmt.Sprintf("schemaVersion %d is from the future (this binary understands up to %d); upgrade samebox to read this snapshot", s.SchemaVersion, SchemaVersion))
	}
	if s.CapturedAt == "" && !s.Deterministic {
		errs = append(errs, "capturedAt is empty")
	}
	if s.Machine.OS == "" {
		errs = append(errs, "machine.os is empty")
	}
	if s.Machine.Arch == "" {
		errs = append(errs, "machine.arch is empty")
	}
	if s.Machine.Hostname.Value == "" {
		errs = append(errs, "machine.hostname.value is empty")
	}

	names := make(map[string]int, len(s.Tools))
	for i, t := range s.Tools {
		if t.Name == "" {
			errs = append(errs, fmt.Sprintf("tools[%d].name is empty", i))
			continue
		}
		if names[t.Name] > 0 {
			errs = append(errs, fmt.Sprintf("tools[%d]: duplicate tool %q", i, t.Name))
		}
		names[t.Name]++
		switch t.Status {
		case StatusOK, StatusMissing, StatusError, StatusTimeout:
		default:
			errs = append(errs, fmt.Sprintf("tools[%d] (%s): invalid status %q", i, t.Name, t.Status))
		}
		if t.Status == StatusOK && t.Version == "" && t.Raw == "" {
			errs = append(errs, fmt.Sprintf("tools[%d] (%s): status ok but no version or raw output", i, t.Name))
		}
	}

	return wrap(errs)
}

func wrap(errs []string) error {
	if len(errs) == 0 {
		return nil
	}
	return &ValidationError{Errors: errs}
}

// Parse reads a snapshot from JSON, rejecting empty input and future schema
// versions with actionable errors. Unknown fields are tolerated so that
// newer snapshots remain readable (forward compatibility).
func Parse(r io.Reader) (*Snapshot, error) {
	var s Snapshot
	dec := json.NewDecoder(r)
	if err := dec.Decode(&s); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("empty snapshot file")
		}
		var se *json.SyntaxError
		if errors.As(err, &se) {
			return nil, fmt.Errorf("invalid JSON at byte %d: %w", se.Offset, err)
		}
		return nil, fmt.Errorf("parsing snapshot: %w", err)
	}
	// Reject trailing garbage after the top-level object.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after snapshot JSON object")
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

// ParseFile reads and validates a snapshot from a file path.
func ParseFile(path string) (*Snapshot, error) {
	f, err := osOpen(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()
	return Parse(f)
}

// Marshal renders the snapshot as indented JSON. Field order follows the
// struct definition, which makes output stable across runs of the same
// binary.
func (s *Snapshot) Marshal() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	// HTML-escape off: snapshots are files, not embedded in HTML <script>.
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
