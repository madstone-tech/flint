# Quickstart Validation: Shell-first authentication

## Prerequisites

- Go 1.24 or later.
- Bash and Zsh for shell-wrapper validation.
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
- Logs contain metadata but no token.

## 2. Validate the shell wrapper

Run the shell integration test suite:

```sh
go test ./internal/cli -run 'TestShell|TestIntegration' -count=1
```

The test harness must source the generated `shellenv` output with a fake `flint` binary on `PATH`. It must verify:

1. Successful interactive authentication sets `AWS_BEARER_TOKEN_BEDROCK` in the shell under test.
2. A failed authentication does not execute eval and preserves the exit code.
3. Picker cancellation exits 130 and leaves the variable unset.
4. `flint --print` does not eval through the wrapper.
5. Redirected stdout delegates to the binary and does not change shell state.
6. `verify`, `profiles`, `version`, and `shellenv` pass through to the binary.

## 3. Validate the picker recording

Run the VHS tape with isolated AWS files:

```sh
vhs docs/assets/picker.tape
```

Expected results:

- `docs/assets/picker.gif` is regenerated.
- The animation shows filtering, movement, and selection.
- The frame contains no real account name, token, credential, or user home path.
- The README image resolves and plays.

## 4. Validate the README workflow

Inspect the README in a Markdown preview. Verify:

- The quickstart shows `eval "$(flint shellenv)"` before `flint`.
- Bare `flint` is the common authentication flow.
- `flint --print`, `--raw`, `--json`, and `--exec` are documented.
- The Converse example has no `...` placeholders.
- The example uses the shape verified by the AWS CLI skeleton and service documentation.
- The sample output has the `output`, `stopReason`, `usage`, and `metrics` fields, or it is marked as illustrative when not observed.
- The project-layout and exit-code-table sections are absent.
- Links to the docs site cover the removed reference material.

Optional live check:

```sh
flint --exec PROFILE -- aws bedrock-runtime converse \
  --model-id MODEL_ID \
  --messages '[{"role":"user","content":[{"text":"Hello"}]}]' \
  --region us-east-1
```

Replace `PROFILE` and `MODEL_ID` with values available in the test account. Do not commit the live response if it contains account-specific data.

## 5. Run the repository checks

```sh
task ci
```

Expected results:

- Formatting and `go vet` pass.
- `golangci-lint` passes.
- `go test ./...` passes. The CI workflow also runs `go test -race ./...`.
- The binary builds.
- `git diff --check` passes.