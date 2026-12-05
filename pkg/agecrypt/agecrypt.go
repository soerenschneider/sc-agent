// Package agecrypt decrypts data encrypted to the machine's age identity.
package agecrypt

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"filippo.io/age"
	"filippo.io/age/armor"
)

// DefaultMaxPlaintextSize limits the size of decrypted data.
const DefaultMaxPlaintextSize = 50 * 1024 * 1024

// ReadIdentities parses all age identities from the given file.
func ReadIdentities(file string) ([]age.Identity, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("could not open age identity file: %w", err)
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	identities, err := age.ParseIdentities(f)
	if err != nil {
		return nil, fmt.Errorf("could not parse age identity file %q: %w", file, err)
	}
	return identities, nil
}

// Decrypter decrypts age encrypted data, both binary and ASCII armored, using a fixed set of identities.
type Decrypter struct {
	identities       []age.Identity
	maxPlaintextSize int64
}

// NewDecrypter reads the identities from the given file.
func NewDecrypter(identityFile string) (*Decrypter, error) {
	identities, err := ReadIdentities(identityFile)
	if err != nil {
		return nil, err
	}
	return NewDecrypterFromIdentities(identities...)
}

func NewDecrypterFromIdentities(identities ...age.Identity) (*Decrypter, error) {
	if len(identities) == 0 {
		return nil, errors.New("no age identities provided")
	}
	return &Decrypter{identities: identities, maxPlaintextSize: DefaultMaxPlaintextSize}, nil
}

// Decrypt decrypts the given ciphertext. ASCII armored ciphertexts are detected automatically. Empty plaintexts are
// rejected.
func (d *Decrypter) Decrypt(ciphertext []byte) ([]byte, error) {
	var src io.Reader = bytes.NewReader(ciphertext)
	if bytes.HasPrefix(bytes.TrimSpace(ciphertext), []byte(armor.Header)) {
		src = armor.NewReader(bufio.NewReader(bytes.NewReader(bytes.TrimSpace(ciphertext))))
	}

	r, err := age.Decrypt(src, d.identities...)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt: %w", err)
	}

	// read one byte more than allowed to detect oversized plaintexts
	plaintext, err := io.ReadAll(io.LimitReader(r, d.maxPlaintextSize+1))
	if err != nil {
		return nil, fmt.Errorf("could not decrypt: %w", err)
	}
	if int64(len(plaintext)) > d.maxPlaintextSize {
		return nil, fmt.Errorf("plaintext exceeds maximum size of %d bytes", d.maxPlaintextSize)
	}
	if len(plaintext) == 0 {
		return nil, errors.New("empty plaintext")
	}
	return plaintext, nil
}
