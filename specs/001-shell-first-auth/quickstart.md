# Quickstart Validation: Shell-first authentication

## Prerequisites

- Go 1.24 or later.
- Bash and Zsh for shell-wrapper validation.
- A Unix host for the PTY end-to-end test.
- The Task runner for the repository CI command.
- VHS for the picker recording.
- An AWS profile with Bedrock model access only for the optional live Converse check.

## 1. Validate the command contract

Build a test binary:

```sh
go build -o /tmp/flint-test ./cmd/flint
```

Run the focused command tests:

```sh
go test ./internal/cli ./internal/token ./internal/ui ./internal/awsprofiles ./internal/awsconf
```

Expected results:

- `flint --print` and direct `flint` emit the export form in non-wrapper tests.
- `flint --raw` emits one token line.
- `flint --json` emits valid JSON with `token`, `region`, and `expires`.
- `flint auth` uses the same fake resolver path as the root command.
- `--exec` preserves child success and failure statuses.
- Direct interactive use prints a stderr hint. Non-interactive use prints no hint.
- Logs contain metadata but no token.

## 2. Validate the shell wrapper

Run the shell integration tests:

```sh
go test ./internal/cli -run 'TestShell|TestIntegration' -count=1
```

The test harness must source the generated `shellenv` output with a fake `flint` binary on `PATH`. It must verify:

1. Successful interactive authentication sets `AWS_BEARER_TOKEN_BEDROCK` in the shell under test.
2. A failed authentication does not execute eval and preserves the exit code.
3. Picker cancellation exits 130 and leaves the variable unset.
4. `flint --print` does not eval through the wrapper.
5. Redirected stdout delegates to the binary and does not change shell state.
6. `verify`, `profiles`, `version`, `shellenv`, help, and version flags pass through to the binary.
7. Explicit output modes and `--` markers pass through to the binary.
8. Non-flag profile names and authentication flag values route correctly.
9. Reserved command names follow the documented behavior.
10. Malformed shell-code output is rejected without eval.

## 3. Validate the real terminal flow

Run the Unix PTY test:

```sh
go test ./internal/cli -run TestShellIntegrationPTY -count=1 -v
```

The test builds the real binary in a temporary directory and opens Bash at 120x30 through a PTY with a 30-second timeout. It starts the shell through a `TestMain` helper process. It uses isolated synthetic AWS files. It must:

1. Source the generated shell integration.
2. Run bare `flint`.
3. Wait for the picker and select the fixed profile with Enter.
4. Verify that `AWS_BEARER_TOKEN_BEDROCK` is set in the shell.
5. Run `sh -c 'test -n "$AWS_BEARER_TOKEN_BEDROCK"'` to verify that a child receives the token.
6. Verify that the token value did not appear in terminal output.

The test must make no network call.

## 4. Validate the picker recording

Run the VHS tape with isolated AWS files:

```sh
vhs docs/assets/picker.tape
```

Expected results:

- `docs/assets/picker.gif` is regenerated.
- The animation shows filtering, movement, and selection.
- The recording uses `flint > /dev/null`, so no token appears.
- The frame contains no real account name, token, credential, or user home path.
- The README image resolves and plays.

## 5. Validate the README and docs-site content

Inspect the README in a Markdown preview. Verify:

- The quickstart shows `eval "$(flint shellenv)"` before `flint`.
- Bare `flint` is the common authentication flow.
- `flint --print`, `--raw`, `--json`, and `--exec` are documented.
- The Converse example has no `...` placeholders.
- The example uses the shape verified by the AWS CLI skeleton and service documentation.
- The sample output has the `output`, `stopReason`, `usage`, and `metrics` fields, or it is marked as illustrative when not observed.
- The project-layout and exit-code-table sections are absent.
- Links to the docs site cover the removed reference material.

Check `specs/001-shell-first-auth/docs-site-update.md` against `content/tools/flint.md` in the docs repository. The file must be patch-ready. Do not apply it in this feature.

Optional live check:

```sh
flint --exec PROFILE -- aws bedrock-runtime converse \
  --model-id MODEL_ID \
  --messages '[{"role":"user","content":[{"text":"Hello"}]}]' \
  --region us-east-1
```

Replace `PROFILE` and `MODEL_ID` with values available in the test account. Do not commit the live response if it contains account-specific data.

## 6. Run the repository checks

```sh
task ci
```

Expected results:

- Formatting and `go vet` pass.
- `golangci-lint` passes.
- `go test ./...` passes. The CI workflow also runs `go test -race ./...`.
- The binary builds.
- `git diff --check` passes.