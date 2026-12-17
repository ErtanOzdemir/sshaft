// Package openssh runs the system OpenSSH tools. sshaft never speaks the
// SSH protocol itself.
package openssh

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

const connectTimeout = "ConnectTimeout=10"

// Target is a server that is not (yet) saved in the ssh config.
type Target struct {
	HostName     string
	User         string
	Port         string
	IdentityFile string
}

// TestTarget checks that the target accepts the given key. ssh may ask the
// user to accept an unknown host key or to enter the key's passphrase, but
// password login is never attempted.
func TestTarget(t Target) error {
	return probe(
		"-o", "PreferredAuthentications=publickey",
		"-o", "IdentitiesOnly=yes",
		"-i", t.IdentityFile,
		"-p", t.Port,
		"-l", t.User,
		"--", t.HostName,
	)
}

// TestAlias checks a saved host without any prompts (BatchMode).
func TestAlias(alias string) error {
	return probe("-o", "BatchMode=yes", "--", alias)
}

// Connect replaces the sshaft process with "ssh <alias>".
func Connect(alias string) error {
	path, err := exec.LookPath("ssh")
	if err != nil {
		return err
	}
	return syscall.Exec(path, []string{"ssh", "--", alias}, os.Environ())
}

// CopyID installs a public key on the target with ssh-copy-id. The user
// authenticates interactively (usually with a password); sshaft never sees it.
func CopyID(t Target, publicKeyPath string) error {
	cmd := exec.Command("ssh-copy-id", "-i", publicKeyPath, "-p", t.Port, "--", t.User+"@"+t.HostName)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh-copy-id failed: %w", err)
	}
	return nil
}

// HasCopyID reports whether ssh-copy-id is installed.
func HasCopyID() bool {
	_, err := exec.LookPath("ssh-copy-id")
	return err == nil
}

// EffectiveConfig returns the settings ssh would use for alias ("ssh -G").
// Keys are lower case; only the first value of each option is kept.
// It fails if the config file has errors.
func EffectiveConfig(alias string) (map[string]string, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("ssh", "-G", "--", alias)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ssh -G %s failed: %s", alias, strings.TrimSpace(stderr.String()))
	}

	settings := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		key, value, _ := strings.Cut(line, " ")
		if _, seen := settings[key]; !seen && key != "" {
			settings[key] = value
		}
	}
	return settings, nil
}

// probe runs "ssh ... true" to check reachability and authentication.
// ssh exits with 255 on its own errors; any other status means the login
// worked and only the remote command's result is reported.
func probe(args ...string) error {
	args = append([]string{"-n", "-o", connectTimeout}, args...)
	args = append(args, "true")

	var stderr bytes.Buffer
	cmd := exec.Command("ssh", args...)
	cmd.Stderr = &stderr

	err := cmd.Run()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &exitErr) && exitErr.ExitCode() != 255:
		return nil
	case errors.As(err, &exitErr):
		return classify(stderr.String())
	default:
		return err
	}
}
