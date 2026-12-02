# Implementation Plan: Shell-first authentication and focused documentation

**Branch**: `001-shell-first-auth` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-shell-first-auth/spec.md`

## Summary

Make `flint` the friendly current-shell authentication command while preserving scriptable output modes. Add an explicit `auth` subcommand that shares the existing token workflow. Introduce an `FLINT_SHELL=1` handshake between the generated shell wrapper and the binary. The wrapper captures successful authentication shell code and evaluates it in the current shell. Direct binary use retains export-line output and never claims to have changed the shell.

Add `--print`, retain raw, JSON, and exec modes, and remove the old helper functions without compatibility aliases. Update the README with a VHS picker recording, a complete Converse example, and links to the documentation site for removed reference material.

## Technical Context

**Language/Version**: Go 1.24.0

**Primary Dependencies**: Cobra v1.10.2, AWS SDK for Go v2, Bubble Tea v1.3.5, Bubbles v0.21.0, Lip Gloss v1.1.0, go-isatty v0.0.20

**Storage**: AWS shared config and credentials files for profile discovery; no application storage

**Testing**: Go table-driven tests, Cobra integration tests with a fake resolver, Bubble Tea `teatest`, shell subprocess tests, `go test -race ./...`

**Target Platform**: Linux, macOS, and Windows for the binary; Bash and Zsh for shell integration; GitHub Actions matrix

**Project Type**: Single-project CLI

**Performance Goals**: No additional AWS calls, no startup token mint, and no new runtime dependency. Shell integration must not perform work at shell startup.

**Constraints**: Secrets only on documented output channels; shell wrapper eval only after success; parent shell changes only through the wrapper; preserve exit codes; retain `internal/awsconf` and `internal/token` isolation

**Scale/Scope**: One CLI binary, seven internal packages, two shells, one README, one docs-site contract, one VHS tape and GIF

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Pre-research | Post-design |
|---|---|---|
| Shell-Aware User Experience | PASS: explicit wrapper and direct-use behavior | PASS: `FLINT_SHELL=1` handshake, success-only eval, and no false shell-state claims |
| Secret Safety | PASS: synthetic fixtures and no secrets in logs | PASS: token only on stdout or child environment; no token echo in the wrapper; synthetic docs assets |
| Local Token Derivation and Isolation | PASS: no changes to AWS or signing packages | PASS: `runToken` and `token.Generate` stay in their existing boundaries |
| Stable Command Contracts | PASS: spec records a clean pre-release interface change | PASS: output modes and exit statuses are explicit in `contracts/cli.md` |
| Small, Verified Changes | PASS: reuse existing package seams | PASS: focused Go tests plus shell tests; no runtime dependency |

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
└── tasks.md              # Created by /speckit.tasks, not this command
```

### Source Code (repository root)

```text
cmd/flint/
└── main.go

internal/
├── cli/
│   ├── root.go              # Root command and auth subcommand wiring
│   ├── token.go             # Cobra-free token workflow, output modes, exec
│   ├── token_cobra.go       # Token flags, picker wiring, auth command binding
│   ├── shellenv.go          # Shell wrapper and handshake
│   ├── errors.go            # Stable exit codes
│   ├── verify*.go           # Unchanged token verification
│   ├── profiles.go          # Unchanged profile listing
│   ├── integration_test.go  # Full command tree tests
│   ├── token_test.go        # Token output and argument tests
│   ├── shellenv_test.go     # New shell protocol tests
│   └── logging_test.go      # Secret-safe logging tests
├── awsconf/                 # Unchanged AWS SDK boundary
├── awsprofiles/             # Unchanged profile discovery
├── logging/                 # Unchanged metadata-only logging
├── token/                   # Unchanged derivation and parsing
├── ui/                      # Unchanged picker
└── version/                 # Unchanged build metadata

docs/
└── assets/
    ├── picker.tape          # Reproducible VHS source
    └── picker.gif           # README recording

README.md                    # New quickstart and trimmed reference material
CHANGELOG.md                 # Unreleased interface change
```

**Structure Decision**: Keep the existing single Go project and package boundaries. CLI changes stay under `internal/cli`. Shell tests live beside the shell integration. Documentation assets live under `docs/assets`. No new runtime package or module is needed.

## Implementation Phases

### Phase 1: Define the command and output contract

- Add an output-mode value to `tokenOptions` and map the existing flags to it.
- Add `--print` as the explicit direct-use default.
- Make the root authentication command and `auth` subcommand share `bindTokenCommand` and `runToken`.
- Keep `flint --exec` argument handling and child exit propagation.
- Update help, examples, error messages, and command usage for the clean interface change.

### Phase 2: Implement the shell handshake

- Generate a Bash/Zsh `flint()` wrapper from `flint shellenv`.
- Set `FLINT_SHELL=1` only for wrapper-driven authentication.
- Capture stdout and return status. Eval only successful auth output.
- Delegate non-auth commands and explicit output modes without eval.
- Emit a non-secret confirmation to stderr after the current shell changes.
- Remove `bedrock-auth`, `bedrock-run`, and their documentation.

### Phase 3: Add focused tests

- Extend token tests for `--print`, mode exclusivity, and shared `auth` behavior.
- Update integration tests for bare `flint`, `flint auth`, raw, JSON, and exec modes.
- Add shell subprocess tests that source generated integration with a fake binary.
- Test success, failure, cancellation, redirected output, and exit-code preservation.
- Retain log leak tests and update their mode expectations.

### Phase 4: Update documentation assets

- Rewrite README quickstart around shell integration, bare `flint`, and explicit output modes.
- Add a VHS tape and generated GIF using isolated AWS profile fixtures.
- Replace the placeholder Converse command with a complete request and response-shaped example.
- Remove project layout and the full exit-code table. Link to the docs site.
- Update CHANGELOG with the clean interface change.
- Record the docs-site changes needed in `mdstn-docs`; do not modify the sibling repository in this feature.

## Verification Plan

- `go test ./internal/cli ./internal/token ./internal/ui ./internal/awsprofiles ./internal/awsconf`
- Shell subprocess tests for Bash and Zsh.
- `go test -race ./...`
- `task ci`
- `vhs docs/assets/picker.tape`
- README link and placeholder scan.
- `git diff --check`.

## Risks and Mitigations

| Risk | Mitigation |
|---|---|
| Eval executes unintended output | Use the explicit shell handshake, private shell mode, and success-only eval |
| Direct `flint` falsely implies shell mutation | Keep direct export output and document the wrapper requirement |
| Wrapper loses child exit status | Capture status immediately and return it before any other command can overwrite it |
| GIF leaks host account data | Isolate HOME and AWS files; inspect rendered frames |
| Converse sample presents invented output as observed | Mark as illustrative unless a live call verifies it |
| Docs site and README diverge | Record exact docs-site changes in the feature and link from README |

## Complexity Tracking

No constitution violations. No additional complexity justification is required.