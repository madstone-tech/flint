# Verification: Shell-first authentication

## Environment

- Date: 2026-12-02
- Host: macOS arm64
- Go: 1.24.0
- Shells: Bash 5.3.0, Zsh
- AWS: synthetic credentials and a fake `credential_process`; no network calls

## Automated tests

- `go test ./...`: PASS
- `go test -race ./...`: PASS
- `task ci`: PASS
- Implementation commit: a4d5cb2ee5
- CI portability fix: 4517ecdc30
- `go vet ./...`: PASS
- `golangci-lint run`: PASS
- `vhs validate docs/assets/picker.tape`: PASS
- `sh scripts/check-docs.sh`: PASS
- `git diff --check`: PASS

## CI matrix

The PR workflow passed on Ubuntu, macOS, and Windows after the portability fix.
Shell-only tests use `//go:build !windows`.

## GIF inspection

- Source: `docs/assets/picker.tape`
- Output: `docs/assets/picker.gif` (1100x620, 60 KB)
- Extracted frames: 10, 45, and 90 with ffmpeg.
- Rendered the extracted frames with a local terminal image renderer. The
  picker is visible with the profile list and filter text. The frames are not
  blank. OCR is not reliable at the GIF font size.
- The VHS commands contain no token values, real account names, or host paths.
- The tape uses `flint > /dev/null` and isolated AWS fixtures.

## Manual checks

- `flint --help` and `flint shellenv` produce the new command surface.
- Shell syntax checks run in `TestShellScriptSyntax` for Bash and Zsh.
- The Unix PTY test builds the real binary, drives the picker, verifies the
  current-shell export, and proves a child receives the token.
- The PTY test also verifies that token material does not appear in terminal
  output.
- The PTY test verifies that malformed payload output is rejected without eval.
- The PTY test verifies that the wrapper preserves the binary exit status.

## Limits

- The Converse response in the README is illustrative, not observed.
- The docs-site replacement is patch-ready but not published to the sibling
  repository in this feature.
