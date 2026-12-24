# AGENTS.md — dp1-cli

Repository contract for coding agents working on `dp1-cli`, the Go CLI for [DP-1](https://github.com/display-protocol/dp1) (validate, sign, verify, draft, and publish via `internal/feed`).

## Engineering principles

Follow [Canon's engineering principles](https://github.com/feral-file/canon/blob/main/reference/engineering-principles.md) (the 5-step algorithm: question requirements, delete, simplify, shorten the cycle, automate last) and Canon's Error Correction Culture: PRs have no named approver or merge gate; safety comes from checks, harnesses, and fast correction.

## Canonical docs and boundaries

- [dp1-go](https://github.com/display-protocol/dp1-go) owns DP-1 validation, canonicalization (JCS), payload hashing, signing, and verification. Orchestrate it; never reimplement protocol semantics in `cmd/`.
- `docs/architecture.md`: package layout, dependency direction, and flows. Update when package boundaries change.
- `docs/cli_design.md`: operator contract (commands, flags, env vars, `--json` output via `internal/output`). Keep in sync with user-visible behavior.
- `docs/go_coding_standards.md` and `DEVELOPMENT.md`: Go standards, build, and local tooling.
- `.cursor/rules/`: Cursor-specific rule adapters.

## Verification

- Run `make check` (golangci-lint + race tests).
- Run `make lint` when changing Markdown files.
- Use Conventional Commits (`!` for breaking CLI behavior).

## Review

For non-trivial changes, run a fresh-context review using `prompts/code-review.md` (generated from Canon's `reference/review-contract.md`; never edit it by hand). Findings and verdicts are observability for the named human change owner, never a gate on commit, push, PR creation, merge, or release. This supersedes tool-specific rules that treat a local review verdict as a gate.
