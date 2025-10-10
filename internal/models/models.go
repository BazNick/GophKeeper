// Package models определяет основные структуры данных, используемые во всем GophKeeper.
// Эти модели представляют пользователей и их зашифрованные элементы данных.
package models

import (
	"time"
)

// ItemType представляет тип данных, хранящихся в DataItem
type ItemType string

const (
	// ItemTypeCredentials представляет пары логин/пароль
	ItemTypeCredentials ItemType = "credentials"
	// ItemTypeText представляет произвольные текстовые данные
	ItemTypeText ItemType = "text"
	// ItemTypeBinary представляет произвольные бинарные данные
	ItemTypeBinary ItemType = "binary"
	// ItemTypeCard представляет данные банковской карты
	ItemTypeCard ItemType = "card"
)

// User представляет зарегистрированного пользователя в системе
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Не сериализуем хэш пароля
	OTPSecret    string    `json:"-"` // Не сериализуем OTP секрет
	OTPEnabled   bool      `json:"otp_enabled"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// DataItem представляет зашифрованный элемент данных, хранимый пользователем
type DataItem struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	Type            ItemType  `json:"type"`
	Name            string    `json:"name"`
	Metadata        string    `json:"metadata"`
	EncryptedData   []byte    `json:"-"` // Сырые зашифрованные байты, не сериализуем
	EncryptionNonce []byte    `json:"-"` // Для дешифрования, не сериализуем
	Version         int64     `json:"version"`
	Deleted         bool      `json:"deleted"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CredentialsData представляет учетные данные логин/пароль
type CredentialsData struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	URL      string `json:"url,omitempty"`
}

// TextData представляет произвольные текстовые данные
type TextData struct {
	Content string `json:"content"`
}

// BinaryData представляет произвольные бинарные данные
type BinaryData struct {
	Content  []byte `json:"content"`
	Filename string `json:"filename,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
}

// CardData представляет данные банковской карты
type CardData struct {
	Number     string `json:"number"`
	HolderName string `json:"holder_name"`
	ExpiryDate string `json:"expiry_date"` // Формат: MM/YY
	CVV        string `json:"cvv"`
	BankName   string `json:"bank_name,omitempty"`
}

// SyncRequest представляет запрос клиента на синхронизацию
type SyncRequest struct {
	LastSyncTime time.Time   `json:"last_sync_time"`
	ClientItems  []*DataItem `json:"client_items"`
}

// SyncResponse представляет ответ сервера на синхронизацию
type SyncResponse struct {
	ServerItems []*DataItem `json:"server_items"`
	SyncTime    time.Time   `json:"sync_time"`
	Conflicts   []string    `json:"conflicts,omitempty"`
}
