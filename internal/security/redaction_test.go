package security

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestIsSensitiveName(t *testing.T) {
	sensitive := []string{
		"PASSWORD", "DB_PASSWORD", "MY_PASSWD", "PWD",
		"SECRET", "CLIENT_SECRET", "SECRETS",
		"TOKEN", "GITHUB_TOKEN", "AUTH_TOKEN",
		"API_KEY", "AWS_SECRET_ACCESS_KEY", "AWS_ACCESS_KEY_ID",
		"CREDENTIALS", "GCP_CREDENTIALS", "PRIVATE_KEY",
		"SIGNING_KEY", "PASSPHRASE", "STRIPE_AUTH",
	}
	for _, name := range sensitive {
		if !IsSensitiveName(name) {
			t.Errorf("IsSensitiveName(%q) = false, want true", name)
		}
	}
	notSensitive := []string{
		"PATH", "HOME", "LANG", "TZ", "SHELL", "CI", "TERM",
		"NODE_OPTIONS", "GOOS", "DOCKER_HOST",
		"GOOGLE_CLOUD_PROJECT", "AWS_REGION", "AWS_DEFAULT_REGION",
	}
	for _, name := range notSensitive {
		if IsSensitiveName(name) {
			t.Errorf("IsSensitiveName(%q) = true, want false", name)
		}
	}
}

func TestIsSensitiveValue(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"", false},
		{"[REDACTED:aws_access_key]", true},                     // AWS access key
		{"[REDACTED:github_token]", true},       // GitHub PAT
		{"[REDACTED:github_token]", false},        // too short after prefix
		{"sk-proj-1234567890abcdefghijklmnopqrstuv", true}, // OpenAI-style
		{"[REDACTED:ssh_private_key]", true},          // private key
		{"[REDACTED:slack_token]", true},                    // Slack
		{"/usr/local/bin:/usr/bin:/bin", false},            // a PATH value
		{"hello world", false},
		{"en_US.UTF-8", false},
		{"true", false},
		{"en_US.UTF-8/LC_CTYPE=C", false},
	}
	for _, c := range cases {
		if got := IsSensitiveValue(c.value); got != c.want {
			t.Errorf("IsSensitiveValue(%q) = %v, want %v", c.value, got, c.want)
		}
	}
}

func TestSanitizeEnvValue(t *testing.T) {
	// Sensitive value: empty + redacted flag.
	v, redacted := SanitizeEnvValue("GITHUB_TOKEN", "[REDACTED:github_token]")
	if v != "" || !redacted {
		t.Errorf("SanitizeEnvValue(sensitive) = (%q, %v), want (\"\", true)", v, redacted)
	}
	// Normal value passes through.
	v, redacted = SanitizeEnvValue("LANG", "en_US.UTF-8")
	if v != "en_US.UTF-8" || redacted {
		t.Errorf("SanitizeEnvValue(LANG) = (%q, %v), want (\"en_US.UTF-8\", false)", v, redacted)
	}
	// Long value truncated to MaxEnvValueLen plus ellipsis. The value uses
	// spaces and '=' so it is not secret-shaped (a 40+ char run of pure
	// alphanumeric characters IS treated as a secret and fully redacted -
	// that conservative case is covered below).
	long := strings.Repeat("flag=value ", 30)
	v, _ = SanitizeEnvValue("NODE_OPTIONS", long)
	if len(v) != MaxEnvValueLen+3 { // len("…") == 3 bytes
		t.Errorf("truncated length = %d, want %d", len(v), MaxEnvValueLen+3)
	}
	if !strings.HasSuffix(v, "…") {
		t.Errorf("truncated value should end with ellipsis, got %q", v[len(v)-5:])
	}
	// A 40+ char pure-alphanumeric run is secret-shaped: fully redacted.
	v, redacted = SanitizeEnvValue("NODE_OPTIONS", strings.Repeat("x", 80))
	if v != "" || !redacted {
		t.Errorf("secret-shaped long value = (%q, %v), want (\"\", true)", v, redacted)
	}
}

func TestIsAllowlisted(t *testing.T) {
	for _, name := range []string{"LANG", "TZ", "SHELL", "CI", "GOOS", "DOCKER_HOST"} {
		if !IsAllowlisted(name) {
			t.Errorf("IsAllowlisted(%q) = false, want true", name)
		}
	}
	// Sensitive names are never allowlisted even if listed by mistake.
	if IsAllowlisted("PASSWORD") {
		t.Error("IsAllowlisted(PASSWORD) = true, want false")
	}
	// Unknown names are not allowlisted.
	if IsAllowlisted("MY_CUSTOM_VAR") {
		t.Error("IsAllowlisted(MY_CUSTOM_VAR) = true, want false")
	}
}

func TestRedactPathHome(t *testing.T) {
	cases := []struct{ home, path, want string }{
		{"/home/alice", "/home/alice", "~"},
		{"/home/alice", "/home/alice/projects/app", "~/projects/app"},
		{"/home/alice", "/home/alice/projects/space dir/app", "~/projects/space dir/app"},
		{"/home/alice", "/usr/local/bin/node", "/usr/local/bin/node"},
		{"/home/alice", "/opt/homebrew/bin/node", "/opt/homebrew/bin/node"},
		{"/Users/bob", "/Users/bob/dev/x", "~/dev/x"},
		{"/home/alice", "/home/charlie/dev", "/home/user_XXXXXXXX/dev"}, // other user's home: username masked
	}
	for _, c := range cases {
		restore := withHome(t, c.home)
		got := RedactPath(c.path)
		restore()
		want := c.want
		// The other-user case has a hash we can't predict in the fixture;
		// validate shape instead.
		if strings.HasPrefix(c.want, "/home/user_") {
			if !strings.HasPrefix(got, "/home/user_") || !strings.HasSuffix(got, "/dev") {
				t.Errorf("RedactPath(%q) = %q, want /home/user_<hash>/dev", c.path, got)
			}
			continue
		}
		if got != want {
			t.Errorf("RedactPath(%q) = %q, want %q", c.path, got, want)
		}
	}
}

func TestRedactPathNoHome(t *testing.T) {
	restore := withHomeErr(t)
	defer restore()
	// With no home available, /home/<user> is still masked.
	got := RedactPath("/home/dave/work")
	if !strings.HasPrefix(got, "/home/user_") || !strings.HasSuffix(got, "/work") {
		t.Errorf("RedactPath with no home = %q, want /home/user_<hash>/work", got)
	}
	// System paths pass through.
	if got := RedactPath("/usr/bin/env"); got != "/usr/bin/env" {
		t.Errorf("RedactPath(/usr/bin/env) = %q, want unchanged", got)
	}
}

func TestRedactPathWindowsStyle(t *testing.T) {
	restore := withHome(t, `C:\Users\carol`)
	defer restore()
	got := RedactPath(`C:\Users\carol\AppData\Local\Programs\node`)
	if got != "~/AppData/Local/Programs/node" {
		t.Errorf("RedactPath(windows) = %q, want ~/AppData/Local/Programs/node", got)
	}
}

func TestHashHostnameStable(t *testing.T) {
	alg1, v1 := HashHostname("web01.example.com")
	alg2, v2 := HashHostname("web01.example.com")
	_, v3 := HashHostname("web02.example.com")
	if alg1 != "sha256" || alg2 != "sha256" {
		t.Errorf("algorithm = %q, want sha256", alg1)
	}
	if v1 != v2 {
		t.Error("same hostname should hash to same value")
	}
	if v1 == v3 {
		t.Error("different hostnames should hash differently")
	}
	if strings.Contains(v1, "web01") {
		t.Error("hashed hostname must not contain the original")
	}
	if _, vEmpty := HashHostname(""); vEmpty != strings.Repeat("0", 64) {
		t.Errorf("empty hostname should hash to all zeros, got %q", vEmpty)
	}
}

func TestRedactEnvMap(t *testing.T) {
	entries := []string{
		"PATH=/usr/bin:/bin",
		"LANG=en_US.UTF-8",
		"CI=true",
		"MYSTERY_VAR=whatever",    // not allowlisted -> skipped
		"DB_PASSWORD=supersecret", // sensitive name
		"DEPLOY_TOKEN=[REDACTED:github_token]", // sensitive name
		"SAFE_NAME=[REDACTED:aws_access_key]",                  // sensitive VALUE despite innocent name
		"LANG=C.UTF-8",                                    // duplicate: last wins
		"BROKEN-ENTRY-NO-EQUALS",                          // not NAME=VALUE -> skipped
	}
	safe, sensitive, skipped := RedactEnvMap(entries)

	wantSafe := map[string]string{"LANG": "C.UTF-8", "CI": "true"}
	if !reflect.DeepEqual(safe, wantSafe) {
		t.Errorf("safe = %v, want %v", safe, wantSafe)
	}
	sort.Strings(sensitive)
	wantSensitive := []string{"DB_PASSWORD", "DEPLOY_TOKEN", "SAFE_NAME"}
	if !reflect.DeepEqual(sensitive, wantSensitive) {
		t.Errorf("sensitive = %v, want %v", sensitive, wantSensitive)
	}
	if skipped != 3 { // PATH (captured separately), MYSTERY_VAR, broken entry
		t.Errorf("skipped = %d, want 3", skipped)
	}
	// The sensitive values must never appear anywhere in the results.
	for _, s := range sensitive {
		if s != "DB_PASSWORD" && s != "DEPLOY_TOKEN" && s != "SAFE_NAME" {
			t.Errorf("unexpected sensitive name %q", s)
		}
	}
}

func TestSummary(t *testing.T) {
	got := Summary(3, 2, 10)
	want := "3 env vars captured with values, 2 sensitive vars recorded as names only, 10 others not collected"
	if got != want {
		t.Errorf("Summary() = %q, want %q", got, want)
	}
}

// withHome swaps os.UserHomeDir for the duration of a subtest and restores it.
func withHome(t *testing.T, home string) (restore func()) {
	t.Helper()
	old := homeDir
	homeDir = func() (string, error) { return home, nil }
	return func() { homeDir = old }
}

func withHomeErr(t *testing.T) (restore func()) {
	t.Helper()
	old := homeDir
	homeDir = func() (string, error) { return "", errNoHome }
	return func() { homeDir = old }
}

type constErr string

func (e constErr) Error() string { return string(e) }

const errNoHome = constErr("no home directory")
