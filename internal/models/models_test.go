package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestItemTypeConstants(t *testing.T) {
	tests := []struct {
		name     string
		itemType ItemType
		expected string
	}{
		{"credentials", ItemTypeCredentials, "credentials"},
		{"text", ItemTypeText, "text"},
		{"binary", ItemTypeBinary, "binary"},
		{"card", ItemTypeCard, "card"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, ItemType(tt.expected), tt.itemType)
		})
	}
}

func TestUserJSONSerialization(t *testing.T) {
	user := &User{
		ID:           "user-123",
		Username:     "testuser",
		Email:        "test@example.com",
		PasswordHash: "secret-hash",
		OTPSecret:    "secret-otp",
		OTPEnabled:   true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	data, err := json.Marshal(user)
	require.NoError(t, err)

	dataStr := string(data)
	assert.NotContains(t, dataStr, "secret-hash")
	assert.NotContains(t, dataStr, "secret-otp")
	assert.Contains(t, dataStr, "testuser")
	assert.Contains(t, dataStr, "test@example.com")
}

func TestDataItemJSONSerialization(t *testing.T) {
	item := &DataItem{
		ID:              "item-123",
		UserID:          "user-123",
		Type:            ItemTypeCredentials,
		Name:            "Test Item",
		Metadata:        "test metadata",
		EncryptedData:   []byte("encrypted"),
		EncryptionNonce: []byte("nonce"),
		Version:         1,
		Deleted:         false,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	data, err := json.Marshal(item)
	require.NoError(t, err)

	dataStr := string(data)
	assert.NotContains(t, dataStr, "encrypted")
	assert.NotContains(t, dataStr, "nonce")
	assert.Contains(t, dataStr, "Test Item")
}

func TestCredentialsDataSerialization(t *testing.T) {
	creds := &CredentialsData{
		Login:    "user@example.com",
		Password: "password123",
		URL:      "https://example.com",
	}

	data, err := json.Marshal(creds)
	require.NoError(t, err)

	var decoded CredentialsData
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, creds.Login, decoded.Login)
	assert.Equal(t, creds.Password, decoded.Password)
	assert.Equal(t, creds.URL, decoded.URL)
}

func TestTextDataSerialization(t *testing.T) {
	textData := &TextData{
		Content: "This is a test note with multiple lines\nLine 2\nLine 3",
	}

	data, err := json.Marshal(textData)
	require.NoError(t, err)

	var decoded TextData
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, textData.Content, decoded.Content)
}

func TestBinaryDataSerialization(t *testing.T) {
	binaryData := &BinaryData{
		Content:  []byte{0x00, 0x01, 0x02, 0xFF, 0xFE},
		Filename: "test.bin",
		MimeType: "application/octet-stream",
	}

	data, err := json.Marshal(binaryData)
	require.NoError(t, err)

	var decoded BinaryData
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, binaryData.Content, decoded.Content)
	assert.Equal(t, binaryData.Filename, decoded.Filename)
	assert.Equal(t, binaryData.MimeType, decoded.MimeType)
}

func TestCardDataSerialization(t *testing.T) {
	cardData := &CardData{
		Number:     "1234567812345678",
		HolderName: "John Doe",
		ExpiryDate: "12/25",
		CVV:        "123",
		BankName:   "Test Bank",
	}

	data, err := json.Marshal(cardData)
	require.NoError(t, err)

	var decoded CardData
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, cardData.Number, decoded.Number)
	assert.Equal(t, cardData.HolderName, decoded.HolderName)
	assert.Equal(t, cardData.ExpiryDate, decoded.ExpiryDate)
	assert.Equal(t, cardData.CVV, decoded.CVV)
	assert.Equal(t, cardData.BankName, decoded.BankName)
}

func TestSyncRequestResponse(t *testing.T) {
	now := time.Now()

	syncReq := &SyncRequest{
		LastSyncTime: now,
		ClientItems: []*DataItem{
			{
				ID:     "item-1",
				UserID: "user-1",
				Type:   ItemTypeText,
				Name:   "Test Item",
			},
		},
	}

	data, err := json.Marshal(syncReq)
	require.NoError(t, err)

	var decoded SyncRequest
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, 1, len(decoded.ClientItems))
	assert.Equal(t, "item-1", decoded.ClientItems[0].ID)
}
