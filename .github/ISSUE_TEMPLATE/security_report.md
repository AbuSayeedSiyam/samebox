---
name: Security report guidance
about: IMPORTANT — security reports should NOT use public issues
title: ""
labels: ""
assignees: ""
---

**Do not describe a security vulnerability in a public issue.**

Instead, use GitHub's private vulnerability reporting:
1. Go to the **Security** tab of this repository
2. Click **Report a vulnerability**

Include: a description of the impact, steps or PoC, and your samebox version. You'll get a response within 7 days. See [SECURITY.md](../blob/main/SECURITY.md) for the full policy and the scope notes (we especially care about snapshot-parsing panics, HTML injection into reports, and any path a secret value could be serialized).

This template exists only to redirect you — close this issue after reading. Thank you for responsible disclosure!
