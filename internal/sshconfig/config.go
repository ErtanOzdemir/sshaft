// Package sshconfig reads and edits the sshaft-managed block of an OpenSSH
// client config file. Lines outside that block are never changed.
package sshconfig

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	beginMarker = "# >>> sshaft managed >>>"
	endMarker   = "# <<< sshaft managed <<<"
	blockNote   = "# Hosts in this block were added by sshaft. Plain OpenSSH reads them as usual."
)

var (
	ErrNotFound       = errors.New("no host with this alias in the ssh config")
	ErrNotManaged     = errors.New("host is defined in the ssh config but not managed by sshaft")
	ErrAliasExists    = errors.New("an entry with this alias already exists in the ssh config")
	ErrMalformedBlock = errors.New("the sshaft-managed block markers in the ssh config are incomplete; please fix them by hand")
)

// Config is an OpenSSH config file held as lines, so that everything
// sshaft does not touch is written back byte for byte.
type Config struct {
	lines []string
}

// entry is the position of one Host stanza inside the managed block.
type entry struct {
	host       Host
	start, end int // lines[start:end] is the stanza, without trailing blank lines
}

// Load reads the config file. A missing file is treated as empty.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Parse(""), nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(string(data)), nil
}

// Parse builds a Config from file content.
func Parse(content string) *Config {
	if content == "" {
		return &Config{}
	}
	return &Config{lines: strings.Split(strings.TrimSuffix(content, "\n"), "\n")}
}

// String returns the file content.
func (c *Config) String() string {
	if len(c.lines) == 0 {
		return ""
	}
	return strings.Join(c.lines, "\n") + "\n"
}

// Save writes the config atomically with mode 0600. If path is a symlink
// (for example into a dotfiles repository), the link target is updated.
func (c *Config) Save(path string) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	dir := filepath.Dir(path)

	tmp, err := os.CreateTemp(dir, ".config.sshaft-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once the rename has succeeded

	if _, err := tmp.WriteString(c.String()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// ManagedHosts lists the hosts inside the sshaft-managed block.
func (c *Config) ManagedHosts() ([]Host, error) {
	entries, err := c.entries()
	hosts := make([]Host, len(entries))
	for i, e := range entries {
		hosts[i] = e.host
	}
	return hosts, err
}

// Defines reports whether any Host line in the file, managed or not,
// names exactly this alias.
func (c *Config) Defines(alias string) bool {
	for _, line := range c.lines {
		keyword, value := splitLine(line)
		if keyword == "host" && hasPattern(value, alias) {
			return true
		}
	}
	return false
}

// IdentityFiles returns every IdentityFile value in the file.
func (c *Config) IdentityFiles() []string {
	var files []string
	for _, line := range c.lines {
		if keyword, value := splitLine(line); keyword == "identityfile" {
			files = append(files, unquote(value))
		}
	}
	return files
}

// Add appends a host to the managed block, creating the block if needed.
func (c *Config) Add(h Host) error {
	if c.Defines(h.Alias) {
		return ErrAliasExists
	}
	_, end, found, err := c.block()
	if err != nil {
		return err
	}
	if found {
		c.insert(end, append([]string{""}, h.lines()...))
		return nil
	}

	block := append([]string{beginMarker, blockNote, ""}, h.lines()...)
	block = append(block, endMarker)

	// Settings in OpenSSH are "first match wins", so the block goes before
	// the first Host/Match stanza. Global options at the top of the file
	// stay global because they still come before any Host line.
	if at := c.firstStanza(); at >= 0 {
		c.insert(at, append(block, ""))
		return nil
	}
	if len(c.lines) > 0 && strings.TrimSpace(c.lines[len(c.lines)-1]) != "" {
		block = append([]string{""}, block...)
	}
	c.insert(len(c.lines), block)
	return nil
}

// Remove deletes a host from the managed block. Hosts outside the block
// are never removed; for those it returns ErrNotManaged.
func (c *Config) Remove(alias string) error {
	entries, err := c.entries()
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !hasPattern(e.host.Alias, alias) {
			continue
		}
		start := e.start
		if start > 0 && strings.TrimSpace(c.lines[start-1]) == "" {
			start-- // drop the blank separator line as well
		}
		c.lines = append(c.lines[:start], c.lines[e.end:]...)
		return nil
	}
	if c.Defines(alias) {
		return ErrNotManaged
	}
	return ErrNotFound
}

// block finds the marker lines. found is false when there is no block yet.
func (c *Config) block() (begin, end int, found bool, err error) {
	begin, end = -1, -1
	for i, line := range c.lines {
		switch strings.TrimSpace(line) {
		case beginMarker:
			if begin >= 0 {
				return 0, 0, false, ErrMalformedBlock
			}
			begin = i
		case endMarker:
			if begin < 0 || end >= 0 {
				return 0, 0, false, ErrMalformedBlock
			}
			end = i
		}
	}
	if begin < 0 {
		return 0, 0, false, nil
	}
	if end < 0 {
		return 0, 0, false, ErrMalformedBlock
	}
	return begin, end, true, nil
}

// entries parses the Host stanzas inside the managed block.
func (c *Config) entries() ([]entry, error) {
	begin, end, found, err := c.block()
	if err != nil || !found {
		return nil, err
	}

	var entries []entry
	var current *entry
	finish := func(stop int) {
		if current == nil {
			return
		}
		for stop > current.start && strings.TrimSpace(c.lines[stop-1]) == "" {
			stop--
		}
		current.end = stop
		entries = append(entries, *current)
		current = nil
	}

	for i := begin + 1; i < end; i++ {
		keyword, value := splitLine(c.lines[i])
		if keyword == "host" || keyword == "match" {
			finish(i)
			if keyword == "host" {
				current = &entry{host: Host{Alias: value}, start: i}
			}
			continue
		}
		if current != nil {
			current.host.set(keyword, value)
		}
	}
	finish(end)
	return entries, nil
}

func (c *Config) firstStanza() int {
	for i, line := range c.lines {
		if keyword, _ := splitLine(line); keyword == "host" || keyword == "match" {
			return i
		}
	}
	return -1
}

func (c *Config) insert(at int, lines []string) {
	c.lines = append(c.lines[:at], append(lines, c.lines[at:]...)...)
}

// splitLine returns the lower-cased keyword and the value of a config line.
// OpenSSH accepts both "Keyword value" and "Keyword=value".
func splitLine(line string) (keyword, value string) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", ""
	}
	i := strings.IndexAny(line, " \t=")
	if i < 0 {
		return strings.ToLower(line), ""
	}
	value = strings.TrimSpace(line[i:])
	value = strings.TrimSpace(strings.TrimPrefix(value, "="))
	return strings.ToLower(line[:i]), value
}

func hasPattern(patterns, alias string) bool {
	for _, p := range strings.Fields(patterns) {
		if unquote(p) == alias {
			return true
		}
	}
	return false
}

func unquote(value string) string {
	if len(value) >= 2 && strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		return value[1 : len(value)-1]
	}
	return value
}
