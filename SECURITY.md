# Security Policy

## Supported versions

Only the latest release line receives security fixes.

## Reporting a vulnerability

**Do not open a public issue for security problems.**

Use GitHub's private vulnerability reporting: Security tab → "Report a vulnerability". If that's unavailable to you, email the address listed on the maintainers' GitHub profile.

Please include:
- A description of the issue and its impact
- Steps or a proof of concept
- Affected version (`samebox version`)

You can expect an acknowledgment within 7 days. We will credit reporters in release notes unless you prefer otherwise.

## Scope notes specific to this project

Samebox runs subprocesses (only version probes), parses untrusted JSON (snapshots), and generates HTML (reports). We especially welcome reports about:
- Snapshot parsing panics or resource exhaustion (a hostile snapshot file)
- HTML/JS injection through snapshot fields into the report
- Any path where a secret value could be serialized into a snapshot or report
- Command injection through tool names or arguments

## Non-goals

Samebox intentionally never evaluates project code. Reports that it "doesn't execute my project's build" are working as designed.
