package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/denisbrodbeck/machineid"
	"golang.org/x/crypto/hkdf"
)

const (
	CredentialScheme = "machineid-hkdf-sha256-aes-256-gcm"
	appID            = "vibeEmbyPlayer.credentials.v1"
	hkdfInfo         = "vibeEmbyPlayer/local-config/password"
)

type EncryptedCredential struct {
	Scheme     string `json:"scheme"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

type CredentialService struct {
	key []byte
}

func NewCredentialService() (*CredentialService, error) {
	protectedID, err := machineid.ProtectedID(appID)
	if err != nil {
		return nil, fmt.Errorf("read protected machine id: %w", err)
	}
	key, err := deriveKey([]byte(protectedID))
	if err != nil {
		return nil, err
	}
	return &CredentialService{key: key}, nil
}

func deriveKey(secret []byte) ([]byte, error) {
	reader := hkdf.New(sha256.New, secret, []byte(appID), []byte(hkdfInfo))
	key := make([]byte, 32)
	if _, err := io.ReadFull(reader, key); err != nil {
		return nil, fmt.Errorf("derive credential key: %w", err)
	}
	return key, nil
}

func (s *CredentialService) Encrypt(plaintext string) (*EncryptedCredential, error) {
	if plaintext == "" {
		return nil, nil
	}
	gcm, err := s.gcm()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generate credential nonce: %w", err)
	}
	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), []byte(CredentialScheme))
	return &EncryptedCredential{
		Scheme:     CredentialScheme,
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
	}, nil
}

func (s *CredentialService) Decrypt(credential *EncryptedCredential) (string, error) {
	if credential == nil || credential.Ciphertext == "" {
		return "", nil
	}
	if credential.Scheme != CredentialScheme {
		return "", fmt.Errorf("unsupported credential scheme %q", credential.Scheme)
	}
	gcm, err := s.gcm()
	if err != nil {
		return "", err
	}
	nonce, err := base64.StdEncoding.DecodeString(credential.Nonce)
	if err != nil {
		return "", fmt.Errorf("decode credential nonce: %w", err)
	}
	ciphertext, err := base64.StdEncoding.DecodeString(credential.Ciphertext)
	if err != nil {
		return "", fmt.Errorf("decode credential ciphertext: %w", err)
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, []byte(CredentialScheme))
	if err != nil {
		return "", fmt.Errorf("decrypt credential: %w", err)
	}
	return string(plaintext), nil
}

func (s *CredentialService) gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, fmt.Errorf("create aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	return gcm, nil
}
