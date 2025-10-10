// Package crypto предоставляет утилиты шифрования и дешифрования для GophKeeper.
// Использует AES-256-GCM для аутентифицированного шифрования, обеспечивающего конфиденциальность и целостность данных.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	KeySize = 32
	NonceSize = 12
	SaltSize = 32
	PBKDF2Iterations = 100000
)

var (
	// ErrInvalidKeySize возвращается при неверном размере ключа
	ErrInvalidKeySize = errors.New("invalid key size")
	// ErrEncryptionFailed возвращается при ошибке шифрования
	ErrEncryptionFailed = errors.New("encryption failed")
	// ErrDecryptionFailed возвращается при ошибке дешифрования
	ErrDecryptionFailed = errors.New("decryption failed")
	// ErrInvalidCiphertext возвращается при слишком коротком зашифрованном тексте
	ErrInvalidCiphertext = errors.New("invalid ciphertext")
)

// Encryptor предоставляет методы для шифрования и дешифрования данных
type Encryptor struct {
	key []byte
}

// NewEncryptor создает новый Encryptor с предоставленным ключом.
// Ключ должен быть 32 байта (256 бит) для AES-256.
func NewEncryptor(key []byte) (*Encryptor, error) {
	if len(key) != KeySize {
		return nil, ErrInvalidKeySize
	}
	return &Encryptor{key: key}, nil
}

// NewEncryptorFromPassword создает новый Encryptor, деривируя ключ из пароля.
// Использует PBKDF2 с SHA-256 для деривации ключа.
func NewEncryptorFromPassword(password string, salt []byte) (*Encryptor, error) {
	if len(salt) < SaltSize {
		return nil, fmt.Errorf("salt must be at least %d bytes", SaltSize)
	}
	key := pbkdf2.Key([]byte(password), salt, PBKDF2Iterations, KeySize, sha256.New)
	return NewEncryptor(key)
}

// Encrypt шифрует открытый текст с помощью AES-256-GCM и возвращает зашифрованный текст и nonce.
// Nonce генерируется случайно для каждой операции шифрования.
func (e *Encryptor) Encrypt(plaintext []byte) (ciphertext []byte, nonce []byte, err error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrEncryptionFailed, err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrEncryptionFailed, err)
	}

	nonce = make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, fmt.Errorf("%w: failed to generate nonce: %v", ErrEncryptionFailed, err)
	}

	ciphertext = aesGCM.Seal(nil, nonce, plaintext, nil)
	return ciphertext, nonce, nil
}

// Decrypt дешифрует зашифрованный текст с помощью AES-256-GCM.
func (e *Encryptor) Decrypt(ciphertext []byte, nonce []byte) (plaintext []byte, err error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}

	plaintext, err = aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}

	return plaintext, nil
}

// GenerateKey генерирует случайный 256-битный ключ для AES-256.
func GenerateKey() ([]byte, error) {
	key := make([]byte, KeySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}
	return key, nil
}

// GenerateSalt генерирует случайную соль.
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}
	return salt, nil
}

// HashPassword хэширует пароль с использованием PBKDF2 и SHA-256.
// Возвращает base64-закодированную строку, содержащую соль и хэш.
func HashPassword(password string) (string, error) {
	salt, err := GenerateSalt()
	if err != nil {
		return "", err
	}

	hash := pbkdf2.Key([]byte(password), salt, PBKDF2Iterations, KeySize, sha256.New)

	combined := append(salt, hash...)
	return base64.StdEncoding.EncodeToString(combined), nil
}

// VerifyPassword проверяет пароль хэша, созданного HashPassword.
func VerifyPassword(password, encodedHash string) (bool, error) {
	combined, err := base64.StdEncoding.DecodeString(encodedHash)
	if err != nil {
		return false, fmt.Errorf("failed to decode hash: %w", err)
	}

	if len(combined) < SaltSize+KeySize {
		return false, errors.New("invalid hash format")
	}

	salt := combined[:SaltSize]
	hash := combined[SaltSize:]

	expectedHash := pbkdf2.Key([]byte(password), salt, PBKDF2Iterations, KeySize, sha256.New)

	if len(hash) != len(expectedHash) {
		return false, nil
	}

	var result byte
	for i := 0; i < len(hash); i++ {
		result |= hash[i] ^ expectedHash[i]
	}

	return result == 0, nil
}
