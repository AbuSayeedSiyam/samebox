package snapshot

import (
	"reflect"
	"testing"
)

func baseSnapshot() *Snapshot {
	return &Snapshot{
		SchemaVersion: 1,
		CapturedAt:    "2026-01-01T00:00:00Z",
		Machine: Machine{
			OS: "linux", Arch: "amd64", Kernel: "6.1.0", Shell: "bash",
			Hostname: Hash{Algorithm: "sha256", Value: "h"},
		},
		Project: Project{Name: "app", Root: "~/app", Manifests: []Manifest{}, Lockfiles: []string{}},
		Tools: []Tool{
			{Name: "git", Status: StatusOK, Version: "2.43.0"},
		},
		Env:  EnvSummary{},
	}
}

func TestValidateOK(t *testing.T) {
	if err := baseSnapshot().Validate(); err != nil {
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
		{"no os", func(s *Snapshot) { s.Machine.OS = "" }, "machine.os"},
		{"no arch", func(s *Snapshot) { s.Machine.Arch = "" }, "machine.arch"},
		{"bad status", func(s *Snapshot) { s.Tools[0].Status = "weird" }, "invalid status"},
		{"ok without version", func(s *Snapshot) { s.Tools[0].Version = ""; s.Tools[0].Raw = "" }, "no version"},
		{"empty tool name", func(s *Snapshot) { s.Tools[0].Name = "" }, "name is empty"},
	}
	for _, c := range cases {
		s := baseSnapshot()
		c.mutate(s)
		err := s.Validate()
		if err == nil {
			t.Errorf("%s: expected error", c.name)
			continue
		}
		if !contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not mention %q", c.name, err.Error(), c.want)
		}
	}
}

func TestParseValid(t *testing.T) {
	s := baseSnapshot()
	data, err := s.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(stringReader(string(data)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.Machine.OS != "linux" || len(parsed.Tools) != 1 || parsed.Tools[0].Name != "git" {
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
		{"truncated", `{"schemaVersion":1,`, "unexpected"},
		{"trailing garbage", `{"schemaVersion":1} trailing`, "unexpected data"},
		{"missing fields", `{}`, "machine.os"},
		{"future version", `{"schemaVersion":99,"capturedAt":"x","machine":{"os":"a","arch":"b","hostname":{"value":"c"}},"tools":[]}`, "future"},
	}
	for _, c := range cases {
		_, err := Parse(stringReader(c.in))
		if err == nil {
			t.Errorf("%s: expected error", c.name)
			continue
		}
		if !contains(err.Error(), c.wantErr) {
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
	if _, err := Parse(stringReader(in)); err != nil {
		t.Errorf("forward-compatible snapshot rejected: %v", err)
	}
}

func TestMarshalDeterministicOrder(t *testing.T) {
	s := baseSnapshot()
	a, _ := s.Marshal()
	b, _ := s.Marshal()
	if string(a) != string(b) {
		t.Error("two marshals of the same snapshot differ")
	}
}

func TestDuplicateTools(t *testing.T) {
	s := baseSnapshot()
	s.Tools = append(s.Tools, Tool{Name: "git", Status: StatusOK, Version: "2.43.0"})
	err := s.Validate()
	if err == nil || !contains(err.Error(), "duplicate") {
		t.Errorf("duplicate tools should fail validation, got: %v", err)
	}
}

func TestFindRuntimeAndTools(t *testing.T) {
	s := baseSnapshot()
	if got := s.findTool("git"); got == nil || got.Version != "2.43.0" {
		t.Errorf("findTool(git) = %+v", got)
	}
	if got := s.findTool("nope"); got != nil {
		t.Errorf("findTool(nope) = %+v, want nil", got)
	}
}

func TestToolCounts(t *testing.T) {
	s := baseSnapshot()
	s.Tools = append(s.Tools,
		Tool{Name: "go", Status: StatusMissing},
		Tool{Name: "java", Status: StatusTimeout},
	)
	ok, missing := s.ToolCounts()
	if ok != 1 || missing != 1 {
		t.Errorf("ToolCounts() = %d ok, %d missing; want 1, 1", ok, missing)
	}
}

func TestFindRuntimeField(t *testing.T) {
	s := baseSnapshot()
	s.Tools = append(s.Tools, Tool{Name: "go", Status: StatusOK, Version: "1.24.0"})
	got := s.FindRuntime("go")
	if got == nil || got.Version != "1.24.0" {
		t.Errorf("FindRuntime(go) = %+v", got)
	}
	if reflect.DeepEqual(s.FindRuntime("nope"), Tool{}) == false {
		// FindRuntime returns zero Tool{} when absent; verify that contract.
		if s.FindRuntime("nope").Name != "" {
			t.Error("FindRuntime for absent tool should be zero value")
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func stringReader(s string) *strings.Reader { return strings.NewReader(s) }
