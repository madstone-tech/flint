---
description: "Task list for shell-first authentication and focused documentation"
---

# Tasks: Shell-first authentication and focused documentation

**Input**: Design documents from `/specs/001-shell-first-auth/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli.md, quickstart.md

**Tests**: Required by FR-018. Write the tests for each story before its implementation and confirm they fail for the expected reason.

**Organization**: Tasks are grouped by user story. User Story 1 is the MVP. User Story 2 completes the output contracts. User Story 3 delivers the documentation. User Story 4 completes shell lifecycle and compatibility behavior.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel because it touches different files and has no dependency on an incomplete task.
- **[Story]**: The user story that owns the task.
- Paths are relative to the repository root.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Prepare the documentation, test fixtures, and test-only dependency.

- [X] T001 Create docs/assets/README.md describing the VHS source, generated GIF, and synthetic-fixture policy
- [X] T002 [P] Add isolated synthetic AWS profile fixtures in internal/cli/testdata/aws/config and internal/cli/testdata/aws/credentials
- [X] T003 Add `github.com/creack/pty` v1.1.24 to go.mod and go.sum, verify it is imported only by the `//go:build unix` PTY test, and run `go mod tidy` without adding a runtime import
- [X] T004 [P] Add a shell test helper that builds a fake flint executable and sources generated shell integration in internal/cli/shell_test.go

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Define the command and output-mode model that all user stories consume.

**Critical**: No user story work starts until this phase is complete.

- [X] T005 Define an output-mode type with `print`, `shell`, `raw`, `json`, and `exec` values, plus validation for exactly one mode, in internal/cli/token.go
- [X] T006 Replace the independent JSON, raw, and exec booleans in tokenOptions with the validated output mode in internal/cli/token.go
- [X] T007 Add a `FLINT_SHELL` handshake constant and an injected environment reader in internal/cli/token_cobra.go
- [X] T008 Add the `--print` flag and include it in the mutually exclusive output flags in internal/cli/token_cobra.go
- [X] T009 Create the `auth` subcommand and bind it to the same token command implementation and flag set in internal/cli/root.go
- [X] T010 Update `splitArgs` usage so `flint auth` and the root command share profile validation while `auth --` without a command is rejected clearly in internal/cli/token.go
- [X] T011 Update the root command examples and help to name bare `flint`, `flint auth`, `flint --print`, and `flint --exec` in internal/cli/root.go
- [X] T012 Add foundational unit tests for mode selection, handshake detection, `--print`, and mutually exclusive flags in internal/cli/token_test.go and internal/cli/integration_test.go

**Checkpoint**: Both authentication entry points compile, share one implementation, and select an explicit output mode.

---

## Phase 3: User Story 1 - Authenticate the current shell (Priority: P1) MVP

**Goal**: `flint` and `flint auth [profile]` put the token into the current shell through the shell wrapper and picker.

**Independent Test**: Source the generated shell integration with a fake binary. Run bare `flint` and `flint auth PROFILE`. Verify that the environment variable changes only after success, the picker is used when no profile is given, and failure leaves the shell unchanged.

### Tests for User Story 1

- [X] T013 [US1] Add shell tests that run bare `flint` and `flint auth PROFILE`, verify `AWS_BEARER_TOKEN_BEDROCK` in the shell under test, and run `sh -c 'test -n "$AWS_BEARER_TOKEN_BEDROCK"'` to prove the child receives it in internal/cli/shell_test.go
- [X] T014 [US1] Add shell tests for authentication failure, picker cancellation, and exit-code preservation in internal/cli/shell_test.go
- [X] T015 [US1] Add a shell test that redirected stdout delegates without eval in internal/cli/shell_test.go
- [X] T016 [US1] Add integration tests for the interactive picker through bare `flint` and `flint auth` in internal/cli/integration_test.go
- [X] T017 [US1] Add a `//go:build unix` PTY test that builds the real binary in a temporary directory, starts Bash at 120x30 with a 30-second timeout through a `TestMain` helper process, uses isolated AWS files and synthetic credentials, waits for the picker, selects a fixed profile with Enter, verifies the shell environment, and runs a child token check in internal/cli/shell_pty_unix_test.go

### Implementation for User Story 1

- [X] T018 [US1] Replace the old helper functions with a `flint()` Bash/Zsh wrapper that intercepts authentication invocations in internal/cli/shellenv.go
- [X] T019 [US1] Implement first-match routing for `--`, explicit output flags, help, version, `auth`, known command names, non-flag profile names, and no-argument auth in internal/cli/shellenv.go
- [X] T020 [US1] Implement flag-value handling for `--region`, `--duration`, and `--log-format` so values are not treated as profiles in internal/cli/shellenv.go
- [X] T021 [US1] Check the wrapper's own stdout with `[ -t 1 ]`, invoke the binary with `FLINT_SHELL=1`, and preserve the original exit status in internal/cli/shellenv.go
- [X] T022 [US1] Validate the captured assignment and optional comment, then eval only after a successful authentication command in internal/cli/shellenv.go
- [X] T023 [US1] Emit a shell-code assignment with safe quoting and no other stdout content in shell mode in internal/cli/token.go
- [X] T024 [US1] Select shell mode only for the `FLINT_SHELL=1` handshake and an authentication command in internal/cli/token_cobra.go
- [X] T025 [US1] Preserve picker behavior for bare `flint` and `flint auth` when no profile is provided in internal/cli/token_cobra.go
- [X] T026 [US1] Update shell integration help and usage text to remove `bedrock-auth` and `bedrock-run` in internal/cli/shellenv.go

**Checkpoint**: User Story 1 is independently functional in Bash and Zsh. The shell changes only on success.

---

## Phase 4: User Story 2 - Print or isolate credentials (Priority: P2)

**Goal**: Users can print an export line, raw token, or JSON, and run one isolated child command.

**Independent Test**: Run each output mode with a fake resolver. Verify stdout format, stderr diagnostics, mode exclusivity, and child exit propagation.

### Tests for User Story 2

- [X] T027 [US2] Add tests for `flint --print` and direct non-wrapper export output in internal/cli/token_test.go
- [X] T028 [US2] Add tests that `--print`, `--raw`, `--json`, and `--exec` are mutually exclusive in internal/cli/integration_test.go
- [X] T029 [US2] Add a test that `flint --raw` emits exactly one token line with verbose logging enabled in internal/cli/integration_test.go
- [X] T030 [US2] Add a test that `flint --json` emits only token, region, and expiry fields in internal/cli/token_test.go
- [X] T031 [US2] Add a regression test that `--exec` preserves child stdout, environment scope, and exit status in internal/cli/integration_test.go
- [X] T032 [US2] Add tests that direct interactive `flint` prints a stderr hint and direct non-interactive use prints no hint in internal/cli/integration_test.go
- [X] T033 [US2] Add a shell test that explicit output modes delegate without eval in internal/cli/shell_test.go

### Implementation for User Story 2

- [X] T034 [US2] Implement print mode as the direct-use default and make `--print` select the same output in internal/cli/token.go
- [X] T035 [US2] Keep raw and JSON output free of shell wrappers, extra stdout text, and credential fields in internal/cli/token.go
- [X] T036 [US2] Preserve `runExec`, child signal handling, and exit-code propagation while moving it to the output-mode model in internal/cli/token.go
- [X] T037 [US2] Ensure the wrapper bypasses eval for `--print`, `--raw`, `--json`, `--exec`, help, version, known commands, and any `--` marker in internal/cli/shellenv.go
- [X] T038 [US2] Update `flint auth --help` and root help to document every output mode and the direct-use fallback in internal/cli/root.go
- [X] T039 [US2] Ensure direct mode prints export code with a non-secret region and expiry comment in internal/cli/token.go
- [X] T040 [US2] Add direct interactive guidance to stderr and suppress it for non-interactive and explicit output modes in internal/cli/token_cobra.go

**Checkpoint**: User Stories 1 and 2 work independently. All output formats are scriptable and clean.

---

## Phase 5: User Story 3 - Learn the workflow from the README (Priority: P3)

**Goal**: A new user can follow the README, see the picker, and run a complete Bedrock Converse command.

**Independent Test**: Render the README, confirm the GIF plays, scan for placeholders and secrets, and run the command shape through AWS CLI validation or a live account.

### Tests for User Story 3

- [X] T041 [P] [US3] Add a documentation check script for broken local links, placeholder ellipses in the Converse example, old helper names, and removed README sections in scripts/check-docs.sh
- [X] T042 [P] [US3] Add a VHS tape with isolated AWS profile fixtures and `flint > /dev/null` so no token appears in the recording in docs/assets/picker.tape
- [X] T043 [P] [US3] Add a CI step that runs `sh scripts/check-docs.sh` after checkout and fails the job on any documentation error in .github/workflows/ci.yml

### Implementation for User Story 3

- [X] T044 [US3] Render docs/assets/picker.gif from docs/assets/picker.tape and inspect it for real account names, credentials, tokens, and host paths
- [X] T045 [US3] Rewrite the README quickstart to install shell integration and show bare `flint` as the current-shell authentication flow in README.md
- [X] T046 [US3] Add the picker GIF to the README and explain filtering, arrow navigation, Enter, and Esc in README.md
- [X] T047 [US3] Add a complete Converse command with a real model ID, user message payload, explicit region, and labeled example output in README.md
- [X] T048 [US3] Document `--print`, `--raw`, `--json`, and `--exec`, including the child-process boundary, in README.md
- [X] T049 [US3] Remove the project layout and full exit-code table from README.md and link to the documentation site for reference material
- [X] T050 [US3] Update CHANGELOG.md with the clean command change, shell wrapper, removed helper functions, and documentation assets
- [X] T051 [US3] Write complete patch-ready docs-site content for `content/tools/flint.md`, including the command reference, shell integration, troubleshooting, and exit codes, in specs/001-shell-first-auth/docs-site-update.md

**Checkpoint**: The README is the primary user path. The recording and command example are complete and safe.

---

## Phase 6: User Story 4 - Install and maintain the shell integration (Priority: P4)

**Goal**: Bash and Zsh users can install the wrapper once, get lazy setup, and retain correct command behavior.

**Independent Test**: Source generated integration in fresh Bash and Zsh processes. Exercise successful auth, failure, cancellation, non-auth commands, and shell startup.

### Tests for User Story 4

- [X] T052 [US4] Add shell tests that source generated integration in Bash and Zsh and verify no command runs at startup in internal/cli/shell_test.go
- [X] T053 [US4] Add shell tests for non-auth delegation to `verify`, `profiles`, `version`, `shellenv`, help, and version flags in internal/cli/shell_test.go
- [X] T054 [US4] Add shell tests that verify the wrapper returns the original failure status rather than the eval or printing status in internal/cli/shell_test.go
- [X] T055 [US4] Add shell delegation tests for quoted token assignment and malformed payload rejection in internal/cli/shell_test.go
- [X] T056 [US4] Add shell tests for non-flag profile names, flag values, `auth` with a reserved profile name, and the reserved-name limitation in internal/cli/shell_test.go
- [X] T057 [US4] Update the existing shellenv test to assert a `flint()` wrapper and the absence of old helper names in internal/cli/integration_test.go

### Implementation for User Story 4

- [X] T058 [US4] Generate Bash/Zsh-compatible wrapper source with no Bash-only constructs beyond the shared Bash/Zsh syntax and write it through `flint shellenv` using the existing `shellEnvScript` constant in internal/cli/shellenv.go
- [X] T059 [US4] Verify the generated wrapper mints no token until an authentication invocation and covers success, failure, and cancellation paths in internal/cli/shellenv.go
- [X] T060 [US4] Remove the old helper definitions and all references to them from internal/cli/shellenv.go
- [X] T061 [US4] Document the shell integration lifecycle, supported shells, fallback behavior, and reserved command names in README.md
- [X] T062 [US4] Add reserved-name and shell-integration troubleshooting for install, redirect, failure, cancellation, and eval rejection to specs/001-shell-first-auth/docs-site-update.md

**Checkpoint**: All four stories pass independently. The old helper interface is gone.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Verify security, compatibility, and the complete feature.

- [X] T063 Run a secret scan over test fixtures, shell scripts, the VHS tape, generated GIF metadata, and README examples; write results to specs/001-shell-first-auth/verification.md
- [X] T064 Run the full race-enabled Go test suite with `go test -race ./...` and append results to specs/001-shell-first-auth/verification.md after T063
- [X] T065 Run formatting, vet, lint, test, and build with `task ci` and fix any failures
- [X] T066 Run the quickstart validation in specs/001-shell-first-auth/quickstart.md and update any mismatched command or expected result
- [X] T067 Run `git diff --check` and verify no real AWS account identifiers, token values, or generated temporary files remain
- [X] T068 Review the final command help against contracts/cli.md and update the contract if the approved implementation differs

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: Starts immediately.
- **Foundational (Phase 2)**: Depends on Setup. Blocks all user stories.
- **User Stories (Phases 3–6)**: Depend on Foundational. US1 is the MVP. US2 uses the output-mode model. US3 follows the stabilized command contract. US4 completes shell lifecycle behavior after US1.
- **Polish (Phase 7)**: Depends on all desired user stories.

### User Story Dependencies

- **US1 (P1)**: Requires Foundational only. Delivers the core shell-first flow, routing, and PTY test.
- **US2 (P2)**: Requires Foundational. Uses the output-mode model and validates the direct and exec contracts independently.
- **US3 (P3)**: Requires the command contract from US1 and US2. Documentation can be drafted earlier but must be verified against the final help and output.
- **US4 (P4)**: Requires US1's wrapper. Extends it across Bash/Zsh lifecycle, routing, reserved names, and delegation cases.

### Within Each User Story

- Tests come first and must fail for the expected reason.
- Shared types and validation come before command wiring.
- Command wiring comes before shell integration.
- Shell integration comes before documentation that describes it.
- Each story ends with its independent test gate.

### Parallel Opportunities

- T002, T003, and T004 can run in parallel after T001.
- T041, T042, and T043 touch different files and can run in parallel.
- Same-file tasks are intentionally sequential and do not carry `[P]`.
- Documentation drafting can proceed alongside implementation only after the command contract is stable.

## Parallel Example: Setup

```text
T002: synthetic AWS profile fixtures
T003: Unix-only PTY test dependency
T004: shell test helper
```

## Implementation Strategy

### MVP First

1. Complete Setup and Foundational.
2. Complete US1.
3. Validate Bash and Zsh current-shell authentication independently, including the Unix PTY test.
4. Stop and demonstrate the MVP before expanding output and docs.

### Incremental Delivery

1. Foundation: one output-mode model and shared auth entry points.
2. US1: current-shell authentication, picker, routing, and PTY coverage.
3. US2: explicit print, raw, JSON, and exec modes.
4. US3: README, GIF, and Converse example.
5. US4: complete shell lifecycle, reserved names, and delegation.
6. Polish: secret scan, race tests, task CI, and quickstart validation.

### Parallel Team Strategy

- One developer owns command and output modes.
- One developer owns shell wrapper tests and behavior after Foundation.
- One developer owns README and VHS assets after the command contract stabilizes.
- Integrate at the checkpoints, not at the end.

## Notes

- Do not preserve `bedrock-auth` or `bedrock-run` aliases. The project has no production compatibility requirement.
- Do not modify `internal/awsconf` or `internal/token` for this feature.
- Do not write to the sibling `mdstn-docs` repository from this task list.
- Do not commit live AWS output or credentials.
- Reserved command names take precedence in bare `flint` routing. `flint auth NAME` remains available for a profile with a reserved name.
