// Command sshaft is a small SSH companion built on plain OpenSSH and ~/.ssh/config.
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/ErtanOzdemir/sshaft/internal/cli"
)

// version is set by GoReleaser at build time.
var version = "dev"

func main() {
	if err := cli.Run(os.Args[1:], buildVersion()); err != nil {
		fmt.Fprintln(os.Stderr, "sshaft:", err)
		os.Exit(1)
	}
}

// buildVersion falls back to the module version for "go install ...@vX.Y.Z".
func buildVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}
