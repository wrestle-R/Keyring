package main

import (
	"fmt"
	"github.com/wrestle-R/Keyring/Go-cli/internal/keyring"
	"os"
)

func main() {
	if err := keyring.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "keyring:", err)
		os.Exit(1)
	}
}
