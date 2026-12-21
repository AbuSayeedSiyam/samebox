// Package security implements Samebox's privacy controls: secret-pattern
// detection, path redaction, and environment-variable filtering.
//
// Design rule: when in doubt, redact. A false redaction costs a little
// diagnostic value; a leaked secret costs everything.
package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// MaxEnvValueLen is the longest value ever stored for a non-sensitive
// environment variable. Longer values are truncated.
const MaxEnvValueLen = 120

// sensitiveNamePatterns match environment variable NAMES that conventionally
// hold secrets or tokens. Matched variables are never captured; only their
// names may be recorded.
var sensitiveNamePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(^|_)(PASSWORD|PASSWD|PWD)$`),
	regexp.MustCompile(`(?i)(^|_)SECRET(S)?($|_)`),
	regexp.MustCompile(`(?i)(^|_)(TOKEN|API_?KEY|KEY)$`),
	regexp.MustCompile(`(?i)(^|_)(CREDENTIALS?|CRED)$`),
	regexp.MustCompile(`(?i)(^|_)AUTH($|_)`),
	regexp.MustCompile(`(?i)(^|_)(AWS_ACCESS_KEY_ID|AWS_SECRET_ACCESS_KEY)`),
	regexp.MustCompile(`(?i)(^|_)PRIVATE_KEY`),
	regexp.MustCompile(`(?i)(^|_)(SIGNATURE|SIGNING)`),
	regexp.MustCompile(`(?i)(^|_)(PASSPHRASE)`),
}

// sensitiveValuePatterns detect secret-shaped VALUES even when the variable
// name looks innocent (e.g. GITHUB_PAT, DOPPLER_TOKEN). If a value matches,
// it is treated as sensitive regardless of name.
var sensitiveValuePatterns = []*regexp.Regexp{
	// AWS access key ID: AKIA followed by 16 uppercase alphanumerics.
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	// AWS secret access keys are 40-char base64-ish; too noisy alone, only
	// checked combined with names containing AWS/SECRET.
	// GitHub tokens (classic & fine-grained PATs).
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),
	// GitLab PATs.
	regexp.MustCompile(`glpat-[A-Za-z0-9\-_]{20,}`),
	// Slack tokens.
	regexp.MustCompile(`xox[baprs]-[A-Za-z0-9\-]+`),
	// OpenAI-style keys.
	regexp.MustCompile(`sk-[A-Za-z0-9\-_]{20,}`),
	// Private key blocks.
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	// Bearer-style long hex/base64 runs (40+ chars, no spaces): catches
	// many raw API keys. Applied only to full value, and requires high
	// entropy-ish density; conservative length to avoid false positives
	// on ordinary paths.
	regexp.MustCompile(`^[A-Za-z0-9+/_\-]{40,}$`),
}

// allowlistedVars are environment variables that are known-safe to capture
// with values because they describe the environment rather than identity or
// credentials. Everything else is captured as name-only metadata.
var allowlistedVars = []string{
	"LANG", "LC_ALL", "LC_CTYPE",
	"TZ",
	"TERM",
	"SHELL", // path to shell binary; not a secret
	"COLORTERM",
	"CI", // "true" on CI runners - highly diagnostic
	"GIT_SSH_VARIANT",
	"GO111MODULE", "GOOS", "GOARCH", "GOPROXY", "GOTOOLCHAIN",
	"NODE_OPTIONS",
	"PYTHONUNBUFFERED", "PYTHONDONTWRITEBYTECODE",
	"DOCKER_HOST",
	"MSYSTEM", // Git Bash / MSYS2 environment marker
}

// IsSensitiveName reports whether an environment variable name looks like it
// holds a secret. Used to decide both capture and display.
func IsSensitiveName(name string) bool {
	for _, re := range sensitiveNamePatterns {
		if re.MatchString(name) {
			return true
		}
	}
	return false
}

// IsSensitiveValue reports whether a value looks like a secret even though
// its name may be innocent.
func IsSensitiveValue(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return false
	}
	for _, re := range sensitiveValuePatterns {
		if re.MatchString(v) {
			return true
		}
	}
	return false
}

// IsSensitive combines name and value checks.
func IsSensitive(name, value string) bool {
	// Values are checked in full regardless of truncation.
	if IsSensitiveName(name) {
		return true
	}
	if IsSensitiveValue(value) {
		return true
	}
	return false
}

// IsAllowlisted reports whether a variable is known-safe to capture with its
// value. Sensitive variables are never allowlisted regardless of this list.
func IsAllowlisted(name string) bool {
	if IsSensitiveName(name) {
		return false
	}
	for _, a := range allowlistedVars {
		if a == name {
			return true
		}
	}
	return false
}

// SanitizeEnvValue returns a value safe for storage: empty for sensitive
// values, truncated otherwise. Pure function, deterministic.
func SanitizeEnvValue(name, value string) (string, bool) {
	if IsSensitive(name, value) {
		return "", true
	}
	if len(value) > MaxEnvValueLen {
		return value[:MaxEnvValueLen] + "…", false
	}
	return value, false
}

// homeDir is a seam for tests.
var homeDir = os.UserHomeDir

// RedactPath rewrites a path so the user's home directory never appears in
// snapshots. The result still lets readers tell "same location" apart from
// "different location" because the replacement is deterministic: the
// username is replaced with a short stable hash. Standard system prefixes
// (/usr, /opt, /bin, ...) pass through unchanged.
func RedactPath(p string) string {
	if p == "" {
		return p
	}
	home, err := homeDir()
	if err != nil || home == "" {
		// No home dir: fall back to a generic per-user prefix swap that
		// still avoids embedding the literal username.
		return redactUserSegment(p)
	}
	home = toSlash(home)
	p2 := toSlash(p)
	if p2 == home {
		return "~"
	}
	if strings.HasPrefix(p2, home+"/") {
		return "~/" + p2[len(home)+1:]
	}
	return redactUserSegment(p2)
}

// toSlash normalizes both forward and back slashes. filepath.ToSlash only
// converts the separator that is foreign to the current OS, but snapshots
// must redact consistently regardless of which OS performs the comparison.
func toSlash(p string) string {
	return strings.ReplaceAll(p, "\\", "/")
}

// redactUserSegment masks the username in /home/<user>/... and
// /Users/<user>/... on the leading segment only.
func redactUserSegment(p string) string {
	for _, prefix := range []string{"/home/", "/Users/"} {
		if strings.HasPrefix(p, prefix) {
			rest := p[len(prefix):]
			slash := strings.Index(rest, "/")
			if slash <= 0 {
				return p // /home/ or /home/<user> with nothing after: leave as-is
			}
			user := rest[:slash]
			return prefix + maskUser(user) + rest[slash:]
		}
	}
	return p
}

// maskUser hashes the username so two snapshots from the same user still
// compare equal while the raw name never appears.
func maskUser(user string) string {
	h := sha256.Sum256([]byte("user:" + user))
	return "user_" + hex.EncodeToString(h[:4])
}

// HashHostname returns a stable, non-reversible representation of a hostname
// (algorithm, value). Pairwise comparison still works because equal hostnames
// hash equally.
func HashHostname(host string) (alg string, value string) {
	if host == "" {
		return "sha256", strings.Repeat("0", 64)
	}
	h := sha256.Sum256([]byte("hostname:" + host))
	return "sha256", hex.EncodeToString(h[:])
}

// RedactEnvMap processes os.Environ()-style "NAME=VALUE" entries and returns
// per-entry capture decisions:
//
//	allowlisted, non-sensitive     -> value (possibly truncated)
//	sensitive name or value        -> name only, marked redacted
//	anything else                  -> not captured at all
//
// Duplicate names follow the environment's own rule: the last entry wins.
// It returns three groups: safe name/value pairs, sensitive names (no
// values), and a count of everything skipped. Pure and deterministic.
func RedactEnvMap(entries []string) (safe map[string]string, sensitiveNames []string, skipped int) {
	safe = make(map[string]string)
	sensitive := make(map[string]bool)
	for _, e := range entries {
		i := strings.Index(e, "=")
		if i <= 0 {
			skipped++
			continue
		}
		name, value := e[:i], e[i+1:]
		switch {
		case IsSensitive(name, value):
			sensitive[name] = true
			delete(safe, name) // a later sensitive entry overrides an earlier safe one
		case IsAllowlisted(name):
			v, _ := SanitizeEnvValue(name, value)
			safe[name] = v
			delete(sensitive, name) // and vice versa
		default:
			skipped++
		}
	}
	for name := range sensitive {
		sensitiveNames = append(sensitiveNames, name)
	}
	sort.Strings(sensitiveNames)
	return safe, sensitiveNames, skipped
}

// Summary returns a human-readable line about redaction, suitable for a
// report footer: what was redacted and why.
func Summary(safeCount, sensitiveCount, skipped int) string {
	return fmt.Sprintf("%d env vars captured with values, %d sensitive vars recorded as names only, %d others not collected",
		safeCount, sensitiveCount, skipped)
}
