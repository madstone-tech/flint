package cli

import (
	"io"

	"github.com/spf13/cobra"
)

// shellEnvScript is the Bash/Zsh integration that `flint shellenv` prints. The
// user adds `eval "$(flint shellenv)"` to ~/.bashrc or ~/.zshrc. It defines a
// lazy wrapper. It does not export a token at shell startup.
//
// The wrapper routes explicit output modes, help, version, and known commands
// directly to the binary. For authentication requests on an interactive
// terminal, it sets FLINT_SHELL=1, captures the shell-code payload, validates
// its shape, and evaluates it in the current shell.
const shellEnvScript = `# flint shell integration. Add this to ~/.bashrc or ~/.zshrc:
#   eval "$(flint shellenv)"
#
# flint mints short-term Amazon Bedrock bearer tokens on demand. This wrapper
# is lazy. It does not export a token at shell startup.

# Resolve the real binary before defining the wrapper. A caller can set
# FLINT_BIN first, which the wrapper preserves.
if [ -z "${FLINT_BIN:-}" ]; then
  FLINT_BIN=$(command -v flint)
fi

flint() {
  if [ -z "${FLINT_BIN:-}" ]; then
    printf 'flint: FLINT_BIN is not set\n' >&2
    return 1
  fi

  local _flint_route=auth
  local _flint_arg
  local _flint_prev=
  local _flint_out
  local _flint_status
  local _flint_line
  local _flint_body
  local _flint_token
  local _flint_rest
  local _flint_comment
  local _flint_region
  local _flint_expiry
  local _flint_nl

  _flint_nl=$(printf '\n_')
  _flint_nl=${_flint_nl%_}

  # First pass: output modes, help, version, and an explicit -- always go
  # directly to the binary. Never evaluate their output.
  for _flint_arg in "$@"; do
    case "$_flint_arg" in
      --|--print|--raw|--json|--exec|--help|-h|help|--version|-v|--print=*|--raw=*|--json=*|--exec=*|--help=*|--version=*)
        command "$FLINT_BIN" "$@"
        return $?
        ;;
    esac
  done

  # Second pass: find the first positional token. Skip flags and the values
  # for flags that take one.
  for _flint_arg in "$@"; do
    if [ -n "$_flint_prev" ]; then
      _flint_prev=
      continue
    fi
    case "$_flint_arg" in
      --region|--duration|--log-format)
        _flint_prev=value
        ;;
      -*)
        ;;
      *)
        case "$_flint_arg" in
          auth)
            _flint_route=auth
            ;;
          verify|profiles|shellenv|version|completion|help)
            _flint_route=delegate
            ;;
          *)
            _flint_route=auth
            ;;
        esac
        break
        ;;
    esac
  done

  if [ "$_flint_route" != auth ]; then
    command "$FLINT_BIN" "$@"
    return $?
  fi

  # A pipe, file, or script must not change the current shell.
  if ! test -t 1; then
    command "$FLINT_BIN" "$@"
    return $?
  fi

  _flint_out=$(FLINT_SHELL=1 command "$FLINT_BIN" "$@")
  _flint_status=$?
  if [ "$_flint_status" -ne 0 ]; then
    printf 'flint: authentication failed (exit %s)\n' "$_flint_status" >&2
    return "$_flint_status"
  fi

  # Validate the exact payload shape before eval:
  #   export AWS_BEARER_TOKEN_BEDROCK='bedrock-api-key-<base64>'
  #   # flint: region=<region> expires=<RFC3339>
  _flint_line=${_flint_out%%"$_flint_nl"*}
  _flint_body=${_flint_line#"export AWS_BEARER_TOKEN_BEDROCK='bedrock-api-key-"}
  if [ "$_flint_body" = "$_flint_line" ]; then
    printf 'flint: refusing unexpected authentication output\n' >&2
    return 1
  fi
  case "$_flint_body" in
    *\')
      ;;
    *)
      printf 'flint: refusing unexpected authentication output\n' >&2
      return 1
      ;;
  esac
  _flint_token=${_flint_body%\'}
  case "$_flint_token" in
    ''|*[!A-Za-z0-9+/=]*)
      printf 'flint: refusing malformed authentication token\n' >&2
      return 1
      ;;
  esac

  _flint_rest=${_flint_out#"$_flint_line"}
  case "$_flint_rest" in
    "$_flint_nl"*)
      ;;
    *)
      printf 'flint: refusing incomplete authentication output\n' >&2
      return 1
      ;;
  esac
  _flint_comment=${_flint_rest#"$_flint_nl"}

  case "$_flint_comment" in
    '# flint: region='*' expires='*'')
      _flint_region=${_flint_comment#"# flint: region="}
      _flint_expiry=${_flint_region#*" expires="}
      _flint_region=${_flint_region%%" expires="*}
      case "$_flint_region" in
        ''|*[!a-z0-9-]*)
          printf 'flint: refusing unexpected authentication region\n' >&2
          return 1
          ;;
      esac
      case "$_flint_expiry" in
        ''|*[!0-9A-Za-z:.+-]*)
          printf 'flint: refusing unexpected authentication expiry\n' >&2
          return 1
          ;;
      esac
      ;;
    *)
      printf 'flint: refusing unexpected authentication metadata\n' >&2
      return 1
      ;;
  esac

  eval "$_flint_out"
  _flint_status=$?
  if [ "$_flint_status" -eq 0 ]; then
    printf 'flint: Bedrock token exported into the current shell\n' >&2
  fi
  return "$_flint_status"
}
`

func newShellenvCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shellenv",
		Short: "Print shell integration to eval in your ~/.bashrc or ~/.zshrc",
		Long: `shellenv prints a Bash/Zsh wrapper you can load with:

    eval "$(flint shellenv)"

The wrapper makes bare ` + "`flint`" + ` and ` + "`flint auth`" + ` export a fresh token
into the current shell on an interactive terminal. It does not mint a token at
shell startup. Explicit output modes, help, version, completion, and other
commands pass through to the binary.

The wrapper validates the authentication payload before it evaluates it. It
never evaluates failed or cancelled authentication output.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return writeShellenv(cmd.OutOrStdout())
		},
	}
}

func writeShellenv(w io.Writer) error {
	_, err := io.WriteString(w, shellEnvScript)
	return err
}
