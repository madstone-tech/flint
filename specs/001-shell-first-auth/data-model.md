# Data Model: Shell-first authentication and focused documentation

## Authentication Request

The input to the Cobra-free token workflow.

| Field | Meaning | Validation |
|---|---|---|
| Profile | Requested AWS shared-config profile | Empty means the default AWS credential chain, unless the picker selects a profile |
| Region | Explicit region override | Empty means resolve from profile or environment |
| Duration | Requested token lifetime | Clamped to the existing 5-minute floor and 12-hour cap |
| Mode | `print`, `shell`, `raw`, `json`, or `exec` | Exactly one mode |
| ExecArgv | Child command and arguments | Required and non-empty in `exec` mode; follows `--` |

## Authentication Session

The result of profile selection and credential resolution.

| Field | Meaning | Source |
|---|---|---|
| Profile | Profile used to resolve credentials | Request, picker, or empty for default chain |
| Credentials | AWS credentials used for signing | `awsconf.Resolver` |
| Region | Region the token is locked to | `awsconf.Resolver` |
| Requested expiry | Clamped requested lifetime | Request |
| Effective expiry | Earlier of requested expiry and credential expiry | Session calculation |
| Token | Derived short-term Bedrock bearer token | `token.Generate` |
| Mode | Output mode carried from the request | Request |

**State transitions**:

```text
received -> profile-selected -> credentials-resolved -> token-minted -> output-complete
          \-> cancelled                                  \-> failed
```

- `cancelled` and `failed` must not produce a success payload.
- Cancellation exits with 130. Credential failures exit with 3.
- `output-complete` writes only the selected output format.

## Authentication Output

The externally observable result of a successful session.

| Mode | Stdout contract | Shell effect |
|---|---|---|
| `print` | Export assignment plus optional non-secret region and expiry comment | None until the caller evaluates it |
| `shell` | Private shell-code exchange for the wrapper | The wrapper evals on success |
| `raw` | One token line | None |
| `json` | JSON object with `token`, `region`, and `expires` | None |
| `exec` | Child stdout and stderr pass through | Token is limited to the child environment |

**Validation rules**:

- The token must have the `bedrock-api-key-` prefix before it enters shell code.
- `shell` mode must contain only the assignment and non-secret comments.
- `raw` mode must contain no extra text.
- `json` mode must not include AWS credential fields.
- `exec` mode must not write the token to the parent environment or stdout.

## Shell Integration

The user-installed wrapper contract.

| Field | Meaning |
|---|---|
| Binary path | Resolved through `command flint` to avoid recursion |
| Trigger | Bare `flint [profile]` and `flint auth [profile]` in a supported shell |
| Routing | First-match rules for auth, known commands, explicit modes, help, version, and profiles |
| Handshake | `FLINT_SHELL=1` in the binary's environment |
| Terminal check | The wrapper checks its own stdout before it starts capture |
| Captured output | Successful authentication shell code |
| Payload validation | One quoted export assignment and an optional non-secret comment |
| Status | Original binary or child exit code |

**State transitions**:

```text
invoked -> delegated (non-auth command)
        -> auth-running -> eval-success -> current-shell-updated
                        -> failed-or-cancelled -> shell-unchanged
```

- No token mint at shell startup.
- No eval when the binary exits non-zero.
- No eval when payload validation fails.
- No token echo on success or failure.
- Preserve the original exit status.
- Support Bash and Zsh.

## Picker Recording

A documentation asset, not a runtime entity.

| Field | Meaning |
|---|---|
| Tape source | VHS script under `docs/assets/` |
| GIF output | Rendered animation referenced by the README |
| AWS config fixture | Isolated test profiles in a temporary directory |
| AWS credentials fixture | Synthetic test profile names and credentials |
| Display flow | Filter, move selection, select a profile |

**Validation rules**:

- No real account IDs, credentials, tokens, or host home paths.
- The GIF must play from the README.
- The tape must reproduce the GIF without network access.