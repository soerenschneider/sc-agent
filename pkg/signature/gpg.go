// Package signature verifies detached signatures of downloaded data.
package signature

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/ProtonMail/go-crypto/openpgp"
)

const TypeGpg = "gpg"

// GpgVerifier verifies detached OpenPGP signatures against a fixed set of trusted public keys.
type GpgVerifier struct {
	keyring openpgp.EntityList
}

// NewGpgVerifier reads the trusted public keys from the given keyring file, which may be ASCII armored or binary,
// e.g. the output of "gpg --export [--armor] <key-id>".
func NewGpgVerifier(keyringFile string) (*GpgVerifier, error) {
	data, err := os.ReadFile(keyringFile)
	if err != nil {
		return nil, fmt.Errorf("could not read gpg keyring: %w", err)
	}

	var keyring openpgp.EntityList
	if isArmored(data) {
		keyring, err = openpgp.ReadArmoredKeyRing(bytes.NewReader(data))
	} else {
		keyring, err = openpgp.ReadKeyRing(bytes.NewReader(data))
	}
	if err != nil {
		return nil, fmt.Errorf("could not parse gpg keyring %q: %w", keyringFile, err)
	}

	return NewGpgVerifierFromKeyring(keyring)
}

func NewGpgVerifierFromKeyring(keyring openpgp.EntityList) (*GpgVerifier, error) {
	if len(keyring) == 0 {
		return nil, errors.New("empty gpg keyring")
	}
	return &GpgVerifier{keyring: keyring}, nil
}

// Verify checks that the detached signature, ASCII armored or binary, is a valid signature of data made by one of the
// trusted keys. Expired or revoked keys and signatures are rejected.
func (v *GpgVerifier) Verify(data, signature []byte) error {
	if len(signature) == 0 {
		return errors.New("empty signature")
	}

	var err error
	if isArmored(signature) {
		_, err = openpgp.CheckArmoredDetachedSignature(v.keyring, bytes.NewReader(data), bytes.NewReader(signature), nil)
	} else {
		_, err = openpgp.CheckDetachedSignature(v.keyring, bytes.NewReader(data), bytes.NewReader(signature), nil)
	}
	if err != nil {
		return fmt.Errorf("invalid gpg signature: %w", err)
	}
	return nil
}

func isArmored(data []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(data), []byte("-----BEGIN PGP"))
}
