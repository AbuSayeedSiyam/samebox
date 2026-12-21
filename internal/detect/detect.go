// Package detect probes the local machine for toolchain and runtime
// versions using bounded subprocess execution.
//
// Safety rules:
//
//   - Only version/print style flags are ever passed (--version, -v,
//     --num, -version, version). No project script is ever executed.
//   - Every probe has a hard timeout; a hung tool becomes a "timeout"
//     status, never a hang of samebox itself.
//   - A missing executable is a "missing" status, never an error.
//   - Probe output is truncated to a small bound so a misbehaving tool
//     cannot produce a giant snapshot.
package detect

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
	"unicode"
)

// ProbeTimeout is the per-command deadline.
const ProbeTimeout = 3 * time.Second

// MaxOutputLen bounds how much stdout we keep from any probe.
const MaxOutputLen = 2000

// ErrTimeout is returned when a probe exceeds ProbeTimeout.
var ErrTimeout = errors.New("command timed out")

// ErrMissing is returned when the executable cannot be found.
var ErrMissing = errors.New("executable not found")

// ErrEmpty is returned when the command ran but printed nothing useful.
var ErrEmpty = errors.New("no output")

// Runner executes commands. It is an interface so tests can provide fake
// runners without touching the real system.
type Runner interface {
	// Run executes name with args and returns trimmed stdout.
	// Implementations must enforce a timeout and return ErrMissing when
	// the executable does not exist.
	Run(name string, args ...string) (string, error)
}

// ExecRunner is the production Runner: real subprocesses, bounded.
type ExecRunner struct {
	// Timeout overrides ProbeTimeout when non-zero.
	Timeout time.Duration
	// Env is the environment for the child (typically os.Environ()).
	Env []string
	// LookPath is the executable resolver; defaults to exec.LookPath.
	LookPath func(string) (string, error)
	// Dir is the working directory for the child; empty means current.
	Dir string
}

func (r *ExecRunner) timeout() time.Duration {
	if r.Timeout > 0 {
		return r.Timeout
	}
	return ProbeTimeout
}

func (r *ExecRunner) lookPath() func(string) (string, error) {
	if r.LookPath != nil {
		return r.LookPath
	}
	return exec.LookPath
}

// Run implements Runner. Output is trimmed and truncated to MaxOutputLen.
// Some tools print their version to stderr (java -version is the classic
// case), so stderr is captured as a fallback when stdout is empty and the
// command "failed" only in the exit-code sense.
func (r *ExecRunner) Run(name string, args ...string) (string, error) {
	if _, err := r.lookPath()(name); err != nil {
		return "", ErrMissing
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout())
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	if len(r.Env) > 0 {
		cmd.Env = r.Env
	}
	if r.Dir != "" {
		cmd.Dir = r.Dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", ErrTimeout
	}
	out := strings.TrimSpace(stdout.String())
	if out == "" {
		// java -version & friends write to stderr and may exit non-zero.
		out = strings.TrimSpace(stderr.String())
	}
	if err != nil && out == "" {
		return "", err
	}
	if len(out) > MaxOutputLen {
		out = out[:MaxOutputLen]
	}
	if out == "" {
		return "", ErrEmpty
	}
	return out, nil
}

// Resolve reports the absolute path of an executable, or ErrMissing.
func (r *ExecRunner) Resolve(name string) (string, error) {
	p, err := r.lookPath()(name)
	if err != nil {
		return "", ErrMissing
	}
	return p, nil
}

// ParseVersion extracts a semantic-ish version from tool output.
//
// Tool version banners are wildly inconsistent:
//
//	node  -> "v22.11.0"
//	python -> "Python 3.11.2"
//	go    -> "go version go1.24.0 linux/amd64"
//	java  -> 'openjdk version "21.0.2" 2024-01-16'
//	rustc -> "rustc 1.77.2 (a2c076c8f 2024-04-09)"
//	php   -> "PHP 8.3.4 (cli)"
//
// The strategy: find the first token that starts with a digit (optionally
// prefixed by 'v') and contains at least one dot, and keep its leading
// numeric part. If none matches, return the first non-empty line as raw.
func ParseVersion(output string) (version string, found bool) {
	// java style: version "21.0.2"
	if v, ok := parseQuotedVersion(output); ok {
		return v, true
	}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for _, tok := range strings.Fields(line) {
			if v, ok := parseNumericToken(tok); ok {
				return v, true
			}
		}
	}
	// Fall back: entire first line is the "version" (e.g. git describe output).
	lines := strings.Split(output, "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
		return strings.TrimSpace(lines[0]), true
	}
	return "", false
}

func parseQuotedVersion(s string) (string, bool) {
	const marker = `version "`
	i := strings.Index(s, marker)
	if i < 0 {
		return "", false
	}
	rest := s[i+len(marker):]
	j := strings.Index(rest, `"`)
	if j <= 0 {
		return "", false
	}
	return rest[:j], true
}

// parseNumericToken accepts tokens like "1.2.3", "v1.2.3", "3.11.2," (with
// trailing punctuation), "go1.24.0", "12.2.0-14" (distro patch suffix) and
// "2024-04-09" (date-shaped) and returns the numeric part.
//
// A token is version-like when it has at least one digit-dot group (e.g.
// "22.11.0") or at least two dash-separated digit groups (e.g. "2024-04-09").
// Plain integers ("12345") and identifiers ("x86_64") are rejected.
func parseNumericToken(tok string) (string, bool) {
	tok = strings.Trim(tok, ",;()[]")
	if tok == "" {
		return "", false
	}
	// Strip a leading letter prefix such as "v" or "go" or "Python".
	start := 0
	for start < len(tok) && tok[start] != '.' && tok[start] != '-' && !isDigit(tok[start]) {
		start++
	}
	rest := tok[start:]
	if rest == "" || !isDigit(rest[0]) {
		return "", false
	}
	end := 0
	dots := 0
	dashGroups := 1
	for end < len(rest) {
		c := rest[end]
		switch {
		case isDigit(c):
			end++
		case c == '.':
			// A dot must sit between digits: "1..2" and "1.2." stop here.
			if end+1 >= len(rest) || !isDigit(rest[end+1]) {
				goto done
			}
			dots++
			end++
		case c == '-':
			// A dash continues the token only when a digit follows
			// ("12.2.0-14", "2024-04-09"), not when a letter does
			// ("x86_64-unknown").
			if end+1 < len(rest) && isDigit(rest[end+1]) {
				dashGroups++
				end++
			} else {
				goto done
			}
		default:
			goto done
		}
	}
done:
	rest = rest[:end]
	if !isDigit(rest[len(rest)-1]) {
		return "", false
	}
	if dots == 0 && dashGroups < 2 {
		return "", false
	}
	return rest, true
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// FirstLine returns the first non-empty line of output, truncated.
func FirstLine(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			if len(line) > 200 {
				line = line[:200]
			}
			return line
		}
	}
	return ""
}

// IsGraphic reports whether s is printable (used to sanity-check probe
// output before storing it in a snapshot).
func IsGraphic(s string) bool {
	for _, r := range s {
		if !unicode.IsPrint(r) && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}
