package pki

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"testing"
	"time"

	vault "github.com/hashicorp/vault/api"
	domain "github.com/soerenschneider/sc-agent/internal/domain/x509"
	"github.com/soerenschneider/sc-agent/pkg/pki"
)

type fakeVaultClient struct {
	path    string
	reqData map[string]any
	resp    *vault.Secret
}

func (f *fakeVaultClient) WriteWithContext(_ context.Context, path string, reqData map[string]any) (*vault.Secret, error) {
	f.path = path
	f.reqData = reqData
	return f.resp, nil
}

func (f *fakeVaultClient) ReadWithContext(_ context.Context, _ string) (*vault.Secret, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeVaultClient) ReadRawWithContext(_ context.Context, _ string) (*vault.Response, error) {
	return nil, errors.New("not implemented")
}

func TestVaultX509Client_Sign(t *testing.T) {
	fake := &fakeVaultClient{
		resp: &vault.Secret{Data: map[string]any{
			"certificate": "cert",
			"issuing_ca":  "ca",
			"ca_chain":    []any{"ca", "root"},
		}},
	}

	client, err := NewVaultClient(fake, WithMountPath("my-pki"))
	if err != nil {
		t.Fatal(err)
	}

	certData, err := client.Sign(context.Background(), domain.CertificateConfig{Role: "my-role", CommonName: "host.example.com"}, []byte("csr"))
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}

	if fake.path != "my-pki/sign/my-role" {
		t.Errorf("unexpected path %q", fake.path)
	}
	if fake.reqData["csr"] != "csr" {
		t.Errorf("csr not passed to vault: %v", fake.reqData)
	}
	if fake.reqData["common_name"] != "host.example.com" {
		t.Errorf("common_name not passed to vault: %v", fake.reqData)
	}
	if certData.HasPrivateKey() {
		t.Error("expected no private key in signed response")
	}
	if string(certData.Certificate) != "cert" || string(certData.CaData) != "ca" || string(certData.CaChain) != "ca\nroot" {
		t.Errorf("unexpected cert data %+v", certData)
	}
}

func TestVaultX509Client_SignEmptyCsr(t *testing.T) {
	client, err := NewVaultClient(&fakeVaultClient{})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.Sign(context.Background(), domain.CertificateConfig{Role: "role"}, nil); err == nil {
		t.Fatal("expected error for empty csr")
	}
}

// signingX509Client acts like a CA and signs incoming CSRs with a self-generated CA key.
type signingX509Client struct {
	X509Client
	issueCalled bool
}

func (s *signingX509Client) Issue(_ context.Context, _ domain.CertificateConfig) (*pki.CertData, error) {
	s.issueCalled = true
	return nil, errors.New("issue must not be called")
}

func (s *signingX509Client) Sign(_ context.Context, _ domain.CertificateConfig, csrPem []byte) (*pki.CertData, error) {
	block, _ := pem.Decode(csrPem)
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		return nil, err
	}

	caKey, err := pki.GeneratePrivateKey(pki.KeyTypeEc, 256)
	if err != nil {
		return nil, err
	}

	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "ca"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	caDer, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, caKey.Public(), caKey)
	if err != nil {
		return nil, err
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      csr.Subject,
		DNSNames:     csr.DNSNames,
		IPAddresses:  csr.IPAddresses,
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Hour),
	}
	certDer, err := x509.CreateCertificate(rand.Reader, template, caTemplate, csr.PublicKey, caKey)
	if err != nil {
		return nil, err
	}

	return &pki.CertData{
		Certificate: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDer}),
		CaData:      pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDer}),
	}, nil
}

func TestService_requestCertificate_GenerateKeyLocally(t *testing.T) {
	for _, keyType := range []string{pki.KeyTypeEc, pki.KeyTypeRsa, pki.KeyTypeEd25519} {
		t.Run(keyType, func(t *testing.T) {
			client := &signingX509Client{}
			svc := &Service{client: client}

			req := domain.CertificateConfig{
				Id:                 "test",
				Role:               "role",
				CommonName:         "host.example.com",
				AltNames:           []string{"alt.example.com"},
				IpSans:             []string{"192.168.1.1"},
				GenerateKeyLocally: true,
				KeyType:            keyType,
			}

			certData, err := svc.requestCertificate(context.Background(), req)
			if err != nil {
				t.Fatalf("requestCertificate() error = %v", err)
			}
			if client.issueCalled {
				t.Fatal("expected sign instead of issue")
			}
			if !certData.HasPrivateKey() {
				t.Fatal("expected locally generated private key in cert data")
			}

			// make sure the locally generated private key matches the signed certificate
			if _, err := tls.X509KeyPair(certData.Certificate, certData.PrivateKey); err != nil {
				t.Fatalf("private key does not match certificate: %v", err)
			}

			cert, err := pki.ParseCertPem(certData.Certificate)
			if err != nil {
				t.Fatal(err)
			}
			if cert.Subject.CommonName != "host.example.com" || len(cert.DNSNames) != 1 || len(cert.IPAddresses) != 1 {
				t.Errorf("csr data not carried over to certificate: %v %v %v", cert.Subject.CommonName, cert.DNSNames, cert.IPAddresses)
			}
		})
	}
}
