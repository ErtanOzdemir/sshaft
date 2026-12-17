# sshaft

A simple SSH companion built on plain OpenSSH and your `~/.ssh/config`. No database, no lock-in.

sshaft only edits a clearly marked block in `~/.ssh/config` and runs the system
`ssh`, `ssh-keygen` and `ssh-copy-id`. Everything it sets up keeps working with
plain OpenSSH, even if sshaft is uninstalled.

## Install

Requires Go 1.25+ (macOS for now).

```sh
go install github.com/ErtanOzdemir/sshaft@latest
```

## Usage

```sh
sshaft new              # add a server (asks for alias, host, user, port and key)
sshaft list             # list saved connections
sshaft test badi        # check that the server is reachable and accepts your key
sshaft connect badi     # same as: ssh badi
sshaft remove badi      # remove the entry; key files are kept
```

`sshaft new` saves the host only after a login with the chosen key works.
If the server rejects the key, you can try another key, install the key with
your password (`ssh-copy-id`), or show the public key to install it yourself.
Passwords are typed into ssh directly and are never stored.

## What it writes

```
# >>> sshaft managed >>>
# Hosts in this block were added by sshaft. Plain OpenSSH reads them as usual.

Host badi
    HostName 89.167.3.73
    User root
    Port 22
    IdentityFile ~/.ssh/id_ed25519
    IdentitiesOnly yes
# <<< sshaft managed <<<
```

- Lines outside the block are never changed.
- The block is placed before your first `Host`/`Match` entry, because in
  OpenSSH the first value found wins. Global options at the top of the file
  stay global.
- After writing, the file is checked with `ssh -G`; if OpenSSH rejects it,
  the previous content is restored.
- `~/.ssh` is kept at mode 700 and the config at 600.
- Host key checking is never disabled.

## Development

```sh
go test ./...
go build .
```

Code layout:

| Package              | Responsibility                                          |
| -------------------- | ------------------------------------------------------- |
| `internal/cli`       | the commands and their dialogs                          |
| `internal/sshconfig` | reading and editing the managed block in `~/.ssh/config` |
| `internal/openssh`   | running `ssh`, `ssh -G`, `ssh-copy-id`; classifying errors |
| `internal/keys`      | finding key pairs and creating them with `ssh-keygen`   |
| `internal/prompt`    | simple terminal questions                               |
