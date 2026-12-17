// Package cli implements the sshaft commands.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ErtanOzdemir/sshaft/internal/prompt"
)

const usage = `sshaft - a simple SSH companion built on OpenSSH and ~/.ssh/config

Usage:
  sshaft new              add a server connection
  sshaft list             list saved connections
  sshaft connect <alias>  connect with ssh
  sshaft test <alias>     check that the server is reachable and accepts your key
  sshaft remove <alias>   remove a saved connection (keys are kept)
  sshaft version          print the sshaft version
`

var errCancelled = errors.New("cancelled; nothing was changed")

// app holds what every command needs: where the files are and how to talk
// to the user.
type app struct {
	ask        *prompt.Prompter
	out        io.Writer
	home       string
	sshDir     string
	configPath string
}

// Run executes the command given on the command line.
func Run(args []string, version string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(usage)
		return nil
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		fmt.Println("sshaft", version)
		return nil
	}

	a, err := newApp()
	if err != nil {
		return err
	}

	name, rest := args[0], args[1:]
	switch {
	case name == "new" && len(rest) == 0:
		err = a.newHost()
	case name == "list" && len(rest) == 0:
		err = a.list()
	case name == "connect" && len(rest) == 1:
		err = a.connect(rest[0])
	case name == "test" && len(rest) == 1:
		err = a.test(rest[0])
	case name == "remove" && len(rest) == 1:
		err = a.remove(rest[0])
	default:
		return fmt.Errorf("unknown command or wrong arguments: %s\n\n%s", strings.Join(args, " "), usage)
	}

	if errors.Is(err, prompt.ErrAborted) {
		return errCancelled
	}
	return err
}

func newApp() (*app, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	sshDir := filepath.Join(home, ".ssh")
	return &app{
		ask:        prompt.New(os.Stdin, os.Stdout),
		out:        os.Stdout,
		home:       home,
		sshDir:     sshDir,
		configPath: filepath.Join(sshDir, "config"),
	}, nil
}

// ensureSSHDir creates ~/.ssh with mode 700, or tightens a looser mode.
func (a *app) ensureSSHDir() error {
	info, err := os.Stat(a.sshDir)
	if errors.Is(err, os.ErrNotExist) {
		return os.Mkdir(a.sshDir, 0o700)
	}
	if err != nil {
		return err
	}
	if info.Mode().Perm() != 0o700 {
		fmt.Fprintf(a.out, "Setting permissions of %s to 700.\n", a.tilde(a.sshDir))
		return os.Chmod(a.sshDir, 0o700)
	}
	return nil
}

// tilde shortens a path under the home directory to "~/...".
func (a *app) tilde(path string) string {
	if rest, ok := strings.CutPrefix(path, a.home+string(filepath.Separator)); ok {
		return "~/" + rest
	}
	return path
}

// expand turns "~/..." into an absolute path.
func (a *app) expand(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(a.home, rest)
	}
	return path
}
