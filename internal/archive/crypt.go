package archive

import (
	"bytes"
	"io"
	"os"
	"strings"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/exit"
)

// ParseRecipients accepts classic (age1…) and post-quantum (age1pq1…) recipients, one kind
// per archive: age refuses the mix, because the classic key would leave the file open to a future
// quantum attack.
func ParseRecipients(encoded []string) ([]age.Recipient, error) {
	recipients := make([]age.Recipient, 0, len(encoded))
	postQuantum, classic := false, false
	for _, value := range encoded {
		var recipient age.Recipient
		var err error
		if strings.HasPrefix(value, "age1pq1") {
			recipient, err = age.ParseHybridRecipient(value)
			postQuantum = true
		} else {
			recipient, err = age.ParseX25519Recipient(value)
			classic = true
		}
		if err != nil {
			return nil, exit.New(exit.Usage, "invalid age recipient")
		}
		recipients = append(recipients, recipient)
	}
	if postQuantum && classic {
		return nil, exit.New(exit.Usage, "post-quantum and classic age recipients cannot be mixed in one archive; use one kind")
	}
	return recipients, nil
}

func ReadIdentities(path string) ([]age.Identity, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, exit.New(exit.Usage, "cannot read the identity file")
	}
	defer file.Close()
	identities, err := age.ParseIdentities(file)
	if err != nil || len(identities) == 0 {
		return nil, exit.New(exit.Usage, "invalid identity file")
	}
	return identities, nil
}

func PassphraseRecipient(passphrase string) (age.Recipient, error) {
	if passphrase == "" {
		return nil, exit.New(exit.Usage, "passphrase must not be empty")
	}
	recipient, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, exit.New(exit.Usage, "cannot use the supplied passphrase")
	}
	return recipient, nil
}

func PassphraseIdentity(passphrase string) (age.Identity, error) {
	if passphrase == "" {
		return nil, exit.New(exit.Usage, "passphrase must not be empty")
	}
	identity, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, exit.New(exit.Usage, "cannot use the supplied passphrase")
	}
	return identity, nil
}

func Encrypt(plaintext []byte, recipients ...age.Recipient) ([]byte, error) {
	var ciphertext bytes.Buffer
	writer, err := age.Encrypt(&ciphertext, recipients...)
	if err != nil {
		return nil, exit.New(exit.System, "cannot initialise archive encryption")
	}
	if _, err := writer.Write(plaintext); err != nil {
		writer.Close()
		return nil, exit.New(exit.System, "cannot encrypt archive")
	}
	if err := writer.Close(); err != nil {
		return nil, exit.New(exit.System, "cannot finish archive encryption")
	}
	return ciphertext.Bytes(), nil
}

func Decrypt(ciphertext []byte, identities ...age.Identity) ([]byte, error) {
	reader, err := age.Decrypt(bytes.NewReader(ciphertext), identities...)
	if err != nil {
		return nil, exit.New(exit.Usage, "cannot decrypt archive; check the passphrase or identity and archive integrity")
	}
	plaintext, err := io.ReadAll(reader)
	if err != nil {
		return nil, exit.New(exit.Usage, "cannot decrypt archive; the ciphertext is damaged")
	}
	return plaintext, nil
}
