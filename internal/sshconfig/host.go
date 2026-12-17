package sshconfig

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Host is one connection entry in the sshaft-managed block.
type Host struct {
	Alias        string
	HostName     string
	User         string
	Port         string
	IdentityFile string // as written in the config, usually starting with "~/"
}

// lines renders the host as an OpenSSH "Host" stanza.
func (h Host) lines() []string {
	return []string{
		"Host " + h.Alias,
		"    HostName " + h.HostName,
		"    User " + h.User,
		"    Port " + h.Port,
		"    IdentityFile " + quoteIfNeeded(h.IdentityFile),
		"    IdentitiesOnly yes",
	}
}

// set applies one config option. Like OpenSSH, the first value wins.
func (h *Host) set(keyword, value string) {
	var field *string
	switch keyword {
	case "hostname":
		field = &h.HostName
	case "user":
		field = &h.User
	case "port":
		field = &h.Port
	case "identityfile":
		field, value = &h.IdentityFile, unquote(value)
	default:
		return
	}
	if *field == "" {
		*field = value
	}
}

func quoteIfNeeded(value string) string {
	if strings.ContainsAny(value, " \t") {
		return `"` + value + `"`
	}
	return value
}

// The validators below keep user input from breaking the config file
// or from being read as an option by ssh.

func ValidateAlias(alias string) error {
	if err := validateToken("alias", alias); err != nil {
		return err
	}
	if strings.ContainsAny(alias, "*?!,") {
		return errors.New("alias must not contain wildcard characters (* ? ! ,)")
	}
	return nil
}

func ValidateHostName(hostname string) error {
	return validateToken("hostname", hostname)
}

func ValidateUser(user string) error {
	if err := validateToken("username", user); err != nil {
		return err
	}
	if strings.Contains(user, "@") {
		return errors.New("username must not contain '@'")
	}
	return nil
}

func ValidatePort(port string) error {
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("port must be a number between 1 and 65535")
	}
	return nil
}

func validateToken(name, value string) error {
	switch {
	case value == "":
		return fmt.Errorf("%s must not be empty", name)
	case strings.ContainsAny(value, " \t\"'#=%"):
		return fmt.Errorf("%s must not contain spaces, quotes, '#', '=' or '%%'", name)
	case strings.HasPrefix(value, "-"):
		return fmt.Errorf("%s must not start with '-'", name)
	}
	return nil
}
