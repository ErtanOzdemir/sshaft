# sshaft

[![CI](https://github.com/ErtanOzdemir/sshaft/actions/workflows/ci.yml/badge.svg)](https://github.com/ErtanOzdemir/sshaft/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ErtanOzdemir/sshaft)](https://github.com/ErtanOzdemir/sshaft/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A simple SSH companion built on plain OpenSSH and your `~/.ssh/config`.
No database, no lock-in.

sshaft helps you set up and manage SSH connections, but it does not replace
OpenSSH. It writes normal `Host` entries to `~/.ssh/config` and runs the
system `ssh`, `ssh-keygen` and `ssh-copy-id`. Everything it sets up keeps
working with plain `ssh`, even if you uninstall sshaft.

> sshaft is young and targets macOS for now. Linux support is planned.

## Install

With [Homebrew](https://brew.sh):

```sh
brew install ErtanOzdemir/tap/sshaft
```

Or download the archive for your Mac (Apple Silicon: `darwin_arm64`, Intel:
`darwin_amd64`) from the [latest release](https://github.com/ErtanOzdemir/sshaft/releases/latest),
then:

```sh
tar -xzf sshaft_*_darwin_arm64.tar.gz
sudo mv sshaft /usr/local/bin/
```

Or install with Go:

```sh
go install github.com/ErtanOzdemir/sshaft@latest
```

## Usage

```sh
sshaft new              # add a server connection
sshaft list             # list saved connections
sshaft test <alias>     # check that the server is reachable and accepts your key
sshaft connect <alias>  # connect (same as: ssh <alias>)
sshaft remove <alias>   # remove a saved connection; key files are kept
sshaft version
```

### Adding a server

```
$ sshaft new
Pick a short name for this server. You will connect with: ssh <name>
Name (e.g. web-prod, hetzner-vps): web-prod
Hostname or IP address: 203.0.113.10
SSH username (e.g. root, ubuntu, deploy): deploy
Port [22]:

Which key should be used for this server?
  1) ~/.ssh/id_ed25519            SHA256:… you@mac (ED25519)
  2) Create a new Ed25519 key
Choose: 1

Testing login to deploy@203.0.113.10 with ~/.ssh/id_ed25519 ...
Login works.

Saved "web-prod" in ~/.ssh/config.
Connect with: ssh web-prod  (or: sshaft connect web-prod)
```

sshaft saves a server **only after a login with the chosen key works**.
If the server does not accept the key, you can:

- try another key,
- log in once with your password and install the key with `ssh-copy-id`
  (if the server allows password login), or
- show the public key and install it yourself, for example through your
  provider's web console.

Your password is typed into `ssh` directly. sshaft never sees or stores it.

### Multiple GitHub accounts

Add one entry per account, each with its own key:

| Question | Personal account     | Work account         |
| -------- | -------------------- | -------------------- |
| Name     | `github-personal`    | `github-work`        |
| Hostname | `github.com`         | `github.com`         |
| Username | `git`                | `git`                |
| Key      | `~/.ssh/id_personal` | `~/.ssh/id_work`     |

Then use the alias instead of `github.com`:

```sh
git clone git@github-work:company/repo.git
```

## How it works

sshaft keeps its entries in a clearly marked block of `~/.ssh/config`:

```
# >>> sshaft managed >>>
# Hosts in this block were added by sshaft. Plain OpenSSH reads them as usual.

Host web-prod
    HostName 203.0.113.10
    User deploy
    Port 22
    IdentityFile ~/.ssh/id_ed25519
    IdentitiesOnly yes
# <<< sshaft managed <<<
```

- Lines outside the block are never changed.
- The block is placed before your first `Host` or `Match` entry, because in
  OpenSSH the first value found for a setting wins. Global options at the
  top of the file stay global.
- After writing, sshaft checks the file with `ssh -G`. If OpenSSH rejects it,
  the previous content is restored.
- `sshaft remove` only removes entries from this block. Hosts you wrote by
  hand are left untouched, and key files are never deleted.

## Security

- Server passwords are never stored.
- Private key contents are never printed or logged.
- Existing keys are never overwritten.
- Host key checking is never disabled.
- A public key is only copied to a server after you approve it.
- `~/.ssh` is kept at mode 700 and `~/.ssh/config` at 600.

Found a security problem? Please report it privately, see
[SECURITY.md](SECURITY.md).

## Uninstall

If you installed with Homebrew:

```sh
brew uninstall sshaft
brew untap ErtanOzdemir/tap   # optional, removes the tap
```

Otherwise, delete the `sshaft` binary (for example `/usr/local/bin/sshaft`, or
`$(go env GOPATH)/bin/sshaft` for `go install`).

Your connections keep working with plain `ssh`. If you also want to remove the
entries, delete the block between the `# >>> sshaft managed >>>` and
`# <<< sshaft managed <<<` lines in `~/.ssh/config`. Your keys are never
touched.

## Contributing

Bug reports, ideas and pull requests are welcome. Please read
[CONTRIBUTING.md](CONTRIBUTING.md) first.

## License

[MIT](LICENSE)
