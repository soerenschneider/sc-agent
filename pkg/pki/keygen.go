package pki

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
)

const (
	KeyTypeRsa     = "rsa"
	KeyTypeEc      = "ec"
	KeyTypeEd25519 = "ed25519"

	DefaultKeyType   = KeyTypeRsa
	defaultRsaBits   = 3072
	defaultEcBits    = 256
	minimumRsaKeyLen = 3072
)

// GeneratePrivateKey generates a new private key of the given type, defaulting to rsa which matches the default of
// Vault PKI roles. If bits is 0, a sensible default for the key type is chosen. bits is ignored for ed25519 keys.
func GeneratePrivateKey(keyType string, bits int) (crypto.Signer, error) {
	if keyType == "" {
		keyType = DefaultKeyType
	}

	switch keyType {
	case KeyTypeRsa:
		if bits == 0 {
			bits = defaultRsaBits
		}
		if bits < minimumRsaKeyLen {
			return nil, fmt.Errorf("rsa key length must be at least %d bits, got %d", minimumRsaKeyLen, bits)
		}
		return rsa.GenerateKey(rand.Reader, bits)
	case KeyTypeEc:
		if bits == 0 {
			bits = defaultEcBits
		}
		curve, err := getCurve(bits)
		if err != nil {
			return nil, err
		}
		return ecdsa.GenerateKey(curve, rand.Reader)
	case KeyTypeEd25519:
		_, key, err := ed25519.GenerateKey(rand.Reader)
		return key, err
	default:
		return nil, fmt.Errorf("unsupported key type %q", keyType)
	}
}

func getCurve(bits int) (elliptic.Curve, error) {
	switch bits {
	case 224:
		return elliptic.P224(), nil
	case 256:
		return elliptic.P256(), nil
	case 384:
		return elliptic.P384(), nil
	case 521:
		return elliptic.P521(), nil
	default:
		return nil, fmt.Errorf("unsupported ec key length %d", bits)
	}
}

// EncodePrivateKeyPem encodes the private key to PEM using the same formats that Vault uses when it generates keys:
// PKCS#1 for RSA, SEC 1 for EC and PKCS#8 for ed25519 keys.
func EncodePrivateKeyPem(key crypto.Signer) ([]byte, error) {
	var block *pem.Block
	switch k := key.(type) {
	case *rsa.PrivateKey:
		block = &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}
	case *ecdsa.PrivateKey:
		der, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			return nil, err
		}
		block = &pem.Block{Type: "EC PRIVATE KEY", Bytes: der}
	case ed25519.PrivateKey:
		der, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			return nil, err
		}
		block = &pem.Block{Type: "PRIVATE KEY", Bytes: der}
	default:
		return nil, fmt.Errorf("unsupported private key type %T", key)
	}

	return pem.EncodeToMemory(block), nil
}

// CreateCsrPem creates a PEM encoded certificate signing request that is signed by the given key.
func CreateCsrPem(key crypto.Signer, commonName string, dnsNames []string, ipSans []string) ([]byte, error) {
	if key == nil {
		return nil, errors.New("empty key provided")
	}

	var ips []net.IP
	for _, ipSan := range ipSans {
		ip := net.ParseIP(ipSan)
		if ip == nil {
			return nil, fmt.Errorf("invalid ip san %q", ipSan)
		}
		ips = append(ips, ip)
	}

	template := &x509.CertificateRequest{
		Subject: pkix.Name{
			CommonName: commonName,
		},
		DNSNames:    dnsNames,
		IPAddresses: ips,
	}

	der, err := x509.CreateCertificateRequest(rand.Reader, template, key)
	if err != nil {
		return nil, fmt.Errorf("could not create csr: %w", err)
	}

	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}), nil
}
