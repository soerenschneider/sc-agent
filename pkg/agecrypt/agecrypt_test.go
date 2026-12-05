package agecrypt

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"filippo.io/age"
	"filippo.io/age/armor"
)

func encrypt(t *testing.T, recipient age.Recipient, plaintext []byte, armored bool) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	var out interface {
		Write([]byte) (int, error)
		Close() error
	}
	var armorWriter interface{ Close() error }
	if armored {
		aw := armor.NewWriter(buf)
		armorWriter = aw
		w, err := age.Encrypt(aw, recipient)
		if err != nil {
			t.Fatal(err)
		}
		out = w
	} else {
		w, err := age.Encrypt(buf, recipient)
		if err != nil {
			t.Fatal(err)
		}
		out = w
	}
	if _, err := out.Write(plaintext); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	if armorWriter != nil {
		if err := armorWriter.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func TestDecrypter(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	other, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}

	identityFile := filepath.Join(t.TempDir(), "age.key")
	if err := os.WriteFile(identityFile, []byte(identity.String()+"\n"), 0600); err != nil {
		t.Fatal(err)
	}

	d, err := NewDecrypter(identityFile)
	if err != nil {
		t.Fatal(err)
	}

	plaintext := []byte("secret value")
	tests := []struct {
		name       string
		ciphertext []byte
		wantErr    bool
	}{
		{name: "binary", ciphertext: encrypt(t, identity.Recipient(), plaintext, false)},
		{name: "armored", ciphertext: encrypt(t, identity.Recipient(), plaintext, true)},
		{name: "armored with surrounding whitespace", ciphertext: append(append([]byte("\n  "), encrypt(t, identity.Recipient(), plaintext, true)...), '\n', '\n')},
		{name: "wrong recipient", ciphertext: encrypt(t, other.Recipient(), plaintext, false), wantErr: true},
		{name: "empty plaintext", ciphertext: encrypt(t, identity.Recipient(), nil, false), wantErr: true},
		{name: "not encrypted", ciphertext: plaintext, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := d.Decrypt(tt.ciphertext)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Decrypt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !bytes.Equal(got, plaintext) {
				t.Fatalf("Decrypt() = %q, want %q", got, plaintext)
			}
		})
	}
}

func TestDecrypter_MaxPlaintextSize(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	d, err := NewDecrypterFromIdentities(identity)
	if err != nil {
		t.Fatal(err)
	}
	d.maxPlaintextSize = 4

	if _, err := d.Decrypt(encrypt(t, identity.Recipient(), []byte("1234"), false)); err != nil {
		t.Fatalf("expected plaintext of maximum size to be accepted, got %v", err)
	}
	if _, err := d.Decrypt(encrypt(t, identity.Recipient(), []byte("12345"), false)); err == nil {
		t.Fatal("expected oversized plaintext to be rejected")
	}
}

func TestNewDecrypter_Errors(t *testing.T) {
	if _, err := NewDecrypter(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected error for missing identity file")
	}
	if _, err := NewDecrypterFromIdentities(); err == nil {
		t.Fatal("expected error without identities")
	}
}
