package main

import (
	"bytes"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"filippo.io/age"
)

func main() {
	output := flag.String("output", "", "directory for disposable synthetic fixtures")
	flag.Parse()
	if *output == "" {
		fmt.Fprintln(os.Stderr, "-output is required")
		os.Exit(1)
	}
	if err := os.MkdirAll(*output, 0o700); err != nil {
		fmt.Fprintln(os.Stderr, "cannot create fixture directory")
		os.Exit(1)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot generate synthetic identity")
		os.Exit(1)
	}
	wrongIdentity, err := age.GenerateX25519Identity()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot generate synthetic wrong identity")
		os.Exit(1)
	}
	plaintext := []byte("envctl-backup v2\n" +
		"created 2026-12-12T00:00:00Z\n" +
		"HIDDEN_TOKEN hidden " + base64.StdEncoding.EncodeToString([]byte("synthetic-hidden-linux-value")) + "\n" +
		"SYNTHETIC_TOKEN export " + base64.StdEncoding.EncodeToString([]byte("synthetic-linux-value")) + "\n")
	var ciphertext bytes.Buffer
	writer, err := age.Encrypt(&ciphertext, identity.Recipient())
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot initialise synthetic archive")
		os.Exit(1)
	}
	if _, err := writer.Write(plaintext); err != nil {
		fmt.Fprintln(os.Stderr, "cannot encrypt synthetic archive")
		os.Exit(1)
	}
	if err := writer.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "cannot finish synthetic archive")
		os.Exit(1)
	}
	files := map[string][]byte{
		"identity.txt":       []byte(identity.String() + "\n"),
		"wrong-identity.txt": []byte(wrongIdentity.String() + "\n"),
		"archive.age":        ciphertext.Bytes(),
		"corrupt.age":        []byte("synthetic corrupt archive\n"),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(*output, name), content, 0o600); err != nil {
			fmt.Fprintln(os.Stderr, "cannot write synthetic fixture")
			os.Exit(1)
		}
	}
}
