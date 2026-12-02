# CLI Contract: Shell-first authentication

## Commands

| Invocation | Direct binary behavior | Shell-wrapper behavior |
|---|---|---|
| `flint [profile]` | Print export shell code | Export into the current shell when the wrapper stdout is a terminal |
| `flint auth [profile]` | Print export shell code | Export into the current shell when the wrapper stdout is a terminal |
| `flint --print [profile]` | Print export shell code | Delegate without eval |
| `flint --raw [profile]` | Print one token line | Delegate without eval |
| `flint --json [profile]` | Print token, region, and expiry JSON | Delegate without eval |
| `flint --exec PROFILE -- CMD [ARG...]` | Run the child with the token | Delegate without eval |
| `flint verify [token]` | Verify structurally or with `--live` | Delegate without eval |
| `flint profiles` | List profiles | Delegate without eval |
| `flint shellenv` | Print shell integration | Delegate without eval |
| `flint version` | Print build metadata | Delegate without eval |
| `flint --help`, `flint -h`, `flint help` | Print help | Delegate without eval |
| `flint --version`, `flint -v` | Print build metadata | Delegate without eval |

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

The token must not appear in diagnostic logs. In wrapper mode, the shell function captures the token and does not print it. Direct interactive use prints export code and a stderr hint. Direct non-interactive use prints no hint.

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

The shell wrapper returns the original binary status. It must not replace a failure with the status of `eval`, `printf`, or another helper.

## Output Mode Selection

The binary selects its mode in this order:

1. An explicit `--print`, `--raw`, `--json`, or `--exec` flag.
2. `shell` mode when `FLINT_SHELL=1` is present and the command is an authentication request.
3. `print` mode in all other cases.

`FLINT_SHELL=1` is a private handshake. It does not grant additional privileges. It only selects the shell-code output format for the wrapper. The wrapper sets it only after its own stdout terminal check. Command substitution makes the binary stdout a pipe, so the binary must not test stdout to detect the wrapper.

The binary ignores the handshake for non-authentication commands. An explicit output flag takes precedence over the handshake.

## Direct-Use Behavior

Outside the wrapper, `flint` and `flint auth` print export code:

```sh
export AWS_BEARER_TOKEN_BEDROCK='<token>'
# flint: region=<region> expires=<RFC3339>
```

They must not claim that the current shell changed. In an interactive terminal, direct use also prints a stderr hint to install `flint shellenv` or use `flint --print`. Non-interactive use prints no hint. The hint uses the existing stdin and stderr terminal check.

The implementation must quote the assignment safely. The token is base64 with a fixed prefix and does not require expansion, but the assignment must still use single quotes and reject unexpected characters.

## Shell Wrapper Routing

The wrapper routes each invocation before it captures output. It uses `command flint` and never calls itself recursively. Rules run from top to bottom. The first match wins.
| Order | Condition | Wrapper action |
|---|---|---|
| 1 | Any argument is `--` | Delegate without eval |
| 2 | Any argument is `--print`, `--raw`, `--json`, or `--exec` | Delegate without eval |
| 3 | Any argument is `--help`, `-h`, `help`, `--version`, or `-v` | Delegate without eval |
| 4 | First positional token is `auth` | Authentication request |
| 5 | First positional token is a known command name | Delegate without eval |
| 6 | First positional token is not a known command name | Authentication request for that profile |
| 7 | No positional token exists | Authentication request |

Known command names are `auth`, `verify`, `profiles`, `shellenv`, `version`, and `help`.

Positional-token detection must skip flags and their values. Authentication flags include `--region`, `--duration`, `--verbose`, and `--log-format`. `--verbose` may appear before or after the profile. `--log-format` consumes its value. The wrapper must not mistake a flag value for a profile.

Reserved command names take precedence in bare `flint NAME` routing. Bare `flint verify` runs the verify command, not a profile named `verify`. `flint auth verify` authenticates the profile named `verify` because `auth` establishes the authentication context.

The wrapper does not need an "unknown subcommand" route. The root command accepts a profile argument. A misspelled command name is treated as a profile by the existing CLI contract.

## Shell Wrapper Protocol

The generated wrapper follows these steps:

1. Route the invocation with the table above. Delegate non-authentication requests with `command flint "$@"`.
2. For an authentication request, test the wrapper's own stdout with `[ -t 1 ]`. If stdout is not a terminal, delegate without eval.
3. Set `FLINT_SHELL=1` only for the binary invocation. Capture stdout with command substitution. Leave stderr attached to the terminal for the picker and diagnostics.
4. Capture the binary status immediately. On non-zero status, discard the output, write a non-secret failure message to stderr, and return the original status.
5. On success, validate that the output is one `export AWS_BEARER_TOKEN_BEDROCK='bedrock-api-key-...` assignment and an optional `# flint:` comment. Reject malformed output without eval.
6. Evaluate the validated shell code in the current shell.
7. Return the eval status. On eval success, print a non-secret confirmation to stderr.

The wrapper must not evaluate error output, help output, version output, or cancellation output. It must not echo the captured token. It must not run authentication at shell startup.

## Verification Hooks

- Unit tests assert mode precedence, direct output formats, handshake behavior, and exit-code mapping.
- Shell subprocess tests source generated integration and substitute a fake `flint` binary.
- Routing tests cover bare auth, `auth`, explicit modes, help, version, known commands, non-flag profile names, global flags, flag values, reserved names, and redirected stdout.
- Shell tests assert eval success, no eval on failure, malformed payload rejection, and preserved statuses.
- A Unix-only PTY test builds the real binary, opens Bash with isolated AWS files, drives the picker, and verifies the current-shell environment variable. It uses no network.
- Integration tests retain the fake AWS resolver.
- Documentation validation checks the README command shape and the absence of secrets and placeholders.