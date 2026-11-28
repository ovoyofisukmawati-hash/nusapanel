package main

import (
	"testing"
	"time"
)

func TestTOTPVector(t *testing.T) {
	// RFC 6238 SHA-1 test secret; this helper truncates to six digits.
	secret := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	at := time.Unix(59, 0)
	code, err := totpCode(secret, at)
	if err != nil { t.Fatal(err) }
	if code != "287082" { t.Fatalf("got %s, want 287082", code) }
	if !verifyTOTP(secret, code, at) { t.Fatal("expected valid code") }
	if verifyTOTP(secret, "000000", at) && code != "000000" { t.Fatal("unexpected code accepted") }
}

func TestMFASecretEncryption(t *testing.T) {
	key := []byte("01234567890123456789012345678901")
	sealed, err := encryptMFASecret(key, "TESTSECRET")
	if err != nil { t.Fatal(err) }
	plain, err := decryptMFASecret(key, sealed)
	if err != nil || plain != "TESTSECRET" { t.Fatalf("decrypt: %q, %v", plain, err) }
	if _, err := decryptMFASecret([]byte("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"), sealed); err == nil { t.Fatal("wrong key should fail") }
}
