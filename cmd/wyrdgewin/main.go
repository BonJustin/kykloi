package main

import (
	"flag"
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
	// Define flags
	vaultPath := flag.String("vault", ".", "path to the markdown content vault")
	showVersion := flag.Bool("version", false, "print version and exit")

	flag.Parse()

	if *showVersion {
		fmt.Printf("wyrdgewin v%s\n", version)
		os.Exit(0)
	}

	fmt.Printf("wyrdgewin v%s\n", version)
	fmt.Printf("Target vault: %s\n", *vaultPath)

	// Next step: verify vault exists
	info, err := os.Stat(*vaultPath)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: vault directory '%s' does not exist\n", *vaultPath)
		os.Exit(1)
	}

	fmt.Println("Vault verified successfully.")
}
