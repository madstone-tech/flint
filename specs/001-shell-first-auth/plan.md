# Implementation Plan: Shell-first authentication and focused documentation

**Branch**: `001-shell-first-auth` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-shell-first-auth/spec.md`

## Summary

Make `flint` the friendly current-shell authentication command while preserving scriptable output modes. Add an explicit `auth` subcommand that shares the existing token workflow. Introduce an `FLINT_SHELL=1` handshake between the generated shell wrapper and the binary. The wrapper captures successful authentication shell code and evaluates it in the current shell. Direct binary use retains export-line output and never claims to have changed the shell.

Add `--print`, retain raw, JSON, and exec modes, and remove the old helper functions without compatibility aliases. Update the README with a VHS picker recording, a complete Converse example, and links to the documentation site for removed reference material.

## Technical Context

**Language/Version**: Go 1.24.0

**Primary Dependencies**: Cobra v1.10.2, AWS SDK for Go v2, Bubble Tea v1.3.5, Bubbles v0.21.0, Lip Gloss v1.1.0, go-isatty v0.0.20, `github.com/creack/pty` v1.1.24 (Unix-only test dependency)

**Storage**: AWS shared config and credentials files for profile discovery; no application storage

**Testing**: Go table-driven tests, Cobra integration tests with a fake resolver, Bubble Tea `teatest`, shell subprocess tests, Unix PTY integration with a real binary, `go test -race ./...`

**Target Platform**: Linux, macOS, and Windows for the binary; Bash and Zsh for shell integration; GitHub Actions matrix

**Project Type**: Single-project CLI

**Performance Goals**: No additional AWS calls, no startup token mint, and no new runtime dependency. Shell integration must not perform work at shell startup.

**Constraints**: Secrets only on documented output channels; shell wrapper eval only after success; parent shell changes only through the wrapper; preserve exit codes; retain `internal/awsconf` and `internal/token` isolation

**Scale/Scope**: One CLI binary, seven internal packages, two shells, one README, one patch-ready docs-site update, one VHS tape and GIF

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Pre-research | Post-design |
|---|---|---|
| Shell-Aware User Experience | PASS: explicit wrapper and direct-use behavior | PASS: `FLINT_SHELL=1` handshake, wrapper-side terminal check, routing, and success-only eval |
| Secret Safety | PASS: synthetic fixtures and no secrets in logs | PASS: token only on stdout or child environment; no token echo in the wrapper; synthetic docs assets |
| Local Token Derivation and Isolation | PASS: no changes to AWS or signing packages | PASS: `runToken` and `token.Generate` stay in their existing boundaries |
| Stable Command Contracts | PASS: spec records a clean pre-release interface change | PASS: output modes and exit statuses are explicit in `contracts/cli.md` |
| Small, Verified Changes | PASS: reuse existing package seams | PASS: focused Go tests plus shell tests; one Unix-only PTY test dependency |

No violations. Complexity Tracking is empty.

## Project Structure

### Documentation (this feature)

```text
specs/001-shell-first-auth/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── cli.md
├── checklists/
│   └── requirements.md
├── tasks.md
└── docs-site-update.md      # Created during implementation
```

### Source Code (repository root)

```text
cmd/flint/
└── main.go

internal/
├── cli/
│   ├── root.go                  # Root command and auth subcommand wiring
│   ├── token.go                 # Cobra-free token workflow, output modes, exec
│   ├── token_cobra.go           # Token flags, picker wiring, auth command binding
│   ├── shellenv.go              # Shell wrapper, routing, and handshake
│   ├── errors.go                # Stable exit codes
│   ├── verify*.go               # Unchanged token verification
│   ├── profiles.go              # Unchanged profile listing
│   ├── integration_test.go      # Full command tree tests
│   ├── token_test.go            # Token output and argument tests
│   ├── shell_test.go            # Shell protocol and routing tests
│   ├── shell_pty_unix_test.go   # Unix PTY end-to-end test
│   └── logging_test.go          # Secret-safe logging tests
├── awsconf/                     # Unchanged AWS SDK boundary
├── awsprofiles/                 # Unchanged profile discovery
├── logging/                     # Unchanged metadata-only logging
├── token/                       # Unchanged derivation and parsing
├── ui/                          # Unchanged picker
└── version/                     # Unchanged build metadata

docs/
└── assets/
    ├── picker.tape              # Reproducible VHS source
    └── picker.gif               # README recording

README.md                        # New quickstart and trimmed reference material
CHANGELOG.md                     # Unreleased interface change
```

**Structure Decision**: Keep the existing single Go project and package boundaries. CLI changes stay under `internal/cli`. Shell tests live beside the shell integration. Documentation assets live under `docs/assets`. No new runtime dependency is needed. Add `github.com/creack/pty` v1.1.24 as a Unix-only test dependency.

## Implementation Phases

### Phase 1: Define the command and output contract

- Add an output-mode value to `tokenOptions` and map the existing flags to it.
- Add `--print` as the explicit direct-use default.
- Make the root authentication command and `auth` subcommand share `bindTokenCommand` and `runToken`.
- Keep `flint --exec` argument handling and child exit propagation.
- Update help, examples, error messages, and command usage for the clean interface change.

### Phase 2: Implement the shell handshake and routing

- Generate a Bash/Zsh `flint()` wrapper from `flint shellenv`.
- Set `FLINT_SHELL=1` only for wrapper-driven authentication after the wrapper's own stdout terminal check.
- Route bare auth, `auth`, non-flag profile names, and authentication flags to the shell-code exchange.
- Delegate explicit output modes, help, version, known commands, and non-auth requests without eval.
- Consume `--region`, `--duration`, and `--log-format` values during routing so they are not treated as profiles.
- Capture stdout and return status. Validate the shell-code shape and eval only successful auth output.
- Emit a non-secret confirmation to stderr after the current shell changes.
- Remove `bedrock-auth`, `bedrock-run`, and their documentation.

### Phase 3: Add focused tests

- Extend token tests for `--print`, mode exclusivity, and shared `auth` behavior.
- Update integration tests for bare `flint`, `flint auth`, raw, JSON, and exec modes.
- Add shell subprocess tests that source generated integration with a fake binary.
- Test routing for help, version, explicit modes, non-flag profile names, reserved names, global flags, and flag values.
- Add a Unix PTY test with the real binary, a real picker, isolated static credentials, and no network.
- Test success, failure, cancellation, redirected output, malformed shell payload rejection, and exit-code preservation.
- Retain log leak tests and update their mode expectations.

### Phase 4: Update documentation assets

- Rewrite README quickstart around shell integration, bare `flint`, and explicit output modes.
- Add a VHS tape and generated GIF using isolated AWS profile fixtures and redirected stdout.
- Replace the placeholder Converse command with a complete request and response-shaped example.
- Remove project layout and the full exit-code table. Link to the docs site.
- Update CHANGELOG with the clean interface change.
- Write patch-ready docs-site content to `specs/001-shell-first-auth/docs-site-update.md` for the `mdstn-docs` file `content/tools/flint.md`; do not modify the sibling repository in this feature.

## Verification Plan

- `go test ./internal/cli ./internal/token ./internal/ui ./internal/awsprofiles ./internal/awsconf`
- Shell subprocess tests for Bash and Zsh.
- Unix PTY end-to-end test with the real binary and isolated static credentials.
- `go test -race ./...`
- `task ci`
- `vhs docs/assets/picker.tape`
- README link and placeholder scan.
- `git diff --check`.

## Risks and Mitigations

| Risk | Mitigation |
|---|---|
| Eval executes unintended output | Use the explicit handshake, private shell mode, payload-shape validation, and success-only eval |
| Direct `flint` falsely implies shell mutation | Keep direct export output and document the wrapper requirement |
| Wrapper loses child exit status | Capture status immediately and return it before any other command can overwrite it |
| Wrapper mistakes a flag value for a profile | Consume `--region`, `--duration`, and `--log-format` values during routing and test them |
| GIF leaks host account data | Isolate HOME and AWS files; redirect stdout; inspect rendered frames |
| Converse sample presents invented output as observed | Mark as illustrative unless a live call verifies it |
| Docs site and README diverge | Write complete patch-ready content in the feature and link from README |
| PTY test is flaky | Use isolated static credentials, deterministic terminal dimensions, timeouts, and no network |

## Complexity Tracking

No constitution violations. No additional complexity justification is required.