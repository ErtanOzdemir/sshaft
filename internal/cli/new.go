package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ErtanOzdemir/sshaft/internal/keys"
	"github.com/ErtanOzdemir/sshaft/internal/openssh"
	"github.com/ErtanOzdemir/sshaft/internal/sshconfig"
)

// newHost runs "sshaft new": ask for the server details, make sure a key
// can log in, and only then save the Host entry.
func (a *app) newHost() error {
	cfg, err := sshconfig.Load(a.configPath)
	if err != nil {
		return err
	}
	if err := a.ensureSSHDir(); err != nil {
		return err
	}

	host, err := a.askHost(cfg)
	if err != nil {
		return err
	}
	key, err := a.chooseKey(cfg, host.Alias)
	if err != nil {
		return err
	}
	key, err = a.verifyLogin(cfg, host, key)
	if err != nil {
		return err
	}

	host.IdentityFile = a.tilde(key.Path)
	return a.save(host)
}

func (a *app) askHost(cfg *sshconfig.Config) (sshconfig.Host, error) {
	var h sshconfig.Host
	var err error

	uniqueAlias := func(alias string) error {
		if err := sshconfig.ValidateAlias(alias); err != nil {
			return err
		}
		if cfg.Defines(alias) {
			return fmt.Errorf("%q already exists in %s; choose another alias", alias, a.tilde(a.configPath))
		}
		return nil
	}

	fmt.Fprintln(a.out, "Pick a short name for this server. You will connect with: ssh <name>")
	if h.Alias, err = a.ask.Ask("Name (e.g. web-prod, hetzner-vps)", "", uniqueAlias); err != nil {
		return h, err
	}
	if h.HostName, err = a.ask.Ask("Hostname or IP address", "", sshconfig.ValidateHostName); err != nil {
		return h, err
	}
	if h.User, err = a.ask.Ask("SSH username (e.g. root, ubuntu, deploy)", "", sshconfig.ValidateUser); err != nil {
		return h, err
	}
	if h.Port, err = a.ask.Ask("Port", "22", sshconfig.ValidatePort); err != nil {
		return h, err
	}
	return h, nil
}

// chooseKey lets the user pick an existing key pair, or create a new one.
func (a *app) chooseKey(cfg *sshconfig.Config, alias string) (keys.Key, error) {
	var configured []string
	for _, path := range cfg.IdentityFiles() {
		configured = append(configured, a.expand(path))
	}
	found := keys.Discover(a.sshDir, configured)

	if len(found) == 0 {
		fmt.Fprintln(a.out, "No existing SSH key pairs were found.")
		create, err := a.ask.Confirm("Create a new Ed25519 key?")
		if err != nil {
			return keys.Key{}, err
		}
		if !create {
			return keys.Key{}, errCancelled
		}
		return a.createKey(alias)
	}

	options := make([]string, 0, len(found)+1)
	for _, k := range found {
		options = append(options, fmt.Sprintf("%-28s %s", a.tilde(k.Path), k.Fingerprint))
	}
	options = append(options, "Create a new Ed25519 key")

	choice, err := a.ask.Choose("\nWhich key should be used for this server?", options)
	if err != nil {
		return keys.Key{}, err
	}
	if choice == len(found) {
		return a.createKey(alias)
	}
	return found[choice], nil
}

func (a *app) createKey(alias string) (keys.Key, error) {
	suggestion := filepath.Join(a.sshDir, "id_ed25519")
	if keys.CheckFree(suggestion) != nil {
		suggestion = filepath.Join(a.sshDir, "id_ed25519_"+alias)
	}

	path, err := a.ask.Ask("Path for the new key", a.tilde(suggestion), func(p string) error {
		return keys.CheckFree(a.expand(p))
	})
	if err != nil {
		return keys.Key{}, err
	}
	return keys.Generate(a.expand(path))
}

// verifyLogin tests the key against the server. When the server rejects
// the key, it offers the next steps until a login works or the user gives up.
// It returns the key that finally worked.
func (a *app) verifyLogin(cfg *sshconfig.Config, h sshconfig.Host, key keys.Key) (keys.Key, error) {
	for {
		target := openssh.Target{HostName: h.HostName, User: h.User, Port: h.Port, IdentityFile: key.Path}
		fmt.Fprintf(a.out, "\nTesting login to %s@%s with %s ...\n", h.User, h.HostName, a.tilde(key.Path))

		err := openssh.TestTarget(target)
		if err == nil {
			fmt.Fprintln(a.out, "Login works.")
			return key, nil
		}

		var probeErr *openssh.ProbeError
		if !errors.As(err, &probeErr) || probeErr.Kind != openssh.Auth {
			return key, fmt.Errorf("%s\nNothing was saved.", explain(err, target))
		}

		fmt.Fprintf(a.out, "The server did not accept this key (%s).\n", probeErr.Detail)
		if key, err = a.nextAuthStep(cfg, h.Alias, target, key); err != nil {
			return key, err
		}
	}
}

func (a *app) nextAuthStep(cfg *sshconfig.Config, alias string, target openssh.Target, key keys.Key) (keys.Key, error) {
	choice, err := a.ask.Choose("\nWhat would you like to do?", []string{
		"Try another key",
		"Log in with a password and install this key (needs password login on the server)",
		"Show the public key so I can install it myself",
		"Cancel",
	})
	if err != nil {
		return key, err
	}

	switch choice {
	case 0:
		return a.chooseKey(cfg, alias)
	case 1:
		return key, a.installWithPassword(target, key)
	case 2:
		return key, a.showPublicKey(key)
	default:
		return key, errCancelled
	}
}

// installWithPassword runs ssh-copy-id after the user agrees. The password
// is typed into ssh itself; sshaft never sees or stores it.
func (a *app) installWithPassword(target openssh.Target, key keys.Key) error {
	if !openssh.HasCopyID() {
		fmt.Fprintln(a.out, "ssh-copy-id is not installed, so the key has to be installed by hand.")
		return a.showPublicKey(key)
	}

	fmt.Fprintf(a.out, "\nssh-copy-id will log in to %s@%s with your password and add\n%s to ~/.ssh/authorized_keys on the server.\n",
		target.User, target.HostName, a.tilde(key.PublicPath()))
	approved, err := a.ask.Confirm("Continue?")
	if err != nil || !approved {
		return err
	}

	if err := openssh.CopyID(target, key.PublicPath()); err != nil {
		fmt.Fprintf(a.out, "%v\nThe server may not allow password login. You can install the key by hand instead.\n", err)
	}
	return nil
}

func (a *app) showPublicKey(key keys.Key) error {
	publicKey, err := key.PublicKey()
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, `
Add this line to ~/.ssh/authorized_keys of the user on the server
(for example through your provider's web console):

%s

On the server, this command does it:

  mkdir -p ~/.ssh && chmod 700 ~/.ssh && echo '%s' >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys

`, publicKey, publicKey)
	return a.ask.Pause("Press Enter when the key is installed to test again...")
}

// save adds the host to the config and checks the result with "ssh -G".
// If OpenSSH rejects the new file, the previous content is restored.
func (a *app) save(h sshconfig.Host) error {
	// Read the file again: it may have changed while the login was tested.
	cfg, err := sshconfig.Load(a.configPath)
	if err != nil {
		return err
	}
	original := cfg.String()
	if err := cfg.Add(h); err != nil {
		return err
	}
	if err := cfg.Save(a.configPath); err != nil {
		return err
	}

	effective, err := openssh.EffectiveConfig(h.Alias)
	if err != nil {
		if restoreErr := sshconfig.Parse(original).Save(a.configPath); restoreErr != nil {
			return fmt.Errorf("%w; restoring the previous config also failed: %v", err, restoreErr)
		}
		return fmt.Errorf("OpenSSH rejected the new config, so it was restored: %w", err)
	}
	a.warnAboutOverrides(h, effective)

	fmt.Fprintf(a.out, "\nSaved %q in %s.\nConnect with: ssh %s  (or: sshaft connect %s)\n",
		h.Alias, a.tilde(a.configPath), h.Alias, h.Alias)
	return nil
}

// warnAboutOverrides reports settings that an earlier line in the ssh
// config overrides, because in OpenSSH the first value found wins.
func (a *app) warnAboutOverrides(h sshconfig.Host, effective map[string]string) {
	checks := []struct{ option, want, got string }{
		{"HostName", strings.ToLower(h.HostName), effective["hostname"]},
		{"User", h.User, effective["user"]},
		{"Port", h.Port, effective["port"]},
	}
	for _, c := range checks {
		if c.want != c.got {
			fmt.Fprintf(a.out, "Warning: ssh will use %s %q for %s instead of %q; an earlier line in your ssh config takes precedence.\n",
				c.option, c.got, h.Alias, c.want)
		}
	}
}
