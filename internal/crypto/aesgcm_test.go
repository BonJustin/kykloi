package crypto

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	pass := "secret-test-passphrase"
	original := "Hello, Wyrdgewin!"

	encrypted, err := EncryptPayload(original, pass)
	if err != nil {
		t.Fatalf("unexpected encrypt error: %v", err)
	}

	decrypted, err := DecryptPayload(encrypted, pass)
	if err != nil {
		t.Fatalf("unexpected decrypt error: %v", err)
	}

	if decrypted != original {
		t.Fatalf("expected %q, got %q", original, decrypted)
	}
}
