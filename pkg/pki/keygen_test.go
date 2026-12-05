package pki

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func TestGeneratePrivateKey(t *testing.T) {
	tests := []struct {
		name    string
		keyType string
		bits    int
		pemType string
		wantErr bool
	}{
		{name: "default", pemType: "RSA PRIVATE KEY"},
		{name: "ec 384", keyType: KeyTypeEc, bits: 384, pemType: "EC PRIVATE KEY"},
		{name: "rsa default", keyType: KeyTypeRsa, pemType: "RSA PRIVATE KEY"},
		{name: "ed25519", keyType: KeyTypeEd25519, pemType: "PRIVATE KEY"},
		{name: "rsa too short", keyType: KeyTypeRsa, bits: 1024, wantErr: true},
		{name: "ec invalid bits", keyType: KeyTypeEc, bits: 123, wantErr: true},
		{name: "unknown type", keyType: "dsa", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := GeneratePrivateKey(tt.keyType, tt.bits)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GeneratePrivateKey() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}

			encoded, err := EncodePrivateKeyPem(key)
			if err != nil {
				t.Fatalf("EncodePrivateKeyPem() error = %v", err)
			}

			block, _ := pem.Decode(encoded)
			if block == nil || block.Type != tt.pemType {
				t.Fatalf("expected pem block of type %q, got %v", tt.pemType, block)
			}

			csrPem, err := CreateCsrPem(key, "test.example.com", []string{"alt.example.com"}, []string{"10.0.0.1"})
			if err != nil {
				t.Fatalf("CreateCsrPem() error = %v", err)
			}

			csrBlock, _ := pem.Decode(csrPem)
			csr, err := x509.ParseCertificateRequest(csrBlock.Bytes)
			if err != nil {
				t.Fatalf("could not parse csr: %v", err)
			}
			if err := csr.CheckSignature(); err != nil {
				t.Fatalf("invalid csr signature: %v", err)
			}
			if csr.Subject.CommonName != "test.example.com" {
				t.Errorf("unexpected common name %q", csr.Subject.CommonName)
			}
			if len(csr.DNSNames) != 1 || csr.DNSNames[0] != "alt.example.com" {
				t.Errorf("unexpected dns names %v", csr.DNSNames)
			}
			if len(csr.IPAddresses) != 1 || csr.IPAddresses[0].String() != "10.0.0.1" {
				t.Errorf("unexpected ip addresses %v", csr.IPAddresses)
			}

			switch csr.PublicKey.(type) {
			case *rsa.PublicKey, *ecdsa.PublicKey, ed25519.PublicKey:
			default:
				t.Errorf("unexpected public key type %T", csr.PublicKey)
			}
		})
	}
}

func TestCreateCsrPem_InvalidIp(t *testing.T) {
	key, err := GeneratePrivateKey(KeyTypeEc, 0)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := CreateCsrPem(key, "test", nil, []string{"not-an-ip"}); err == nil {
		t.Fatal("expected error for invalid ip san")
	}
}
