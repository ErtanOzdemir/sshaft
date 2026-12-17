package cli

import (
	"errors"
	"fmt"

	"github.com/ErtanOzdemir/sshaft/internal/openssh"
)

// explain turns a failed ssh attempt into a message with a next step.
func explain(err error, target openssh.Target) string {
	var probeErr *openssh.ProbeError
	if !errors.As(err, &probeErr) {
		return err.Error()
	}

	switch probeErr.Kind {
	case openssh.Network:
		return fmt.Sprintf("Could not reach the server: %s\n"+
			"Check the hostname, the port and your network or firewall.", probeErr.Detail)

	case openssh.HostKeyUnknown:
		return fmt.Sprintf("The server's host key is not trusted yet: %s\n"+
			"sshaft never turns off host key checking. Connect once with ssh to review and accept the key.", probeErr.Detail)

	case openssh.HostKeyChanged:
		return fmt.Sprintf("WARNING: the server's host key has changed since you last connected.\n"+
			"This happens when a server is reinstalled, but it can also mean someone is intercepting the connection.\n"+
			"Only if you are sure the change is expected, remove the old key and connect again:\n"+
			"  ssh-keygen -R %s", knownHostsName(target))

	case openssh.Auth:
		return fmt.Sprintf("The server did not accept your key: %s\n"+
			"If the key has a passphrase, load it into the agent first:\n"+
			"  ssh-add --apple-use-keychain %s", probeErr.Detail, target.IdentityFile)

	default:
		return "ssh failed: " + probeErr.Detail
	}
}

// knownHostsName is how ssh names a server in ~/.ssh/known_hosts.
func knownHostsName(target openssh.Target) string {
	if target.Port == "" || target.Port == "22" {
		return target.HostName
	}
	return fmt.Sprintf("'[%s]:%s'", target.HostName, target.Port)
}
