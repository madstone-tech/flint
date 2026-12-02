# Research: Shell-first authentication and focused documentation

## Decision 1: Use an explicit shell handshake

**Decision**: The `flint` shell wrapper sets `FLINT_SHELL=1` only while it invokes the binary. A binary invocation that sees this variable knows that an interactive shell wrapper is present. The wrapper captures the authentication command's stdout, checks its exit status, and evaluates the output only on success.

**Rationale**:

- A child process cannot modify its parent shell. The shell wrapper must perform the assignment.
- The explicit handshake avoids guessing from terminal state. Scripts and command substitutions can call the binary without being treated as an integrated shell.
- A success-only eval prevents Cobra errors, cancellation messages, and usage text from reaching the shell parser.

**Alternatives considered**:

- Infer integration from `stdin` and `stderr` terminal state: rejected. A wrapper can run with redirected output, and a script can run from a terminal.
- Always print the export line: safe, but it cannot make bare `flint` update the current shell.
- Use a temporary file or background agent: rejected. It adds state, cleanup, and a secret-bearing channel.

## Decision 2: Preserve direct binary use as export output

**Decision**: Outside the wrapper, `flint` and `flint auth` keep the useful scriptable behavior: they print the shell export line. They do not claim that they changed the caller's shell. `flint --print` is the explicit form and produces the same export-line contract.

**Rationale**:

- Existing callers can use command substitution or a pipe without a behavior change.
- The shell wrapper remains the only path that can alter the current shell.
- Users get a clear fallback when the integration is absent.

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

**Decision**: The token command has mutually exclusive output modes: `shell` (the wrapper's private exchange format), `print`, `raw`, `json`, and `exec`. The default for direct use is `print`. The wrapper requests `shell` mode. `--print` is an alias for the default direct-use behavior and is accepted by both `flint` and `flint auth`.

`shell` mode writes only the assignment payload intended for the wrapper. It includes the export assignment and optional shell comments. The wrapper performs the eval. The user-facing success message goes to stderr from the wrapper.

**Rationale**:

- A private exchange mode makes the trust boundary explicit.
- A user can inspect the direct output without an unmarked protocol.
- One mode prevents contradictory output flags.

**Alternatives considered**:

- Let the wrapper eval arbitrary stdout: rejected. Future output changes could become shell input.
- Treat `--print` as a required subcommand only: rejected. The user explicitly asked for `flint --print`.

## Decision 5: Keep wrapper code small and POSIX-compatible

**Decision**: `flint shellenv` emits a `flint()` function for Bash and Zsh. The function intercepts `auth` and bare token invocations, supplies `FLINT_SHELL=1`, captures stdout and status, and evals only successful auth output. All non-auth subcommands use `command flint "$@"`.

The wrapper must preserve failure status. It must not use `eval` on a command that failed. It must not echo the captured token. The shell tests will run generated code in a subprocess with a fake `flint` binary, not with live AWS.

**Rationale**:

- `eval` is required to set shell state. The wrapper controls the trust boundary.
- A fake binary makes exit propagation and non-evaluation deterministic.
- `command` prevents recursive function lookup.

**Alternatives considered**:

- Alias-only solution: rejected. Aliases cannot capture, check, and conditionally evaluate output cleanly.
- Separate global functions named `bedrock-auth` and `bedrock-run`: rejected by the clean-break requirement.

## Decision 6: Use a VHS tape for the picker asset

**Decision**: Store a VHS tape and its generated GIF under `docs/assets/`. The tape builds or points to a test binary, sets `AWS_CONFIG_FILE` and `AWS_SHARED_CREDENTIALS_FILE` to isolated fixtures, and avoids network calls. The GIF shows filtering, movement, and selection only. Token generation is not part of the recording.

**Rationale**:

- VHS is installed and can reproduce the asset.
- The picker is a terminal interaction, so a scripted terminal recording is more maintainable than manual capture.
- Isolated profile files prevent real account names from appearing in the asset.

**Alternatives considered**:

- Manual screen recording: rejected. It is not reproducible and may expose host state.
- An asciinema-only recording: rejected. The user asked for a GIF, and the repository does not carry the required playback context.

## Decision 7: Verify the Converse example before publication

**Decision**: Use AWS CLI skeleton and AWS documentation evidence while drafting the example. The final README command must use a real model ID, `--messages` with a user text block, and an explicit `--region`. A live response may replace the sample only after a real call against an account with model access. Otherwise the output is explicitly labeled illustrative and follows the Converse response shape (`output.message.content[].text`, `stopReason`, `usage`, `metrics`).

**Rationale**:

- The repository has no test Bedrock credentials. The sample response cannot be represented as observed without a call.
- Model IDs and response fields must match the service contract.

**Alternatives considered**:

- Keep `--model-id ...`: rejected. It is not runnable.
- Invent a response without a label: rejected by the evidence and user requirements.

## Decision 8: Treat the docs site as a linked, separate repository

**Decision**: The implementation plan for this repository includes the README and a patch-ready documentation update. The documentation site lives in the sibling `mdstn-docs` repository, outside this feature's write scope. This feature records the required docs-site changes and does not modify that repository without an explicit cross-repository request.

**Rationale**:

- The user asked to initialize this project and implement the proposed changes. The primary repository is `flint`.
- Cross-repository writes affect independent history and deployment.

**Alternatives considered**:

- Modify `mdstn-docs` in the same change: rejected for scope and ownership. The plan will give exact target content for a follow-up.

## Decision 9: No new runtime dependency

**Decision**: Keep the existing Go, Cobra, Bubble Tea, and VHS tooling. Do not add a new runtime dependency for the shell protocol or documentation.

**Rationale**:

- The existing code already covers the needed functionality.
- A dependency would add release and vulnerability surface.

**Alternatives considered**:

- Add a shell parser library: rejected. The generated wrapper is fixed code, and shell-level tests can validate it.