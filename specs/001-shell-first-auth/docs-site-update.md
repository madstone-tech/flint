# Docs-site update: `content/tools/flint.md`

Replace the contents of `mdstn-docs/content/tools/flint.md` with the following.
Keep the frontmatter and update the version when the release ships.

---

````markdown
---
title: "flint"
description: "Issue temporary Amazon Bedrock bearer tokens from an AWS profile."
weight: 4
version: "0.1.0"
---

[GitHub →](https://github.com/madstone-tech/flint)

`flint` is a small CLI that issues temporary Amazon Bedrock bearer tokens from
an AWS profile. It works like the `assume` command from
[granted.dev](https://granted.dev), but it issues a Bedrock API key instead of
raw AWS credentials.

## What flint does

A Bedrock short-term API key is not a server-issued resource. It is a SigV4
query-presigned request against `bedrock.amazonaws.com`. flint base64-encodes
that request and adds the prefix `bedrock-api-key-`. The token comes from the
credentials your profile resolves to:

1. Resolve credentials through the standard AWS configuration chain (static
   keys, SSO, `assume-role`, environment variables).
2. SigV4 query-presign the `CallWithBearerToken` action for your region.
3. Encode the result into the `bedrock-api-key-...&Version=1` token format.

The token inherits the permissions of the resolved principal, is locked to the
region flint signed it for, and is valid for the shortest of three values:
`--duration`, 12 hours, and the time left on the credentials (with a 5-minute
floor). flint makes no privileged "issue key" API call. It derives the token on
the client.

## Install

```bash
# Homebrew (macOS and Linux)
brew install --cask madstone-tech/tap/flint

# Go
go install github.com/madstone-tech/flint/cmd/flint@latest
```

Or download an archive from
[GitHub Releases](https://github.com/madstone-tech/flint/releases) and put
`flint` on your `PATH`. Confirm the install with `flint --version`.

## Authenticate the current shell

Install the shell integration once. It supports Bash and Zsh:

```bash
eval "$(flint shellenv)"
```

Add that line to `~/.bashrc` or `~/.zshrc`. The integration is lazy. It does not
mint a token at shell startup.

Run `flint` with no profile in an interactive terminal. flint opens a filterable
profile picker. Select a profile, and the wrapper exports
`AWS_BEARER_TOKEN_BEDROCK` into the current shell.

You can also name a profile:

```bash
flint auth my-profile
```

Without shell integration, `flint` and `flint auth` print the export line. They
do not change the current shell. Interactive use also prints a stderr hint.

## Other output modes

```bash
flint --print my-profile       # print a shell export line
flint --raw my-profile         # print the token only
flint --json my-profile        # {"token":...,"region":...,"expires":...}
flint --region us-west-2 my-profile
flint --duration 1h my-profile
flint --exec my-profile -- python app.py
```

With `--exec`, flint puts the token in the child process environment only. It
propagates the child command's exit code, so it acts as a transparent wrapper.
It keeps the token out of your shell history.

## Interactive profile picker

Run `flint` with no profile argument in an interactive terminal. flint opens a
filterable picker listing the profiles from `~/.aws/config` and
`~/.aws/credentials`:

```bash
flint                 # pick a profile and export into the current shell
flint auth my-profile # name a profile explicitly
```

Type part of a profile name to filter, use the arrow keys to move, Enter to
select, and Esc to cancel. flint draws the picker on stderr. Without a
terminal, flint skips the picker. In that case, give a profile argument, or
flint uses the default credential chain.

## Shell integration

Add the wrapper to your `~/.bashrc` or `~/.zshrc`:

```bash
eval "$(flint shellenv)"
```

The wrapper handles these commands:

```bash
flint                  # authenticate the current shell
flint auth my-profile  # authenticate a named profile
flint --print          # print an export line
flint --raw            # print only the token
flint --json           # print token metadata
flint --exec PROFILE -- COMMAND
```

The wrapper routes help, version, output modes, and other commands directly to
the binary. It validates the authentication payload before it evaluates it. It
never evaluates failed, cancelled, help, or version output. It preserves the
binary exit code.

Bare `flint NAME` gives command names precedence. Use `flint auth NAME` for a
profile named `verify`, `profiles`, `shellenv`, `version`, or `help`.

List the profiles flint can see with `flint profiles` (alias `ls`), one per
line.

## Verifying a token

`flint verify` checks a token in two tiers.

The **structural check** runs offline and makes no AWS call. flint decodes the
token and confirms the `bedrock-api-key-` prefix, the base64 payload, the
`&Version=1` suffix, the `bedrock.amazonaws.com` host, the SigV4 parameters,
the region, and the signature window:

```bash
flint --raw my-profile | flint verify
```

```text
structure: valid
  region:    us-east-1
  action:    CallWithBearerToken
  issued:    2026-10-29T15:00:00Z
  expires:   2026-10-30T03:00:00Z (in 11h59m)
```

The **live check** adds `--live`. It calls `ListFoundationModels` with the token
to confirm Bedrock accepts it. The region must match the region flint signed
the token for:

```bash
flint --raw my-profile | flint verify --live
# live:      accepted by Bedrock (HTTP 200) in us-east-1
```

flint reads the token from the positional argument first, then from piped
stdin, then from the `AWS_BEARER_TOKEN_BEDROCK` environment variable. `verify`
exits non-zero when the token is invalid, expired, or rejected, so it works in
scripts. flint also detects a long-term Bedrock API key and reports that it
handles short-term tokens only.

## Logging and exit codes

flint is quiet by default. Pass `--verbose` for step-by-step diagnostic logs on
stderr, and `--log-format json` for machine-readable logs. The logs carry only
metadata (profile, region, expiry, output mode), never the token or any secret.

Commands return stable exit codes, so scripts can branch on a failure:

| Code | Meaning |
|------|---------|
| 0 | success |
| 1 | generic error |
| 2 | bad invocation (flags or arguments, or no token to verify) |
| 3 | flint could not resolve credentials or a region |
| 4 | the token is invalid, expired, or rejected |
| 130 | the user cancelled (for example, the picker closed) |

An error prints a one-line message, with a `hint:` line for the next step where
it is useful. When a profile is not signed in, the hint is
`aws sso login --profile X`.

## CLI reference

| Command | Description |
|---------|-------------|
| `flint [profile]` | Authenticate the current shell, or print an export line |
| `flint auth [profile]` | Explicit authentication command |
| `flint --print [profile]` | Print a shell export line |
| `flint verify [token]` | Validate a token structurally, or with `--live` |
| `flint profiles` (alias `ls`) | List the discovered AWS profiles |
| `flint shellenv` | Print the shell wrapper for `eval "$(flint shellenv)"` |
| `flint version` | Print the build metadata |

**Flags on authentication commands:**

| Flag | Description |
|------|-------------|
| `--print` | Print the shell export line |
| `--raw` | Print the token only |
| `--json` | Print `{"token":...,"region":...,"expires":...}` |
| `--region <region>` | Set the region (otherwise resolved from the profile) |
| `--duration <dur>` | Set the token lifetime, clamped to 5m–12h |
| `--exec -- <cmd>` | Run a command with the token in its environment |
| `--verbose` | Step-by-step diagnostic logs on stderr |
| `--log-format <text\|json>` | Choose the log format |
| `--version` | Print build metadata |

**`verify` flag:** `--live` probes Bedrock with `ListFoundationModels` to
confirm acceptance.

## Troubleshooting

### `flint` does not change the current shell

Install the shell integration:

```bash
eval "$(flint shellenv)"
```

Without the wrapper, `flint` prints an export line. It cannot change the parent
shell from a child process.

### `flint` prints an export line in a script

This is expected. The wrapper changes the shell only on an interactive
terminal. Use `--print` in scripts, or evaluate the output explicitly.

### A profile name matches a command name

Bare `flint NAME` routes known command names to the command. Use
`flint auth NAME` for a profile named `verify`, `profiles`, `shellenv`,
`version`, or `help`.

### The wrapper rejects authentication output

The wrapper accepts only the expected assignment and metadata comment. It
rejects malformed output before eval. Run `flint --print` to inspect the
export line. If the problem continues, report an issue with the command and
error text. Do not post the token.

## Notes

- The Bedrock SDKs and the AWS CLI read the
  `AWS_BEARER_TOKEN_BEDROCK` environment variable.
- You cannot refresh or extend a token. When a token expires, generate a new
  one.
- Store tokens in a safe place and do not log them. `--exec` keeps the token
  out of your shell history.

flint is MIT-licensed and maintained in the
[madstone-tech](https://github.com/madstone-tech/flint) GitHub org. For issues
and feature requests, visit the
[GitHub repository](https://github.com/madstone-tech/flint/issues).
```
````
