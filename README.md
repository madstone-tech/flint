# flint

[![CI](https://github.com/madstone-tech/flint/actions/workflows/ci.yml/badge.svg)](https://github.com/madstone-tech/flint/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

flint issues temporary Amazon Bedrock bearer tokens from an AWS profile. Use it to authenticate a shell or run one command with a Bedrock token.

## Install

```sh
# Homebrew (macOS and Linux)
brew install --cask madstone-tech/tap/flint

# Go
go install github.com/madstone-tech/flint/cmd/flint@latest

# From source
git clone https://github.com/madstone-tech/flint.git
cd flint && task build   # or: go build -o flint ./cmd/flint
```

Confirm the install:

```sh
flint --version
```

## Authenticate the current shell

Install the shell integration once. It supports Bash and Zsh:

```sh
eval "$(flint shellenv)"
```

Add that line to `~/.bashrc` or `~/.zshrc`. The integration is lazy. It does not mint a token when the shell starts.

Run `flint` with no profile in an interactive terminal. flint opens a filterable profile picker. Select a profile, and the wrapper exports `AWS_BEARER_TOKEN_BEDROCK` into the current shell.

![flint profile picker](docs/assets/picker.gif)

You can also name a profile:

```sh
flint auth my-profile
```

Use the token with the AWS CLI or a Bedrock SDK:

```sh
aws bedrock-runtime converse \
  --model-id anthropic.claude-sonnet-4-5-20250929-v1:0 \
  --messages '[{"role":"user","content":[{"text":"Hello from flint"}]}]' \
  --region us-east-1
```

Example output (illustrative):

```json
{
  "output": {
    "message": {
      "role": "assistant",
      "content": [
        {
          "text": "Hello! How can I help you?"
        }
      ]
    }
  },
  "stopReason": "end_turn",
  "usage": {
    "inputTokens": 12,
    "outputTokens": 9,
    "totalTokens": 21
  },
  "metrics": {
    "latencyMs": 800
  }
}
```

The model ID must be available in your account and region. The example output is illustrative. It is not a captured response.

## Other output modes

```sh
flint --print my-profile       # print a shell export line
flint --raw my-profile         # print only the token
flint --json my-profile        # print token, region, and expiry JSON
flint --exec my-profile -- aws bedrock-runtime converse \
  --model-id anthropic.claude-sonnet-4-5-20250929-v1:0 \
  --messages '[{"role":"user","content":[{"text":"Hello"}]}]' \
  --region us-east-1
```

`--exec` puts the token in the child process environment only. It does not change the parent shell. It propagates the child exit code.

Without shell integration, `flint` and `flint auth` print the export line. Interactive use also prints a stderr hint. They do not change the current shell.

## Profiles and verification

```sh
flint profiles                 # list profiles from ~/.aws/config and ~/.aws/credentials
flint --raw my-profile | flint verify
flint --raw my-profile | flint verify --live
```

`verify` checks the token structure offline. `--live` calls `ListFoundationModels` in the token region.

## Token properties

- Tokens are short-term and region-locked.
- Token lifetime is the shortest of `--duration`, 12 hours, and the remaining credential lifetime.
- `--duration` is clamped to a 5-minute floor.
- Tokens cannot be refreshed. Generate a new token when one expires.
- flint derives the token locally. It makes no privileged key-issuing API call.
- Logs never contain the token or AWS credential secrets.

## Reference

- [CLI reference and exit codes](https://docs.mdstn.dev/tools/flint)
- [AWS Bedrock API keys](https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html)
- [Changelog](CHANGELOG.md)

## License

[MIT](LICENSE) © MADSTONE TECHNOLOGY™

flint and MADSTONE TECHNOLOGY™ are trademarks of MADSTONE TECHNOLOGY. The MIT license covers the source code. It does not grant rights to use the MADSTONE TECHNOLOGY name or marks.