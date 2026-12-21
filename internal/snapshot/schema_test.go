package snapshot

import (
	"strings"
	"testing"
)

// validSnapshot returns a minimal snapshot that passes Validate.
func validSnapshot() *Snapshot {
	return &Snapshot{
		SchemaVersion: SchemaVersion,
		CapturedAt:    "2026-01-01T00:00:00Z",
		Machine: Machine{
			OS:       "linux",
			Arch:     "amd64",
			Hostname: Hash{Algorithm: "sha256", Value: "abc"},
		},
		Tools: []Tool{
			{Name: "git", Version: "2.43.0", Status: StatusOK},
			{Name: "go", Status: StatusMissing},
		},
	}
}

func TestValidateOK(t *testing.T) {
	if err := validSnapshot().Validate(); err != nil {
		t.Fatalf("valid snapshot rejected: %v", err)
	}
}

func TestValidateFailures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Snapshot)
		want   string
	}{
		{"zero schema", func(s *Snapshot) { s.SchemaVersion = 0 }, "schemaVersion"},
		{"future schema", func(s *Snapshot) { s.SchemaVersion = SchemaVersion + 1 }, "future"},
		{"no capturedAt", func(s *Snapshot) { s.CapturedAt = "" }, "capturedAt"},
		{"no os", func(s *Snapshot) { s.Machine.OS = "" }, "machine.os"},
		{"no arch", func(s *Snapshot) { s.Machine.Arch = "" }, "machine.arch"},
		{"no hostname", func(s *Snapshot) { s.Machine.Hostname.Value = "" }, "hostname"},
		{"bad status", func(s *Snapshot) { s.Tools[0].Status = "weird" }, "invalid status"},
		{"ok without version", func(s *Snapshot) { s.Tools[0].Version = ""; s.Tools[0].Raw = "" }, "no version"},
		{"empty tool name", func(s *Snapshot) { s.Tools[0].Name = "" }, "name is empty"},
	}
	for _, c := range cases {
		s := validSnapshot()
		c.mutate(s)
		err := s.Validate()
		if err == nil {
			t.Errorf("%s: expected error, got nil", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not mention %q", c.name, err.Error(), c.want)
		}
	}
}

func TestParseValid(t *testing.T) {
	s := validSnapshot()
	data, err := s.Marshal()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := Parse(strings.NewReader(string(data)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.Machine.OS != "linux" || len(parsed.Tools) != 2 {
		t.Errorf("round-trip lost data: %+v", parsed)
	}
}

func TestParseMalformed(t *testing.T) {
	cases := []struct {
		name, in, wantErr string
	}{
		{"empty", "", "empty snapshot"},
		{"whitespace", "   ", "empty snapshot"},
		{"not json", "this is not json", "invalid JSON"},
		{"array", "[]", "cannot"},
		{"truncated", `{"schemaVersion":1,`, "unexpected EOF"},
		{"trailing garbage", `{"schemaVersion":1} trailing`, "unexpected data"},
		{"missing fields", `{}`, "machine.os"},
		{"future version", `{"schemaVersion":99,"capturedAt":"x","machine":{"os":"a","arch":"b","hostname":{"value":"c"}},"tools":[]}`, "future"},
	}
	for _, c := range cases {
		_, err := Parse(strings.NewReader(c.in))
		if err == nil {
			t.Errorf("%s: expected error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: error %q does not contain %q", c.name, err.Error(), c.wantErr)
		}
	}
}

func TestParseForwardCompatible(t *testing.T) {
	// A snapshot from a NEWER samebox with an extra field must still parse
	// (unknown fields tolerated), as long as the schema version is current.
	in := `{
		"schemaVersion": 1,
		"capturedAt": "2026-01-01T00:00:00Z",
		"machine": {"os": "linux", "arch": "amd64", "hostname": {"algorithm": "sha256", "value": "x"}},
		"tools": [{"name": "git", "version": "2.43.0", "status": "ok"}],
		"someFutureField": {"nested": [1, 2, 3]}
	}`
	if _, err := Parse(strings.NewReader(in)); err != nil {
		t.Errorf("forward-compatible snapshot rejected: %v", err)
	}
}

func TestMarshalDeterministicOrder(t *testing.T) {
	s := validSnapshot()
	a, _ := s.Marshal()
	b, _ := s.Marshal()
	if string(a) != string(b) {
		t.Error("two marshals of the same snapshot differ")
	}
}

func TestParseFileErrors(t *testing.T) {
	restore := WithOpenFunc(func(string) (*osFile, error) { return nil, errFakeOpen })
	defer restore()
	_, err := ParseFile("whatever.json")
	if err == nil || !strings.Contains(err.Error(), "whatever.json") {
		t.Errorf("ParseFile error should mention the path, got %v", err)
	}
}

type fakeErr string

func (e fakeErr) Error() string { return string(e) }

const errFakeOpen = fakeErr("simulated open failure")
