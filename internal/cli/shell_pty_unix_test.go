//go:build unix

package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

type ptyRead struct {
	data []byte
	err  error
}

// TestShellIntegrationPTY drives the real binary, shell wrapper, and picker
// through a terminal. The AWS profile uses a fake credential_process, so the
// test makes no network call.
func TestShellIntegrationPTY(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}

	binDir := t.TempDir()
	buildTestBinary(t, binDir)

	home := t.TempDir()
	awsDir := t.TempDir()
	credentialProcess := filepath.Join(awsDir, "credential-process.sh")
	writeExecutable(t, credentialProcess, `#!/bin/sh
printf '%s\n' '{"Version":1,"AccessKeyId":"AKID","SecretAccessKey":"SECRET"}'
`)
	configPath := filepath.Join(awsDir, "config")
	writeTestFile(t, configPath, "[profile flint-test]\nregion = us-east-1\ncredential_process = "+credentialProcess+"\n")

	tty, reads := startTestShell(t, bash, binDir, home, []string{
		"AWS_CONFIG_FILE=" + configPath,
		"AWS_SHARED_CREDENTIALS_FILE=" + filepath.Join(awsDir, "credentials"),
		"AWS_EC2_METADATA_DISABLED=true",
	})
	defer stopTestShell(tty)

	runShellCommand(t, tty, reads, "eval \"$(flint shellenv)\"", "FLINT_SHELL_READY")
	runShellCommand(t, tty, reads, "flint", "")

	output := waitForPTY(t, reads, "flint-test", 15*time.Second)
	if !strings.Contains(output, "flint-test") {
		t.Fatalf("picker did not list the test profile: %s", safeTerminalTail(output))
	}

	writePTY(t, tty, "\r")
	output = waitForPTY(t, reads, "Bedrock token exported", 15*time.Second)
	if !strings.Contains(output, "Bedrock token exported") {
		t.Fatalf("wrapper did not report success: %s", safeTerminalTail(output))
	}

	output = runShellCommand(t, tty, reads,
		"sh -c 'test -n \"$AWS_BEARER_TOKEN_BEDROCK\"' && printf 'CHILD_TOKEN_OK\\n'",
		"CHILD_CHECK_DONE")
	if !strings.Contains(output, "CHILD_TOKEN_OK") {
		t.Fatalf("child did not receive token: %s", safeTerminalTail(output))
	}
	if strings.Contains(output, "bedrock-api-key-") {
		t.Fatalf("terminal output exposed token material: %s", safeTerminalTail(output))
	}

	runShellCommand(t, tty, reads, "exit", "")
}

func TestShellIntegrationPTYRejectsMalformedPayload(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	binDir := t.TempDir()
	buildTestBinary(t, binDir)

	fake := filepath.Join(t.TempDir(), "fake-flint")
	writeExecutable(t, fake, "#!/bin/sh\nprintf 'not shell code\\n'\n")

	tty, reads := startTestShell(t, bash, binDir, t.TempDir(), []string{
		"FLINT_BIN=" + fake,
	})
	defer stopTestShell(tty)
	runShellCommand(t, tty, reads, "eval \"$(flint shellenv)\"", "FLINT_SHELL_READY")

	writePTY(t, tty, "flint\n")
	output := waitForPTY(t, reads, "refusing", 10*time.Second)
	if !strings.Contains(output, "refusing") {
		t.Fatalf("wrapper accepted malformed payload: %s", safeTerminalTail(output))
	}
	runShellCommand(t, tty, reads, "printf 'SHELL_OK\\n'", "SHELL_OK")
}

func TestShellIntegrationPTYPreservesFailureStatus(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	binDir := t.TempDir()
	buildTestBinary(t, binDir)

	fake := filepath.Join(t.TempDir(), "fake-flint")
	writeExecutable(t, fake, "#!/bin/sh\nprintf 'auth error\\n'\nexit 7\n")

	tty, reads := startTestShell(t, bash, binDir, t.TempDir(), []string{
		"FLINT_BIN=" + fake,
	})
	runShellCommand(t, tty, reads, "eval \"$(flint shellenv)\"", "FLINT_SHELL_READY")
	writePTY(t, tty, "flint\n")
	output := waitForPTY(t, reads, "exit 7", 10*time.Second)
	if !strings.Contains(output, "exit 7") {
		t.Fatalf("wrapper did not report the original status: %s", safeTerminalTail(output))
	}
	runShellCommand(t, tty, reads, "printf 'STATUS=%s\\n' \"$?\"", "STATUS=7")
}

func startTestShell(t *testing.T, bash, binDir, home string, extraEnv []string) (*os.File, chan ptyRead) {
	t.Helper()
	cmd := exec.Command(bash, "--noprofile", "--norc", "-i")
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"PATH="+binDir+":"+os.Getenv("PATH"),
		"TERM=xterm-256color",
		"PS1=PROMPT> ",
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 30, Cols: 120})
	if err != nil {
		t.Fatalf("start PTY: %v", err)
	}
	reads := make(chan ptyRead, 128)
	go readPTY(tty, reads)
	t.Cleanup(func() {
		_ = tty.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_, _ = cmd.Process.Wait()
	})
	return tty, reads
}

func stopTestShell(tty *os.File) {
	_ = tty.Close()
}

// runShellCommand sends a command and then a marker. The marker is split into
// two printf arguments so terminal echo cannot satisfy the wait. An empty
// marker only writes the command. It returns the output read through the
// marker.
func runShellCommand(t *testing.T, tty *os.File, reads <-chan ptyRead, command, marker string) string {
	t.Helper()
	if marker == "" {
		writePTY(t, tty, command+"\n")
		return ""
	}
	split := len(marker) / 2
	writePTY(t, tty, command+"; printf '"+marker[:split]+"%s\\n' '"+marker[split:]+"'\n")
	return waitForPTY(t, reads, marker, 15*time.Second)
}

func readPTY(tty *os.File, out chan<- ptyRead) {
	buf := make([]byte, 4096)
	for {
		n, err := tty.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			out <- ptyRead{data: chunk}
		}
		if err != nil {
			out <- ptyRead{err: err}
			return
		}
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	if err := os.Chmod(path, 0o700); err != nil { //nolint:gosec // executable test fixture
		t.Fatalf("chmod %s: %v", path, err)
	}
}

func writePTY(t *testing.T, tty *os.File, s string) {
	t.Helper()
	if _, err := tty.Write([]byte(s)); err != nil {
		t.Fatalf("write PTY: %v", err)
	}
}

func buildTestBinary(t *testing.T, binDir string) {
	t.Helper()
	binary := filepath.Join(binDir, "flint")
	build := exec.Command("go", "build", "-o", binary, "./cmd/flint")
	build.Dir = filepath.Join("..", "..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build flint: %v\n%s", err, out)
	}
}

// waitForPTY reads until want appears or the timeout expires. It returns all
// text read during the wait. The PTY test does not print the full output.
func waitForPTY(t *testing.T, reads <-chan ptyRead, want string, timeout time.Duration) string {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	var out strings.Builder
	for {
		select {
		case read := <-reads:
			if len(read.data) > 0 {
				out.Write(read.data)
				if want != "" && strings.Contains(out.String(), want) {
					return out.String()
				}
			}
			if read.err != nil {
				t.Fatalf("PTY closed before %q: %s", want, safeTerminalTail(out.String()))
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for %q: %s", want, safeTerminalTail(out.String()))
		}
	}
}

// safeTerminalTail returns a bounded tail for diagnostics.
func safeTerminalTail(s string) string {
	const maxLen = 1000
	if len(s) > maxLen {
		s = s[len(s)-maxLen:]
	}
	return fmt.Sprintf("%q", s)
}
