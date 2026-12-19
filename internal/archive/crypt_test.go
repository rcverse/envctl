package archive

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"filippo.io/age"
)

func TestArchiveCryptRecipientRoundTrip(t *testing.T) {
	first, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	second, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	recipients, err := ParseRecipients([]string{first.Recipient().String(), second.Recipient().String()})
	if err != nil {
		t.Fatalf("ParseRecipients: %v", err)
	}
	plaintext := []byte("envctl-backup v2\ncreated 2026-12-10T14:30:00Z\nALPHA export c3ludGhldGljLWE=\n")
	ciphertext, err := Encrypt(plaintext, recipients...)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if bytes.Contains(ciphertext, plaintext) || bytes.Contains(ciphertext, []byte("synthetic-a")) {
		t.Fatal("ciphertext contains plaintext")
	}
	for _, identity := range []*age.X25519Identity{first, second} {
		got, err := Decrypt(ciphertext, identity)
		if err != nil {
			t.Fatalf("Decrypt: %v", err)
		}
		if !bytes.Equal(got, plaintext) {
			t.Error("recipient round-trip did not preserve plaintext")
		}
	}
	if _, err := ParseRecipients([]string{"not-a-recipient"}); err == nil {
		t.Error("malformed recipient accepted")
	}
}

func TestArchiveCryptPassphraseAndFailures(t *testing.T) {
	const passphrase = "synthetic-archive-passphrase"
	recipient, err := PassphraseRecipient(passphrase)
	if err != nil {
		t.Fatalf("PassphraseRecipient: %v", err)
	}
	identity, err := PassphraseIdentity(passphrase)
	if err != nil {
		t.Fatalf("PassphraseIdentity: %v", err)
	}
	plaintext := []byte("envctl-backup v1\nALPHA c3ludGhldGljLWE=\n")
	ciphertext, err := Encrypt(plaintext, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if bytes.Contains(ciphertext, []byte(passphrase)) {
		t.Fatal("ciphertext contains the passphrase")
	}
	got, err := Decrypt(ciphertext, identity)
	if err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("passphrase round-trip: %v", err)
	}
	wrong, err := PassphraseIdentity("wrong-synthetic-passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if plaintext, err := Decrypt(ciphertext, wrong); err == nil || plaintext != nil {
		t.Error("wrong passphrase returned plaintext or no error")
	}
	damaged := bytes.Clone(ciphertext)
	damaged[len(damaged)-1] ^= 1
	if plaintext, err := Decrypt(damaged, identity); err == nil || plaintext != nil {
		t.Error("corrupt ciphertext returned plaintext or no error")
	}
	if _, err := PassphraseRecipient(""); err == nil {
		t.Error("empty encryption passphrase accepted")
	}
	if _, err := PassphraseIdentity(""); err == nil {
		t.Error("empty decryption passphrase accepted")
	}
}

func TestArchiveCryptIdentityFile(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/identity.txt"
	content := "# synthetic acceptance identity\n\n" + identity.String() + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	identities, err := ReadIdentities(path)
	if err != nil || len(identities) != 1 {
		t.Fatalf("ReadIdentities: %d identities, %v", len(identities), err)
	}
	plaintext := []byte("envctl-backup v1\nALPHA c3ludGhldGljLWE=\n")
	ciphertext, err := Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decrypt(ciphertext, identities...)
	if err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("identity-file round-trip: %v", err)
	}

	malformed := "malformed-identity-marker"
	if err := os.WriteFile(path, []byte(malformed+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadIdentities(path); err == nil || strings.Contains(err.Error(), malformed) {
		t.Error("malformed identity file succeeded or echoed its contents")
	}
	if _, err := ReadIdentities(path + ".missing"); err == nil {
		t.Error("missing identity file accepted")
	}
}
