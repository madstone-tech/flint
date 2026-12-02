# CLI Contract: Shell-first authentication

## Commands

| Invocation | Direct binary behavior | Shell-wrapper behavior |
|---|---|---|
| `flint [profile]` | Print export shell code | Export into the current shell in an interactive terminal |
| `flint auth [profile]` | Print export shell code | Export into the current shell in an interactive terminal |
| `flint --print [profile]` | Print export shell code | Delegate to the binary without eval |
| `flint --raw [profile]` | Print one token line | Delegate to the binary without eval |
| `flint --json [profile]` | Print token, region, and expiry JSON | Delegate to the binary without eval |
| `flint --exec PROFILE -- CMD [ARG...]` | Run the child with the token in its environment | Delegate to the binary |
| `flint verify [token]` | Verify structurally or with `--live` | Delegate to the binary |
| `flint profiles` | List profiles | Delegate to the binary |
| `flint shellenv` | Print shell integration | Delegate to the binary |
| `flint version` | Print build metadata | Delegate to the binary |

`[profile]` is optional. With no profile:

- An interactive terminal uses the profile picker.
- A non-interactive session uses the default AWS credential chain.

## Token Flags

These flags are accepted by the root authentication command and `flint auth`:

| Flag | Meaning |
|---|---|
| `--print` | Print export shell code; this is the direct-use default |
| `--raw` | Print only the token |
| `--json` | Print token, region, and expiry JSON |
| `--exec` | Run the command after `--` with the token in its environment |
| `--region REGION` | Override the profile or environment region |
| `--duration DURATION` | Request a lifetime, clamped to 5 minutes through 12 hours |

`--print`, `--raw`, `--json`, and `--exec` are mutually exclusive.

## Output Channels

| Stream | Allowed content |
|---|---|
| stdout | The selected output payload: export code, token, JSON, or child output |
| stderr | Picker, diagnostics, errors, hints, and wrapper success confirmation |

The token must not appear in diagnostic logs. In wrapper mode, the token is captured by the shell function and is not printed. The user-facing success message goes to stderr after eval succeeds.

## Exit Codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Generic error |
| 2 | Invalid invocation |
| 3 | Credentials or region resolution failed |
| 4 | Token invalid, expired, or rejected |
| 130 | User cancelled |
| Child status | `flint --exec` returns the child's exit status |

The shell wrapper returns the original status. It must not replace a failure with the status of `eval`, `printf`, or another helper.

## Direct-Use Behavior

Outside the shell wrapper, `flint` and `flint auth` print export code. They must not claim that the current shell changed. Help and documentation must direct current-shell users to install `flint shellenv`.

The direct export form is equivalent to:

```sh
export AWS_BEARER_TOKEN_BEDROCK='<token>'
# flint: region=<region> expires=<RFC3339>
```

The implementation must quote the assignment safely. The token is base64 with a fixed prefix and does not require expansion, but the assignment must still use single quotes and reject unexpected characters.

## Shell Wrapper Protocol

The generated wrapper is an implementation contract between `shellenv` and the binary.

1. Detect an authentication invocation: no subcommand or `auth`.
2. If stdout is not a terminal, delegate directly with `command flint "$@"`. This keeps pipes, files, and scripts from changing the current shell.
3. If stdout is a terminal, run the binary with `FLINT_SHELL=1` in its environment and capture stdout.
4. On non-zero status, discard the captured output, write a failure message to stderr, and return the original status.
5. On success, evaluate the captured output in the current shell.
6. Return the eval status and print a non-secret confirmation on stderr.

The wrapper must not use `eval` for `--print`, `--raw`, `--json`, `--exec`, or any non-authentication subcommand.

## Verification Hooks

- Unit tests assert direct output formats and exit-code mapping.
- Shell subprocess tests source generated integration and substitute a fake `flint` binary.
- Shell tests assert eval success, no eval on failure, no eval when stdout is redirected, and preserved statuses.
- Integration tests retain the fake AWS resolver.
- Documentation validation checks the README command shape and the absence of secrets and placeholders.