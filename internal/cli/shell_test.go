//go:build !windows

package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellWrapperDelegatesExplicitModes(t *testing.T) {
	for _, invocation := range []string{
		"flint --print my-profile",
		"flint --raw my-profile",
		"flint --json my-profile",
		"flint --exec my-profile -- sh -c 'exit 0'",
		"flint --help",
		"flint --version",
		"flint auth --help",
		"flint --print=my-profile",
		"flint --raw=my-profile",
		"flint --json=my-profile",
		"flint --exec=my-profile",
	} {
		t.Run(invocation, func(t *testing.T) {
			h := newShellHarness(t)
			log := h.run(t, invocation)
			if !strings.Contains(log, "args=") {
				t.Fatalf("fake flint was not called:\n%s", log)
			}
			if strings.Contains(log, "FLINT_SHELL=1") {
				t.Errorf("explicit mode must not set FLINT_SHELL:\n%s", log)
			}
		})
	}
}

func TestShellWrapperDelegatesKnownCommands(t *testing.T) {
	for _, invocation := range []string{
		"flint verify some-token",
		"flint profiles",
		"flint version",
		"flint shellenv",
	} {
		t.Run(invocation, func(t *testing.T) {
			h := newShellHarness(t)
			log := h.run(t, invocation)
			if !strings.Contains(log, "args=") {
				t.Fatalf("fake flint was not called:\n%s", log)
			}
			if strings.Contains(log, "FLINT_SHELL=1") {
				t.Errorf("known command must not set FLINT_SHELL:\n%s", log)
			}
		})
	}
}

func TestShellWrapperDelegatesAuthWithoutTerminal(t *testing.T) {
	for _, invocation := range []string{
		"flint",
		"flint auth",
		"flint auth my-profile",
		"flint --region us-east-1",
		"flint auth --region us-east-1",
		"flint --log-format json my-profile",
		"flint my-profile",
	} {
		t.Run(invocation, func(t *testing.T) {
			h := newShellHarness(t)
			log := h.run(t, invocation)
			if !strings.Contains(log, "args=") {
				t.Fatalf("fake flint was not called:\n%s", log)
			}
			if strings.Contains(log, "FLINT_SHELL=1") {
				t.Errorf("non-terminal auth must delegate without the handshake:\n%s", log)
			}
		})
	}
}

// shellHarness runs the generated wrapper in Bash with a fake flint binary.
// stdout is captured, so the wrapper takes its non-terminal delegation path.
type shellHarness struct {
	t      *testing.T
	binDir string
	log    string
}

func newShellHarness(t *testing.T) *shellHarness {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not installed")
	}
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "calls.log")
	fake := filepath.Join(binDir, "flint")
	body := `#!/bin/sh
: > "` + logPath + `"
printf 'args=%s\n' "$*" >> "` + logPath + `"
printf 'FLINT_SHELL=%s\n' "${FLINT_SHELL-}" >> "` + logPath + `"
printf "export AWS_BEARER_TOKEN_BEDROCK='bedrock-api-key-QUJDRA=='\n# flint: region=us-east-1 expires=2030-01-01T00:00:00Z\n"
`
	if err := os.WriteFile(fake, []byte(body), 0o600); err != nil {
		t.Fatalf("write fake flint: %v", err)
	}
	if err := os.Chmod(fake, 0o700); err != nil { //nolint:gosec // executable test fixture
		t.Fatalf("chmod fake flint: %v", err)
	}
	return &shellHarness{t: t, binDir: binDir, log: logPath}
}

func (h *shellHarness) run(t *testing.T, invocation string) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	var script bytes.Buffer
	if err := writeShellenv(&script); err != nil {
		t.Fatalf("writeShellenv: %v", err)
	}
	scriptPath := filepath.Join(t.TempDir(), "shellenv.sh")
	if err := os.WriteFile(scriptPath, script.Bytes(), 0o600); err != nil {
		t.Fatalf("write shellenv script: %v", err)
	}

	cmd := exec.Command(bash, "--noprofile", "--norc", "-c", `
unset AWS_BEARER_TOKEN_BEDROCK FLINT_SHELL
export FLINT_BIN="`+filepath.Join(h.binDir, "flint")+`"
. "`+scriptPath+`"
`+invocation+`
`)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("shell wrapper failed: %v\n%s", err, out)
	}
	logBytes, _ := os.ReadFile(h.log)
	return string(logBytes)
}
