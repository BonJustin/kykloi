// Package crypto provides AES-GCM encryption and key derivation utilities.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	SaltSize        = 16
	NonceSize       = 12
	KeySize         = 32     // AES-256
	PBKDF2Rounds    = 100000 // Kykloi standard
	TagSize         = 16     // GCM standard tag size
	FingerprintSalt = "kykloi:key_rotation_fingerprint:v1"
)

var (
	ErrEnvelopeTooShort = errors.New("crypto: envelope too short")
	ErrDecryptionFailed = errors.New("crypto: authentication failed (incorrect passphrase or corrupted data)")
)

// DeriveKey implements PBKDF2-HMAC-SHA256 (RFC 2898 / RFC 8018)
// using only Go standard library primitives.
// Fully interoperable with browser WebCrypto window.crypto.subtle.deriveKey().
func DeriveKey(password string, salt []byte, iter int, keyLen int) []byte {
	prf := hmac.New(sha256.New, []byte(password))
	hashLen := prf.Size()
	numBlocks := (keyLen + hashLen - 1) / hashLen

	var (
		blockBuf [4]byte
		dk       = make([]byte, 0, numBlocks*hashLen)
		u        = make([]byte, hashLen)
		t        = make([]byte, hashLen)
	)

	for block := 1; block <= numBlocks; block++ {
		// U_1 = PRF(password, salt || INT_32_BE(block))
		prf.Reset()
		prf.Write(salt)
		binary.BigEndian.PutUint32(blockBuf[:], uint32(block))
		prf.Write(blockBuf[:])
		u = prf.Sum(u[:0])
		copy(t, u)

		// U_2 ... U_iter
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for k := 0; k < hashLen; k++ {
				t[k] ^= u[k]
			}
		}
		dk = append(dk, t...)
	}

	return dk[:keyLen]
}

// ComputePassphraseFingerprint creates a deterministic SHA-256 fingerprint of the passphrase.
func ComputePassphraseFingerprint(passphrase string) string {
	h := sha256.New()
	h.Write([]byte(FingerprintSalt))
	h.Write([]byte(passphrase))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Encrypt packages plaintext into Kykloi's envelope:
// salt(16) + iv(12) + ciphertext(N) + tag(16)
func Encrypt(plaintext []byte, passphrase string) ([]byte, error) {
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	iv := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, fmt.Errorf("failed to generate iv: %w", err)
	}

	key := DeriveKey(passphrase, salt, PBKDF2Rounds, KeySize)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Output buffer: Salt + IV + Ciphertext + Tag
	envelope := make([]byte, 0, SaltSize+NonceSize+len(plaintext)+gcm.Overhead())
	envelope = append(envelope, salt...)
	envelope = append(envelope, iv...)

	// gcm.Seal appends the ciphertext and 16-byte tag
	envelope = gcm.Seal(envelope, iv, plaintext, nil)

	return envelope, nil
}

// Decrypt opens and authenticates a Kykloi envelope.
func Decrypt(envelope []byte, passphrase string) ([]byte, error) {
	minLen := SaltSize + NonceSize + TagSize
	if len(envelope) < minLen {
		return nil, ErrEnvelopeTooShort
	}

	salt := envelope[:SaltSize]
	iv := envelope[SaltSize : SaltSize+NonceSize]
	ciphertextAndTag := envelope[SaltSize+NonceSize:]

	key := DeriveKey(passphrase, salt, PBKDF2Rounds, KeySize)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	plaintext, err := gcm.Open(nil, iv, ciphertextAndTag, nil)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	return plaintext, nil
}

// EncryptPayload encrypts UTF-8 content and formats as Base64 (for HTML payload embeds).
func EncryptPayload(content, passphrase string) (string, error) {
	envelope, err := Encrypt([]byte(content), passphrase)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(envelope), nil
}

// DecryptPayload decodes a Base64 string and decrypts the content (for CLI inspection).
func DecryptPayload(base64Payload, passphrase string) (string, error) {
	envelope, err := base64.StdEncoding.DecodeString(base64Payload)
	if err != nil {
		return "", fmt.Errorf("invalid base64 payload: %w", err)
	}
	plaintext, err := Decrypt(envelope, passphrase)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// EncryptBinaryFile encrypts a file atomically to dstPath.
func EncryptBinaryFile(srcPath, dstPath, passphrase string) error {
	plaintext, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read source file: %w", err)
	}

	envelope, err := Encrypt(plaintext, passphrase)
	if err != nil {
		return fmt.Errorf("failed to encrypt file: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return fmt.Errorf("failed to create destination dir: %w", err)
	}

	tmpFile := dstPath + ".tmp"
	if err := os.WriteFile(tmpFile, envelope, 0644); err != nil {
		return fmt.Errorf("failed to write tmp file: %w", err)
	}

	if err := os.Rename(tmpFile, dstPath); err != nil {
		_ = os.Remove(tmpFile)
		return fmt.Errorf("failed to commit encrypted file: %w", err)
	}

	return nil
}

// DecryptBinaryFile decrypts an on-disk .enc file directly to dstPath.
func DecryptBinaryFile(srcPath, dstPath, passphrase string) error {
	envelope, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read encrypted file: %w", err)
	}

	plaintext, err := Decrypt(envelope, passphrase)
	if err != nil {
		return fmt.Errorf("failed to decrypt file: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return fmt.Errorf("failed to create destination dir: %w", err)
	}

	return os.WriteFile(dstPath, plaintext, 0644)
}
