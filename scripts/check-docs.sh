#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

fail=0

check_absent() {
  pattern=$1
  file=$2
  message=$3
  if grep -n -- "$pattern" "$file" >/dev/null 2>&1; then
    printf 'docs: %s\n' "$message" >&2
    grep -n -- "$pattern" "$file" >&2 || true
    fail=1
  fi
}

check_present() {
  pattern=$1
  file=$2
  message=$3
  if ! grep -n -- "$pattern" "$file" >/dev/null 2>&1; then
    printf 'docs: %s\n' "$message" >&2
    fail=1
  fi
}

# README local links. Keep this in the current shell so a missing target fails
# the script. A pipeline would run the loop in a subshell.
targets=$(grep -o '](\./[^)]*)' README.md | sed 's/^](//; s/)$//' || true)
for target in $targets; do
  if [ ! -e "$target" ]; then
    printf 'docs: broken local link: %s\n' "$target" >&2
    fail=1
  fi
done

check_present 'flint auth' README.md 'README must document flint auth'
check_present 'flint shellenv' README.md 'README must document shell integration'
check_present 'docs/assets/picker.gif' README.md 'README must embed the picker GIF'
check_present 'converse' README.md 'README must show a Converse example'
check_absent '^## Project layout' README.md 'README must not contain project layout'
check_absent '^## Logging and exit codes' README.md 'README must not contain the exit-code table'
check_absent 'bedrock-auth()' README.md 'README must not contain the old auth helper'
check_absent 'bedrock-run()' README.md 'README must not contain the old run helper'
check_absent 'model-id \.\.\.' README.md 'README must not contain a placeholder model ID'

if [ "$fail" -ne 0 ]; then
  exit 1
fi

printf 'docs: checks passed\n'