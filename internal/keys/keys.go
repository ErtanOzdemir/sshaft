// Package keys finds and creates SSH key pairs with ssh-keygen.
// It never reads or prints private key contents.
package keys

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Key is a private key file that has a matching ".pub" file next to it.
type Key struct {
	Path        string
	Fingerprint string // e.g. "SHA256:... user@mac (ED25519)", empty if unknown
}

func (k Key) PublicPath() string {
	return k.Path + ".pub"
}

// PublicKey returns the public key line, which is safe to show.
func (k Key) PublicKey() (string, error) {
	data, err := os.ReadFile(k.PublicPath())
	return strings.TrimSpace(string(data)), err
}

// Discover lists key pairs in sshDir plus any extra private key paths
// (for example IdentityFile values from the ssh config).
func Discover(sshDir string, extra []string) []Key {
	candidates := map[string]bool{}

	publicKeys, _ := filepath.Glob(filepath.Join(sshDir, "*.pub"))
	for _, pub := range publicKeys {
		candidates[strings.TrimSuffix(pub, ".pub")] = true
	}
	for _, path := range extra {
		candidates[path] = true
	}

	var found []Key
	for path := range candidates {
		if fileExists(path) && fileExists(path+".pub") {
			found = append(found, Key{Path: path, Fingerprint: fingerprint(path + ".pub")})
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Path < found[j].Path })
	return found
}

// Generate creates a new Ed25519 key pair. ssh-keygen runs interactively
// so the user can choose a passphrase. Existing files are never replaced.
func Generate(path string) (Key, error) {
	if err := CheckFree(path); err != nil {
		return Key{}, err
	}
	cmd := exec.Command("ssh-keygen", "-t", "ed25519", "-f", path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return Key{}, fmt.Errorf("ssh-keygen failed: %w", err)
	}
	return Key{Path: path, Fingerprint: fingerprint(path + ".pub")}, nil
}

// CheckFree returns an error if a key file already exists at path.
func CheckFree(path string) error {
	if fileExists(path) || fileExists(path+".pub") {
		return fmt.Errorf("%s already exists; sshaft will not overwrite it", path)
	}
	return nil
}

// fingerprint asks ssh-keygen for a short description of a public key.
func fingerprint(publicPath string) string {
	out, err := exec.Command("ssh-keygen", "-l", "-f", publicPath).Output()
	if err != nil {
		return ""
	}
	// Output looks like: "256 SHA256:abc... comment (ED25519)"
	_, rest, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	return rest
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}
