# Security Policy

sshaft edits `~/.ssh/config` and helps install SSH keys, so security problems
are taken seriously.

## Reporting a vulnerability

Please **do not open a public issue** for security problems.

Report them privately through
[GitHub security advisories](https://github.com/ErtanOzdemir/sshaft/security/advisories/new).
You will get a reply as soon as possible, and you will be credited in the fix
unless you prefer otherwise.

Never include private keys in a report. If a report needs an example
`~/.ssh/config`, replace real hostnames, addresses and usernames.

## Supported versions

Security fixes are made for the latest release only.

## What sshaft promises

These are the security guarantees sshaft is built around. A way to break any
of them is a vulnerability:

- It never stores server passwords.
- It never prints, logs or transmits private key contents.
- It never overwrites an existing key.
- It never disables host key checking (for example `StrictHostKeyChecking no`).
- It never copies a public key to a server without the user's approval.
- It never changes lines in `~/.ssh/config` outside its own managed block.
