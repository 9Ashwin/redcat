# Maintainers

This is an early-stage project. The current maintainer is the repository owner
(`@9Ashwin` on GitHub), who reviews contributions, releases and security reports.

## Responsibilities

- Triage issues and pull requests; keep `main` green.
- Review changes that touch credential handling, keychain access, host token
  gating, network allowlists, plugin route registration and release workflows.
- Cut release tags and verify published assets/checksums.
- Apply `CODE_OF_CONDUCT.md` and handle private vulnerability reports per
  `SECURITY.md`.

## Becoming a maintainer

Consistent, thoughtful contributions and reviews over time are the main path.
There is no fixed quota; maintainers are added by agreement of existing
maintainers. Before then, contributors can help by triaging issues, improving
docs/i18n/tests, and reviewing pull requests.

## Decision making

Routine changes use lazy consensus on issues/pull requests. Design or protocol
changes (plugin contract, AI provider interface, release/signing) should update
`docs/` first or in the same PR. For security or release-blocking disagreements,
the current maintainer makes the final call.
