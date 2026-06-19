package security

import "testing"

func TestCredentialServiceEncryptDecrypt(t *testing.T) {
	t.Parallel()

	service, err := NewCredentialService()
	if err != nil {
		t.Fatalf("NewCredentialService() error = %v", err)
	}

	credential, err := service.Encrypt("secret-password")
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}
	if credential == nil {
		t.Fatal("Encrypt() returned nil credential")
	}
	if credential.Scheme != CredentialScheme {
		t.Fatalf("scheme = %q, want %q", credential.Scheme, CredentialScheme)
	}
	if credential.Ciphertext == "" || credential.Nonce == "" {
		t.Fatal("credential is missing ciphertext or nonce")
	}
	if credential.Ciphertext == "secret-password" {
		t.Fatal("ciphertext should not be plaintext")
	}

	plaintext, err := service.Decrypt(credential)
	if err != nil {
		t.Fatalf("Decrypt() error = %v", err)
	}
	if plaintext != "secret-password" {
		t.Fatalf("Decrypt() = %q, want secret-password", plaintext)
	}
}
