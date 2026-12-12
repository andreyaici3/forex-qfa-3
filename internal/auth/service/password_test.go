package service

import "testing"

func TestHashPassword(t *testing.T) {
	password := "SecurePassword123!"

	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if hash == "" {
		t.Fatal("expected password hash, got empty string")
	}

	if hash == password {
		t.Fatal("password hash must not equal original password")
	}

	valid, err := verifyPassword(password, hash)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !valid {
		t.Fatal("expected password verification to succeed")
	}
}

func TestVerifyPasswordWithWrongPassword(t *testing.T) {
	password := "SecurePassword123!"

	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	valid, err := verifyPassword("WrongPassword123!", hash)
	if err != nil {
		t.Fatalf("verify password: %v", err)
	}

	if valid {
		t.Fatal("expected password verification to fail")
	}
}

func TestHashPasswordGeneratesDifferentHashes(t *testing.T) {
	password := "SecurePassword123!"

	firstHash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("first hash: %v", err)
	}

	secondHash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("second hash: %v", err)
	}

	if firstHash == secondHash {
		t.Fatal("expected different hashes because salts should be random")
	}
}
