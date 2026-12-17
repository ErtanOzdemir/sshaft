## What does this change?

<!-- A short description of the change and why it is needed. -->

Closes #

## How was it tested?

<!-- Commands you ran, servers or setups you tried. -->

## Checklist

- [ ] `go test ./...` and `go vet ./...` pass
- [ ] `~/.ssh/config` lines outside the sshaft-managed block are never changed
- [ ] Everything still works with plain OpenSSH if sshaft is uninstalled
- [ ] No security default is weakened (host key checking, permissions, no stored passwords, no printed private keys)
- [ ] README updated if the behaviour or commands changed
