package http_replication

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"filippo.io/age"
	"github.com/soerenschneider/sc-agent/internal/domain/http_replication"
	"github.com/soerenschneider/sc-agent/pkg/agecrypt"
)

const (
	testSource          = "https://example.com/secret.age"
	testSignatureSource = "https://example.com/secret.age.sig"
)

type fakeClient struct {
	body      []byte
	signature []byte
}

func (f *fakeClient) Do(req *http.Request) (*http.Response, error) {
	body := f.body
	if req.URL.String() == testSignatureSource {
		body = f.signature
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
}

// fakeVerifier accepts a signature if it equals "signed:" + data
type fakeVerifier struct{}

func (f fakeVerifier) Verify(data, signature []byte) error {
	if string(signature) != "signed:"+string(data) {
		return errors.New("invalid signature")
	}
	return nil
}

type fakeStorage struct {
	data   []byte
	writes int
}

func (f *fakeStorage) Read() ([]byte, error) {
	if f.data == nil {
		return nil, errors.New("not found")
	}
	return f.data, nil
}

func (f *fakeStorage) CanRead() error { return nil }

func (f *fakeStorage) Write(data []byte) error {
	f.data = data
	f.writes++
	return nil
}

func encrypt(t *testing.T, recipient age.Recipient, plaintext string) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	w, err := age.Encrypt(buf, recipient)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(plaintext)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestReplicate_AgeDecrypt(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	decrypter, err := agecrypt.NewDecrypterFromIdentities(identity)
	if err != nil {
		t.Fatal(err)
	}

	client := &fakeClient{body: encrypt(t, identity.Recipient(), "secret")}
	storage := &fakeStorage{}
	item := http_replication.ReplicationItem{
		ReplicationConf: http_replication.ReplicationConf{
			Id:     "item",
			Source: testSource,
			FileValidation: &http_replication.FileValidation{
				Test: "starts_with",
				Arg:  "sec",
			},
		},
		Destination: storage,
		Decrypter:   decrypter,
	}

	svc, err := New(client, []http_replication.ReplicationItem{item})
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.Replicate(context.Background(), item); err != nil {
		t.Fatalf("Replicate() error = %v", err)
	}
	if string(storage.data) != "secret" {
		t.Fatalf("expected decrypted payload on disk, got %q", storage.data)
	}

	// the same plaintext encrypted again yields a different ciphertext, which must not cause a rewrite
	client.body = encrypt(t, identity.Recipient(), "secret")
	if err := svc.Replicate(context.Background(), item); err != nil {
		t.Fatalf("Replicate() error = %v", err)
	}
	if storage.writes != 1 {
		t.Fatalf("expected exactly one write, got %d", storage.writes)
	}

	// payloads that can not be decrypted are never written
	client.body = []byte("not encrypted")
	if err := svc.Replicate(context.Background(), item); err == nil {
		t.Fatal("expected error for payload that can not be decrypted")
	}
	if string(storage.data) != "secret" || storage.writes != 1 {
		t.Fatalf("expected file to be untouched, got %q after %d writes", storage.data, storage.writes)
	}
}

func TestReplicate_Signature(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	decrypter, err := agecrypt.NewDecrypterFromIdentities(identity)
	if err != nil {
		t.Fatal(err)
	}

	ciphertext := encrypt(t, identity.Recipient(), "secret")
	client := &fakeClient{body: ciphertext, signature: []byte("signed:" + string(ciphertext))}
	storage := &fakeStorage{}
	item := http_replication.ReplicationItem{
		ReplicationConf: http_replication.ReplicationConf{Id: "item", Source: testSource},
		Destination:     storage,
		Decrypter:       decrypter,
		Signature:       &http_replication.SignatureVerification{Source: testSignatureSource, Verifier: fakeVerifier{}},
	}

	svc, err := New(client, []http_replication.ReplicationItem{item})
	if err != nil {
		t.Fatal(err)
	}

	// the signature is made over the ciphertext as served
	if err := svc.Replicate(context.Background(), item); err != nil {
		t.Fatalf("Replicate() error = %v", err)
	}
	if string(storage.data) != "secret" {
		t.Fatalf("expected decrypted payload on disk, got %q", storage.data)
	}

	// a payload with an invalid signature is never written
	client.body = encrypt(t, identity.Recipient(), "tampered")
	if err := svc.Replicate(context.Background(), item); err == nil {
		t.Fatal("expected error for invalid signature")
	}
	if string(storage.data) != "secret" || storage.writes != 1 {
		t.Fatalf("expected file to be untouched, got %q after %d writes", storage.data, storage.writes)
	}

	// oversized signatures are rejected
	client.body = ciphertext
	client.signature = bytes.Repeat([]byte("a"), maxSignatureSize+1)
	if err := svc.Replicate(context.Background(), item); err == nil {
		t.Fatal("expected error for oversized signature")
	}
}
