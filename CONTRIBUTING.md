# Contributing to sshaft

Thanks for your interest in sshaft! Bug reports, ideas and pull requests are
all welcome. By taking part you agree to follow the
[Code of Conduct](CODE_OF_CONDUCT.md).

## Design principles

Every change must follow these rules:

1. `~/.ssh/config` is the single source of truth. No separate database.
2. Delegate to the system tools (`ssh`, `ssh-keygen`, `ssh-copy-id`, `scp`,
   `rsync`, `ssh-agent`) instead of reimplementing the SSH protocol.
3. Anything sshaft sets up must keep working with plain OpenSSH, even if
   sshaft is uninstalled.
4. Never weaken security defaults silently. See [SECURITY.md](SECURITY.md)
   for the full list of guarantees.

Password storage and server monitoring are permanently out of scope.

## Before you start

For anything bigger than a small fix, please open an issue first so we can
agree on the approach before you spend time on it.

## Development

Requirements: Go (the version in `go.mod`) and OpenSSH. sshaft targets macOS
for now.

```sh
go build .           # builds ./sshaft
go test ./...        # runs the tests
go vet ./...
gofmt -l .           # must print nothing
```

CI also runs [staticcheck](https://staticcheck.dev):

```sh
go run honnef.co/go/tools/cmd/staticcheck@2025.1.1 ./...
```

### Trying it out safely

`sshaft` edits your real `~/.ssh/config`. To try commands without touching it,
point `HOME` at a temporary directory:

```sh
mkdir -p /tmp/sshaft-home/.ssh
HOME=/tmp/sshaft-home ./sshaft list
```

Note that `ssh` itself ignores `HOME` and still reads your real
`~/.ssh/config` and `known_hosts`, so commands that run `ssh` (`new`, `test`,
`connect`) are not fully isolated this way.

### Project layout

| Package              | Responsibility                                              |
| -------------------- | ----------------------------------------------------------- |
| `main.go`            | entry point and version                                     |
| `internal/cli`       | the commands and their dialogs                              |
| `internal/sshconfig` | reading and editing the managed block in `~/.ssh/config`    |
| `internal/openssh`   | running `ssh`, `ssh -G`, `ssh-copy-id`; classifying errors  |
| `internal/keys`      | finding key pairs and creating them with `ssh-keygen`       |
| `internal/prompt`    | simple terminal questions                                   |

## Code style

- Keep the code simple and readable. Small functions, clear names, comments
  that explain *why*.
- Standard library only, unless there is a strong reason for a dependency.
- `internal/sshconfig` must never change lines outside the managed block; add
  a test for every new editing case.
- User-facing messages are in English and should say what to do next.

## Pull requests

- One logical change per pull request, with tests where possible.
- Fill in the pull request template checklist.
- Update the README when commands or behaviour change.
