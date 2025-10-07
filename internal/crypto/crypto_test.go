package crypto

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateKey(t *testing.T) {
	key, err := GenerateKey()
	require.NoError(t, err)
	assert.Len(t, key, KeySize)

	key2, err := GenerateKey()
	require.NoError(t, err)
	assert.NotEqual(t, key, key2)
}

func TestGenerateSalt(t *testing.T) {
	salt, err := GenerateSalt()
	require.NoError(t, err)
	assert.Len(t, salt, SaltSize)

	salt2, err := GenerateSalt()
	require.NoError(t, err)
	assert.NotEqual(t, salt, salt2)
}

func TestNewEncryptor(t *testing.T) {
	t.Run("valid key", func(t *testing.T) {
		key, err := GenerateKey()
		require.NoError(t, err)

		enc, err := NewEncryptor(key)
		require.NoError(t, err)
		assert.NotNil(t, enc)
	})

	t.Run("invalid key size", func(t *testing.T) {
		invalidKey := []byte("short")
		enc, err := NewEncryptor(invalidKey)
		assert.Error(t, err)
		assert.Nil(t, enc)
		assert.ErrorIs(t, err, ErrInvalidKeySize)
	})
}

func TestNewEncryptorFromPassword(t *testing.T) {
	t.Run("valid password and salt", func(t *testing.T) {
		password := "securePassword123!"
		salt, err := GenerateSalt()
		require.NoError(t, err)

		enc, err := NewEncryptorFromPassword(password, salt)
		require.NoError(t, err)
		assert.NotNil(t, enc)
	})

	t.Run("invalid salt size", func(t *testing.T) {
		password := "securePassword123!"
		invalidSalt := []byte("short")

		enc, err := NewEncryptorFromPassword(password, invalidSalt)
		assert.Error(t, err)
		assert.Nil(t, enc)
	})

	t.Run("same password and salt produce same key", func(t *testing.T) {
		password := "securePassword123!"
		salt, err := GenerateSalt()
		require.NoError(t, err)

		enc1, err := NewEncryptorFromPassword(password, salt)
		require.NoError(t, err)

		enc2, err := NewEncryptorFromPassword(password, salt)
		require.NoError(t, err)

		assert.Equal(t, enc1.key, enc2.key)
	})
}

func TestEncryptDecrypt(t *testing.T) {
	key, err := GenerateKey()
	require.NoError(t, err)

	enc, err := NewEncryptor(key)
	require.NoError(t, err)

	testCases := []struct {
		name      string
		plaintext []byte
	}{
		{
			name:      "simple text",
			plaintext: []byte("Hello, World!"),
		},
		{
			name:      "empty data",
			plaintext: []byte(""),
		},
		{
			name:      "binary data",
			plaintext: []byte{0x00, 0x01, 0x02, 0xFF, 0xFE},
		},
		{
			name:      "long text",
			plaintext: bytes.Repeat([]byte("a"), 10000),
		},
		{
			name:      "json data",
			plaintext: []byte(`{"username":"user","password":"pass123"}`),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ciphertext, nonce, err := enc.Encrypt(tc.plaintext)
			require.NoError(t, err)
			assert.NotEmpty(t, ciphertext)
			assert.Len(t, nonce, NonceSize)

			if len(tc.plaintext) > 0 {
				assert.NotEqual(t, tc.plaintext, ciphertext)
			}

			decrypted, err := enc.Decrypt(ciphertext, nonce)
			require.NoError(t, err)

			if len(tc.plaintext) == 0 {
				assert.Empty(t, decrypted)
			} else {
				assert.Equal(t, tc.plaintext, decrypted)
			}
		})
	}
}

func TestEncryptProducesDifferentCiphertexts(t *testing.T) {
	key, err := GenerateKey()
	require.NoError(t, err)

	enc, err := NewEncryptor(key)
	require.NoError(t, err)

	plaintext := []byte("Same plaintext")

	ciphertext1, nonce1, err := enc.Encrypt(plaintext)
	require.NoError(t, err)

	ciphertext2, nonce2, err := enc.Encrypt(plaintext)
	require.NoError(t, err)

	assert.NotEqual(t, ciphertext1, ciphertext2)
	assert.NotEqual(t, nonce1, nonce2)

	decrypted1, err := enc.Decrypt(ciphertext1, nonce1)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted1)

	decrypted2, err := enc.Decrypt(ciphertext2, nonce2)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted2)
}

func TestDecryptWithWrongKey(t *testing.T) {
	key1, err := GenerateKey()
	require.NoError(t, err)

	key2, err := GenerateKey()
	require.NoError(t, err)

	enc1, err := NewEncryptor(key1)
	require.NoError(t, err)

	enc2, err := NewEncryptor(key2)
	require.NoError(t, err)

	plaintext := []byte("Secret message")
	ciphertext, nonce, err := enc1.Encrypt(plaintext)
	require.NoError(t, err)

	_, err = enc2.Decrypt(ciphertext, nonce)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrDecryptionFailed)
}

func TestDecryptWithWrongNonce(t *testing.T) {
	key, err := GenerateKey()
	require.NoError(t, err)

	enc, err := NewEncryptor(key)
	require.NoError(t, err)

	plaintext := []byte("Secret message")
	ciphertext, _, err := enc.Encrypt(plaintext)
	require.NoError(t, err)

	wrongNonce := make([]byte, NonceSize)
	for i := range wrongNonce {
		wrongNonce[i] = 0xFF
	}

	_, err = enc.Decrypt(ciphertext, wrongNonce)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrDecryptionFailed)
}

func TestHashPassword(t *testing.T) {
	password := "securePassword123!"

	hash, err := HashPassword(password)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)

	hash2, err := HashPassword(password)
	require.NoError(t, err)
	assert.NotEqual(t, hash, hash2)
}

func TestVerifyPassword(t *testing.T) {
	t.Run("correct password", func(t *testing.T) {
		password := "securePassword123!"

		hash, err := HashPassword(password)
		require.NoError(t, err)

		valid, err := VerifyPassword(password, hash)
		require.NoError(t, err)
		assert.True(t, valid)
	})

	t.Run("incorrect password", func(t *testing.T) {
		password := "securePassword123!"
		wrongPassword := "wrongPassword456!"

		hash, err := HashPassword(password)
		require.NoError(t, err)

		valid, err := VerifyPassword(wrongPassword, hash)
		require.NoError(t, err)
		assert.False(t, valid)
	})

	t.Run("invalid hash format", func(t *testing.T) {
		password := "securePassword123!"
		invalidHash := "invalidHash"

		valid, err := VerifyPassword(password, invalidHash)
		assert.Error(t, err)
		assert.False(t, valid)
	})

	t.Run("empty password", func(t *testing.T) {
		password := ""

		hash, err := HashPassword(password)
		require.NoError(t, err)

		valid, err := VerifyPassword(password, hash)
		require.NoError(t, err)
		assert.True(t, valid)
	})
}

func TestPasswordHashingIsSecure(t *testing.T) {
	password1 := "password123"
	password2 := "password124"

	hash1, err := HashPassword(password1)
	require.NoError(t, err)

	hash2, err := HashPassword(password2)
	require.NoError(t, err)

	assert.NotEqual(t, hash1, hash2)

	valid, err := VerifyPassword(password1, hash1)
	require.NoError(t, err)
	assert.True(t, valid)

	valid, err = VerifyPassword(password2, hash1)
	require.NoError(t, err)
	assert.False(t, valid)

	valid, err = VerifyPassword(password1, hash2)
	require.NoError(t, err)
	assert.False(t, valid)

	valid, err = VerifyPassword(password2, hash2)
	require.NoError(t, err)
	assert.True(t, valid)
}
