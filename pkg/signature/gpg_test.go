package signature

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
)

func newEntity(t *testing.T, name string) *openpgp.Entity {
	t.Helper()
	entity, err := openpgp.NewEntity(name, "", name+"@example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	return entity
}

func sign(t *testing.T, signer *openpgp.Entity, data []byte, armored bool) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	var err error
	if armored {
		err = openpgp.ArmoredDetachSign(buf, signer, bytes.NewReader(data), nil)
	} else {
		err = openpgp.DetachSign(buf, signer, bytes.NewReader(data), nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeKeyring(t *testing.T, entity *openpgp.Entity, armored bool) string {
	t.Helper()
	buf := &bytes.Buffer{}
	if armored {
		w, err := armor.Encode(buf, openpgp.PublicKeyType, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := entity.Serialize(w); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	} else if err := entity.Serialize(buf); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(t.TempDir(), "keyring")
	if err := os.WriteFile(file, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestGpgVerifier(t *testing.T) {
	trusted := newEntity(t, "trusted")
	untrusted := newEntity(t, "untrusted")
	data := []byte("payload")

	for _, armoredKeyring := range []bool{true, false} {
		verifier, err := NewGpgVerifier(writeKeyring(t, trusted, armoredKeyring))
		if err != nil {
			t.Fatalf("NewGpgVerifier() error = %v", err)
		}

		tests := []struct {
			name      string
			data      []byte
			signature []byte
			wantErr   bool
		}{
			{name: "armored signature", data: data, signature: sign(t, trusted, data, true)},
			{name: "binary signature", data: data, signature: sign(t, trusted, data, false)},
			{name: "tampered data", data: []byte("payload!"), signature: sign(t, trusted, data, true), wantErr: true},
			{name: "untrusted signer", data: data, signature: sign(t, untrusted, data, true), wantErr: true},
			{name: "empty signature", data: data, signature: nil, wantErr: true},
			{name: "garbage signature", data: data, signature: []byte("garbage"), wantErr: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := verifier.Verify(tt.data, tt.signature)
				if (err != nil) != tt.wantErr {
					t.Fatalf("Verify() error = %v, wantErr %v (armored keyring: %v)", err, tt.wantErr, armoredKeyring)
				}
			})
		}
	}
}

func TestNewGpgVerifier_Errors(t *testing.T) {
	dir := t.TempDir()
	if _, err := NewGpgVerifier(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("expected error for missing keyring")
	}

	garbage := filepath.Join(dir, "garbage")
	if err := os.WriteFile(garbage, []byte("garbage"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGpgVerifier(garbage); err == nil {
		t.Fatal("expected error for invalid keyring")
	}
}
