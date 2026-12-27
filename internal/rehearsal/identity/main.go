// Command identity writes a made-up age identity file and prints its recipient, so scripts/compare-plain can make
// and open backups.
package main

import (
	"fmt"
	"os"

	"filippo.io/age"
)

func main() {
	identity, err := age.GenerateX25519Identity()
	if err == nil {
		err = os.WriteFile(os.Args[1], []byte(identity.String()+"\n"), 0o600)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(identity.Recipient())
}
