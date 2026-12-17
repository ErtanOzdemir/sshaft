package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/ErtanOzdemir/sshaft/internal/openssh"
	"github.com/ErtanOzdemir/sshaft/internal/sshconfig"
)

// list runs "sshaft list".
func (a *app) list() error {
	cfg, err := sshconfig.Load(a.configPath)
	if err != nil {
		return err
	}
	hosts, err := cfg.ManagedHosts()
	if err != nil {
		return err
	}
	if len(hosts) == 0 {
		fmt.Fprintln(a.out, "No connections yet. Add one with: sshaft new")
		return nil
	}

	w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ALIAS\tHOSTNAME\tUSER\tPORT\tIDENTITY FILE")
	for _, h := range hosts {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			h.Alias, orDash(h.HostName), orDash(h.User), orDash(h.Port), orDash(h.IdentityFile))
	}
	return w.Flush()
}

// connect runs "sshaft connect <alias>" by handing over to ssh.
func (a *app) connect(alias string) error {
	return openssh.Connect(alias)
}

// test runs "sshaft test <alias>".
func (a *app) test(alias string) error {
	fmt.Fprintf(a.out, "Testing %s ...\n", alias)
	if err := openssh.TestAlias(alias); err != nil {
		return errors.New(explain(err, effectiveTarget(alias)))
	}
	fmt.Fprintf(a.out, "OK: %s is reachable and accepted your key.\n", alias)
	return nil
}

// remove runs "sshaft remove <alias>". Only entries in the sshaft-managed
// block are removed, and key files are never deleted.
func (a *app) remove(alias string) error {
	cfg, err := sshconfig.Load(a.configPath)
	if err != nil {
		return err
	}

	// Remove only changes the copy in memory; nothing is written before
	// the user confirms.
	switch err := cfg.Remove(alias); {
	case errors.Is(err, sshconfig.ErrNotManaged):
		return fmt.Errorf("%q is defined in %s but was not added by sshaft, so it was left untouched", alias, a.tilde(a.configPath))
	case errors.Is(err, sshconfig.ErrNotFound):
		return fmt.Errorf("there is no sshaft connection named %q", alias)
	case err != nil:
		return err
	}

	confirmed, err := a.ask.Confirm(fmt.Sprintf("Remove %q from %s? Key files are not deleted.", alias, a.tilde(a.configPath)))
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Fprintln(a.out, "Nothing was changed.")
		return nil
	}
	if err := cfg.Save(a.configPath); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Removed %q.\n", alias)
	return nil
}

// effectiveTarget asks ssh which server and key it uses for alias. It is
// only used to make error messages more specific, so errors are ignored.
func effectiveTarget(alias string) openssh.Target {
	settings, _ := openssh.EffectiveConfig(alias)
	return openssh.Target{
		HostName:     settings["hostname"],
		User:         settings["user"],
		Port:         settings["port"],
		IdentityFile: settings["identityfile"],
	}
}

func orDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
