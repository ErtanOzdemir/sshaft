// Command sshaft is a small SSH companion built on plain OpenSSH and ~/.ssh/config.
package main

import (
	"fmt"
	"os"

	"github.com/ErtanOzdemir/sshaft/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sshaft:", err)
		os.Exit(1)
	}
}
