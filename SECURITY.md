# Security Policy

## Supported versions

| Version | Supported |
| --- | --- |
| `main` (0.2 preview) | ✅ security fixes |
| `v0.1.0` | ✅ critical fixes until the next tagged release |
| older tags / forks | ❌ |

## Reporting a vulnerability

**Do not open a public issue for security problems.** Use GitHub's private
vulnerability reporting: open the repository's **Security → Report a
vulnerability** form (GitHub private advisory). Include affected commit/tag,
impact, reproduction steps and any suggested fix. You should get an initial
response within 3 business days; we will coordinate a fix and disclosure date
with you.

## Scope notes

- redcat's host binds to loopback and gates `/api/*` with a per-launch token;
  bypassing that gate, SSRF through media/catalog fetches, path traversal in
  plugin storage, or leaking credentials are in scope.
- Model API keys are stored in the OS keychain (`go-keyring`) and must never be
  returned by `/api/ai/providers`, written to `ai-providers.json`, or logged.
  CLI providers (`claude`, `codex`, `opencode`, `agy`) use their own logins;
  redcat only invokes them and reads their final text output.
- Third-party model API providers receive the prompt/README excerpt you submit
  by design. Only enable providers and custom endpoints you trust; custom
  headers can override auth headers and are stored in the host config file
  with `0600` permissions.
- `agy` runs through `agy acp` with a client that advertises no filesystem or
  terminal capabilities and cancels permission requests; it is not started
  with `--dangerously-skip-permissions`.
- The Windows installers are built in CI; macOS builds may be ad-hoc signed in
  local/dev builds. Report signing/notarization issues separately from app
  vulnerabilities.

Please allow time for a fix before public disclosure. Non-security bugs go
through [issues](https://github.com/9Ashwin/redcat/issues); see [SUPPORT.md](SUPPORT.md).
