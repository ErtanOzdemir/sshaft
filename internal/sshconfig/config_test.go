package sshconfig

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

var badi = Host{
	Alias:        "badi",
	HostName:     "89.167.3.73",
	User:         "root",
	Port:         "22",
	IdentityFile: "~/.ssh/id_ed25519",
}

const badiBlock = `# >>> sshaft managed >>>
# Hosts in this block were added by sshaft. Plain OpenSSH reads them as usual.

Host badi
    HostName 89.167.3.73
    User root
    Port 22
    IdentityFile ~/.ssh/id_ed25519
    IdentitiesOnly yes
# <<< sshaft managed <<<
`

func TestAddToEmptyFile(t *testing.T) {
	c := Parse("")
	if err := c.Add(badi); err != nil {
		t.Fatal(err)
	}
	assertContent(t, c, badiBlock)
}

func TestAddPlacesBlockAfterGlobalOptionsAndBeforeFirstHost(t *testing.T) {
	c := Parse("Include extra.conf\nAddKeysToAgent yes\n\nHost old\n    User me\n")
	if err := c.Add(badi); err != nil {
		t.Fatal(err)
	}
	want := "Include extra.conf\nAddKeysToAgent yes\n\n" + badiBlock + "\nHost old\n    User me\n"
	assertContent(t, c, want)
}

func TestAddToFileWithOnlyGlobalOptions(t *testing.T) {
	c := Parse("AddKeysToAgent yes\n")
	if err := c.Add(badi); err != nil {
		t.Fatal(err)
	}
	assertContent(t, c, "AddKeysToAgent yes\n\n"+badiBlock)
}

func TestAddSecondHostAndList(t *testing.T) {
	c := Parse("")
	other := Host{Alias: "web", HostName: "web.example.com", User: "deploy", Port: "2222", IdentityFile: "~/.ssh/my key"}
	for _, h := range []Host{badi, other} {
		if err := c.Add(h); err != nil {
			t.Fatal(err)
		}
	}

	hosts, _ := c.ManagedHosts()
	if len(hosts) != 2 || hosts[0] != badi || hosts[1] != other {
		t.Fatalf("ManagedHosts() = %+v", hosts)
	}
}

func TestAddRefusesExistingAlias(t *testing.T) {
	c := Parse("Host foo badi\n    User me\n")
	if err := c.Add(badi); !errors.Is(err, ErrAliasExists) {
		t.Fatalf("Add() error = %v, want ErrAliasExists", err)
	}
}

func TestRemoveDeletesOnlyTheChosenHost(t *testing.T) {
	c := Parse("AddKeysToAgent yes\n\nHost old\n    User me\n")
	web := badi
	web.Alias = "web"
	for _, h := range []Host{badi, web} {
		if err := c.Add(h); err != nil {
			t.Fatal(err)
		}
	}

	if err := c.Remove("badi"); err != nil {
		t.Fatal(err)
	}
	if hosts, _ := c.ManagedHosts(); len(hosts) != 1 || hosts[0].Alias != "web" {
		t.Fatalf("after removing badi: %+v", hosts)
	}
	if err := c.Remove("web"); err != nil {
		t.Fatal(err)
	}
	if hosts, _ := c.ManagedHosts(); len(hosts) != 0 {
		t.Fatal("expected no managed hosts")
	}
	if !c.Defines("old") {
		t.Fatal("unmanaged host was lost")
	}
}

func TestRemoveLeavesUnmanagedHostsAlone(t *testing.T) {
	original := "Host mine\n    User me\n"
	c := Parse(original)

	if err := c.Remove("mine"); !errors.Is(err, ErrNotManaged) {
		t.Fatalf("Remove(mine) error = %v, want ErrNotManaged", err)
	}
	if err := c.Remove("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Remove(missing) error = %v, want ErrNotFound", err)
	}
	assertContent(t, c, original)
}

func TestParsesHandEditedEntries(t *testing.T) {
	c := Parse(`# >>> sshaft managed >>>
host badi
  hostname=1.2.3.4
  USER root
  User ignored
  IdentityFile "~/.ssh/a key"
# <<< sshaft managed <<<
`)
	hosts, _ := c.ManagedHosts()
	want := Host{Alias: "badi", HostName: "1.2.3.4", User: "root", IdentityFile: "~/.ssh/a key"}
	if len(hosts) != 1 || hosts[0] != want {
		t.Fatalf("ManagedHosts() = %+v, want %+v", hosts, want)
	}
}

func TestMalformedBlockIsNotEdited(t *testing.T) {
	c := Parse("# >>> sshaft managed >>>\nHost badi\n")
	if err := c.Add(Host{Alias: "web"}); !errors.Is(err, ErrMalformedBlock) {
		t.Fatalf("Add() error = %v, want ErrMalformedBlock", err)
	}
}

func TestSaveWritesPrivateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	c := Parse("Host a\n")
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestValidators(t *testing.T) {
	bad := map[string]error{
		"empty alias":    ValidateAlias(""),
		"wildcard alias": ValidateAlias("web*"),
		"spaced host":    ValidateHostName("a b"),
		"option host":    ValidateHostName("-oProxyCommand=x"),
		"user with at":   ValidateUser("root@host"),
		"port zero":      ValidatePort("0"),
		"port text":      ValidatePort("ssh"),
	}
	for name, err := range bad {
		if err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if ValidateAlias("badi") != nil || ValidatePort("22") != nil || ValidateUser("root") != nil {
		t.Error("valid input was rejected")
	}
}

func assertContent(t *testing.T, c *Config, want string) {
	t.Helper()
	if got := c.String(); got != want {
		t.Fatalf("content mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}
