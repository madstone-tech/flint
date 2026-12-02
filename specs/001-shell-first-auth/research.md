# Research: Shell-first authentication and focused documentation

## Decision 1: Use an explicit shell handshake

**Decision**: The `flint` shell wrapper sets `FLINT_SHELL=1` only while it invokes the binary. The wrapper checks its own stdout terminal state before it captures output. The binary uses the handshake to select shell-code output and does not inspect stdout terminal state. Command substitution makes binary stdout a pipe.

The wrapper routes the invocation before it captures output. It intercepts bare authentication and `flint auth`. It delegates explicit output modes, help, version, known commands, and non-authentication requests without eval.

**Rationale**:

- A child process cannot modify its parent shell. The shell wrapper must perform the assignment.
- The explicit handshake avoids guessing from terminal state. Scripts and command substitutions can call the binary without being treated as an integrated shell.
- The wrapper's terminal check preserves the requested interactive behavior while redirected output remains scriptable.
- A success-only eval prevents Cobra errors, cancellation messages, and help text from reaching the shell parser.

**Alternatives considered**:

- Infer integration from `stdin` and `stderr` terminal state: rejected. A wrapper can run with redirected output, and a script can run from a terminal.
- Always print the export line: safe, but it cannot make bare `flint` update the current shell.
- Use a temporary file or background agent: rejected. It adds state, cleanup, and a secret-bearing channel.

## Decision 2: Preserve direct binary use as export output

**Decision**: Outside the wrapper, `flint` and `flint auth` keep the useful scriptable behavior: they print the shell export line. They do not claim that they changed the caller's shell. `flint --print` is the explicit form and produces the same export-line contract.

Direct interactive use prints a stderr hint to install shell integration or use `flint --print`. Direct non-interactive use prints no hint.

**Rationale**:

- Existing callers can use command substitution or a pipe without a behavior change.
- The shell wrapper remains the only path that can alter the current shell.
- Users get a clear fallback when the integration is absent.
- Non-interactive output stays clean for scripts.

**Alternatives considered**:

- Make direct `flint` fail until integration is installed: rejected. It breaks pipes, CI, and remote shells.
- Infer an eval request from a missing environment variable: rejected. It creates different behavior in scripts without a reliable signal.

## Decision 3: Share one token command implementation

**Decision**: The root command and an `auth` subcommand both use the existing Cobra-free `runToken` path. The `auth` subcommand receives the same token flags. `runToken` receives an output mode rather than inferring one from terminal state.

**Rationale**:

- `flint` and `flint auth` must have the same semantics.
- The existing `runToken` dependency seams allow tests without live AWS.
- A single implementation avoids drift between the friendly command and the explicit command.

**Alternatives considered**:

- Duplicate command logic for `auth`: rejected.
- Make `auth` a shell-only function: rejected. It would not exist for completion, help, direct use, or non-integrated shells.

## Decision 4: Use output modes with one selected at a time

**Decision**: The token command has mutually exclusive output modes: `shell` (the wrapper's private exchange format), `print`, `raw`, `json`, and `exec`. The default for direct use is `print`. The wrapper requests `shell` mode through `FLINT_SHELL=1`. `--print` is an alias for the default direct-use behavior and is accepted by both `flint` and `flint auth`.

`shell` mode writes only the assignment payload intended for the wrapper. It includes the export assignment and an optional non-secret comment. The wrapper validates the payload shape, performs the eval, and prints a non-secret confirmation on stderr.

**Rationale**:

- A private exchange mode makes the trust boundary explicit.
- A user can inspect the direct output without an unmarked protocol.
- One mode prevents contradictory output flags.
- The wrapper can reject unexpected output before eval.

**Alternatives considered**:

- Let the wrapper eval arbitrary stdout: rejected. Future output changes could become shell input.
- Treat `--print` as a required subcommand only: rejected. The user explicitly asked for `flint --print`.

## Decision 5: Route wrapper calls before evaluation

**Decision**: `flint shellenv` emits a `flint()` function for Bash and Zsh. The function uses an explicit routing table. Authentication requests receive `FLINT_SHELL=1`, captured stdout, and success-only eval. All other invocations use `command flint "$@"` without capture or eval.

The wrapper checks `[ -t 1 ]` before capture. It preserves failure status and does not echo the captured token. It validates that captured output has the expected export assignment and optional comment before eval.

Routing is top-to-bottom, first match wins:

1. `--` delegates.
2. Explicit output flags delegate.
3. Help and version flags delegate.
4. `auth` with valid authentication arguments routes to auth.
5. A known command name delegates.
6. Any other first non-flag token is a profile and routes to auth.
7. No arguments routes to auth.

`--region`, `--duration`, and `--log-format` consume their values so the wrapper does not mistake a value for a profile. Reserved command names take precedence in bare `flint NAME` routing. `flint auth NAME` still supports a profile with a reserved name.

**Rationale**:

- `eval` is required to set shell state. The wrapper controls the trust boundary.
- Explicit routes prevent help, version, and output modes from reaching eval.
- The root command accepts profile names, so an "unknown subcommand" route would break valid profiles.
- `command` prevents recursive function lookup.

**Alternatives considered**:

- Alias-only solution: rejected. Aliases cannot capture, check, and conditionally evaluate output cleanly.
- Separate global functions named `bedrock-auth` and `bedrock-run`: rejected by the clean-break requirement.
- Treat every unknown name as an unknown command: rejected. The root command treats it as a profile.

## Decision 6: Use fake-shell tests and one real PTY test

**Decision**: Shell subprocess tests source generated integration and substitute a fake `flint` binary. They cover routing, success, failure, cancellation, redirected output, malformed payload rejection, and exit-code preservation.

A Unix-only PTY test also runs the real binary with isolated static credentials and no network. It opens Bash, sources the real shell integration, drives the picker, and verifies the current-shell environment variable. `github.com/creack/pty` v1.1.24 is a test-only dependency.

**Rationale**:

- A fake binary makes shell routing and exit propagation deterministic.
- The real PTY test proves the picker, wrapper, local token generation, eval, and shell state together.
- Static credentials keep the test offline.
- Unix build tags keep the PTY dependency out of Windows test builds.

**Alternatives considered**:

- Fake-only tests: rejected. They would not prove the complete user journey.
- Live AWS in CI: rejected. It would add cost, secrets, and network flakiness.

## Decision 7: Use a VHS tape for the picker asset

**Decision**: Store a VHS tape and its generated GIF under `docs/assets/`. The tape builds or points to a test binary, sets `AWS_CONFIG_FILE` and `AWS_SHARED_CREDENTIALS_FILE` to isolated fixtures, and avoids network calls. The GIF shows filtering, movement, and selection only. The recording invokes `flint > /dev/null` so the token and success output do not appear on screen.

**Rationale**:

- VHS is installed and can reproduce the asset.
- The picker is a terminal interaction, so a scripted terminal recording is more maintainable than manual capture.
- Isolated profile files prevent real account names from appearing in the asset.
- Redirected stdout keeps the token out of the recording.

**Alternatives considered**:

- Manual screen recording: rejected. It is not reproducible and may expose host state.
- An asciinema-only recording: rejected. The user asked for a GIF, and the repository does not carry the required playback context.

## Decision 8: Verify the Converse example before publication

**Decision**: Use AWS CLI skeleton and AWS documentation evidence while drafting the example. The final README command must use a real model ID, `--messages` with a user text block, and an explicit `--region`. A live response may replace the sample only after a real call against an account with model access. Otherwise the output is explicitly labeled illustrative and follows the Converse response shape (`output.message.content[].text`, `stopReason`, `usage`, `metrics`).

**Rationale**:

- The repository has no test Bedrock credentials. The sample response cannot be represented as observed without a call.
- Model IDs and response fields must match the service contract.

**Alternatives considered**:

- Keep `--model-id ...`: rejected. It is not runnable.
- Invent a response without a label: rejected by the evidence and user requirements.

## Decision 9: Treat the docs site as a linked, separate repository

**Decision**: The implementation plan for this repository includes the README and a patch-ready documentation update. The documentation site lives in the sibling `mdstn-docs` repository, outside this feature's write scope. This feature writes `specs/001-shell-first-auth/docs-site-update.md` with complete replacement content for `content/tools/flint.md`.

**Rationale**:

- The user asked to initialize this project and implement the proposed changes. The primary repository is `flint`.
- Cross-repository writes affect independent history and deployment.
- The deliverable is useful without claiming that the live docs site changed.

**Alternatives considered**:

- Modify `mdstn-docs` in the same change: rejected for scope and ownership.
- Merely list the required changes: rejected. FR-015 requires patch-ready content.

## Decision 10: No new runtime dependency

**Decision**: Keep the existing Go, Cobra, Bubble Tea, and VHS tooling. Do not add a new runtime dependency for the shell protocol or documentation. Add `github.com/creack/pty` v1.1.24 as a Unix-only test dependency for the real terminal integration test.

**Rationale**:

- The existing code already covers the needed functionality.
- A runtime dependency would add release and vulnerability surface.
- The PTY dependency is limited to tests and Unix builds.

**Alternatives considered**:

- Add a shell parser library: rejected. The generated wrapper is fixed code, and shell-level tests can validate it.
- Add a general-purpose PTY abstraction to production code: rejected. It is not needed at runtime.