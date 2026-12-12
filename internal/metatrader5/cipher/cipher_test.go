package cipher

import (
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func newTestCipher(t *testing.T) *Cipher {
	t.Helper()

	key := make([]byte, keyLength)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test key: %v", err)
	}

	c, err := New(base64.StdEncoding.EncodeToString(key))
	if err != nil {
		t.Fatalf("create cipher: %v", err)
	}

	return c
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	c := newTestCipher(t)

	encrypted, err := c.Encrypt("SuperSecretPassword!")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	if encrypted == "SuperSecretPassword!" {
		t.Fatal("ciphertext must differ from plaintext")
	}

	decrypted, err := c.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}

	if decrypted != "SuperSecretPassword!" {
		t.Fatalf("expected plaintext, got %q", decrypted)
	}
}

func TestEncryptProducesUniqueCiphertext(t *testing.T) {
	c := newTestCipher(t)

	first, err := c.Encrypt("same-password")
	if err != nil {
		t.Fatalf("encrypt first: %v", err)
	}

	second, err := c.Encrypt("same-password")
	if err != nil {
		t.Fatalf("encrypt second: %v", err)
	}

	if first == second {
		t.Fatal("ciphertext must differ across encryptions")
	}
}

func TestDecryptRejectsTamperedCiphertext(t *testing.T) {
	c := newTestCipher(t)

	encrypted, err := c.Encrypt("password")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	raw, err := base64.RawStdEncoding.DecodeString(encrypted)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	raw[len(raw)-1] ^= 0xff

	if _, err := c.Decrypt(
		base64.RawStdEncoding.EncodeToString(raw),
	); err == nil {
		t.Fatal("expected tampered ciphertext to fail")
	}
}

func TestNewRejectsInvalidKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "empty", key: ""},
		{name: "not base64", key: "not-base64!"},
		{name: "wrong length", key: base64.StdEncoding.EncodeToString([]byte("short"))},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := New(test.key); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
