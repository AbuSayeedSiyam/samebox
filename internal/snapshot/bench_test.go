package snapshot

import (
	"strings"
	"testing"
)

// benchJSON is a realistic-size snapshot serialized as JSON.
var benchJSON = func() string {
	s := &Snapshot{
		SchemaVersion: 1,
		CapturedAt:    "2026-01-01T00:00:00Z",
		Machine:       Machine{OS: "linux", OSVersion: "Debian 13", Arch: "amd64", Kernel: "6.1", Shell: "bash", Hostname: Hash{Algorithm: "sha256", Value: "abc"}},
	}
	for i := 0; i < 19; i++ {
		s.Tools = append(s.Tools, Tool{Name: strings.Repeat("t", 3) + string(rune('a'+i%26)), Version: "1.2.3", Status: "ok"})
	}
	for i := 0; i < 12; i++ {
		s.Env.Path = append(s.Env.Path, "/usr/local/example"+string(rune('a'+i%26))+"/bin")
	}
	s.Project.ConfigDigests = map[string]string{"tsconfig.json": "sha256:aaaa", "Dockerfile": "sha256:bbbb"}
	d, _ := s.Marshal()
	return string(d)
}()

func BenchmarkParse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := Parse(strings.NewReader(benchJSON)); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarshal(b *testing.B) {
	s, _ := Parse(strings.NewReader(benchJSON))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Marshal(); err != nil {
			b.Fatal(err)
		}
	}
}
