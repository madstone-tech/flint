# Feature Specification: Shell-first authentication and focused documentation

**Feature Branch**: `001-shell-first-auth`

**Created**: 2026-12-02

**Status**: Draft

**Input**: User description: "Make the common Bedrock authentication flow the default. Make `flint` and `flint auth [profile]` set the token in the current shell through shell integration, add `flint --print` for the export line, keep raw, JSON, and isolated execution modes, remove the old helper commands, simplify the README, record the profile picker, and show a complete Bedrock Converse example with output."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Authenticate the current shell (Priority: P1)

A developer runs `flint` without arguments in an interactive terminal. flint shows the profile picker. After the developer selects a profile, the current shell has a valid Bedrock bearer token. The developer does not copy an export command or run another command.

**Why this priority**: Current-shell authentication is the common workflow and the main usability improvement.

**Independent Test**: Install the shell integration, run `flint` in an interactive shell with test profiles, select a profile, and verify that `AWS_BEARER_TOKEN_BEDROCK` is set in that shell.

**Acceptance Scenarios**:

1. **Given** shell integration is active and the user supplies no profile, **When** the user runs `flint`, **Then** flint shows the interactive profile picker and exports the selected profile's token into the current shell.
2. **Given** shell integration is active, **When** the user runs `flint auth PROFILE`, **Then** flint resolves that profile and exports its token into the current shell.
3. **Given** shell integration is active, **When** authentication succeeds, **Then** the user receives a confirmation without the token value.
4. **Given** no profile argument and no interactive terminal, **When** the user runs `flint`, **Then** flint uses the default AWS credential chain instead of showing the picker.
5. **Given** the user cancels the picker, **When** the command ends, **Then** the shell remains unchanged and the command returns the cancellation exit code.
6. **Given** credential resolution fails, **When** the shell integration receives the failure, **Then** it does not evaluate output as shell code and it preserves the failure exit code.
7. **Given** the user runs `flint --help`, `flint --version`, or `flint auth --help` through the wrapper, **When** the command succeeds, **Then** the wrapper delegates without evaluating output.

---

### User Story 2 - Print or isolate credentials (Priority: P2)

A developer can request an export line for a script or another shell. The developer can also run one command with the token in only that command's environment.

**Why this priority**: Explicit output and process isolation are necessary for automation and safe command execution.

**Independent Test**: Generate a test token, inspect each output mode, and run a child process that reports whether it received the environment variable.

**Acceptance Scenarios**:

1. **Given** valid credentials, **When** the user runs `flint --print PROFILE`, **Then** stdout contains only the shell export line and optional non-secret metadata.
2. **Given** valid credentials, **When** the user runs `flint --raw PROFILE`, **Then** stdout contains only the token.
3. **Given** valid credentials, **When** the user runs `flint --json PROFILE`, **Then** stdout contains valid JSON with the token, region, and expiry.
4. **Given** shell integration is not active, **When** the user runs interactive `flint`, **Then** flint prints an export line and directs the user to `flint shellenv` and `flint --print`. It must not claim that it changed the current shell.
5. **Given** a command after `--`, **When** the user runs `flint --exec PROFILE -- COMMAND`, **Then** the command receives `AWS_BEARER_TOKEN_BEDROCK` and flint returns the command's exit code.
6. **Given** `--print`, `--raw`, `--json`, and `--exec`, **When** the user selects more than one incompatible mode, **Then** the command rejects the invocation.

---

### User Story 3 - Learn the workflow from the README (Priority: P3)

A new user opens the README and sees the picker, the current-shell workflow, and a real Bedrock command with example output.

**Why this priority**: Clear documentation removes the need to understand shell internals before the first successful use.

**Independent Test**: Follow only the README quickstart with an AWS profile that has Bedrock access and verify that the picker, authentication, and Converse example work.

**Acceptance Scenarios**:

1. **Given** the README, **When** a new user reads the quickstart, **Then** it shows `flint` as the common authentication command and shows the prerequisite `flint shellenv` setup.
2. **Given** the README, **When** the user views the profile-picker section, **Then** a working animated recording shows filtering, navigation, and selection.
3. **Given** the README Converse example, **When** the user copies it, **Then** it contains a real model identifier, a region, a message payload, and example output without placeholder ellipses.
4. **Given** the README, **When** the user looks for implementation details, **Then** project layout and the full exit-code table link to the documentation site instead of adding internal detail to the README.

---

### User Story 4 - Install and maintain the shell integration (Priority: P4)

A user can install the current shell integration for Bash or Zsh and remove the old helper functions. The shell wrapper must preserve command success and failure.

**Why this priority**: Shell integration enables the primary flow. Incorrect evaluation can hide failures or expose secrets.

**Independent Test**: Source the generated integration in Bash and Zsh, run successful and failing authentication fixtures, and inspect the shell state and exit code after each case.

**Acceptance Scenarios**:

1. **Given** the user evaluates the `flint shellenv` output, **When** the shell starts, **Then** the integration defines the `flint` wrapper without minting a token.
2. **Given** the wrapper handles an authentication request, **When** the binary returns shell code successfully, **Then** the wrapper evaluates that code and returns success.
3. **Given** the wrapper handles an authentication request, **When** the binary fails, is cancelled, or returns malformed shell code, **Then** the wrapper does not evaluate stdout and returns the original exit code.
4. **Given** the user invokes any non-authentication command through the wrapper, **When** the command runs, **Then** the wrapper delegates directly to the flint binary.
5. **Given** the new interface, **When** the user inspects commands and generated shell code, **Then** the old `bedrock-auth` and `bedrock-run` helpers do not appear.

---

### Edge Cases

- A user runs `flint` with shell integration active but stdin, stdout, or stderr redirected.
- A user runs `flint auth` with more than one profile argument.
- A user passes `--` to `flint auth` without a command or profile.
- A user runs `flint --help`, `flint --version`, or `flint auth --help` through the shell wrapper. The wrapper must not evaluate help output.
- A profile is not signed in. flint must retain the `aws sso login --profile PROFILE` guidance.
- A credential expires before the requested token duration. The effective expiry must remain the earlier time.
- A token value contains characters that need shell quoting. The wrapper must evaluate only the intended assignment.
- A command run through `--exec` cannot start or is terminated by a signal.
- The picker receives SIGINT or SIGTERM. It must leave the shell unchanged.
- The command is run from a shell without the integration. It must not report a successful export into the current shell.
- A pipeline consumes the output of `flint --print`. Diagnostics must not contaminate stdout.
- A profile name matches a known subcommand. The wrapper routes the known command name, so the user must select a distinct AWS profile name.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST provide `flint` and `flint auth [profile]` as the user-facing authentication commands.
- **FR-002**: `flint` and `flint auth` MUST show the interactive profile picker when no profile is supplied and the session is interactive.
- **FR-003**: The shell integration MUST export `AWS_BEARER_TOKEN_BEDROCK` into the current shell after successful authentication.
- **FR-004**: `flint --print [profile]` MUST produce a shell export line without changing the current shell itself.
- **FR-005**: The system MUST retain `--raw`, `--json`, `--region`, `--duration`, and `--exec` output and credential controls.
- **FR-006**: `--exec` MUST limit the token to the child process environment and propagate the child exit code.
- **FR-007**: The shell integration MUST evaluate output only after a successful authentication command and after it validates the shell-code shape. It MUST NOT evaluate error, help, version, malformed, or cancellation output.
- **FR-008**: A non-integrated invocation MUST NOT claim that it modified the current shell. In an interactive terminal, it MUST direct the user to shell integration or `flint --print`.
- **FR-009**: The generated shell integration MUST define a `flint` wrapper for Bash and Zsh. It MUST route authentication requests to the shell-code exchange and delegate other requests to the binary. It MUST preserve normal profile-name routing except for reserved command names.
- **FR-010**: The generated shell integration MUST NOT mint a token when the shell starts.
- **FR-011**: The system MUST remove the `bedrock-auth` and `bedrock-run` helper commands and their documentation. It MUST NOT keep compatibility aliases.
- **FR-012**: Token values and AWS credential secrets MUST NOT appear in diagnostic logs, shell traces, test fixtures, GIF recordings, or documentation output.
- **FR-013**: The README MUST contain a picker recording, a complete Converse command with example output, and the common current-shell workflow.
- **FR-014**: The README MUST remove the project layout and full exit-code table. It MUST link to the documentation site for detailed reference material.
- **FR-015**: This repository MUST contain patch-ready documentation-site content for the new command interface, shell integration, troubleshooting, and exit codes. Publication in the sibling documentation repository is a separate change.
- **FR-016**: The picker recording MUST use reproducible source, isolated test AWS profiles, and redirected output so no token appears in the animation.
- **FR-017**: The Converse example MUST use a valid model identifier and request shape. Any unverified sample response MUST be labeled as illustrative.
- **FR-018**: Automated tests MUST cover interactive authentication, output modes, shell-wrapper success and failure, cancellation, child exit propagation, wrapper routing, and a real terminal end-to-end flow. The real-terminal test MUST run on Unix and use synthetic credentials without network access.
- **FR-019**: Existing token derivation, token verification, region locking, duration limits, profile discovery, and stable exit codes MUST remain intact.

### Key Entities

- **Authentication Session**: One user request for a token. It includes the selected profile, region, requested duration, effective expiry, and output mode.
- **Shell Integration**: The user-installed shell wrapper that performs the current-shell export after a successful authentication response.
- **Authentication Output**: The shell code, token-only text, JSON record, or child-process environment derived from a successful authentication session.
- **Picker Recording**: The documentation asset and its reproducible source, based on test AWS profiles.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a supported interactive shell with integration installed, a test user can run `flint`, select a profile, and use the resulting environment variable without copying or evaluating another command.
- **SC-002**: In all non-integrated test cases, the command makes no false claim that it changed the parent shell. Interactive direct use shows guidance to install shell integration or use `--print`.
- **SC-003**: Shell-wrapper tests preserve the binary exit code for success, authentication failure, picker cancellation, and invalid invocation. Wrapper routing tests cover help, version, explicit output modes, non-flag profile names, and global flags.
- **SC-004**: `flint --print`, `--raw`, and `--json` produce their documented stdout formats, and diagnostics stay off stdout.
- **SC-005**: `flint --exec` passes the token to the child in all success tests and returns the child status in all exit-code tests.
- **SC-006**: A new user can follow the README quickstart and run the Converse example without replacing a placeholder model ID or request field.
- **SC-007**: The README contains a playable picker recording and no project-layout or full exit-code sections.
- **SC-008**: All automated tests pass with the race detector, and the repository's standard formatting, vet, lint, test, and build checks pass.

## Assumptions

- The project has no production compatibility requirement. This feature uses a clean interface change rather than a deprecation cycle.
- Shell integration supports Bash and Zsh. Other shells can use `flint --print` through their own evaluation mechanism.
- A child process cannot change its parent shell without shell cooperation. The shell wrapper is part of the supported interface, not an implementation workaround.
- The wrapper checks its own stdout terminal state before capture. The binary uses the explicit `FLINT_SHELL=1` handshake and does not infer integration from stdout terminal state.
- Reserved command names take precedence in wrapper routing. Profile names must not match a known subcommand when the user wants direct authentication through bare `flint`.
- AWS credentials and Bedrock access are available for final validation of the Converse example. If unavailable, documentation must distinguish illustrative output from observed output.
- Existing AWS token derivation and verification behavior is correct and out of scope for redesign.
- The documentation site remains available for material removed from the README. This feature supplies patch-ready content, and a separate change publishes it.